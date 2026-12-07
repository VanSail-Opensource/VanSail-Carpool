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
func (s *Service) applyDedicatedEgress(ctx context.Context, node Node, users []wire.User, dedicated map[int64]int64, native map[string]any, outs, rules []any, entryPortal bool) ([]any, []any, error) {
	if node.Mode == "" {
		node.Mode = NodeModeNormal
	}
	if node.Mode == NodeModeReverseProxy {
		return s.applyReverseTerminalEgress(ctx, node, native, outs, rules)
	}
	if entryPortal {
		return outs, rules, nil
	}
	return applyDedicatedIPv6(users, dedicated, outs, rules)
}

func applyDedicatedIPv6(users []wire.User, dedicated map[int64]int64, outs, rules []any) ([]any, []any, error) {
	used := outboundTags(outs)
	active := map[int64]bool{}
	for _, user := range users {
		if user.ID > 0 {
			active[int64(user.ID)] = true
		}
	}
	for proxyID, telegramID := range dedicated {
		if !active[proxyID] {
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
		outs = append(outs, map[string]any{
			"tag": tag, "protocol": "freedom", "sendThrough": address.String(),
			"settings":       map[string]any{"finalRules": []any{map[string]any{"action": "allow", "network": "tcp,udp"}}},
			"streamSettings": map[string]any{"sockopt": map[string]any{"domainStrategy": "UseIPv6"}},
		})
		rules = append(rules, map[string]any{
			"type": "field", "user": []string{userMatcher(proxyID)}, "ip": []string{"::/0"}, "outboundTag": tag,
		})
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

// ensureIPv4Default returns a stable direct-v4 handler and guarantees that it is
// the first outbound (Xray's default route).
func ensureIPv4Default(outs []any) ([]any, string) {
	for _, raw := range outs {
		out, _ := raw.(map[string]any)
		if tag, _ := out["tag"].(string); tag == "direct-v4" && out["protocol"] == "freedom" {
			return outs, "direct-v4"
		}
	}
	for _, raw := range outs {
		out, _ := raw.(map[string]any)
		if out["protocol"] == "freedom" {
			tag, _ := out["tag"].(string)
			if tag == "" {
				tag = "direct-v4"
				out["tag"] = tag
			}
			return outs, tag
		}
	}
	tag := "direct-v4"
	return append([]any{map[string]any{
		"tag": tag, "protocol": "freedom",
		"settings":       map[string]any{"finalRules": []any{map[string]any{"action": "allow", "network": "tcp,udp"}}},
		"streamSettings": map[string]any{"sockopt": map[string]any{"domainStrategy": "UseIPv4"}},
	}}, outs...), tag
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
