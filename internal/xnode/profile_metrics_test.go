package xnode

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"math"
	"testing"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

type profileMetricRepository struct {
	Repository
	disabled bool
	date     string
}

func (r profileMetricRepository) identity() Identity {
	return Identity{ProxyUserID: 1, UserID: "member", CurrentPeriodID: "period"}
}
func (r profileMetricRepository) XNodeIdentityByUser(context.Context, string) (Identity, error) {
	return r.identity(), nil
}
func (r profileMetricRepository) XNodeIdentity(context.Context, int64) (Identity, error) {
	return r.identity(), nil
}
func (r profileMetricRepository) XNodeIdentities(context.Context) ([]Identity, error) {
	return []Identity{r.identity()}, nil
}
func (r profileMetricRepository) XNodeNodes(context.Context) ([]Node, error) {
	return []Node{{ID: "node", Name: "Tokyo", Enabled: !r.disabled}}, nil
}
func (r profileMetricRepository) XNodeNode(context.Context, string) (Node, error) {
	return Node{ID: "node", Name: "Tokyo", Enabled: !r.disabled}, nil
}
func (r profileMetricRepository) DesiredEntitlement(context.Context, string, time.Time) (*model.Purchase, error) {
	return &model.Purchase{ID: "purchase", SquadUUIDs: []string{"group"}}, nil
}
func (r profileMetricRepository) XNodeUserRestricted(context.Context, string) (bool, error) {
	return false, nil
}
func (r profileMetricRepository) UserDisabledSquads(context.Context, string) ([]string, error) {
	return nil, nil
}
func (r profileMetricRepository) XNodeGroups(context.Context) ([]Group, error) {
	return []Group{{ID: "group", Enabled: true, Bindings: []GroupBinding{{NodeID: "node"}}}}, nil
}
func (r profileMetricRepository) XNodePeriod(context.Context, string) (Period, error) {
	return Period{ID: "period", PurchaseID: "purchase", UsedBytes: 9007199254741048, LimitBytes: math.MaxInt64, Status: "open"}, nil
}
func (r profileMetricRepository) XNodePeriods(context.Context, int64) ([]Period, error) {
	value, _ := r.XNodePeriod(context.Background(), "period")
	return []Period{value}, nil
}
func (r profileMetricRepository) XNodeImportedUsage(context.Context, int64) (ImportedUsage, error) {
	return ImportedUsage{LifetimeBytes: 1000}, nil
}
func (r profileMetricRepository) XNodeUsage(context.Context, int64, time.Time, time.Time) ([]DailyUsage, error) {
	return []DailyUsage{{NodeID: "node", Date: r.date, UploadBytes: 9007199254740993, DownloadBytes: 10, WeightedBytes: 9007199254741003}}, nil
}
func (r profileMetricRepository) XNodeImportedHistory(context.Context, int64, time.Time, time.Time) ([]ImportedHistory, error) {
	return []ImportedHistory{{NodeID: "node", Date: r.date, RawBytes: 30, WeightedBytes: 45}}, nil
}

func profileMetricMaster(t *testing.T, state string) (*Master, time.Time) {
	t.Helper()
	now := time.Date(2026, 10, 18, 12, 0, 0, 0, time.UTC)
	service := NewService(profileMetricRepository{disabled: state == "disabled", date: now.Format(time.DateOnly)}, cacheTestSettings{}, nil, nil, nil)
	service.now = func() time.Time { return now }
	master := NewMaster(service, slog.New(slog.NewTextHandler(io.Discard, nil)))
	master.peers["node"] = &agentPeer{}
	master.live["node"] = liveSnapshot{receivedAt: now, hello: wire.AgentHello{Capabilities: []string{"sampled_activity_v1"}}, report: wire.TelemetryReport{Ready: true, Synchronized: true, Time: now, Users: wire.UserMetrics{Connections: map[int]int{1: 2}, Rates: map[int]wire.UserRate{1: {UploadBytesPerSecond: 100, DownloadBytesPerSecond: 200}}}}}
	return master, now
}

