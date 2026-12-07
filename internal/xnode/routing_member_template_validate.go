package xnode

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"regexp"
	"strings"
	"unicode"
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

func normalizeMemberRoutingTemplate(id, name string, match routingmatch.Match) (RoutingTemplate, error) {
	id = strings.TrimSpace(id)
	name = strings.TrimSpace(name)
	if !memberTagPattern.MatchString(id) || name == "" || len(name) > maxMemberTemplateNameBytes || utf8.RuneCountInString(name) > maxMemberTemplateNameRunes || hasControlRune(name) {
		return RoutingTemplate{}, ErrInvalid
	}
	domains, err := normalizeMemberDomains(match.Domains)
	if err != nil {
		return RoutingTemplate{}, err
	}
	ips, err := normalizeMemberIPs(match.IPs)
	if err != nil {
		return RoutingTemplate{}, err
	}
	port, err := normalizeMemberPorts(match.Port)
	if err != nil {
		return RoutingTemplate{}, err
	}
	networks, err := normalizeMemberNetworks(match.Networks)
	if err != nil {
		return RoutingTemplate{}, err
	}
	protocols, err := normalizeMemberProtocols(match.Protocols)
	if err != nil {
		return RoutingTemplate{}, err
	}
	if len(domains) == 0 && len(ips) == 0 && port == "" && len(networks) == 0 && len(protocols) == 0 {
		return RoutingTemplate{}, fmt.Errorf("%w: routing template must define at least one matcher", ErrInvalid)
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
	raw, err := json.Marshal(out)
	if err != nil || len(raw) > maxMemberTemplateBytes {
		return RoutingTemplate{}, ErrInvalid
	}
	_, err = routingmatch.Build([]routingmatch.Rule{{ID: out.ID, From: "source", To: "target", Match: out.Match}}, func(selector string) ([]string, error) {
		if len(selector) > 128 || !managedGeoSiteSelector.MatchString(selector) {
			return nil, ErrInvalid
		}
		return []string{"domain:validation.invalid"}, nil
	})
	if err != nil {
		return RoutingTemplate{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	return out, nil
}

func normalizeMemberDomains(input []string) ([]string, error) {
	if len(input) == 0 {
		return nil, nil
	}
	out := make([]string, 0, len(input))
	seen := make(map[string]bool, len(input))
	regexCount := 0
	for _, raw := range input {
		value := strings.TrimSpace(raw)
		if value == "" || hasControlOrSpace(value) {
			return nil, ErrInvalid
		}
		lower := strings.ToLower(value)
		if strings.HasPrefix(lower, "geoip:") || strings.HasPrefix(lower, "ext:") {
			return nil, ErrInvalid
		}
		if strings.HasPrefix(lower, "regexp:") {
			regexCount++
			if regexCount > maxMemberTemplateRegex || len(value) > 256 {
				return nil, ErrInvalid
			}
		} else if strings.HasPrefix(lower, "geosite:") {
			if len(value) > 128 || !managedGeoSiteSelector.MatchString(value) {
				return nil, ErrInvalid
			}
		} else if len(value) > 253 {
			return nil, ErrInvalid
		}
		if seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
		if len(out) > maxMemberTemplateDomains {
			return nil, ErrInvalid
		}
	}
	return out, nil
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
