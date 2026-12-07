package xnode

import (
	"net/netip"
	"strconv"
	"strings"
)

func normalizeMemberIPs(input []string) ([]string, error) {
	if len(input) == 0 {
		return nil, nil
	}
	out := make([]string, 0, len(input))
	seen := make(map[string]bool, len(input))
	for _, raw := range input {
		value := strings.TrimSpace(raw)
		if value == "" || hasControlOrSpace(value) {
			return nil, ErrInvalid
		}
		prefix, err := parseMemberIPPrefix(value)
		if err != nil {
			return nil, err
		}
		canonical := prefix.String()
		if seen[canonical] {
			continue
		}
		seen[canonical] = true
		out = append(out, canonical)
		if len(out) > maxMemberTemplateIPs {
			return nil, ErrInvalid
		}
	}
	return out, nil
}

func parseMemberIPPrefix(value string) (netip.Prefix, error) {
	var prefix netip.Prefix
	if strings.Contains(value, "/") {
		p, err := netip.ParsePrefix(value)
		if err != nil {
			return netip.Prefix{}, ErrInvalid
		}
		prefix = p.Masked()
	} else {
		addr, err := netip.ParseAddr(value)
		if err != nil {
			return netip.Prefix{}, ErrInvalid
		}
		prefix = netip.PrefixFrom(addr, addr.BitLen())
	}
	if prefix.Addr().Is4In6() {
		return netip.Prefix{}, ErrInvalid
	}
	if prefix.Bits() == 0 && (prefix.Addr().Is4() || prefix.Addr().Is6()) {
		return prefix, nil
	}
	for _, blocked := range blockedMemberIPPrefixes {
		if prefix.Overlaps(blocked) {
			return netip.Prefix{}, ErrInvalid
		}
	}
	return prefix, nil
}

func normalizeMemberPorts(raw string) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", nil
	}
	if len(value) > 128 || !memberTemplatePortPattern.MatchString(value) {
		return "", ErrInvalid
	}
	parts := strings.Split(value, ",")
	if len(parts) > maxMemberTemplatePorts {
		return "", ErrInvalid
	}
	normalized := make([]string, 0, len(parts))
	for _, part := range parts {
		if part == "" {
			return "", ErrInvalid
		}
		startText, endText, hasRange := strings.Cut(part, "-")
		start, err := strconv.Atoi(startText)
		if err != nil || start < 1 || start > 65535 {
			return "", ErrInvalid
		}
		if !hasRange {
			normalized = append(normalized, strconv.Itoa(start))
			continue
		}
		end, err := strconv.Atoi(endText)
		if err != nil || end < start || end > 65535 {
			return "", ErrInvalid
		}
		normalized = append(normalized, strconv.Itoa(start)+"-"+strconv.Itoa(end))
	}
	return strings.Join(normalized, ","), nil
}

func normalizeMemberNetworks(input []string) ([]string, error) {
	if len(input) == 0 {
		return nil, nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, 2)
	for _, raw := range input {
		value := strings.ToLower(strings.TrimSpace(raw))
		if value != "tcp" && value != "udp" {
			return nil, ErrInvalid
		}
		if !seen[value] {
			seen[value] = true
			out = append(out, value)
		}
	}
	return out, nil
}

func normalizeMemberProtocols(input []string) ([]string, error) {
	if len(input) == 0 {
		return nil, nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(allowedMemberProtocols))
	for _, raw := range input {
		value := strings.ToLower(strings.TrimSpace(raw))
		if !allowedMemberProtocols[value] {
			return nil, ErrInvalid
		}
		if !seen[value] {
			seen[value] = true
			out = append(out, value)
		}
	}
	return out, nil
}
