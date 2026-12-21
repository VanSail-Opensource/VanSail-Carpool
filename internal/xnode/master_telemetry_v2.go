package xnode

import (
	"context"
	"slices"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/platform/upstreamqueue"
	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

type expandedUserState struct {
	connections      int
	totalConnections int
	status           wire.UserLimitStatus
	hasStatus        bool
	rate             wire.UserRate
	hasRate          bool
	abuse            wire.UserAbuseStatus
	hasAbuse         bool
}

func (m *Master) mergeTelemetryV2Locked(peer *agentPeer, report wire.TelemetryReport) (wire.TelemetryReport, bool) {
	if report.Seq == 0 || report.Full {
		peer.baseKeyframeSeq = report.Seq
		peer.lastTelemetrySeq = report.Seq
		next := make(map[int]expandedUserState)
		collectExpandedUsers(next, report.Users)
		peer.expandedUsers = next
		return report, false
	}
	if report.BaseKeyframeSeq != peer.baseKeyframeSeq || report.Seq != peer.lastTelemetrySeq+1 {
		// Sequence gap or keyframe mismatch: drop delta and request immediate resync.
		m.telemetryResyncTotal.Add(1)
		return report, true
	}
	peer.lastTelemetrySeq = report.Seq
	if peer.expandedUsers == nil {
		peer.expandedUsers = map[int]expandedUserState{}
	}
	for _, offlineID := range report.Users.Offline {
		delete(peer.expandedUsers, offlineID)
	}
	collectExpandedUsers(peer.expandedUsers, report.Users)
	expanded := wire.UserMetrics{
		SampledAt:            report.Users.SampledAt,
		ActiveIPObservations: report.Users.ActiveIPObservations,
		ObservationDrops:     report.Users.ObservationDrops,
		Rejections:           report.Users.Rejections,
		Connections:          map[int]int{},
		TotalConnections:     map[int]int{},
		Status:               map[int]wire.UserLimitStatus{},
		Rates:                map[int]wire.UserRate{},
		Abuse:                map[int]wire.UserAbuseStatus{},
	}
	for id, st := range peer.expandedUsers {
		if st.connections > 0 {
			expanded.Connections[id] = st.connections
		}
		if st.totalConnections > 0 {
			expanded.TotalConnections[id] = st.totalConnections
		}
		if st.hasStatus {
			expanded.Status[id] = st.status
		}
		if st.hasRate {
			expanded.Rates[id] = st.rate
		}
		if st.hasAbuse {
			expanded.Abuse[id] = st.abuse
		}
	}
	report.Users = expanded
	return report, false
}

func collectExpandedUsers(dst map[int]expandedUserState, u wire.UserMetrics) {
	ids := map[int]bool{}
	for id := range u.Connections {
		ids[id] = true
	}
	for id := range u.TotalConnections {
		ids[id] = true
	}
	for id := range u.Status {
		ids[id] = true
	}
	for id := range u.Rates {
		ids[id] = true
	}
	for id := range u.Abuse {
		ids[id] = true
	}
	for id := range ids {
		st := dst[id]
		if c, ok := u.Connections[id]; ok {
			st.connections = c
		}
		if o, ok := u.TotalConnections[id]; ok {
			st.totalConnections = o
		}
		if s, ok := u.Status[id]; ok {
			st.status = s
			st.hasStatus = true
		}
		if r, ok := u.Rates[id]; ok {
			st.rate = r
			st.hasRate = true
		}
		if a, ok := u.Abuse[id]; ok {
			st.abuse = a
			st.hasAbuse = true
		}
		dst[id] = st
	}
}

func (m *Master) sendTelemetryResync(peer *agentPeer, reason string) {
	msg := wire.New(wire.TelemetryResyncType, "", 0, wire.TelemetryResyncArgs{Reason: reason})
	_ = upstreamqueue.Execute(peer.ctx, peer.queue, func(context.Context) error {
		return peer.socket.WriteJSON(msg)
	})
}

func (m *Master) nodeAdvancedCounts() (total, fpCapable, eimCapable int) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, snap := range m.live {
		total++
		if slices.Contains(snap.hello.Capabilities, wire.FingerprintCapability) {
			fpCapable++
		}
		if slices.Contains(snap.hello.Capabilities, wire.PerUserEIMNATCapability) {
			eimCapable++
		}
	}
	return total, fpCapable, eimCapable
}

func (m *Master) receiveAbuseTierTransition(ctx context.Context, peer *agentPeer, message wire.Message) error {
	var ev wire.AbuseTierTransition
	if err := wire.Decode(message.Data, &ev); err != nil || ev.UserID <= 0 {
		return ErrInvalid
	}
	if ev.Direction != wire.DirectionEscalate && ev.Direction != wire.DirectionDeescalate {
		return ErrInvalid
	}
	repo, ok := m.service.advancedRepo()
	if !ok {
		return nil
	}
	nodeName := peer.nodeID
	if node, err := m.service.repo.XNodeNode(ctx, peer.nodeID); err == nil && node.Name != "" {
		nodeName = node.Name
	}
	paid, err := m.service.principalOwners(ctx)
	if err != nil {
		return err
	}
	ownerID := paid[ev.UserID]
	if ownerID != "" {
		_ = repo.RecordAbuseTierTransition(ctx, AbuseTierLogWrite{
			UserID:        ownerID,
			NodeID:        peer.nodeID,
			NodeName:      nodeName,
			Direction:     ev.Direction,
			FromTier:      ev.FromTier,
			ToTier:        ev.ToTier,
			ScoreBps:      int(ev.ScoreBps),
			ActionSummary: ev.ActionSummary,
			OccurredAt:    ev.OccurredAt,
		})
	}
	_ = repo.RecordXNodeAbuseEvent(ctx, peer.nodeID, nodeName, ownerID, wire.AbuseTierEventType, ev, m.service.now())
	return nil
}

func (m *Master) receiveAbuseModelDrift(ctx context.Context, peer *agentPeer, message wire.Message) error {
	var ev wire.AbuseModelDrift
	if err := wire.Decode(message.Data, &ev); err != nil {
		return ErrInvalid
	}
	repo, ok := m.service.advancedRepo()
	if !ok {
		return nil
	}
	nodeName := peer.nodeID
	if node, err := m.service.repo.XNodeNode(ctx, peer.nodeID); err == nil && node.Name != "" {
		nodeName = node.Name
	}
	return repo.RecordXNodeAbuseEvent(ctx, peer.nodeID, nodeName, "", wire.AbuseDriftEventType, ev, m.service.now())
}
