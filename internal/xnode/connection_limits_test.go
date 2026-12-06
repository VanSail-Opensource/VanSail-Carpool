package xnode

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/netip"
	"testing"
	"time"

	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

type limitTestSettings struct {
	global GlobalConfig
}

func (s *limitTestSettings) Optional(_ context.Context, key string) (string, error) {
	if key != GlobalSettingKey {
		return "", ErrNotFound
	}
	raw, err := json.Marshal(s.global)
	return string(raw), err
}

func (*limitTestSettings) PutXNodeGlobalAtVersion(context.Context, string, string, int64, time.Time) error {
	return nil
}

type limitTestRepository struct {
	profileMetricRepository
	nodes      []Node
	groups     []Group
	owners     map[int]string
	missingIDs map[string]bool
}

func (r *limitTestRepository) XNodeIdentityByUser(ctx context.Context, userID string) (Identity, error) {
	if r.missingIDs[userID] {
		return Identity{}, ErrNotFound
	}
	return r.profileMetricRepository.XNodeIdentityByUser(ctx, userID)
}

func (r *limitTestRepository) XNodeNodes(context.Context) ([]Node, error) {
	return r.nodes, nil
}

func (r *limitTestRepository) XNodeNode(_ context.Context, id string) (Node, error) {
	for _, node := range r.nodes {
		if node.ID == id {
			return node, nil
		}
	}
	return Node{}, ErrNotFound
}

func (r *limitTestRepository) XNodeGroups(context.Context) ([]Group, error) {
	return r.groups, nil
}

func (r *limitTestRepository) XNodeObservedPrincipalOwners(_ context.Context, ids []int) (map[int]string, error) {
	out := make(map[int]string, len(ids))
	for _, id := range ids {
		if owner := r.owners[id]; owner != "" {
			out[id] = owner
		}
	}
	return out, nil
}

func newLimitTestHarness(global GlobalConfig) (*Master, *limitTestSettings, *time.Time) {
	now := time.Unix(1700000100, 0).UTC()
	settings := &limitTestSettings{global: global}
	repo := &limitTestRepository{
		profileMetricRepository: profileMetricRepository{date: now.Format(time.DateOnly)},
		nodes: []Node{
			{ID: "node-a", Name: "Node A", ConfigID: "cfg-1", Enabled: true},
			{ID: "node-b", Name: "Node B", ConfigID: "cfg-1", Enabled: true},
		},
		groups: []Group{{
			ID:      "group",
			Enabled: true,
			Bindings: []GroupBinding{
				{NodeID: "node-a", InboundTag: "vless"},
				{NodeID: "node-b", InboundTag: "vless"},
			},
		}},
		owners: map[int]string{1: "member"},
	}
	svc := NewService(repo, settings, nil, nil, nil)
	svc.now = func() time.Time { return now }
	master := NewMaster(svc, slog.New(slog.NewTextHandler(io.Discard, nil)))
	master.peers["node-a"] = &agentPeer{nodeID: "node-a", openConnections: true}
	master.peers["node-b"] = &agentPeer{nodeID: "node-b", openConnections: true}
	return master, settings, &now
}

func setNodeReport(master *Master, nodeID string, reportTime time.Time, active, established int, ips []string) {
	users := wire.UserMetrics{
		SampledAt:   &reportTime,
		Connections: map[int]int{},
		ActiveIPs:   map[int][]string{},
	}
	if active > 0 {
		users.Connections[1] = active
	}
	if master.peers[nodeID] != nil && master.peers[nodeID].openConnections {
		users.TotalConnections = map[int]int{1: established}
	}
	if len(ips) > 0 {
		users.ActiveIPs[1] = ips
	}
	master.live[nodeID] = liveSnapshot{
		receivedAt: reportTime,
		hello:      wire.AgentHello{Capabilities: []string{"sampled_activity_v1"}},
		report: wire.TelemetryReport{
			AgentID:      nodeID,
			Ready:        true,
			Synchronized: true,
			Time:         reportTime,
			Users:        users,
		},
	}
}

