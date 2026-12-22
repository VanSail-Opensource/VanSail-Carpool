package xnode

import (
	"context"
	"encoding/json"
	"math"
	"time"

	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

func (m *Master) receive(ctx context.Context, peer *agentPeer, message wire.Message) error {
	switch message.Type {
	case "compute.claim", "compute.heartbeat", "compute.result", "compute.cancel":
		return m.receiveCompute(ctx, peer, message)
	case "state.request":
		m.queueSync(peer, false)
		return nil
	case "state.accepted", "state.applied":
		peer.mu.Lock()
		if message.Revision > peer.revision {
			peer.mu.Unlock()
			return ErrInvalid
		}
		peer.mu.Unlock()
		if err := m.service.repo.AcknowledgeXNodeState(ctx, peer.nodeID, message.Revision, message.Type == "state.applied"); err != nil {
			return err
		}
		if message.Type == "state.applied" {
			if message.ID != replayStateMessageID {
				m.recordFirstSyncAck(peer, message.Revision)
			}
			peer.mu.Lock()
			if message.Revision == peer.revision {
				if peer.digest == "" {
					peer.digest = peer.failedDigest
				}
				peer.failedDigest, peer.retryDelay, peer.retryAt = "", 0, time.Time{}
			}
			peer.mu.Unlock()
		}
		return nil
	case "state.failed", "error":
		peer.mu.Lock()
		commandError := false
		if message.Type == "error" {
			if pending := peer.pending[message.ID]; pending != nil {
				commandError = true
				offerCommandFrame(pending, message)
			}
		}
		// Command failures and superseded activation results do not invalidate
		// the current configuration. Retry an actual rejection with bounded pace.
		if !commandError && message.Revision > 0 && message.Revision == peer.revision {
			if peer.digest != "" {
				peer.failedDigest = peer.digest
			}
			peer.digest = ""
			peer.retryDelay = min(time.Minute, max(time.Second, peer.retryDelay*2))
			peer.retryAt = m.service.now().Add(peer.retryDelay)
		}
		peer.mu.Unlock()
		return nil
	case "telemetry.report", "telemetry.compact":
		return m.receiveActivity(peer, message)
	case "traffic.report":
		return m.receiveTraffic(ctx, peer, message)
	case "ddns.changes":
		return m.receiveDDNSChanges(ctx, peer, message)
	case "command.accepted", "command.result":
		peer.mu.Lock()
		offerCommandFrame(peer.pending[message.ID], message)
		peer.mu.Unlock()
		return nil
	case "command.progress":
		return m.receiveCertificateProgress(peer, message)
	case "logs.report":
		var report struct {
			Entries []json.RawMessage `json:"entries"`
			Dropped uint64            `json:"dropped"`
		}
		if err := wire.Decode(message.Data, &report); err != nil {
			return ErrInvalid
		}
		if len(report.Entries) > 500 || len(message.Data) > 256<<10 {
			return ErrInvalid
		}
		m.mu.Lock()
		if m.peers[peer.nodeID] != peer {
			m.mu.Unlock()
			return ErrConflict
		}
		snapshot := m.live[peer.nodeID]
		snapshot.logs = append(snapshot.logs, report.Entries...)
		snapshot.logsDropped += min(report.Dropped, ^uint64(0)-snapshot.logsDropped)
		if len(snapshot.logs) > 500 {
			snapshot.logs = snapshot.logs[len(snapshot.logs)-500:]
		}
		m.live[peer.nodeID] = snapshot
		m.mu.Unlock()
		if m.logArchive != nil {
			// This receiver runs on the dedicated log lane, outside the fleet lock.
			return m.logArchive.Append(peer.nodeID, m.service.now(), report.Entries, report.Dropped)
		}
		return nil
	case "firewall.pending":
		return m.confirmFirewall(ctx, peer, message)
	case "firewall.events":
		return m.receiveFirewallEvents(ctx, peer, message)
	case wire.AbuseTierEventType:
		return m.receiveAbuseTierTransition(ctx, peer, message)
	case wire.AbuseDriftEventType:
		return m.receiveAbuseModelDrift(ctx, peer, message)
	case wire.AdaptiveFingerprintReportType:
		return m.receiveAdaptiveFingerprint(ctx, peer, message)
	case "command.cancelled", "admission.rejected", "torrent.detected", "torrent.expired", "agent.error":
		return nil
	default:
		return ErrInvalid
	}
}

func validMetrics(metrics wire.UserMetrics) bool {
	for _, counts := range []map[int]int{metrics.Connections, metrics.TotalConnections} {
		var total int64
		for id, count := range counts {
			if id <= 0 || count < 0 || int64(count) > math.MaxInt64-total {
				return false
			}
			total += int64(count)
		}
	}
	for id, rate := range metrics.Rates {
		if id <= 0 || rate.SampleSeconds <= 0 || rate.UploadBytesPerSecond < 0 || rate.DownloadBytesPerSecond < 0 || math.IsNaN(rate.UploadBytesPerSecond) || math.IsNaN(rate.DownloadBytesPerSecond) || math.IsInf(rate.UploadBytesPerSecond, 0) || math.IsInf(rate.DownloadBytesPerSecond, 0) {
			return false
		}
	}
	for id, status := range metrics.Status {
		if id <= 0 || status.UserID != id {
			return false
		}
	}
	return true
}
