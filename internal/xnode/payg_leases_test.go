package xnode

import (
	"context"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/preferences"
	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
	"testing"
	"time"
)

type paygLeaseRepository struct {
	*cacheTestRepository
	accounts     []PAYGAccount
	enqueues     int
	productReads int
	accountReads int
}

func (r *paygLeaseRepository) XNodeIdentityByService(context.Context, string) (Identity, error) {
	return Identity{}, ErrNotFound
}

func (r *paygLeaseRepository) XNodePAYGAccounts(context.Context, string, string) ([]PAYGAccount, error) {
	r.accountReads++
	return r.accounts, nil
}
func (r *paygLeaseRepository) XNodePAYGAccount(context.Context, int64) (PAYGAccount, error) {
	return r.accounts[0], nil
}
func (r *paygLeaseRepository) SaveXNodePAYGAccount(context.Context, PAYGAccount) error { return nil }
func (r *paygLeaseRepository) ObserveXNodePAYGConnections(context.Context, string, []int64, time.Time) error {
	panic("lease refresh must not bill")
}
func (r *paygLeaseRepository) XNodePAYGUsage(context.Context, string, time.Time, time.Time) ([]PAYGUsage, error) {
	return nil, nil
}
func (r *paygLeaseRepository) ListSquadProductOverrides(context.Context, bool) ([]model.SquadProduct, error) {
	r.productReads++
	return nil, nil
}
func (r *paygLeaseRepository) Balance(context.Context, string) (model.Money, error) {
	return model.TXBMoney(0), nil
}
func (r *paygLeaseRepository) EnqueueOutbox(context.Context, string, string, time.Time) error {
	r.enqueues++
	return nil
}

func TestEmptyPAYGCompilationDoesNotReadProducts(t *testing.T) {
	service, base, _, _ := compileCacheFixture(t)
	r := &paygLeaseRepository{cacheTestRepository: base}
	service.repo = r
	users, err := service.paygUsers(context.Background(), Node{ID: "node"}, nil)
	if err != nil || len(users) != 0 || r.productReads != 0 {
		t.Fatal("empty PAYG compilation loaded products", users, r.productReads, err)
	}
}

func TestPAYGRenewalSlotsKeepTheExistingLeaseHorizon(t *testing.T) {
	start := time.Date(2026, 11, 22, 15, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		node string
		slot time.Duration
	}{{"alpha", 17 * time.Second}, {"bravo", 4 * time.Second}, {"charlie", 8 * time.Second}} {
		t.Run(tc.node, func(t *testing.T) {
			boundary := start.Add(tc.slot)
			// A fresh old-grid baseline may run later than the first phased
			// grant. Its next renewal arrives before either grant expires.
			oldUntil := start.Add(paygLeaseLifetime)
			firstUntil := paygLeaseUntil(tc.node, start, liveSnapshot{})
			nextUntil := paygLeaseUntil(tc.node, boundary, liveSnapshot{})
			if !firstUntil.Before(oldUntil) || !boundary.Before(firstUntil) || !nextUntil.After(oldUntil) {
				t.Fatalf("old baseline %v, first replacement %v, next renewal %v at %v", oldUntil, firstUntil, nextUntil, boundary)
			}
			for _, clockOffset := range []time.Duration{0, 7 * time.Second} {
				for _, elapsed := range []time.Duration{-time.Nanosecond, 0, paygRenewalInterval - time.Nanosecond, paygRenewalInterval} {
					agentTime := boundary.Add(elapsed)
					now := agentTime.Add(-clockOffset)
					live := liveSnapshot{receivedAt: now, report: wire.TelemetryReport{Time: agentTime}}
					until := paygLeaseUntil(tc.node, now, live)
					if remaining := until.Sub(agentTime); remaining <= paygLeaseLifetime-paygRenewalInterval || remaining > paygLeaseLifetime {
						t.Fatalf("at %v with offset %v: remaining authorization %v", elapsed, clockOffset, remaining)
					}
					if until.Sub(boundary)%paygRenewalInterval != 0 {
						t.Fatalf("deadline %v moved off node renewal slot %v", until, boundary)
					}
				}
			}
		})
	}
}

