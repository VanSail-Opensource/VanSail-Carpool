package xnode

import (
	"context"
	"encoding/json"
	"net/netip"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/routingmatch"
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

func (e *TemplateValidationError) Unwrap() error {
	return ErrInvalid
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
		// No active geosite catalog configured; defer live group lookup until compilation.
		out := make(map[string][]string, len(selectors))
		for _, sel := range selectors {
			label := strings.Map(func(r rune) rune {
				if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
					return r
				}
				return '-'
			}, strings.ToLower(strings.TrimPrefix(sel, "geosite:")))
			label = strings.Trim(label, "-")
			if label == "" {
				label = "group"
			}
			out[sel] = []string{"full:" + label + ".geosite.invalid"}
		}
		return out, nil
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
			const dryRunTag = "block"
			rule := managedNativeRule(routingmatch.Rule{ID: out.ID, Match: out.Match}, 1, dryRunTag)
			doc, _ := json.Marshal(map[string]any{
				"inbounds":  []any{},
				"outbounds": []any{map[string]any{"tag": dryRunTag, "protocol": "blackhole"}},
				"routing":   map[string]any{"rules": []any{rule}},
			})
			if validation := ValidateClientConfigurationDocument(doc); !validation.Valid {
				msg := "Xray-core rejected the compiled routing rule."
				if validation.Detail != "" {
					msg += " " + validation.Detail
				}
				issues = append(issues, TemplateValidationIssue{Field: "xray", Code: "xray_compile_error", Message: msg})
			}
		}
	}

	if len(issues) > 0 {
		return RoutingTemplate{}, &TemplateValidationError{Issues: issues}
	}
	return out, nil
}
