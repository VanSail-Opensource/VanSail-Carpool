package xnode

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/validation"
	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

func (s *Service) Compile(ctx context.Context, nodeID string) (wire.Config, error) {
	return s.compile(ctx, nodeID, nil, nil, nil, nil)
}
func (s *Service) compile(ctx context.Context, nodeID string, replacement *Configuration, shared *Snippet, fleet *GlobalConfig, member *Customization) (wire.Config, error) {
	s = s.withCompileReads(nodeID)
	restoreDocuments := s.repo.(*compileReads).useDocuments(replacement, shared)
	defer restoreDocuments()
	if fleet != nil {
		s.globalSettings.publish(*fleet)
	}
	node, settings, err := s.Node(ctx, nodeID)
	if err != nil {
		return wire.Config{}, err
	}
	profile, err := s.repo.XNodeConfiguration(ctx, node.ConfigID)
	if err != nil {
		return wire.Config{}, err
	}
	raw, err := s.vault.Decrypt("xnode.config."+profile.ID, profile.DocumentCipher)
	if err != nil {
		return wire.Config{}, err
	}
	if len(raw) > wire.MaxFrameBytes || validation.JSONDocument([]byte(raw)) != nil {
		return wire.Config{}, ErrInvalid
	}
	var native map[string]any
	if err = json.Unmarshal([]byte(raw), &native); err != nil {
		return wire.Config{}, ErrInvalid
	}
	if !validShadowsocksMethods(native) {
		return wire.Config{}, ErrInvalid
	}
	for _, id := range profile.SnippetIDs {
		snippet, err := s.repo.XNodeSnippet(ctx, id)
		if err != nil {
			return wire.Config{}, err
		}
		text, err := s.vault.Decrypt("xnode.snippet."+id, snippet.DocumentCipher)
		if err != nil {
			return wire.Config{}, err
		}
		var objects []any
		if err = json.Unmarshal([]byte(text), &objects); err != nil {
			return wire.Config{}, ErrInvalid
		}
		if err = appendSharedSnippet(native, snippet.Kind, objects); err != nil {
			return wire.Config{}, err
		}
	}
	applyNodeDNS(native, settings)
	global, err := s.Global(ctx)
	if err != nil {
		return wire.Config{}, err
	}
	settings.Firewall = global.FirewallDetection.Apply(settings.Firewall)
	ports, hashes, err := GlobalWire(global, native)
	if err != nil {
		return wire.Config{}, err
	}
	users, err := s.nodeUsers(ctx, node, native, global)
	if err != nil {
		return wire.Config{}, err
	}
	customizations, err := s.repo.XNodeCustomizations(ctx, nodeID)
	if err != nil {
		return wire.Config{}, err
	}
	if member != nil {
		replaced := false
		for i := range customizations {
			if customizationOwner(customizations[i]) == customizationOwner(*member) {
				customizations[i] = *member
				replaced = true
			}
		}
		if !replaced {
			customizations = append(customizations, *member)
		}
	}
	active := map[string]bool{}
	ownerSelectors := map[string][]string{}
	for _, custom := range customizations {
		if custom.UserID != "" {
			ownerSelectors[custom.UserID] = nil
		}
	}
	for _, user := range users {
		identity, err := s.repo.XNodeIdentity(ctx, int64(user.ID))
		if err != nil {
			return wire.Config{}, err
		}
		active[identityCustomizationOwner(identity)] = true
		if owner := identity.MemberOwnerID(); owner != "" {
			if selectors, wanted := ownerSelectors[owner]; wanted {
				ownerSelectors[owner] = append(selectors, userMatcher(int64(user.ID)))
			}
		}
	}
	memberOutbounds, memberRules, managedOwners, err := s.managedRouting(ctx, nodeID, users)
	if err != nil {
		return wire.Config{}, err
	}
	memberTags := []string{}
	for _, raw := range memberOutbounds {
		out := raw.(map[string]any)
		memberTags = append(memberTags, out["tag"].(string))
	}
	for _, custom := range customizations {
		if managedOwners[custom.ProxyUserID] {
			continue
		}
		if !active[customizationOwner(custom)] {
			continue
		}
		var outs, rules []any
		if err = s.open("xnode.outbounds."+customizationOwner(custom)+"."+nodeID, custom.OutboundsCipher, &outs); err != nil {
			return wire.Config{}, err
		}
		if err = s.open("xnode.routing."+customizationOwner(custom)+"."+nodeID, custom.RoutingCipher, &rules); err != nil {
			return wire.Config{}, err
		}
		if selectors := ownerSelectors[custom.UserID]; len(selectors) > 0 {
			for _, raw := range rules {
				if rule, ok := raw.(map[string]any); ok {
					rule["user"] = selectors
				}
			}
		}
		for _, raw := range outs {
			out, ok := raw.(map[string]any)
			if !ok {
				return wire.Config{}, ErrInvalid
			}
			tag, _ := out["tag"].(string)
			memberTags = append(memberTags, tag)
		}
		memberOutbounds = append(memberOutbounds, outs...)
		memberRules = append(memberRules, rules...)
	}
	outs, ok := native["outbounds"].([]any)
	if !ok {
		return wire.Config{}, ErrInvalid
	}
	outs, hasOuts, err := expandMarker(outs, "UserOutbound", memberOutbounds)
	if err != nil {
		return wire.Config{}, err
	}
	routing, _ := native["routing"].(map[string]any)
	if routing == nil {
		routing = map[string]any{}
	}
	rules, _ := routing["rules"].([]any)
	if rules == nil {
		rules = []any{}
	}
	rules, hasRules, err := expandMarker(rules, "UserRouting", memberRules)
	if err != nil {
		return wire.Config{}, err
	}
	if hasOuts != hasRules {
		return wire.Config{}, ErrInvalid
	}
	if len(memberOutbounds) > 0 && (!hasOuts || !hasRules) {
		return wire.Config{}, ErrInvalid
	}
	users, rules, portalInjected, err := s.applyReverseEntryPortal(ctx, node, users, native, rules)
	if err != nil {
		return wire.Config{}, err
	}
	var reversePolicies map[string]wire.ReverseBridgePolicy
	outs, rules, reversePolicies, err = s.applyDedicatedEgress(ctx, node, users, native, outs, rules, portalInjected)
	if err != nil {
		return wire.Config{}, err
	}
	native["outbounds"] = outs
	routing["rules"] = rules
	native["routing"] = routing
	nativeJSON, err := json.Marshal(native)
	if err != nil {
		return wire.Config{}, err
	}
	config := wire.Config{Xray: nativeJSON, Users: users, Providers: global.Providers, Certificates: settings.Certificates, InboundCertificates: settings.InboundCertificates, DDNS: settings.DDNS, DNS: settings.DNS, Firewall: settings.Firewall, BlockedPorts: ports, AssetHashes: hashes, Updates: global.Updates, Torrent: global.Torrent, MemberOutbounds: memberTags, AbusePolicy: global.AbusePolicy, Warp: global.Warp, ReverseBridgePolicies: reversePolicies}
	config.BlockedDomains = global.BlockedDomains
	if portalInjected && !slices.Contains(config.Firewall.TCPPorts, AutoReversePortalPort) {
		config.Firewall.TCPPorts = append(config.Firewall.TCPPorts, AutoReversePortalPort)
	}
	config.DDNS, s.repo.(*compileReads).ddnsDiagnostic = compiledDDNSJobs(nodeID, settings, global.Providers)
	if node.RemovingAt != nil {
		config.DDNS = nil
	}
	config.Firewall.SourceGeoIP, err = s.sourceGeoIP(ctx, global, settings.Firewall, nativeJSON)
	if err != nil {
		return config, err
	}
	if err = config.Validate(); err != nil {
		return config, rejectedCompilation("native contract", err.Error())
	}
	if result := s.validateNativeCached(nodeID, config); !result.Valid {
		return config, rejectedCompilation("native configuration", result.Detail)
	}
	return config, nil
}
