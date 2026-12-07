package hourlybilling

import (
	"context"
	"sort"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/platform/database"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/xnode"
)

// View projects safe current metadata and owner-scoped committed accounting.
// It neither creates a daily allowance nor grants access or paid-extra consent.
func (s *Service) View(ctx context.Context, user model.User) (model.HourlyAccountView, error) {
	owner, err := s.currentHourlyOwner(ctx, user)
	if err != nil {
		return model.HourlyAccountView{}, err
	}
	if s.policy == nil {
		return model.HourlyAccountView{}, ErrUnavailable
	}
	view := model.HourlyAccountView{Squads: []model.HourlySquadView{}}
	if view.Policy, err = s.policy.HourlyPolicy(ctx); err != nil {
		return view, err
	}
	if err = model.ValidateHourlyPolicy(view.Policy.Policy); err != nil {
		return view, err
	}
	if view.Balance, err = s.store.Balance(ctx, owner.ID); err != nil {
		return view, err
	}
	now := s.now().UTC()
	if view.LegacyBlocked, err = s.store.HourlyLegacyBlocked(ctx, owner.ID, now); err != nil {
		return view, err
	}
	offers, err := s.store.ListHourlyOffers(ctx)
	if err != nil {
		return view, err
	}
	enrollments, err := s.store.HourlyViewEnrollments(ctx, owner.ID, owner.AccountGeneration)
	if err != nil {
		return view, err
	}
	products, err := s.store.ListSquadProductOverrides(ctx, false)
	if err != nil {
		return view, err
	}
	stock, err := s.store.HourlyStockRemaining(ctx)
	if err != nil {
		return view, err
	}
	topology := xnode.CatalogTopology{}
	if s.native != nil {
		topology, err = s.native.CatalogTopology(ctx)
	} else {
		topology.Groups, err = s.store.XNodeGroups(ctx)
	}
	if err != nil {
		return view, err
	}
	latest := make(map[string]*model.HourlyEnrollment, len(enrollments))
	for i := range enrollments {
		latest[enrollments[i].GroupID] = &enrollments[i]
	}
	byOffer, byProduct, byGroup := map[string]model.HourlyOffer{}, map[string]model.SquadProduct{}, map[string]xnode.Group{}
	for _, offer := range offers {
		byOffer[offer.GroupID] = offer
	}
	for group, enrollment := range latest {
		if _, configured := byOffer[group]; configured {
			continue
		}
		// Keep outstanding activations manageable after an offer is removed.
		if enrollment.Status == model.HourlyPreparing || enrollment.Status == model.HourlyActive {
			byOffer[group] = model.HourlyOffer{GroupID: group, HourlyPrice: model.TXBMoney(0)}
		}
	}
	for _, product := range products {
		byProduct[product.GroupID] = product
	}
	for _, group := range topology.Groups {
		byGroup[group.ID] = group
	}
	for group, offer := range byOffer {
		if !offer.Enabled && latest[group] == nil {
			continue
		}
		row := model.HourlySquadView{Offer: offer, Enrollment: latest[group]}
		row.Squad = hourlySquadMetadata(offer, byProduct[group], byGroup[group], topology.Nodes)
		if remaining, limited := stock[group]; limited {
			row.Squad.StockRemaining = &remaining
		}
		row.Squad.StockHeldByCurrentUser = row.Enrollment != nil && row.Enrollment.Status == model.HourlyActive
		minimum, minimumErr := model.HourlyActivationMinimum(view.Policy.Policy, offer.RequiredHours, offer.HourlyPriceTXBMinor)
		if minimumErr == nil {
			money := model.TXBMoney(minimum)
			row.RequiredBalance = &money
		}
		row.ReasonCode = s.hourlyViewReason(ctx, owner, view, row, minimum, minimumErr)
		row.Ready = row.ReasonCode == ""
		view.Squads = append(view.Squads, row)
		if err := ctx.Err(); err != nil {
			return model.HourlyAccountView{}, err
		}
	}
	sort.Slice(view.Squads, func(i, j int) bool { return view.Squads[i].Offer.GroupID < view.Squads[j].Offer.GroupID })
	_, err = s.currentHourlyOwner(ctx, owner)
	return view, err
}

func hourlySquadMetadata(offer model.HourlyOffer, stored model.SquadProduct, group xnode.Group, nodes []xnode.TopologyNode) model.SquadProduct {
	p := model.SquadProduct{ID: offer.GroupID, GroupID: offer.GroupID, Name: group.Name, Description: stored.Description,
		Features: stored.Features, Profile: stored.Profile, Price: offer.HourlyPrice, Visible: offer.Enabled,
		StockLimit: stored.StockLimit, StockRemaining: stored.StockRemaining, ActivationRequired: stored.ActivationRequired, DedicatedIP: stored.DedicatedIP,
		UpstreamPresent: group.ID != "" && group.Enabled, AccessibleNodes: []model.CatalogNode{}, CreatedAt: offer.CreatedAt, UpdatedAt: offer.UpdatedAt}
	if p.Name == "" {
		p.Name = offer.GroupID
	}
	selected := map[string]bool{}
	for _, binding := range group.Bindings {
		selected[binding.NodeID] = true
	}
	for _, node := range nodes {
		if selected[node.ID] && node.Enabled {
			p.AccessibleNodes = append(p.AccessibleNodes, model.CatalogNode{UUID: node.ID, Name: node.Name, CountryCode: node.CountryCode, ConsumptionMultiplier: 1})
		}
	}
	return p
}

func (s *Service) hourlyViewReason(ctx context.Context, owner model.User, view model.HourlyAccountView, row model.HourlySquadView, minimum int64, minimumErr error) string {
	if !row.Squad.UpstreamPresent || !row.Offer.Enabled || minimumErr != nil {
		return "unavailable"
	}
	if view.LegacyBlocked {
		return "legacy_blocked"
	}
	if !view.Policy.Policy.SalesEnabled {
		return "sales_paused"
	}
	held := row.Enrollment != nil && row.Enrollment.Status == model.HourlyActive
	if row.Squad.StockRemaining != nil && *row.Squad.StockRemaining == 0 && !held {
		return "capacity"
	}
	if view.Balance.MinorInt64() < minimum {
		return "insufficient_balance"
	}
	if s.native == nil || !s.store.HourlyTrafficHistoryReady() {
		return "agent_incompatible"
	}
	ready, err := s.native.HourlySquadReadiness(ctx, row.Offer.GroupID, owner.ID)
	if err != nil || !ready.Ready {
		return "agent_incompatible"
	}
	return ""
}

func (s *Service) currentHourlyOwner(ctx context.Context, user model.User) (model.User, error) {
	if s.store == nil || user.ID == "" || user.AccountGeneration < 0 {
		return model.User{}, ErrUnavailable
	}
	current, err := s.store.UserByID(ctx, user.ID)
	if err != nil {
		return model.User{}, err
	}
	if current.AccountStatus != "active" || current.AccountGeneration != user.AccountGeneration {
		return model.User{}, database.ErrAccountUnavailable
	}
	return current, nil
}
