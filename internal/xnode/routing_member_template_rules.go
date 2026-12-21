package xnode

import (
	"context"
	"fmt"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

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
