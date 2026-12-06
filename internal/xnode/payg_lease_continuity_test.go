package xnode

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

func TestPublishedPAYGLeaseSurvivesOnlyUnchangedSameSessionGap(t *testing.T) {
	service, base, peer, master := compileCacheFixture(t)
	now := time.Date(2026, 11, 23, 12, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }
	account := PAYGAccount{ProxyUserID: 8, NodeID: peer.nodeID, PeriodID: "payg-continuous", BalanceMinor: 200, UnitPriceMinor: 100}
	repo := &paygLeaseRepository{cacheTestRepository: base, accounts: []PAYGAccount{account}}
	service.repo, peer.paygReady = repo, true
	master.peers[peer.nodeID] = peer
	master.live[peer.nodeID] = liveSnapshot{receivedAt: now, report: wire.TelemetryReport{Ready: true, Synchronized: true}}
	candidate := wire.Config{Xray: json.RawMessage(`{"inbounds":[]}`), Users: []wire.User{{ID: 8, AccountingPeriod: account.PeriodID}}}
	caps := []string{"traffic_periods_v1", "traffic_period_barriers_v1", "volatile_connection_controls_v1", "measured_user_rates", "authorization_expiry", "member_outbound_guards"}
	ctx := context.Background()
	fresh, err := master.overlayPAYG(ctx, peer, candidate, caps)
	if err != nil || len(fresh.Users) != 1 || fresh.Users[0].ValidUntil == nil {
		t.Fatal("fresh lease missing", fresh.Users, err)
	}
	peer.rememberPublishedPAYG(fresh.Users)
	wireConfig, err := preparePeerWire(peer, fresh, caps)
	if err != nil {
		t.Fatal(err)
	}
	peer.digest, peer.lastControls = wireConfig.digest, master.connectionControls(wireConfig.config)
	now = now.Add(20 * time.Second)
	held, err := master.overlayPAYG(ctx, peer, candidate, caps)
	if err != nil || !peer.paygHeld || len(held.Users) != 1 || !held.Users[0].ValidUntil.Equal(*fresh.Users[0].ValidUntil) {
		t.Fatal("stale gap renewed or removed an unchanged paid deadline", held.Users, err)
	}
	unchanged, err := master.prepareAuthorizationWire(peer, held, caps, false)
	if err != nil || !peer.paygHeld || unchanged.digest != peer.digest {
		t.Fatal("unchanged lease could not be left on the agent", err)
	}
	forced, err := master.prepareAuthorizationWire(peer, held, caps, true)
	if err != nil || peer.paygHeld || forced.config.Users == nil || len(forced.config.Users) != 0 {
		t.Fatal("stale lease was reissued in a requested baseline", forced, err)
	}
	next := &agentPeer{nodeID: peer.nodeID, paygReady: true}
	master.peers[peer.nodeID] = next
	reconnected, err := master.overlayPAYG(ctx, next, candidate, caps)
	if err != nil || len(reconnected.Users) != 0 {
		t.Fatal("new session inherited a lease", reconnected.Users, err)
	}
	master.peers[peer.nodeID] = peer
	now = *fresh.Users[0].ValidUntil
	expired, err := master.overlayPAYG(ctx, peer, candidate, caps)
	if err != nil || len(expired.Users) != 0 {
		t.Fatal("expired authorization held past deadline", expired.Users, err)
	}
}

type fundingJobRepository struct {
	*renewalBeforeRoutingRepository
	fundingReadFails bool
}

func (r *fundingJobRepository) XNodePAYGFunding(ctx context.Context, node string) ([]PAYGFunding, error) {
	accounts, err := r.renewalBeforeRoutingRepository.XNodePAYGFunding(ctx, node)
	if r.fundingReadFails {
		return nil, ErrUnavailable
	}
	return accounts, err
}

func (*fundingJobRepository) UserByID(_ context.Context, id string) (model.User, error) {
	return model.User{ID: id, OnboardingState: "complete"}, nil
}

func (*fundingJobRepository) XNodeGroups(context.Context) ([]Group, error) { return nil, nil }

