package xnode

import (
	"context"
	"encoding/json"
	"math/big"
	"time"

	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

func (m *Master) Metrics(ctx context.Context, summary ...bool) (MetricsSummary, error) {
	nodes, err := m.service.repo.XNodeNodes(ctx)
	if err != nil {
		return MetricsSummary{}, err
	}
	now := m.service.now()
	global, _ := m.service.Global(ctx)
	warpEnabled := global.Warp != nil && global.Warp.Enabled
	paid, err := m.service.principalOwners(ctx)
	if err != nil {
		return MetricsSummary{}, err
	}
	result := MetricsSummary{Nodes: []NodeMetrics{}, TotalNodes: len(nodes), FetchedAt: now}
	var openTotal big.Int
	openAvailableNodes, openLegacyOnlineNodes := 0, 0
	observations := m.captureNodeObservations(nodes)
	for _, node := range nodes {
		live := observations[node.ID]
		snapshot := live.snapshot
		connected := live.peer != nil
		l1Seconds := wire.DefaultTelemetryL1Seconds
		if live.peer != nil && live.peer.telemetryL1Seconds > 0 {
			l1Seconds = live.peer.telemetryL1Seconds
		}
		fresh := node.Enabled && connected && freshSnapshot(snapshot, now, l1Seconds)
		var featureStates map[string]wire.FeatureRuntimeState
		if len(snapshot.hello.FeatureStates) > 0 || (snapshot.report.Abuse != nil && snapshot.report.Abuse.Mode != "") {
			featureStates = make(map[string]wire.FeatureRuntimeState, len(snapshot.hello.FeatureStates)+2)
			for k, v := range snapshot.hello.FeatureStates {
				featureStates[k] = v
			}
			if snapshot.report.Abuse != nil && snapshot.report.Abuse.Mode != "" {
				featureStates["abuse_engine"] = wire.FeatureRuntimeState{Mode: snapshot.report.Abuse.Mode}
			}
			if warpEnabled {
				featureStates["warp_outbound"] = wire.FeatureRuntimeState{Mode: wire.FeatureModeOn}
			} else {
				featureStates["warp_outbound"] = wire.FeatureRuntimeState{Mode: wire.FeatureModeOff, Reason: "warp_unconfigured"}
			}
		}
		item := NodeMetrics{NodeID: node.ID, Enabled: node.Enabled, ReceivedAt: snapshot.receivedAt, Connected: connected, Ready: snapshot.report.Ready, Synchronized: snapshot.report.Synchronized && snapshot.firewallPending == "", Stale: !fresh, Version: snapshot.hello.Version, XrayVersion: snapshot.hello.XrayVersion, Capabilities: effectiveCapabilities(snapshot.hello.Capabilities, warpEnabled), Pressure: snapshot.report.Pressure, Abuse: snapshot.report.Abuse, FeatureStates: featureStates, TelemetryL1Seconds: l1Seconds, Machine: json.RawMessage(`{}`), Certificates: json.RawMessage(`{}`), Logs: []json.RawMessage{}}
		if len(summary) == 0 || !summary[0] {
			item.Logs = append(item.Logs, snapshot.logs...)
		}
		item.Available = fresh && activityAvailable(snapshot, now, l1Seconds, 1)
		item.TelemetryAvailable = fresh
		if node.Enabled && item.Available {
			if live.peer.openConnections {
				openAvailableNodes++
				var count big.Int
				for _, value := range snapshot.report.Users.TotalConnections {
					count.Add(&count, big.NewInt(int64(value)))
				}
				value := count.String()
				item.TotalConnections = &value
				openTotal.Add(&openTotal, &count)
			} else {
				openLegacyOnlineNodes++
			}
		}
		item.Firewall = snapshot.firewall
		if connected && snapshot.certificateProgress != nil && now.Sub(snapshot.certificateProgress.ReceivedAt) < 6*time.Minute {
			progress := *snapshot.certificateProgress
			item.CertificateProgress = &progress
		}
		if fresh {
			at := snapshot.report.Time
			item.ReportedAt = &at
			item.Machine = snapshot.report.Machine
			item.Certificates = snapshot.report.Certificates
			if len(item.Machine) == 0 {
				item.Machine = json.RawMessage(`{}`)
			}
			if len(item.Certificates) == 0 {
				item.Certificates = json.RawMessage(`{}`)
			}
		}
		if fresh && snapshot.report.Ready {
			result.OnlineNodes++
		}
		if item.Available {
			for _, count := range snapshot.report.Users.Connections {
				item.ActiveConnections = addConnectionCount(item.ActiveConnections, int64(count))
			}
			item.UsersOnlineAvailable = item.TotalConnections != nil
			if item.UsersOnlineAvailable {
				seenMembers := map[string]bool{}
				for id, count := range snapshot.report.Users.TotalConnections {
					if owner := paid[id]; count > 0 && owner != "" && !seenMembers[owner] {
						seenMembers[owner] = true
						item.UsersOnline++
					}
				}
			}
			for _, rate := range snapshot.report.Users.Rates {
				item.UploadBytesPerSecond = addMetricRate(item.UploadBytesPerSecond, rate.UploadBytesPerSecond)
				item.DownloadBytesPerSecond = addMetricRate(item.DownloadBytesPerSecond, rate.DownloadBytesPerSecond)
			}
			result.ActiveConnections = addConnectionCount(result.ActiveConnections, item.ActiveConnections)
			result.UploadBytesPerSecond = addMetricRate(result.UploadBytesPerSecond, item.UploadBytesPerSecond)
			result.DownloadBytesPerSecond = addMetricRate(result.DownloadBytesPerSecond, item.DownloadBytesPerSecond)
		}
		result.Nodes = append(result.Nodes, item)
	}
	if openAvailableNodes > 0 && openLegacyOnlineNodes == 0 {
		value := openTotal.String()
		result.TotalConnections = &value
	}
	for index := range result.Nodes {
		result.Nodes[index].Machine = BrowserMetricNumbers(result.Nodes[index].Machine)
		result.Nodes[index].Certificates = BrowserMetricNumbers(result.Nodes[index].Certificates)
	}
	return result, nil
}

func freshSnapshot(snapshot liveSnapshot, now time.Time, reportSeconds int) bool {
	return !snapshot.receivedAt.IsZero() && now.Sub(snapshot.receivedAt) <= reportWindow(reportSeconds)
}
func reportWindow(reportSeconds int) time.Duration {
	if reportSeconds <= 0 {
		reportSeconds = 5
	}
	maximum := time.Duration(reportSeconds*3) * time.Second
	if maximum < 15*time.Second {
		maximum = 15 * time.Second
	}
	return maximum
}

func (m *Master) Capabilities(nodeID string) []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return append([]string{}, m.live[nodeID].hello.Capabilities...)
}

func (m *Master) nodeReport(nodeID string) wire.TelemetryReport {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return wire.Clone(m.live[nodeID].report)
}
