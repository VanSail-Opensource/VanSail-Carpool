package xnode

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/routingmatch"
	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

func (s *Service) routingDocument(plan RoutingPlan) (RoutingDocument, error) {
	var d RoutingDocument
	err := s.open(fmt.Sprintf("xnode.routes.%d", plan.ProxyUserID), plan.Cipher, &d)
	return d, err
}
func (s *Service) managedRouting(ctx context.Context, node string, users []wire.User) ([]any, []any, map[int64]bool, error) {
	outs, rules := []any{}, []any{}
	owners := map[int64]bool{}
	repo, ok := s.routingRepository()
	if !ok {
		return outs, rules, owners, nil
	}
	plans, err := repo.XNodeRoutingPlans(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	for id, p := range s.routingOverrides {
		found := false
		for i := range plans {
			if plans[i].ProxyUserID == id {
				plans[i] = p
				found = true
			}
		}
		if !found {
			plans = append(plans, p)
		}
	}
	for _, plan := range plans {
		owners[plan.ProxyUserID] = true
		if plan.Phase == "disabled" {
			continue
		}
		doc, err := s.routingDocument(plan)
		if err != nil {
			return nil, nil, nil, err
		}
		if plan.Phase == "revoking" {
			// A dependency-only refresh replaces the generation, not the member's
			// graph. Keep the applied routing compiled until the replacement is
			// applied instead of revoking into a ruleless window. Real edits still
			// revoke first, because their graph (and credentials) changes.
			refresh, refreshErr := s.routingRefreshGeneration(plan)
			if refreshErr != nil || !refresh {
				// Unreadable refresh evidence must not fail the whole node
				// compilation; the operation re-reads its own generation.
				continue
			}
		}
		// A plan that does not touch this node contributes no outbound or rule.
		// Resolve member inventory only for plans that actually compile here.
		if !routingDocumentTouchesNode(doc, node) {
			continue
		}
		identity, err := s.repo.XNodeIdentity(ctx, plan.ProxyUserID)
		if err != nil {
			return nil, nil, nil, err
		}
		input, err := s.routingInput(ctx, identity, doc.Choices)
		// Endpoint, template and context validation decides whether this graph can
		// be applied at all. A dependency digest mismatch only means the saved
		// digest is stale: the rules below are re-derived from the current
		// inventory, so they stay valid and are applied while reconciliation
		// re-prepares the generation in the background.
		if err != nil {
			if !errors.Is(err, ErrInvalid) {
				return nil, nil, nil, err
			}
			continue
		}
		for _, r := range input.rules {
			if r.From != node {
				if r.To == OutboundNodeBlock || r.To == OutboundNodeWarp {
					continue
				}
			}
			// Built-in block and warp exits require no relay outbound or transit credentials.
			if r.To == OutboundNodeBlock {
				if r.From != node {
					continue
				}
				rule := managedNativeRule(r, identity.ProxyUserID, wire.BuiltinBlockOutboundTag)
				if !input.legacy {
					rule["inboundTag"] = []string{input.sources[r.ID].InboundTag}
				}
				rules = append(rules, rule)
				continue
			}
			if r.To == OutboundNodeWarp {
				if r.From != node {
					continue
				}
				rule := managedNativeRule(r, identity.ProxyUserID, wire.BuiltinWarpOutboundTag)
				if !input.legacy {
					rule["inboundTag"] = []string{input.sources[r.ID].InboundTag}
				}
				rules = append(rules, rule)
				continue
			}
			e := input.targets[r.ID]
			target, source := input.principals[e.ID], input.principals[input.sources[r.ID].ID]
			if target.ProxyUserID == 0 {
				target = identity
			}
			if source.ProxyUserID == 0 {
				source = identity
			}
			credentials, binding := routingCredentials(doc, target, routingmatchRule{r.ID, r.From, r.To}, e)
			if r.To == node && (plan.Phase == "active" || plan.Phase == "enabling") {
				raw, err := inboundCredential(input.endpointInbounds[e.ID], credentials)
				if err != nil {
					return nil, nil, nil, err
				}
				binding.Credential = raw
				for i := range users {
					if int64(users[i].ID) == target.ProxyUserID {
						found := false
						for _, existing := range users[i].TransitCredentials {
							found = found || existing.SourceNodeID == binding.SourceNodeID && existing.InboundTag == binding.InboundTag
						}
						if !found {
							users[i].TransitCredentials = append(users[i].TransitCredentials, binding)
						}
					}
				}
			}
			if r.From != node {
				continue
			}
			proxy, err := s.endpointProxyCredentials(ctx, e, credentials)
			if err != nil {
				return nil, nil, nil, err
			}
			host := proxy.Address
			proxy.Address, err = s.resolveRoutingPeer(ctx, host, e.NodeID)
			if err != nil {
				return nil, nil, nil, err
			}
			out, err := guardedRoutingOutbound(proxy)
			if err != nil {
				return nil, nil, nil, err
			}
			preserveProxyHost(out, host)
			tag, err := managedRoutingTag(identity, r.ID)
			if err != nil {
				return nil, nil, nil, err
			}
			out["tag"] = tag
			outs = append(outs, out)
			rule := managedNativeRule(r, source.ProxyUserID, tag)
			if !input.legacy {
				rule["inboundTag"] = []string{input.sources[r.ID].InboundTag}
			}
			rules = append(rules, rule)
		}
	}
	return outs, rules, owners, nil
}

func routingDocumentTouchesNode(doc RoutingDocument, node string) bool {
	for _, choice := range doc.Choices {
		if choice.InboundNodeID == node || choice.OutboundNodeID == node {
			return true
		}
	}
	return false
}

func managedNativeRule(r routingmatch.Rule, id int64, tag string) map[string]any {
	raw, _ := json.Marshal(r.Match)
	out := map[string]any{}
	_ = json.Unmarshal(raw, &out)
	// Native Xray accepts network as a comma-separated string, not a JSON list.
	if len(r.Match.Networks) > 0 {
		out["network"] = joinRoutingNetwork(r.Match.Networks)
	}
	out["type"], out["outboundTag"], out["user"] = "field", tag, []string{userMatcher(id)}
	return out
}
func joinRoutingNetwork(values []string) string {
	if len(values) == 2 {
		return "tcp,udp"
	}
	return values[0]
}
