package xnode

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/platform/secret"
	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

type cacheTestRepository struct {
	Repository
	revision   int64
	reads      int
	config     Configuration
	node       Node
	failure    error
	beforeRead func()
}

func (r *cacheTestRepository) XNodeCompileVersion(context.Context, time.Time) (int64, time.Time, error) {
	return r.revision, time.Time{}, nil
}
func (r *cacheTestRepository) XNodeNode(context.Context, string) (Node, error) {
	r.reads++
	if r.beforeRead != nil {
		r.beforeRead()
	}
	return r.node, r.failure
}
func (r *cacheTestRepository) XNodeNodes(context.Context) ([]Node, error) {
	return []Node{r.node}, r.failure
}

type cacheTestSettings struct{}

func (cacheTestSettings) Optional(context.Context, string) (string, error) { return "", nil }
func (cacheTestSettings) PutXNodeGlobalAtVersion(context.Context, string, string, int64, time.Time) error {
	return nil
}

func TestCompileCacheInvalidatesEpochAndAccessBoundary(t *testing.T) {
	vault, err := secret.NewVault(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	repo := &cacheTestRepository{revision: 1, node: Node{ID: "node"}}
	service := NewService(repo, cacheTestSettings{}, vault, nil, nil)
	repo.config.DocumentCipher, err = vault.Encrypt("xnode.config.", `{"inbounds":[],"outbounds":[{"tag":"direct","protocol":"freedom"}]}`)
	if err != nil {
		t.Fatal(err)
	}
	repo.node.SettingsCipher, err = service.seal("xnode.node.node", NodeSettings{})
	if err != nil {
		t.Fatal(err)
	}
	master := NewMaster(service, slog.New(slog.NewTextHandler(io.Discard, nil)))
	peer := &agentPeer{nodeID: "node"}
	ctx := context.Background()
	for range 1000 {
		if _, err = master.cachedConfiguration(ctx, peer, false); err != nil {
			t.Fatal(err)
		}
	}
	if repo.reads != 1 {
		t.Fatal("unchanged state recompiled", repo.reads)
	}
	t.Logf("1000 steady-state reconciliations: full compiles=%d", repo.reads)
	if _, err = master.cachedConfiguration(ctx, peer, true); err != nil || repo.reads != 1 {
		t.Fatal("baseline resend recompiled unchanged configuration", err, repo.reads)
	}
	repo.revision++
	if _, err = master.cachedConfiguration(ctx, peer, false); err != nil {
		t.Fatal(err)
	}
	if repo.reads != 2 {
		t.Fatal("changed state not recompiled")
	}
	peer.compiled.until = time.Now().Add(-time.Second)
	if _, err = master.cachedConfiguration(ctx, peer, false); err != nil {
		t.Fatal(err)
	}
	if repo.reads != 3 {
		t.Fatal("expired access boundary reused")
	}
}

func TestFailedCompileIsBoundedAndAuthoritativeChangesRetryImmediately(t *testing.T) {
	repo := &cacheTestRepository{revision: 1, failure: errors.New("configuration unavailable")}
	service := NewService(repo, cacheTestSettings{}, nil, nil, nil)
	now := time.Now()
	service.now = func() time.Time { return now }
	master := NewMaster(service, slog.New(slog.NewTextHandler(io.Discard, nil)))
	peer := &agentPeer{nodeID: "node"}
	for range 1000 {
		if _, err := master.cachedConfiguration(context.Background(), peer, true); !errors.Is(err, repo.failure) {
			t.Fatal("failed desired state was silently reused", err)
		}
	}
	if repo.reads != 1 {
		t.Fatal("invalid configuration was recompiled on every wake", repo.reads)
	}
	now = now.Add(time.Second)
	_, _ = master.cachedConfiguration(context.Background(), peer, false)
	if repo.reads != 2 {
		t.Fatal("transient failure was never retried")
	}
	repo.revision++
	_, _ = master.cachedConfiguration(context.Background(), peer, false)
	if repo.reads != 3 {
		t.Fatal("changed desired state was held behind old backoff")
	}
	service.localCompileRevision.Add(1)
	_, _ = master.cachedConfiguration(context.Background(), peer, false)
	if repo.reads != 4 {
		t.Fatal("refreshed assets were held behind old backoff")
	}
}

func TestTimedOutCompileBacksOffFromCompletionTime(t *testing.T) {
	repo := &cacheTestRepository{revision: 1, failure: context.DeadlineExceeded}
	service := NewService(repo, cacheTestSettings{}, nil, nil, nil)
	now := time.Now()
	service.now = func() time.Time { return now }
	repo.beforeRead = func() { now = now.Add(10 * time.Second) }
	master := NewMaster(service, slog.New(slog.NewTextHandler(io.Discard, nil)))
	peer := &agentPeer{nodeID: "node"}

	expired, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	if _, err := master.cachedConfiguration(expired, peer, true); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("timed-out compile returned %v", err)
	}
	if repo.reads != 1 {
		t.Fatalf("timed-out compile read count = %d", repo.reads)
	}
	for range 1000 {
		if _, err := master.cachedConfiguration(context.Background(), peer, false); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("timeout backoff returned %v", err)
		}
	}
	if repo.reads != 1 {
		t.Fatalf("timed-out compile retried before completion backoff: %d", repo.reads)
	}
	now = now.Add(time.Second)
	_, _ = master.cachedConfiguration(context.Background(), peer, false)
	if repo.reads != 2 {
		t.Fatalf("timeout was never retried: %d", repo.reads)
	}
	repo.revision++
	_, _ = master.cachedConfiguration(context.Background(), peer, false)
	if repo.reads != 3 {
		t.Fatalf("changed desired state was held behind timeout backoff: %d", repo.reads)
	}
}

