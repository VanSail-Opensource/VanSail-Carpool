package xnode_test

import (
	"context"
	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
	"github.com/gorilla/websocket"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const fixtureAgent = "0123456789abcdef0123456789abcdef"
const fixtureBoot = "abcdef0123456789abcdef0123456789"

func agentSocket(t *testing.T, server *httptest.Server, token, agent string, revision uint64, extraCapabilities ...string) *websocket.Conn {
	t.Helper()
	return agentSocketVersion(t, server, token, agent, "fixture", revision, extraCapabilities...)
}
func agentSocketVersion(t *testing.T, server *httptest.Server, token, agent, version string, revision uint64, extraCapabilities ...string) *websocket.Conn {
	t.Helper()
	dialer := websocket.Dialer{Subprotocols: []string{"x-node.v1"}}
	socket, response, err := dialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), http.Header{
		"Authorization":            []string{"Bearer " + token},
		wire.TelemetryFormatHeader: []string{wire.CompactTelemetryFormat},
	})
	if err != nil {
		t.Fatalf("agent connection=%v,response=%v", err, response)
	}
	t.Cleanup(func() { _ = socket.Close() })
	_ = socket.SetReadDeadline(time.Now().Add(10 * time.Second))
	if err = socket.WriteJSON(wire.New("agent.hello", "", revision, wire.AgentHello{AgentID: agent, BootID: fixtureBoot, Version: version, XrayVersion: "26.10.10", ConfigRevision: revision, Capabilities: append([]string{"traffic_periods_v1", "traffic_period_barriers_v1", "volatile_connection_controls_v1", "config_validation_v1", "measured_user_rates", "sampled_activity_v1", "authorization_expiry", "member_outbound_guards"}, extraCapabilities...)})); err != nil {
		t.Fatal(err)
	}
	return socket
}
func readFrame(t *testing.T, socket *websocket.Conn, kind string) wire.Message {
	t.Helper()
	for {
		var message wire.Message
		if err := socket.ReadJSON(&message); err != nil {
			t.Fatalf("read %s: %v", kind, err)
		}
		if message.Type == kind {
			return message
		}
	}
}
func TestEnrollmentReconnectAndReplayUseAuthoritativeRevisions(t *testing.T) {
	f := controlFixture(t, false)
	ctx := context.Background()
	server := httptest.NewServer(f.master)
	defer server.Close()
	_, token, err := f.service.Enrollment(ctx, f.node.ID)
	if err != nil {
		t.Fatal(err)
	}
	dialer := websocket.Dialer{Subprotocols: []string{"x-node.v1"}}
	_, response, err := dialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), http.Header{"Authorization": []string{"Bearer " + strings.Repeat("a", 43)}})
	if err == nil || response == nil || response.StatusCode != http.StatusUnauthorized {
		t.Fatal("unenrolled token accepted")
	}
	socket := agentSocket(t, server, token, fixtureAgent, 17)
	if err = socket.WriteJSON(wire.New("state.request", "", 0, map[string]any{})); err != nil {
		t.Fatal(err)
	}
	baseline := readFrame(t, socket, "state.sync")
	if baseline.Revision <= 17 {
		t.Fatal("revision did not advance past recovered agent state")
	}
	if err = socket.WriteJSON(wire.New("state.accepted", "", baseline.Revision, map[string]any{})); err != nil {
		t.Fatal(err)
	}
	report := wire.TrafficReport{ID: fixtureAgent + ":1", Traffic: wire.Traffic{}}
	for i := 0; i < 2; i++ {
		if err = socket.WriteJSON(wire.New("traffic.report", report.ID, 0, report)); err != nil {
			t.Fatal(err)
		}
		readFrame(t, socket, "traffic.ack")
	}
	sequence, err := f.store.XNodeReportSequence(ctx, fixtureAgent)
	if err != nil || sequence != 1 {
		t.Fatalf("replayed cursor=%d,error=%v", sequence, err)
	}
	observedAt := time.Now().UTC().Truncate(time.Millisecond)
	telemetry := wire.TelemetryReport{AgentID: fixtureAgent, BootID: fixtureBoot, Time: observedAt, Ready: true, Synchronized: true, ConfigRevision: baseline.Revision}
	if err = socket.WriteJSON(wire.New("telemetry.compact", "", baseline.Revision, wire.CompactTelemetry(telemetry))); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		nodes, readErr := f.master.MachineMetrics(ctx)
		if readErr != nil {
			t.Fatal(readErr)
		}
		if len(nodes) == 1 && nodes[0].ReportedAt != nil && nodes[0].ReportedAt.Equal(observedAt) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("same-session telemetry was not accepted")
		}
		time.Sleep(time.Millisecond)
	}
	if err = socket.WriteJSON(wire.New("state.request", "", baseline.Revision, map[string]any{})); err != nil {
		t.Fatal(err)
	}
	if replay := readFrame(t, socket, "state.sync"); replay.Revision != baseline.Revision || string(replay.Data) != string(baseline.Data) {
		t.Fatalf("applied same-session request created a new baseline: revision=%d, want=%d", replay.Revision, baseline.Revision)
	}

	_ = socket.Close()
	next := agentSocket(t, server, token, fixtureAgent, baseline.Revision)
	if err = next.WriteJSON(wire.New("state.request", "", 0, map[string]any{})); err != nil {
		t.Fatal(err)
	}
	snapshot := readFrame(t, next, "state.sync")
	if snapshot.Revision <= baseline.Revision {
		t.Fatal("reconnect reused an old revision")
	}
	var config wire.Config
	if err = wire.Decode(snapshot.Data, &config); err != nil || config.Users == nil || len(config.Users) != 0 {
		t.Fatal("reconnect omitted authoritative empty authorization")
	}
	_, newToken, err := f.service.Enrollment(ctx, f.node.ID)
	if err != nil || newToken == token {
		t.Fatal("enrollment token did not rotate")
	}
	if _, _, err = dialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), http.Header{"Authorization": []string{"Bearer " + token}}); err == nil {
		t.Fatal("revoked enrollment token accepted")
	}
}
func TestNodeSnapshotsReplaceCountsWithoutPersistingTelemetry(t *testing.T) {
	f := controlFixture(t, false)
	ctx := context.Background()
	server := httptest.NewServer(f.master)
	defer server.Close()
	_, token, err := f.service.Enrollment(ctx, f.node.ID)
	if err != nil {
		t.Fatal(err)
	}
	socket := agentSocket(t, server, token, fixtureAgent, 0)
	if err = socket.WriteJSON(wire.New("state.request", "", 0, map[string]any{})); err != nil {
		t.Fatal(err)
	}
	readFrame(t, socket, "state.sync")
	for _, count := range []int{3, 0} {
		connections := map[int]int{}
		if count > 0 {
			connections[int(f.identity.ProxyUserID)] = count
		}
		report := wire.TelemetryReport{AgentID: fixtureAgent, BootID: fixtureBoot, Time: time.Now(), Ready: true, Synchronized: true, Users: wire.UserMetrics{Connections: connections}}
		if err = socket.WriteJSON(wire.New("telemetry.compact", "", 0, wire.CompactTelemetry(report))); err != nil {
			t.Fatal(err)
		}
		// Telemetry and durable traffic use independent receive lanes. Wait for
		// the observed snapshot itself rather than an unrelated traffic ACK.
		deadline := time.Now().Add(5 * time.Second)
		for {
			metrics, err := f.master.Metrics(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if metrics.ActiveConnections == int64(count) {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("authoritative count=%d, want=%d", metrics.ActiveConnections, count)
			}
			time.Sleep(time.Millisecond)
		}
	}
	rows, err := f.store.DB().QueryContext(ctx, `SELECT table_name,string_agg(column_name,',' ORDER BY ordinal_position) FROM information_schema.columns WHERE table_schema='public' AND table_name LIKE 'xnode_%' GROUP BY table_name`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var name, ddl string
		if err = rows.Scan(&name, &ddl); err != nil {
			t.Fatal(err)
		}
		for _, field := range []string{"connections", "active_ips", "rejections", "bytes_per_second"} {
			if strings.Contains(ddl, field) {
				t.Fatalf("live telemetry entered %s", name)
			}
		}
	}
	if err = rows.Err(); err != nil {
		t.Fatal(err)
	}
}
