package xnode

import (
	"context"
	"strconv"
	"strings"

	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

const (
	nodeIPv6OutboundPrefix  = "xnode-ula-"
	nodeReverseClientPrefix = "xnode-rp-client-"
)

// applyDedicatedEgress appends generated egress rules after all
// administrator-authored and member-chosen rules. Explicit rules therefore keep
// precedence; unmatched traffic receives the automatic default.
func (s *Service) applyDedicatedEgress(ctx context.Context, node Node, users []wire.User, native map[string]any, outs, rules []any, entryPortal bool) ([]any, []any, error) {
	if node.Mode == "" {
		node.Mode = NodeModeNormal
	}
	if node.Mode == NodeModeReverseProxy {
		if !node.Enabled || node.RetiredAt != nil || node.RemovingAt != nil {
			return outs, rules, nil
		}
		return s.applyReverseTerminalEgress(ctx, node, native, outs, rules)
	}
	if entryPortal {
		return outs, rules, nil
	}
	return s.applyDedicatedIPv6(ctx, node, users, native, outs, rules)
}

func (s *Service) applyDedicatedIPv6(ctx context.Context, node Node, users []wire.User, native map[string]any, outs, rules []any) ([]any, []any, error) {
	if !node.DedicatedIPv6 {
		return outs, rules, nil
	}
	used := outboundTags(outs)
	seen := map[int64]bool{}
	injected := false
	for _, user := range users {
		proxyID := int64(user.ID)
		if proxyID <= 0 || seen[proxyID] || isReverseBridgeUserID(user.ID) {
			continue
		}
		seen[proxyID] = true
		telegramID, ok, err := s.memberTelegramID(ctx, proxyID)
		if err != nil {
			return nil, nil, err
		}
		if !ok {
			continue
		}
		address, err := privateULA(telegramID)
		if err != nil {
			continue
		}
		tag := nodeIPv6OutboundPrefix + strconv.FormatInt(proxyID, 10)
		if used[tag] {
			return nil, nil, ErrInvalid
		}
		used[tag] = true
		injected = true
		outs = append(outs, map[string]any{
			"tag": tag, "protocol": "freedom", "sendThrough": address.String(),
			"settings":       map[string]any{"finalRules": []any{map[string]any{"action": "allow", "network": "tcp,udp"}}},
			"streamSettings": map[string]any{"sockopt": map[string]any{"domainStrategy": "UseIPv6"}},
		})
		rules = append(rules, map[string]any{
			"type": "field", "user": []string{userMatcher(proxyID)}, "ip": []string{"::/0"}, "outboundTag": tag,
		})
	}
	if injected {
		ensureRoutingDomainStrategy(native, "IPIfNonMatch")
	}
	return outs, rules, nil
}

func nativeInbounds(native map[string]any) ([]map[string]any, error) {
	raw, ok := native["inbounds"].([]any)
	if !ok {
		return nil, ErrInvalid
	}
	inbounds := make([]map[string]any, 0, len(raw))
	for _, item := range raw {
		inbound, ok := item.(map[string]any)
		if !ok {
			return nil, ErrInvalid
		}
		inbounds = append(inbounds, inbound)
	}
	return inbounds, nil
}

func outboundTags(outs []any) map[string]bool {
	tags := map[string]bool{}
	for _, raw := range outs {
		if out, ok := raw.(map[string]any); ok {
			if tag, _ := out["tag"].(string); tag != "" {
				tags[tag] = true
			}
		}
	}
	return tags
}

func freedomUsesIPv4(out map[string]any) bool {
	if out["protocol"] != "freedom" {
		return false
	}
	stream, _ := out["streamSettings"].(map[string]any)
	sockopt, _ := stream["sockopt"].(map[string]any)
	strategy, _ := sockopt["domainStrategy"].(string)
	return strategy == "UseIPv4"
}

func moveOutboundFirst(outs []any, index int) []any {
	if index <= 0 || index >= len(outs) {
		return outs
	}
	reordered := make([]any, 0, len(outs))
	reordered = append(reordered, outs[index])
	reordered = append(reordered, outs[:index]...)
	reordered = append(reordered, outs[index+1:]...)
	return reordered
}

// ensureIPv4Default returns a UseIPv4 freedom handler and guarantees that it is
// the first outbound (Xray's default route). Legacy freedom outbounds without
// UseIPv4 are not reused so IPv4 fallback never leaks over IPv6.
func ensureIPv4Default(outs []any) ([]any, string) {
	used := outboundTags(outs)
	for i, raw := range outs {
		out, _ := raw.(map[string]any)
		if tag, _ := out["tag"].(string); tag == "direct-v4" && freedomUsesIPv4(out) {
			return moveOutboundFirst(outs, i), "direct-v4"
		}
	}
	for i, raw := range outs {
		out, _ := raw.(map[string]any)
		if !freedomUsesIPv4(out) {
			continue
		}
		tag, _ := out["tag"].(string)
		if tag == "" {
			tag = "direct-v4"
			if used[tag] {
				tag = "_xnode_direct_v4"
			}
			out["tag"] = tag
		}
		return moveOutboundFirst(outs, i), tag
	}
	tag := "direct-v4"
	if used[tag] {
		tag = "_xnode_direct_v4"
	}
	return append([]any{map[string]any{
		"tag": tag, "protocol": "freedom",
		"settings":       map[string]any{"finalRules": []any{map[string]any{"action": "allow", "network": "tcp,udp"}}},
		"streamSettings": map[string]any{"sockopt": map[string]any{"domainStrategy": "UseIPv4"}},
	}}, outs...), tag
}

func ensureRoutingDomainStrategy(native map[string]any, fallback string) {
	routing, _ := native["routing"].(map[string]any)
	if routing == nil {
		routing = map[string]any{}
		native["routing"] = routing
	}
	strategy, _ := routing["domainStrategy"].(string)
	if strategy == "" || strategy == "AsIs" {
		routing["domainStrategy"] = fallback
	}
}

func (s *Service) memberTelegramID(ctx context.Context, proxyUserID int64) (int64, bool, error) {
	identity, err := s.repo.XNodeIdentity(ctx, proxyUserID)
	if err != nil {
		return 0, false, err
	}
	owner := identity.MemberOwnerID()
	if owner == "" {
		return 0, false, nil
	}
	user, err := s.repo.UserByID(ctx, owner)
	if err != nil {
		return 0, false, err
	}
	return user.TelegramID, user.TelegramID > 0, nil
}

func entryHost(raw string) string {
	return strings.Trim(strings.TrimSpace(raw), "[]")
}
