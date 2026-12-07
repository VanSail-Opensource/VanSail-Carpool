package xnode

import (
	"context"
	"encoding/json"
	"strconv"

	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

// applyReverseEntryPortal injects the panel-managed terminal portal on an entry
// node when a reverse-proxy terminal selects it. The portal and its bridge
// credentials are derived, never administrator-authored. Bridge accounts are
// synthetic managed users so the agent's native-account guard stays satisfied;
// they carry no accounting period and remain outside member principals.
func (s *Service) applyReverseEntryPortal(ctx context.Context, node Node, users []wire.User, native map[string]any, rules []any) ([]wire.User, []any, bool, error) {
	usesTargeted := rulesUseOutboundTag(rules, AutoReverseTargetTag)
	if !node.Enabled || len(users) == 0 || (node.Mode != "" && node.Mode != NodeModeNormal) {
		return users, stripRulesByOutboundTag(rules, AutoReverseTargetTag), false, nil
	}
	terminals, err := s.reverseTerminals(ctx, node.ID)
	if err != nil {
		return nil, nil, false, err
	}
	if len(terminals) == 0 {
		return users, stripRulesByOutboundTag(rules, AutoReverseTargetTag), false, nil
	}
	if len(terminals) > 1 {
		return nil, nil, false, ErrInvalid
	}
	terminal := terminals[0]
	server, _, err := s.reversePortalKeypair(node.ID)
	if err != nil {
		return nil, nil, false, err
	}
	inbounds, err := nativeInbounds(native)
	if err != nil {
		return nil, nil, false, err
	}
	for _, inbound := range inbounds {
		if inbound["tag"] == AutoReversePortalTag {
			return nil, nil, false, ErrInvalid
		}
	}
	inboundsByProxy := reverseInboundTagsByProxy(users)
	var bridges []reverseBridgeRule
	seen := map[int64]bool{}
	existing := map[int]bool{}
	for _, user := range users {
		existing[user.ID] = true
	}
	for _, user := range users {
		proxyID := int64(user.ID)
		if proxyID <= 0 || seen[proxyID] || isReverseBridgeUserID(user.ID) {
			continue
		}
		identity, err := s.repo.XNodeIdentity(ctx, proxyID)
		if err != nil {
			return nil, nil, false, err
		}
		if identity.MemberOwnerID() == "" {
			continue
		}
		bridgeID, err := s.reverseBridgeUserID(terminal.ID, proxyID)
		if err != nil {
			return nil, nil, false, err
		}
		if existing[bridgeID] {
			return nil, nil, false, ErrInvalid
		}
		uuid, tag, err := s.reverseBridge(terminal.ID, proxyID)
		if err != nil {
			return nil, nil, false, err
		}
		seen[proxyID] = true
		account, _ := json.Marshal(map[string]any{
			"id": uuid, "email": "xnode-rp-" + terminal.ID + "-" + strconv.FormatInt(proxyID, 10),
			"reverse": map[string]any{"tag": tag},
		})
		users = append(users, wire.User{
			ID: bridgeID, UUID: uuid, InboundTags: []string{AutoReversePortalTag},
			Credentials:     map[string]json.RawMessage{AutoReversePortalTag: account},
			ConnectionLimit: 0, SpeedLimitMbps: 0,
		})
		bridges = append(bridges, reverseBridgeRule{proxyID: proxyID, tag: tag, inbounds: inboundsByProxy[proxyID]})
	}
	if len(bridges) == 0 {
		return users, stripRulesByOutboundTag(rules, AutoReverseTargetTag), false, nil
	}
	if usesTargeted {
		var err error
		rules, err = expandReverseTargetRules(rules, bridges)
		if err != nil {
			return nil, nil, false, err
		}
	} else {
		for _, bridge := range bridges {
			rules = append(rules, map[string]any{
				"type": "field", "user": []string{userMatcher(bridge.proxyID)}, "outboundTag": bridge.tag,
			})
		}
	}
	inbounds = append(inbounds, map[string]any{
		"tag": AutoReversePortalTag, "listen": "0.0.0.0", "port": AutoReversePortalPort, "protocol": "vless",
		"settings":       map[string]any{"decryption": server},
		"streamSettings": map[string]any{"network": "tcp", "security": "none"},
	})
	raw := make([]any, 0, len(inbounds))
	for _, inbound := range inbounds {
		raw = append(raw, inbound)
	}
	native["inbounds"] = raw
	return users, rules, true, nil
}

// applyReverseTerminalEgress renders one reverse outbound and one dedicated ULA
// outbound per active entry member. The terminal never needs manual credentials.
func (s *Service) applyReverseTerminalEgress(ctx context.Context, node Node, native map[string]any, outs, rules []any) ([]any, []any, error) {
	entry, err := s.repo.XNodeNode(ctx, node.EntryNodeID)
	if err != nil || entry.ID == node.ID || entry.Mode == NodeModeReverseProxy || !entry.Enabled || entry.RetiredAt != nil || entry.RemovingAt != nil {
		return nil, nil, ErrInvalid
	}
	entryConfig, err := s.compileEntry(ctx, entry.ID)
	if err != nil {
		return nil, nil, err
	}
	address, err := s.entryAddress(ctx, entry.ID)
	if err != nil {
		return nil, nil, err
	}
	_, clientEncryption, err := s.reversePortalKeypair(entry.ID)
	if err != nil {
		return nil, nil, err
	}
	outs, directTag := ensureIPv4Default(outs)
	used := outboundTags(outs)
	seen := map[int64]bool{}
	ulaInjected := false
	for _, user := range entryConfig.Users {
		proxyID := int64(user.ID)
		if proxyID <= 0 || seen[proxyID] || isReverseBridgeUserID(user.ID) {
			continue
		}
		identity, err := s.repo.XNodeIdentity(ctx, proxyID)
		if err != nil {
			return nil, nil, err
		}
		if identity.MemberOwnerID() == "" {
			continue
		}
		seen[proxyID] = true
		uuid, tag, err := s.reverseBridge(node.ID, proxyID)
		if err != nil {
			return nil, nil, err
		}
		clientTag := nodeReverseClientPrefix + strconv.FormatInt(proxyID, 10)
		if used[clientTag] {
			return nil, nil, ErrInvalid
		}
		used[clientTag] = true
		outs = append(outs, map[string]any{"tag": clientTag, "protocol": "vless", "settings": map[string]any{
			"address": address, "port": AutoReversePortalPort, "encryption": clientEncryption, "id": uuid,
			"reverse": map[string]any{"tag": tag, "sniffing": map[string]any{
				"enabled": true, "destOverride": []string{"http", "tls", "quic"}, "metadataOnly": false, "routeOnly": false,
			}},
		}})
		if node.DedicatedIPv6 {
			telegramID, ok, err := s.memberTelegramID(ctx, proxyID)
			if err != nil {
				return nil, nil, err
			}
			if ok {
				if ula, err := privateULA(telegramID); err == nil {
					ulaTag := nodeIPv6OutboundPrefix + strconv.FormatInt(proxyID, 10)
					if used[ulaTag] {
						return nil, nil, ErrInvalid
					}
					used[ulaTag] = true
					ulaInjected = true
					outs = append(outs, map[string]any{
						"tag": ulaTag, "protocol": "freedom", "sendThrough": ula.String(),
						"settings":       map[string]any{"finalRules": []any{map[string]any{"action": "allow", "network": "tcp,udp"}}},
						"streamSettings": map[string]any{"sockopt": map[string]any{"domainStrategy": "UseIPv6"}},
					})
					rules = append(rules, map[string]any{"type": "field", "inboundTag": []string{tag}, "ip": []string{"::/0"}, "outboundTag": ulaTag})
				}
			}
		}
		rules = append(rules, map[string]any{"type": "field", "inboundTag": []string{tag}, "outboundTag": directTag})
	}
	if ulaInjected {
		ensureRoutingDomainStrategy(native, "IPIfNonMatch")
	}
	return outs, rules, nil
}