func TestGlobalBlockDelayAndMultiMetricLimits(t *testing.T) {
	global := GlobalConfig{
		ConnectionLimit:            5,
		EstablishedConnectionLimit: 10,
		ActiveIPLimit:              2,
		BlockNewAfterSeconds:       10,
		Telemetry:                  wire.TelemetryPolicy{ReportSeconds: 5, SampleSeconds: 1},
	}
	master, _, now := newLimitTestHarness(global)
	setNodeReport(master, "node-a", *now, 3, 5, []string{"192.0.2.1"})
	setNodeReport(master, "node-b", *now, 2, 5, []string{"::ffff:192.0.2.1", "192.0.2.2"})

	if err := master.reconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	if master.Blocked(1) {
		t.Fatal("exact limit values must not trigger block")
	}

	// Cross-node IP count hits 3 (> 2): streak starts, still unblocked before 10s.
	setNodeReport(master, "node-b", *now, 2, 5, []string{"::ffff:192.0.2.1", "192.0.2.2", "192.0.2.3"})
	if err := master.reconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	if master.Blocked(1) {
		t.Fatal("exceedance must wait X seconds before blocking")
	}
	metrics, err := master.UserMetrics(context.Background(), "member")
	if err != nil {
		t.Fatal(err)
	}
	if metrics.ActiveIPs != 3 || metrics.BlockPendingSeconds == nil || *metrics.BlockPendingSeconds != 10 {
		t.Fatalf("unexpected pending metrics: activeIPs=%d pending=%v", metrics.ActiveIPs, metrics.BlockPendingSeconds)
	}

	// Brief dip within limits resets timer completely.
	*now = now.Add(6 * time.Second)
	setNodeReport(master, "node-b", *now, 2, 5, []string{"192.0.2.2"})
	if err := master.reconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	if master.Blocked(1) {
		t.Fatal("reset below limit should stay unblocked")
	}

	// Exceed established connections (> 10) for 10 uninterrupted seconds -> blocks.
	*now = now.Add(1 * time.Second)
	setNodeReport(master, "node-a", *now, 1, 6, []string{"192.0.2.1"})
	setNodeReport(master, "node-b", *now, 1, 5, []string{"192.0.2.2"})
	if err := master.reconcile(context.Background()); err != nil || master.Blocked(1) {
		t.Fatalf("timer did not reset after dip: blocked=%v err=%v", master.Blocked(1), err)
	}
	*now = now.Add(10 * time.Second)
	setNodeReport(master, "node-a", *now, 1, 6, []string{"192.0.2.1"})
	setNodeReport(master, "node-b", *now, 1, 5, []string{"192.0.2.2"})
	if err := master.reconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !master.Blocked(1) {
		t.Fatal("continuous exceedance >= X seconds must block new connections")
	}
	metrics, err = master.UserMetrics(context.Background(), "member")
	if err != nil {
		t.Fatal(err)
	}
	if !metrics.Limited || len(metrics.ExceededReasons) != 1 || metrics.ExceededReasons[0] != limitReasonEstablishedConnections {
		t.Fatalf("unexpected blocked metrics: limited=%v exceeded=%v", metrics.Limited, metrics.ExceededReasons)
	}
	if len(metrics.Reasons) == 0 || metrics.Reasons[0].Reason != limitReasonEstablishedConnections {
		t.Fatalf("expected %s reason, got %+v", limitReasonEstablishedConnections, metrics.Reasons)
	}
}