func TestRoutingMaintenanceFailureDoesNotSpinOnEveryWake(t *testing.T) {
	repo := &cacheTestRepository{revision: 1}
	service := NewService(repo, cacheTestSettings{}, nil, nil, nil)
	now := time.Now()
	service.now = func() time.Time { return now }
	finish, err := service.routingReconcileNeeded(context.Background())
	if err != nil || finish == nil {
		t.Fatal("initial reconciliation was skipped", err)
	}
	finish(false)
	for range 1000 {
		next, err := service.routingReconcileNeeded(context.Background())
		if err != nil || next != nil {
			t.Fatal("failed reconciliation repeated without backoff", err)
		}
	}
	now = now.Add(time.Second)
	if next, err := service.routingReconcileNeeded(context.Background()); err != nil || next == nil {
		t.Fatal("maintenance retry was lost", err)
	} else {
		next(false)
	}
	repo.revision++
	if next, err := service.routingReconcileNeeded(context.Background()); err != nil || next == nil {
		t.Fatal("authoritative edit did not bypass maintenance backoff", err)
	}
}

// The hosted job captures both paths with identical synthetic users and nodes.
func BenchmarkXNodeSteadyState(b *testing.B) {
	for _, nodes := range []int{1, 10, 100} {
		config := wire.Config{Xray: json.RawMessage(`{"inbounds":[{"tag":"paid","protocol":"vless","port":443,"settings":{"decryption":"none"}}],"outbounds":[{"tag":"direct","protocol":"freedom"}]}`), Users: []wire.User{}}
		for id := 1; id <= 1000; id++ {
			config.Users = append(config.Users, wire.User{ID: id, UUID: fmt.Sprintf("550e8400-e29b-41d4-a716-%012d", id), InboundTags: []string{"paid"}})
		}
		b.Run(fmt.Sprintf("nodes-%d/before", nodes), func(b *testing.B) {
			for b.Loop() {
				for range nodes {
					if !ValidateCompiled(config).Valid {
						b.Fatal("invalid profile fixture")
					}
					if _, err := json.Marshal(wire.Clone(config)); err != nil {
						b.Fatal(err)
					}
				}
			}
		})
		b.Run(fmt.Sprintf("nodes-%d/after", nodes), func(b *testing.B) {
			master := &Master{globalBlocks: map[int]bool{}}
			for b.Loop() {
				for range nodes {
					_ = master.connectionControls(config)
				}
			}
		})
		b.Run(fmt.Sprintf("nodes-%d/cached-sync", nodes), func(b *testing.B) {
			repo := &cacheTestRepository{revision: 1}
			service := NewService(repo, cacheTestSettings{}, nil, nil, nil)
			master := NewMaster(service, slog.New(slog.NewTextHandler(io.Discard, nil)))
			capabilities := []string{"traffic_periods_v1", "traffic_period_barriers_v1", "volatile_connection_controls_v1", "measured_user_rates", "authorization_expiry", "member_outbound_guards"}
			peers := make([]*agentPeer, nodes)
			for i := range peers {
				peer := &agentPeer{nodeID: fmt.Sprint(i), compiled: &compiledState{version: 1, config: config}}
				master.peers[peer.nodeID] = peer
				master.live[peer.nodeID] = liveSnapshot{hello: wire.AgentHello{Capabilities: capabilities}}
				prepared, err := preparePeerWire(peer, config, capabilities)
				if err != nil {
					b.Fatal(err)
				}
				peer.digest, peer.lastControls = prepared.digest, master.connectionControls(config)
				peers[i] = peer
			}
			for b.Loop() {
				for _, peer := range peers {
					if err := master.syncNode(context.Background(), peer, false); err != nil {
						b.Fatal(err)
					}
				}
			}
		})
	}
}

func (r *cacheTestRepository) XNodeConfiguration(context.Context, string) (Configuration, error) {
	return r.config, nil
}
func (r *cacheTestRepository) XNodeCustomizations(context.Context, string) ([]Customization, error) {
	return nil, nil
}
