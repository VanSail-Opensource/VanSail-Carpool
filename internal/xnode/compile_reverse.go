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
			ConnectionLimit: 0,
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

// applyReverseTerminalEgress renders one reverse outbound, one dedicated ULA
// outbound, and one egress policy entry per active entry member.
func (s *Service) applyReverseTerminalEgress(ctx context.Context, node Node, native map[string]any, outs, rules []any) ([]any, []any, map[string]wire.ReverseBridgePolicy, error) {
	entry, err := s.repo.XNodeNode(ctx, node.EntryNodeID)
	if err != nil || entry.ID == node.ID || entry.Mode == NodeModeReverseProxy || !entry.Enabled || entry.RetiredAt != nil || entry.RemovingAt != nil {
		return nil, nil, nil, ErrInvalid
	}
	entryConfig, err := s.compileEntry(ctx, entry.ID)
	if err != nil {
		return nil, nil, nil, err
	}
	address, err := s.entryAddress(ctx, entry.ID)
	if err != nil {
		return nil, nil, nil, err
	}
	_, clientEncryption, err := s.reversePortalKeypair(entry.ID)
	if err != nil {
		return nil, nil, nil, err
	}
	outs, directTag := ensureIPv4Default(outs)
	used := outboundTags(outs)
	seen := map[int64]bool{}
	var policies map[string]wire.ReverseBridgePolicy
	ulaInjected := false
	for _, user := range entryConfig.Users {
		proxyID := int64(user.ID)
		if proxyID <= 0 || seen[proxyID] || isReverseBridgeUserID(user.ID) {
			continue
		}
		identity, err := s.repo.XNodeIdentity(ctx, proxyID)
		if err != nil {
			return nil, nil, nil, err
		}
		if identity.MemberOwnerID() == "" {
			continue
		}
		seen[proxyID] = true
		uuid, tag, err := s.reverseBridge(node.ID, proxyID)
		if err != nil {
			return nil, nil, nil, err
		}
		clientTag := nodeReverseClientPrefix + strconv.FormatInt(proxyID, 10)
		if used[clientTag] {
			return nil, nil, nil, ErrInvalid
		}
		used[clientTag] = true
		outs = append(outs, map[string]any{"tag": clientTag, "protocol": "vless", "settings": map[string]any{
			"address": address, "port": AutoReversePortalPort, "encryption": clientEncryption, "id": uuid,
			"reverse": map[string]any{"tag": tag, "sniffing": map[string]any{
				"enabled": true, "destOverride": []string{"http", "tls", "quic"}, "metadataOnly": false, "routeOnly": false,
			}},
		}})
		if fp := wire.NormalizeFingerprintProfile(user.FingerprintProfile); fp != wire.FingerprintOff || user.EIMNATEnabled {
			if policies == nil {
				policies = make(map[string]wire.ReverseBridgePolicy)
			}
			policies[tag] = wire.ReverseBridgePolicy{
				UserID:             user.ID,
				FingerprintProfile: fp,
				EIMNATEnabled:      user.EIMNATEnabled,
			}
		}
		var telegramID int64
		var includeULA bool
		if node.DedicatedIPv6 {
			var err error
			telegramID, includeULA, err = s.memberTelegramID(ctx, proxyID)
			if err != nil {
				return nil, nil, nil, err
			}
		}
		var memberULA bool
		outs, rules, memberULA, err = appendReverseMemberEgress(outs, rules, used, tag, directTag, proxyID, telegramID, includeULA)
		if err != nil {
			return nil, nil, nil, err
		}
		ulaInjected = ulaInjected || memberULA
	}
	if ulaInjected {
		ensureRoutingDomainStrategy(native, "IPIfNonMatch")
	}
	return outs, rules, policies, nil
}
