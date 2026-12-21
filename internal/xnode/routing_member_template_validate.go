package xnode

import (
	"context"
	"encoding/json"
	"fmt"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/routingmatch"
	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

const (
	RoutingTemplateScopeGlobal   = "global"
	RoutingTemplateScopeMember   = "member"
	maxMemberRoutingTemplates    = 32
	maxMemberTemplateBytes       = 64 << 10
	maxMemberTemplatesTotalBytes = 256 << 10
	maxMemberTemplateDomains     = 256
	maxMemberTemplateIPs         = 256
	maxMemberTemplateRegex       = 16
	maxMemberTemplatePorts       = 32
	maxMemberTemplateNameRunes   = 64
	maxMemberTemplateNameBytes   = 128
)

// TemplateValidationIssue reports one exact validation error with optional 1-based line number.
type TemplateValidationIssue struct {
	Field   string `json:"field"`
	Line    int    `json:"line,omitempty"`
	Value   string `json:"value,omitempty"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// TemplateValidationError aggregates all issues so saving is rejected with 422.
type TemplateValidationError struct {
	Issues []TemplateValidationIssue `json:"issues"`
}

func (e *TemplateValidationError) Error() string {
	return "ROUTING_TEMPLATE_VALIDATION_FAILED"
}

var (
	memberTemplatePortPattern = regexp.MustCompile(`^[0-9,-]+$`)
	allowedMemberProtocols    = map[string]bool{
		"http":       true,
		"tls":        true,
		"quic":       true,
		"bittorrent": true,
	}
	blockedMemberIPPrefixes = []netip.Prefix{
		netip.MustParsePrefix("0.0.0.0/8"),
		netip.MustParsePrefix("10.0.0.0/8"),
		netip.MustParsePrefix("100.64.0.0/10"),
		netip.MustParsePrefix("127.0.0.0/8"),
		netip.MustParsePrefix("169.254.0.0/16"),
		netip.MustParsePrefix("172.16.0.0/12"),
		netip.MustParsePrefix("192.168.0.0/16"),
		netip.MustParsePrefix("224.0.0.0/4"),
		netip.MustParsePrefix("240.0.0.0/4"),
		netip.MustParsePrefix("::/128"),
		netip.MustParsePrefix("::1/128"),
		netip.MustParsePrefix("::ffff:0:0/96"),
		netip.MustParsePrefix("fc00::/7"),
		netip.MustParsePrefix("fe80::/10"),
		netip.MustParsePrefix("ff00::/8"),
	}
)

func (s *Service) resolveMemberGeoSite(ctx context.Context, selector string) ([]string, error) {
	resolved, err := s.resolveRoutingGeoSiteSelectors(ctx, []string{selector})
	if err != nil {
		return nil, err
	}
	list := resolved[selector]
	if len(list) == 0 {
		return nil, ErrInvalid
	}
	return list, nil
}

// resolveRoutingGeoSiteSelectors queries the active cached geosite.dat via the
// existing queued downloader when configured.
func (s *Service) resolveRoutingGeoSiteSelectors(ctx context.Context, selectors []string) (map[string][]string, error) {
	if s.routingAssets == nil || len(selectors) == 0 {
		return map[string][]string{}, nil
	}
	config, err := s.Global(ctx)
	if err != nil {
		return nil, err
	}
	if config.GeoSiteURL == "" {
		return nil, &PolicyError{"XNODE_GEOSITE_REQUIRED", ErrUnavailable}
	}
	data, err := s.routingAssets.resolve(ctx, config, selectors, s.now, s.downloadRoutingGeoSite)
	if err != nil {
		return nil, geoSitePolicyFailure(err)
	}
	return data.domains, nil
}

func (s *Service) validateMemberRoutingTemplate(ctx context.Context, id, name string, match routingmatch.Match) (RoutingTemplate, error) {
	var issues []TemplateValidationIssue
	id = strings.TrimSpace(id)
	name = strings.TrimSpace(name)
	if !memberTagPattern.MatchString(id) {
		issues = append(issues, TemplateValidationIssue{Field: "name", Value: id, Code: "invalid_id", Message: "Template identifier contains invalid characters."})
	}
	if name == "" || len(name) > maxMemberTemplateNameBytes || utf8.RuneCountInString(name) > maxMemberTemplateNameRunes || hasControlRune(name) {
		issues = append(issues, TemplateValidationIssue{Field: "name", Value: name, Code: "invalid_name", Message: "Template name is required and must be at most 64 characters without control characters."})
	}

	domains, domainIssues := collectMemberDomains(ctx, match.Domains, s.resolveMemberGeoSite)
	issues = append(issues, domainIssues...)

	ips, ipIssues := collectMemberIPs(match.IPs)
	issues = append(issues, ipIssues...)

	port, portIssues := collectMemberPorts(match.Port)
	issues = append(issues, portIssues...)

	networks, netIssues := collectMemberNetworks(match.Networks)
	issues = append(issues, netIssues...)

	protocols, protoIssues := collectMemberProtocols(match.Protocols)
	issues = append(issues, protoIssues...)

	if len(domains) == 0 && len(ips) == 0 && port == "" && len(networks) == 0 && len(protocols) == 0 && len(issues) == 0 {
		issues = append(issues, TemplateValidationIssue{Field: "domains", Code: "empty_match", Message: "Define at least one domain, IP/CIDR, port, network, or protocol matcher."})
	}

	out := RoutingTemplate{
		ID:    id,
		Name:  name,
		Scope: RoutingTemplateScopeMember,
		Match: routingmatch.Match{
			Domains:   domains,
			IPs:       ips,
			Port:      port,
			Networks:  networks,
			Protocols: protocols,
		},
	}

	if len(issues) == 0 {
		raw, err := json.Marshal(out)
		if err != nil || len(raw) > maxMemberTemplateBytes {
			issues = append(issues, TemplateValidationIssue{Field: "xray", Code: "template_too_large", Message: "Template exceeds the 64 KiB size limit."})
		}
	}

	// Real routingmatch.Build + Xray-core router rule compile dry-run when field checks pass.
	if len(issues) == 0 {
		_, err := routingmatch.Build([]routingmatch.Rule{{ID: out.ID, From: "source", To: "target", Match: out.Match}}, func(selector string) ([]string, error) {
			return s.resolveMemberGeoSite(ctx, selector)
		})
		if err != nil {
			issues = append(issues, TemplateValidationIssue{Field: "graph", Code: "routing_build_error", Message: err.Error()})
		} else {
			rule := managedNativeRule(routingmatch.Rule{ID: out.ID, Match: out.Match}, 1, wire.BuiltinBlockOutboundTag)
			doc, _ := json.Marshal(map[string]any{
				"inbounds":  []any{},
				"outbounds": []any{map[string]any{"tag": wire.BuiltinBlockOutboundTag, "protocol": "blackhole"}},
				"routing":   map[string]any{"rules": []any{rule}},
			})
			if validation := ValidateClientConfigurationDocument(doc); !validation.Valid {
				issues = append(issues, TemplateValidationIssue{Field: "xray", Code: "xray_compile_error", Message: "Xray-core rejected the compiled routing rule."})
			}
		}
	}

	if len(issues) > 0 {
		return RoutingTemplate{}, &TemplateValidationError{Issues: issues}
	}
	return out, nil
}

func collectMemberDomains(ctx context.Context, input []string, resolveGeo func(context.Context, string) ([]string, error)) ([]string, []TemplateValidationIssue) {
	if len(input) == 0 {
		return nil, nil
	}
	var out []string
	var issues []TemplateValidationIssue
	seen := make(map[string]bool, len(input))
	regexCount := 0
	for i, raw := range input {
		line := i + 1
		value := strings.TrimSpace(raw)
		if value == "" {
			continue
		}
		if hasControlOrSpace(value) {
			issues = append(issues, TemplateValidationIssue{Field: "domains", Line: line, Value: value, Code: "invalid_domain_syntax", Message: "Domain rules must not contain whitespace or control characters."})
			continue
		}
		lower := strings.ToLower(value)
		if strings.HasPrefix(lower, "geoip:") || strings.HasPrefix(lower, "ext:") {
			issues = append(issues, TemplateValidationIssue{Field: "domains", Line: line, Value: value, Code: "forbidden_selector", Message: "geoip: and ext: selectors are not allowed in member domain rules."})
			continue
		}
		if strings.HasPrefix(lower, "regexp:") {
			regexCount++
			if regexCount > maxMemberTemplateRegex || len(value) > 256 {
				issues = append(issues, TemplateValidationIssue{Field: "domains", Line: line, Value: value, Code: "invalid_regex", Message: "Too many regexp rules (max 16) or expression exceeds 256 bytes."})
				continue
			}
			pattern := value[len("regexp:"):]
			if _, err := regexp.Compile(pattern); err != nil {
				issues = append(issues, TemplateValidationIssue{Field: "domains", Line: line, Value: value, Code: "invalid_regex", Message: fmt.Sprintf("Invalid RE2 regular expression: %v", err)})
				continue
			}
		} else if strings.HasPrefix(lower, "geosite:") {
			if len(value) > 128 || !managedGeoSiteSelector.MatchString(value) {
				issues = append(issues, TemplateValidationIssue{Field: "domains", Line: line, Value: value, Code: "invalid_geosite_syntax", Message: "Malformed geosite selector syntax."})
				continue
			}
			if _, err := resolveGeo(ctx, value); err != nil {
				issues = append(issues, TemplateValidationIssue{Field: "domains", Line: line, Value: value, Code: "unknown_geosite", Message: "GeoSite group does not exist in the active geosite.dat catalog."})
				continue
			}
		} else if len(value) > 253 {
			issues = append(issues, TemplateValidationIssue{Field: "domains", Line: line, Value: value, Code: "domain_too_long", Message: "Domain entry exceeds 253 bytes."})
			continue
		}
		if seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
		if len(out) > maxMemberTemplateDomains {
			issues = append(issues, TemplateValidationIssue{Field: "domains", Line: line, Value: value, Code: "too_many_domains", Message: "At most 256 domain entries are permitted."})
		}
	}
	return out, issues
}

func collectMemberIPs(input []string) ([]string, []TemplateValidationIssue) {
	if len(input) == 0 {
		return nil, nil
	}
	var out []string
	var issues []TemplateValidationIssue
	seen := make(map[string]bool, len(input))
	for i, raw := range input {
		line := i + 1
		value := strings.TrimSpace(raw)
		if value == "" {
			continue
		}
		if hasControlOrSpace(value) {
			issues = append(issues, TemplateValidationIssue{Field: "ips", Line: line, Value: value, Code: "invalid_ip", Message: "IP/CIDR must not contain spaces or control characters."})
			continue
		}
		prefix, err := parseMemberIPPrefix(value)
		if err != nil {
			code := "invalid_cidr"
			msg := "Invalid IP address or CIDR prefix."
			if _, pErr := netip.ParsePrefix(value); pErr == nil {
				code = "blocked_private_ip"
				msg = "Private, loopback, link-local, or reserved IP ranges are prohibited in custom templates."
			} else if _, aErr := netip.ParseAddr(value); aErr == nil {
				code = "blocked_private_ip"
				msg = "Private, loopback, link-local, or reserved IP addresses are prohibited in custom templates."
			}
			issues = append(issues, TemplateValidationIssue{Field: "ips", Line: line, Value: value, Code: code, Message: msg})
			continue
		}
		canonical := prefix.String()
		if seen[canonical] {
			continue
		}
		seen[canonical] = true
		out = append(out, canonical)
		if len(out) > maxMemberTemplateIPs {
			issues = append(issues, TemplateValidationIssue{Field: "ips", Line: line, Value: value, Code: "too_many_ips", Message: "At most 256 IP/CIDR entries are permitted."})
		}
	}
	return out, issues
}

func collectMemberPorts(raw string) (string, []TemplateValidationIssue) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", nil
	}
	if len(value) > 128 || !memberTemplatePortPattern.MatchString(value) {
		return "", []TemplateValidationIssue{{Field: "port", Value: value, Code: "invalid_port_range", Message: "Ports must use digits, commas, and hyphens only (1-65535)."}}
	}
	parts := strings.Split(value, ",")
	if len(parts) > maxMemberTemplatePorts {
		return "", []TemplateValidationIssue{{Field: "port", Value: value, Code: "too_many_ports", Message: "At most 32 port entries are permitted."}}
	}
	var out []string
	var issues []TemplateValidationIssue
	for _, part := range parts {
		if part == "" {
			issues = append(issues, TemplateValidationIssue{Field: "port", Value: value, Code: "invalid_port_range", Message: "Empty port item in comma-separated list."})
			continue
		}
		aText, bText, isRange := strings.Cut(part, "-")
		a, err := strconv.Atoi(aText)
		if err != nil || a < 1 || a > 65535 {
			issues = append(issues, TemplateValidationIssue{Field: "port", Value: part, Code: "invalid_port_range", Message: "Port must be between 1 and 65535."})
			continue
		}
		if !isRange {
			out = append(out, strconv.Itoa(a))
			continue
		}
		b, err := strconv.Atoi(bText)
		if err != nil || b < a || b > 65535 {
			issues = append(issues, TemplateValidationIssue{Field: "port", Value: part, Code: "invalid_port_range", Message: "Port range must satisfy 1 <= start <= end <= 65535."})
			continue
		}
		out = append(out, strconv.Itoa(a)+"-"+strconv.Itoa(b))
	}
	return strings.Join(out, ","), issues
}

func collectMemberNetworks(input []string) ([]string, []TemplateValidationIssue) {
	if len(input) == 0 {
		return nil, nil
	}
	var out []string
	var issues []TemplateValidationIssue
	seen := map[string]bool{}
	for i, raw := range input {
		v := strings.ToLower(strings.TrimSpace(raw))
		if v != "tcp" && v != "udp" {
			issues = append(issues, TemplateValidationIssue{Field: "networks", Line: i + 1, Value: raw, Code: "invalid_network", Message: "Network must be tcp or udp."})
			continue
		}
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out, issues
}

func collectMemberProtocols(input []string) ([]string, []TemplateValidationIssue) {
	if len(input) == 0 {
		return nil, nil
	}
	var out []string
	var issues []TemplateValidationIssue
	seen := map[string]bool{}
	for i, raw := range input {
		v := strings.ToLower(strings.TrimSpace(raw))
		if !allowedMemberProtocols[v] {
			issues = append(issues, TemplateValidationIssue{Field: "protocols", Line: i + 1, Value: raw, Code: "invalid_protocol", Message: "Protocol must be http, tls, quic, or bittorrent."})
			continue
		}
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out, issues
}

func hasControlRune(value string) bool {
	for _, r := range value {
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}

func hasControlOrSpace(value string) bool {
	for _, r := range value {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			return true
		}
	}
	return false
}
