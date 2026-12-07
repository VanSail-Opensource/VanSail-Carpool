package xnode

import (
	"maps"
	"slices"
	"strconv"

	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

type reverseBridgeRule struct {
	proxyID  int64
	tag      string
	inbounds map[string]bool
}

func reverseInboundTagsByProxy(users []wire.User) map[int64]map[string]bool {
	byProxy := make(map[int64]map[string]bool, len(users))
	for _, user := range users {
		proxyID := int64(user.ID)
		if proxyID <= 0 || isReverseBridgeUserID(user.ID) {
			continue
		}
		set := byProxy[proxyID]
		if set == nil {
			set = map[string]bool{}
			byProxy[proxyID] = set
		}
		for _, tag := range user.InboundTags {
			if tag != "" {
				set[tag] = true
			}
		}
	}
	return byProxy
}

func rulesUseOutboundTag(rules []any, outboundTag string) bool {
	for _, raw := range rules {
		rule, ok := raw.(map[string]any)
		if ok && rule["outboundTag"] == outboundTag {
			return true
		}
	}
	return false
}

func validateReverseTargetRules(rules []any) (valid, used bool) {
	for _, raw := range rules {
		rule, ok := raw.(map[string]any)
		if !ok || rule["outboundTag"] != AutoReverseTargetTag {
			continue
		}
		if ruleHasUserFilter(rule) {
			return false, false
		}
		used = true
	}
	return true, used
}

func ruleHasUserFilter(rule map[string]any) bool {
	values, exists := rule["user"]
	if !exists || values == nil {
		return false
	}
	switch list := values.(type) {
	case []string:
		return len(list) > 0
	case []any:
		return len(list) > 0
	default:
		return true
	}
}

func ruleInboundTags(rule map[string]any) []string {
	switch raw := rule["inboundTag"].(type) {
	case []string:
		return raw
	case []any:
		tags := make([]string, 0, len(raw))
		for _, item := range raw {
			if s, ok := item.(string); ok && s != "" {
				tags = append(tags, s)
			}
		}
		return tags
	default:
		return nil
	}
}

func bridgeMatchesInbounds(inbounds map[string]bool, required []string) bool {
	if len(required) == 0 {
		return true
	}
	return slices.ContainsFunc(required, func(tag string) bool { return inbounds[tag] })
}

func stripRulesByOutboundTag(rules []any, outboundTag string) []any {
	if !rulesUseOutboundTag(rules, outboundTag) {
		return rules
	}
	kept := make([]any, 0, len(rules))
	for _, raw := range rules {
		if rule, ok := raw.(map[string]any); ok && rule["outboundTag"] == outboundTag {
			continue
		}
		kept = append(kept, raw)
	}
	return kept
}

func expandReverseTargetRules(rules []any, bridges []reverseBridgeRule) ([]any, error) {
	expanded := make([]any, 0, len(rules)+len(bridges))
	for _, raw := range rules {
		rule, ok := raw.(map[string]any)
		if !ok || rule["outboundTag"] != AutoReverseTargetTag {
			expanded = append(expanded, raw)
			continue
		}
		if ruleHasUserFilter(rule) {
			return nil, ErrInvalid
		}
		requiredInbounds := ruleInboundTags(rule)
		for _, bridge := range bridges {
			if !bridgeMatchesInbounds(bridge.inbounds, requiredInbounds) {
				continue
			}
			cloned := maps.Clone(rule)
			cloned["type"] = "field"
			cloned["user"] = []string{userMatcher(bridge.proxyID)}
			cloned["outboundTag"] = bridge.tag
			expanded = append(expanded, cloned)
		}
	}
	return expanded, nil
}

func dedicatedULAOutbound(tag, address string) map[string]any {
	return map[string]any{
		"tag": tag, "protocol": "freedom", "sendThrough": address,
		"settings":       map[string]any{"finalRules": []any{map[string]any{"action": "allow", "network": "tcp,udp"}}},
		"streamSettings": map[string]any{"sockopt": map[string]any{"domainStrategy": "UseIPv6"}},
	}
}

func appendReverseMemberEgress(outs, rules []any, used map[string]bool, bridgeTag, directTag string, proxyID, telegramID int64, includeULA bool) ([]any, []any, bool, error) {
	injected := false
	if includeULA {
		if ula, err := privateULA(telegramID); err == nil {
			ulaTag := nodeIPv6OutboundPrefix + strconv.FormatInt(proxyID, 10)
			if used[ulaTag] {
				return nil, nil, false, ErrInvalid
			}
			used[ulaTag] = true
			injected = true
			outs = append(outs, dedicatedULAOutbound(ulaTag, ula.String()))
			rules = append(rules, map[string]any{"type": "field", "inboundTag": []string{bridgeTag}, "ip": []string{"::/0"}, "outboundTag": ulaTag})
		}
	}
	fallback := map[string]any{"type": "field", "inboundTag": []string{bridgeTag}, "outboundTag": directTag}
	if injected {
		// Xray evaluates rules without ip conditions before IPIfNonMatch DNS
		// resolution; constrain the fallback to 0.0.0.0/0 so domains resolve first.
		fallback["ip"] = []string{"0.0.0.0/0"}
	}
	rules = append(rules, fallback)
	return outs, rules, injected, nil
}
