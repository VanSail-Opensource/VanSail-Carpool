package xnode

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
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

func newLimitTestHarness(global GlobalConfig) (*Master, *time.Time) {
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
	}
	svc := NewService(repo, settings, nil, nil, nil)
	svc.now = func() time.Time { return now }
	master := NewMaster(svc, slog.New(slog.NewTextHandler(io.Discard, nil)))
	master.peers["node-a"] = &agentPeer{nodeID: "node-a", openConnections: true}
	master.peers["node-b"] = &agentPeer{nodeID: "node-b", openConnections: true}
	return master, &now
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

func TestDecodeGlobalStripsRetiredConnectionLimitsAndPreservesWarpSecret(t *testing.T) {
	raw := `{"connectionLimit":5,"establishedConnectionLimit":10,"blockNewAfterSeconds":30,"blockedPorts":"","torrent":{"enabled":false},"updates":{"enabled":false},"providers":{},"warp":{"enabled":true,"secret_key":"priv","public_key":"pub","endpoint":"engage.cloudflareclient.com:2408","addresses":["172.16.0.2/32"],"reserved":[1,2,3],"mtu":1280}}`
	decoded, err := DecodeGlobal(raw)
	if err != nil {
		t.Fatalf("DecodeGlobal rejected legacy fields: %v", err)
	}
	if decoded.Warp == nil || !decoded.Warp.Enabled || decoded.Warp.SecretKey != "priv" {
		t.Fatalf("warp config lost on decode: %+v", decoded.Warp)
	}
	merged, err := prepareGlobalChange(decoded, GlobalConfig{
		BlockedPorts: "",
		Providers:    map[string]wire.Provider{},
		Warp:         &wire.WarpConfig{Enabled: true, PublicKey: "pub", Endpoint: "engage.cloudflareclient.com:2408", Addresses: []string{"172.16.0.2/32"}, Reserved: []int{1, 2, 3}, MTU: 1280},
	})
	if err != nil {
		t.Fatalf("prepareGlobalChange failed: %v", err)
	}
	if merged.Warp == nil || merged.Warp.SecretKey != "priv" {
		t.Fatalf("blank warp secret_key did not preserve stored secret: %+v", merged.Warp)
	}
}

func TestOfflineNodeKeepsEstablishedConnectionsAvailableAndMissingIdentityReturnsZeroMetrics(t *testing.T) {
	master, now := newLimitTestHarness(DefaultGlobal())
	setNodeReport(master, "node-a", *now, 2, 7, []string{"192.0.2.10"})
	delete(master.peers, "node-b")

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
	if !userMetrics.Incomplete {
		t.Fatalf("expected Incomplete=true with one node offline, got incomplete=%v", userMetrics.Incomplete)
	}

	repo := master.service.repo.(*limitTestRepository)
	repo.missingIDs = map[string]bool{"new-member": true}
	unprovisioned, err := master.UserMetrics(context.Background(), "new-member")
	if err != nil {
		t.Fatalf("expected missing identity to return empty metrics cleanly, got %v", err)
	}
	if unprovisioned.ActivityStatus != "unavailable" || unprovisioned.AbuseScoreAvailable {
		t.Fatalf("unexpected unprovisioned metrics: %+v", unprovisioned)
	}
}
