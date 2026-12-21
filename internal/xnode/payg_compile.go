package xnode

import (
	"context"
	"encoding/json"
	"sort"

	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

// Financial eligibility and short leases are overlaid at synchronization, not
// compiled into native Xray documents or persisted as member preferences.
func (s *Service) paygUsers(ctx context.Context, node Node, inbounds map[string]map[string]any) ([]wire.User, error) {
	return s.paygUsersWithAdvanced(ctx, node, inbounds, nil)
}

func (s *Service) paygUsersWithAdvanced(ctx context.Context, node Node, inbounds map[string]map[string]any, advancedMap map[string]AdvancedFeatureState) ([]wire.User, error) {
	out := []wire.User{}
	r, ok := s.paygRepository()
	if !ok {
		return out, nil
	}
	accounts, err := paygMemberships(ctx, r, "", node.ID)
	if err != nil {
		return nil, err
	}
	if len(accounts) == 0 {
		return out, nil
	}
	products, err := r.ListSquadProductOverrides(ctx, false)
	if err != nil {
		return nil, err
	}
	payg := map[string]bool{}
	for _, p := range products {
		payg[p.GroupID] = p.PAYGAvailable()
	}
	groups, err := s.repo.XNodeGroups(ctx)
	if err != nil {
		return nil, err
	}
	byGroup := map[string]Group{}
	for _, g := range groups {
		byGroup[g.ID] = g
	}
	coverage := map[string]map[string]string{}
	allowed := map[string]bool{}
	for _, a := range accounts {
		if _, seen := coverage[a.UserID]; !seen {
			coverage[a.UserID], err = s.paygCoverage(ctx, a.UserID)
			if err != nil {
				return nil, err
			}
			user, e := s.repo.UserByID(ctx, a.UserID)
			if e != nil {
				return nil, e
			}
			parent, e := s.repo.XNodeIdentityByUser(ctx, a.UserID)
			if e != nil {
				return nil, e
			}
			restricted, e := s.repo.XNodeUserRestricted(ctx, a.UserID)
			if e != nil {
				return nil, e
			}
			allowed[a.UserID] = user.OnboardingState == "complete" && !parent.AccessDisabled && !restricted
		}
		group := byGroup[a.GroupID]
		if a.Disabled || !payg[a.GroupID] || !group.Enabled || !allowed[a.UserID] || coverage[a.UserID][a.GroupID] != "" {
			continue
		}
		i, e := s.repo.XNodeIdentity(ctx, a.ProxyUserID)
		if e != nil {
			return nil, e
		}
		if i.AccessDisabled {
			continue
		}
		c, e := loadCredentials(s.vault, i)
		if e != nil {
			return nil, e
		}
		u := wire.User{ID: int(i.ProxyUserID), UUID: c.UUID, AccountingPeriod: a.PeriodID, InboundTags: []string{}, Credentials: map[string]json.RawMessage{}}
		applyAdvancedFeatures(&u, advancedMap, a.UserID)
		seen := map[string]bool{}
		for _, b := range group.Bindings {
			if b.NodeID != node.ID || seen[b.InboundTag] {
				continue
			}
			seen[b.InboundTag] = true
			inbound := inbounds[b.InboundTag]
			if inbound == nil {
				continue
			}
			credential, e := inboundCredential(inbound, c)
			if e != nil {
				return nil, e
			}
			u.InboundTags = append(u.InboundTags, b.InboundTag)
			u.Credentials[b.InboundTag] = credential
		}
		sort.Strings(u.InboundTags)
		if len(u.InboundTags) > 0 {
			out = append(out, u)
		}
	}
	return out, nil
}

// PAYGMembership is the stable inventory projection used during compilation and
// subscription rendering. A fresh funding read authorizes every live lease.
type PAYGMembership struct {
	ProxyUserID                       int64
	UserID, GroupID, NodeID, PeriodID string
	Disabled                          bool
}

func paygMemberships(ctx context.Context, repo paygRepository, user, node string) ([]PAYGMembership, error) {
	if r, ok := repo.(interface {
		XNodePAYGMemberships(context.Context, string, string) ([]PAYGMembership, error)
	}); ok {
		return r.XNodePAYGMemberships(ctx, user, node)
	}
	accounts, err := repo.XNodePAYGAccounts(ctx, user, node)
	if err != nil {
		return nil, err
	}
	members := make([]PAYGMembership, 0, len(accounts))
	for _, a := range accounts {
		members = append(members, PAYGMembership{a.ProxyUserID, a.UserID, a.GroupID, a.NodeID, a.PeriodID, a.Disabled})
	}
	return members, nil
}