func TestPAYGJobPublishesOnlyChangedAuthorization(t *testing.T) {
	service, base, peer, master := compileCacheFixture(t)
	now := time.Date(2026, 11, 23, 12, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }
	account := PAYGAccount{ProxyUserID: 8, NodeID: peer.nodeID, PeriodID: "payg-member", UnitPriceMinor: 100}
	repo := &fundingJobRepository{renewalBeforeRoutingRepository: &renewalBeforeRoutingRepository{
		paygLeaseRepository: &paygLeaseRepository{cacheTestRepository: base, accounts: []PAYGAccount{account}},
		funding:             account.Funding(),
	}}
	service.repo = repo
	peer.paygReady = true
	subject := FirstSyncSubject{ProxyUserID: 8, OwnerID: "member", PeriodID: account.PeriodID}
	peer.compiled = &compiledState{
		version: 1, firstSync: map[int64]FirstSyncSubject{8: subject},
		config: wire.Config{
			Xray: json.RawMessage(`{"inbounds":[],"outbounds":[{"tag":"direct","protocol":"freedom"}]}`),
			Users: []wire.User{{
				ID: 8, AccountingPeriod: account.PeriodID, InboundTags: []string{"in"},
				Credentials: map[string]json.RawMessage{"in": json.RawMessage(`{"id":"synthetic"}`)},
			}},
			Telemetry: DefaultGlobal().Telemetry,
		},
	}
	caps := []string{"traffic_periods_v1", "traffic_period_barriers_v1", "volatile_connection_controls_v1", "measured_user_rates", "authorization_expiry", "member_outbound_guards"}
	live := liveSnapshot{receivedAt: now, hello: wire.AgentHello{Capabilities: caps}, report: wire.TelemetryReport{Ready: true, Synchronized: true}}
	master.peers[peer.nodeID], master.live[peer.nodeID] = peer, live
	socket := renewalRoutingSocket(t, peer)
	ctx := context.Background()
	job := model.OutboxJob{Kind: PAYGJob, Payload: `{"userId":"member"}`}
	for _, step := range []struct {
		name                 string
		balance              int64
		stale, force, funded bool
		failedRead, retry    bool
		revision             int32
	}{
		{name: "first funding", balance: 300, funded: true, revision: 1},
		{name: "debit above unit price", balance: 200, funded: true, revision: 1},
		{name: "unavailable funding during debit", balance: 0, failedRead: true, funded: true, revision: 1},
		{name: "exhausted wallet on retry", balance: 0, retry: true, revision: 2},
		{name: "newly funded", balance: 150, funded: true, revision: 3},
		{name: "explicit baseline coalesces with debit", balance: 140, force: true, funded: true, revision: 4},
		{name: "administrative wake during report gap", balance: 140, stale: true, revision: 5},
	} {
		t.Run(step.name, func(t *testing.T) {
			repo.funding.BalanceMinor, repo.fundingReadFails = step.balance, step.failedRead
			if step.stale {
				live.receivedAt = now.Add(-20 * time.Second)
				master.live[peer.nodeID] = live
			}
			if step.force {
				live.report.ConfigRevision = peer.revision
				master.live[peer.nodeID] = live
				master.requestSync(peer)
			}
			if !step.retry {
				if err := service.ReconcilePAYG(ctx, job); err != nil {
					t.Fatal(err)
				}
				select {
				case <-master.stateWake:
				default:
					t.Fatal("committed funding did not wake the reconciler")
				}
			}
			before, reads := repo.advances.Load(), repo.fundingReads.Load()
			master.syncPeer(ctx, peer, now)
			if repo.fundingReads.Load() != reads+1 || repo.advances.Load() != step.revision || peer.revision != uint64(step.revision) {
				t.Fatalf("funding reads %d, revision %d (advances %d)", repo.fundingReads.Load()-reads, peer.revision, repo.advances.Load())
			}
			if _, funded := peer.paygPublished[8]; funded != step.funded || peer.refreshFunding != step.failedRead {
				t.Fatalf("published funding %v, pending refresh %v", funded, peer.refreshFunding)
			}
			if step.funded {
				proof := peer.firstSync
				if proof == nil || proof.revision != peer.revision || len(proof.principals) != 1 || proof.principals[0] != subject {
					t.Fatalf("missing membership evidence for revision %d", peer.revision)
				}
			} else if peer.firstSync != nil {
				t.Fatal("revoked user retained first-sync evidence")
			}
			if before == step.revision {
				return
			}
			if err := socket.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
				t.Fatal(err)
			}
			var frame wire.Message
			if err := socket.ReadJSON(&frame); err != nil || frame.Type != "state.sync" || frame.Revision != uint64(step.revision) {
				t.Fatalf("received revision %d, frame %q, error %v", frame.Revision, frame.Type, err)
			}
			var config wire.Config
			if err := wire.Decode(frame.Data, &config); err != nil {
				t.Fatal(err)
			}
			if step.funded {
				if len(config.Users) != 1 || config.Users[0].ID != 8 || config.Users[0].AccountingPeriod != account.PeriodID || config.Users[0].ValidUntil == nil || !config.Users[0].ValidUntil.After(now) {
					t.Fatalf("expected funded authorization, received %+v", config.Users)
				}
			} else if len(config.Users) != 0 {
				t.Fatalf("expected revocation, received %+v", config.Users)
			}
		})
	}
}