func TestProfileActivityUnavailableAfterDisableDisconnectOrStaleness(t *testing.T) {
	for _, mode := range []string{"native", "disabled", "disconnected", "stale"} {
		t.Run(mode, func(t *testing.T) {
			phase := "native"
			if mode == "disabled" {
				phase = "disabled"
			}
			master, now := profileMetricMaster(t, phase)
			if mode == "disconnected" {
				delete(master.peers, "node")
			}
			if mode == "stale" {
				snapshot := master.live["node"]
				snapshot.receivedAt = now.Add(-time.Minute)
				master.live["node"] = snapshot
			}
			values, err := master.UserNodeMetrics(context.Background(), "member")
			if mode == "disabled" {
				if err != nil || len(values) != 0 {
					t.Fatalf("disabled nodes escaped paid scope: %+v %v", values, err)
				}
				transport, err := master.Metrics(context.Background())
				if err != nil || transport.OnlineNodes != 0 || !transport.Nodes[0].Connected || transport.Nodes[0].Available || transport.ActiveConnections != 0 {
					t.Fatal("disabled node activity leaked", transport, err)
				}
				return
			}
			if err != nil || len(values) != 1 || values[0].Available != (mode == "native") {
				t.Fatal(mode, values, err)
			}
			if mode != "native" && (values[0].Connections != "0" || values[0].CurrentUse || values[0].UploadBytesPerSecond != 0) {
				t.Fatal("unavailable activity leaked", values)
			}
		})
	}
}

func TestProfileSevenDayAccountingPreservesExactCountersAndLegacyDirection(t *testing.T) {
	master, _ := profileMetricMaster(t, "native")
	value, err := master.ProfileMetrics(context.Background(), "member")
	if err != nil || len(value.Usage) != 7 {
		t.Fatal(value, err)
	}
	day := value.Usage[6]
	if day.UploadBytes != "9007199254740993" || day.DownloadBytes != "10" || day.LegacyBytes != "30" || day.WeightedBytes != "9007199254741048" {
		t.Fatal("accounting rounded, duplicated, or invented a source split", day)
	}
	if value.UsedTrafficBytes != "9007199254741048" || value.LifetimeTrafficBytes != "9007199254742003" {
		t.Fatal("period/lifetime projection diverged", value)
	}
}

type unprovisionedMetricRepository struct{ profileMetricRepository }

func (unprovisionedMetricRepository) XNodeIdentityByUser(context.Context, string) (Identity, error) {
	return Identity{}, ErrNotFound
}

func TestProfileMetricsMarshalJSONPreservesAllFields(t *testing.T) {
	master, _ := profileMetricMaster(t, "native")
	value, err := master.ProfileMetrics(context.Background(), "member")
	if err != nil {
		t.Fatal(err)
	}
	value.includeActiveLeases = false
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"nodes", "usage", "usedTrafficBytes", "lifetimeTrafficBytes", "paygHistory"} {
		if _, ok := decoded[key]; !ok {
			t.Fatalf("missing %q in ProfileMetrics JSON: %s", key, string(raw))
		}
	}
	if _, ok := decoded["activeLeases"]; ok {
		t.Fatalf("unexpected activeLeases when includeActiveLeases is false: %s", string(raw))
	}
	value.includeActiveLeases = true
	value.ActiveLeases = 3
	withLeases, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	decoded = nil
	if err := json.Unmarshal(withLeases, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["activeLeases"] != float64(3) {
		t.Fatalf("expected activeLeases=3, got %v", decoded["activeLeases"])
	}
}

func TestProfileMetricsReturnsEmptyDataForUnprovisionedUser(t *testing.T) {
	now := time.Date(2026, 10, 18, 12, 0, 0, 0, time.UTC)
	service := NewService(unprovisionedMetricRepository{}, cacheTestSettings{}, nil, nil, nil)
	service.now = func() time.Time { return now }
	master := NewMaster(service, slog.New(slog.NewTextHandler(io.Discard, nil)))
	value, err := master.ProfileMetrics(context.Background(), "member")
	if err != nil {
		t.Fatal(err)
	}
	if len(value.Nodes) != 0 || len(value.Usage) != 7 || value.UsedTrafficBytes != "0" || value.LifetimeTrafficBytes != "0" {
		t.Fatalf("unexpected unprovisioned profile metrics: %+v", value)
	}
}