func TestPAYGLeasesExpireIndependentlyAndPreserveNativeCandidate(t *testing.T) {
	service, base, peer, master := compileCacheFixture(t)
	now := time.Now().UTC()
	service.now = func() time.Time { return now }
	r := &paygLeaseRepository{cacheTestRepository: base, accounts: []PAYGAccount{{ProxyUserID: 4503599627370496, NodeID: "node", PurchasedBytes: PAYGGB, UsedBytes: 1, UnitPriceMinor: 100, CreditBytes: PAYGGB - 1, CreditStartedAt: now}}}
	service.repo = r
	peer.paygReady = true
	master.peers[peer.nodeID] = peer
	master.live["node"] = liveSnapshot{receivedAt: now, report: wire.TelemetryReport{Ready: true, Synchronized: true}}
	config := wire.Config{Users: []wire.User{{ID: 7}, {ID: int(r.accounts[0].ProxyUserID), AccountingPeriod: "payg-test"}}}
	caps := []string{"traffic_periods_v1", "traffic_period_barriers_v1", "volatile_connection_controls_v1", "measured_user_rates", "authorization_expiry", "member_outbound_guards"}
	first, err := master.overlayPAYG(context.Background(), peer, config, caps)
	if err != nil || len(first.Users) != 2 || first.Users[1].ValidUntil == nil {
		t.Fatal(first, err)
	}
	until := *first.Users[1].ValidUntil
	if until.Sub(now) > 60*time.Second || until.Sub(now) < 40*time.Second || config.Users[1].ValidUntil != nil {
		t.Fatal("lease mutated cached native input", until, config)
	}
	// A wallet without replacement funds cannot obtain a lease past prepaid
	// credit expiry, even within the current 20-second synchronization interval.
	originalKey := peer.paygOverlayKey
	r.accounts[0].CreditStartedAt = now.Add(-PAYGWindow + 10*time.Second)
	limited, err := master.overlayPAYG(context.Background(), peer, config, caps)
	if err != nil || !limited.Users[1].ValidUntil.Equal(now.Add(10*time.Second)) || peer.paygOverlayKey == originalKey {
		t.Fatal("prepaid expiry did not cap lease", limited, err)
	}
	limitedKey := peer.paygOverlayKey
	stable, err := master.overlayPAYG(context.Background(), peer, config, caps)
	if err != nil || !stable.Users[1].ValidUntil.Equal(*limited.Users[1].ValidUntil) || peer.paygOverlayKey != limitedKey {
		t.Fatal("unchanged authorization invalidated prepared wire state", stable, err)
	}
	r.accounts[0].CreditStartedAt = r.accounts[0].CreditStartedAt.Add(time.Nanosecond)
	moved, err := master.overlayPAYG(context.Background(), peer, config, caps)
	if err != nil || !moved.Users[1].ValidUntil.Equal(limited.Users[1].ValidUntil.Add(time.Nanosecond)) || peer.paygOverlayKey == limitedKey {
		t.Fatal("nanosecond expiry change did not invalidate prepared wire state", moved, err)
	}
	r.accounts[0].CreditStartedAt = now.Add(-PAYGWindow)
	expired, err := master.overlayPAYG(context.Background(), peer, config, caps)
	if err != nil || len(expired.Users) != 1 {
		t.Fatal("expired prepaid credit renewed an unfunded lease", expired, err)
	}
	r.accounts[0].CreditStartedAt = now
	key := peer.paygOverlayKey
	now = now.Add(21 * time.Second)
	master.live["node"] = liveSnapshot{receivedAt: now, report: wire.TelemetryReport{Ready: true, Synchronized: true}}
	next, err := master.overlayPAYG(context.Background(), peer, config, caps)
	if err != nil || !next.Users[1].ValidUntil.After(until) || peer.paygOverlayKey == key || base.reads != 0 {
		t.Fatal("lease refresh compiled native state", next, err, base.reads)
	}
	r.accounts[0].BalanceMinor = -1
	blocked, err := master.overlayPAYG(context.Background(), peer, config, caps)
	if err != nil || len(blocked.Users) != 1 || blocked.Users[0].ID != 7 {
		t.Fatal("debt disturbed combo or retained PAYG", blocked, err)
	}
	r.accounts[0].BalanceMinor = 0
	for _, capabilities := range [][]string{nil, caps} {
		if capabilities != nil {
			master.live["node"] = liveSnapshot{receivedAt: now.Add(-time.Minute), report: wire.TelemetryReport{Ready: true, Synchronized: true}}
		}
		blocked, err = master.overlayPAYG(context.Background(), peer, config, capabilities)
		if err != nil || len(blocked.Users) != 1 {
			t.Fatal("unsupported/stale node renewed PAYG", blocked, err)
		}
	}
}

func (r *paygLeaseRepository) XNodePAYGPreferences(context.Context, string) (preferences.PAYG, error) {
	return preferences.PAYG{Enabled: true}, nil
}