func TestActiveIPOverLimitPrunesUnreportedLeasesAndHoldsTemporaryBlock(t *testing.T) {
	global := GlobalConfig{
		ActiveIPLimit:        1,
		BlockNewAfterSeconds: 10,
		Telemetry:            wire.TelemetryPolicy{ReportSeconds: 5, SampleSeconds: 1},
	}
	master, _, now := newLimitTestHarness(global)
	for _, ip := range []string{"8.8.8.8", "9.9.9.9", "7.7.7.7"} {
		if _, err := master.automaticLeases.manualGrant(1, ip, *now); err != nil {
			t.Fatalf("manualGrant(%s): %v", ip, err)
		}
	}
	setNodeReport(master, "node-a", *now, 1, 1, []string{"8.8.8.8", "9.9.9.9"})
	if err := master.reconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, ok := master.automaticLeases.leases[netip.MustParseAddr("7.7.7.7")]; ok {
		t.Fatal("stale lease for an unreported IP was retained")
	}
	if master.Blocked(1) {
		t.Fatal("block must wait for the configured continuous exceedance")
	}
	if metrics, err := master.UserMetrics(context.Background(), "member"); err != nil || metrics.LimitCountdown == nil ||
		metrics.LimitCountdown.Kind != "block_pending" || metrics.LimitCountdown.RemainingSeconds != 10 {
		t.Fatalf("pending countdown = %#v, err = %v", metrics.LimitCountdown, err)
	}

	// The two reported IPs still exceed the limit, so the block remains
	// indefinite even though the stale lease was pruned.
	*now = now.Add(10 * time.Second)
	setNodeReport(master, "node-a", *now, 1, 1, []string{"8.8.8.8", "9.9.9.9"})
	if err := master.reconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !master.Blocked(1) {
		t.Fatal("reported active IPs above the limit did not block new connections")
	}
	if _, ok := master.blockReleaseAt["member"]; ok {
		t.Fatal("release countdown started while a reported parameter still exceeded")
	}

	// Once the reported count is within the limit, the temporary block gets a
	// fresh countdown before it is released.
	*now = now.Add(time.Second)
	setNodeReport(master, "node-a", *now, 1, 1, []string{"8.8.8.8"})
	if err := master.reconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	releaseAt, ok := master.blockReleaseAt["member"]
	if !master.Blocked(1) || !ok || !releaseAt.Equal(now.Add(10*time.Second)) {
		t.Fatalf("release countdown = %v, blocked = %v, want %v", releaseAt, master.Blocked(1), now.Add(10*time.Second))
	}
	if metrics, err := master.UserMetrics(context.Background(), "member"); err != nil || !metrics.Limited ||
		metrics.LimitCountdown == nil || metrics.LimitCountdown.Kind != "release" || metrics.LimitCountdown.RemainingSeconds != 10 {
		t.Fatalf("release countdown = %#v, limited=%v, err=%v", metrics.LimitCountdown, metrics.Limited, err)
	}

	*now = now.Add(9 * time.Second)
	setNodeReport(master, "node-a", *now, 1, 1, []string{"8.8.8.8"})
	if err := master.reconcile(context.Background()); err != nil || !master.Blocked(1) {
		t.Fatalf("block released before the countdown: blocked=%v err=%v", master.Blocked(1), err)
	}
	*now = now.Add(time.Second)
	setNodeReport(master, "node-a", *now, 1, 1, []string{"8.8.8.8"})
	if err := master.reconcile(context.Background()); err != nil || master.Blocked(1) {
		t.Fatalf("block did not release after the countdown: blocked=%v err=%v", master.Blocked(1), err)
	}
	if _, ok := master.blockReleaseAt["member"]; ok {
		t.Fatal("release timer survived an unblock")
	}
}

func TestOfflineNodeKeepsEstablishedConnectionsAvailableAndMissingIdentityReturnsZeroMetrics(t *testing.T) {
	global := GlobalConfig{
		ConnectionLimit: 4,
		Telemetry:       wire.TelemetryPolicy{ReportSeconds: 5, SampleSeconds: 1},
	}
	master, _, now := newLimitTestHarness(global)
	setNodeReport(master, "node-a", *now, 2, 7, []string{"192.0.2.10"})
	delete(master.peers, "node-b") // node-b is offline/disconnected

	fleet, err := master.Metrics(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if fleet.TotalConnections == nil || *fleet.TotalConnections != "7" {
		t.Fatalf("expected fleet TotalConnections=7 with one node offline, got %v", fleet.TotalConnections)
	}

	userMetrics, err := master.UserMetrics(context.Background(), "member")
	if err != nil {
		t.Fatal(err)
	}
	if !userMetrics.Incomplete || userMetrics.TotalConnections == nil || *userMetrics.TotalConnections != "7" {
		t.Fatalf("expected Incomplete=true and TotalConnections=7, got incomplete=%v total=%v", userMetrics.Incomplete, userMetrics.TotalConnections)
	}

	repo := master.service.repo.(*limitTestRepository)
	repo.missingIDs = map[string]bool{"new-member": true}
	unprovisioned, err := master.UserMetrics(context.Background(), "new-member")
	if err != nil {
		t.Fatalf("expected missing identity to return empty metrics cleanly, got %v", err)
	}
	if unprovisioned.ActivityStatus != "unavailable" || unprovisioned.ActiveIPs != 0 {
		t.Fatalf("unexpected unprovisioned metrics: %+v", unprovisioned)
	}
}
