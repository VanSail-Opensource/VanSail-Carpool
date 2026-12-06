package xnode

import (
	"context"
	"fmt"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/subscription"
)

func (s *Service) hostPriceLabels(ctx context.Context, user string, proxies []subscription.Proxy) (map[string]string, error) {
	out := map[string]string{}
	repo, ok := s.paygRepository()
	if !ok || user == "" {
		return out, nil
	}
	pricing, hasPricing := repo.(interface {
		HostPAYGRate(context.Context, string, string, time.Time) (int64, error)
	})
	labels := map[string]string{}
	now := s.now().UTC()
	for _, proxy := range proxies {
		// Every native PAYG host (including its split projections) carries
		// the single billed group. Historical accounts are not export input.
		if !isPAYGProxy(proxy) || proxy.PrincipalID <= 0 || len(proxy.GroupIDs) != 1 {
			continue
		}
		group := proxy.GroupIDs[0]
		label, found := labels[group]
		if !found {
			var price int64
			var err error
			if hasPricing {
				price, err = pricing.HostPAYGRate(ctx, user, group, now)
			} else {
				var account PAYGAccount
				account, err = repo.XNodePAYGAccount(ctx, proxy.PrincipalID)
				if account.UserID == user && account.GroupID == group {
					price = account.UnitPriceMinor
				}
			}
			if err != nil {
				return nil, err
			}
			if price > 0 {
				label = fmt.Sprintf("%d.%02d TXB/GB", price/100, price%100)
			}
			labels[group] = label
		}
		out[proxy.ID] = label
	}
	return out, nil
}

// Active is the durable routing phase reached after the deployment receipts.
// Pending/revoking documents do not produce an applied-route badge.
func (s *Service) annotateHostRoutes(ctx context.Context, user string, proxies []subscription.Proxy) ([]subscription.Proxy, error) {
	r, ok := s.routingRepository()
	if !ok {
		return proxies, nil
	}
	i, err := s.repo.XNodeIdentityByUser(ctx, user)
	if err != nil {
		return nil, err
	}
	plan, err := r.XNodeRoutingPlan(ctx, i.ProxyUserID)
	if isMissing(err) {
		return proxies, nil
	}
	if err != nil {
		return nil, err
	}
	if plan.Phase != "active" {
		return proxies, nil
	}
	doc, err := s.routingDocument(plan)
	if err != nil {
		return nil, err
	}
	result := append([]subscription.Proxy(nil), proxies...)
	for index := range result {
		p := &result[index]
		for _, choice := range doc.Choices {
			if choice.InboundEndpointID == p.ID || choice.InboundEndpointID == "" && choice.InboundNodeID == p.NodeID {
				p.CustomRoute = true
				break
			}
		}
	}
	return result, nil
}
