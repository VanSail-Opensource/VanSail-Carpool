package xnode

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"sort"
	"time"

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

// NodeAbuseBreakdown is one node's raw abuse scoring snapshot for a member.
type NodeAbuseBreakdown struct {
	NodeName  string                      `json:"nodeName"`
	Snapshot  wire.AbuseBreakdownSnapshot `json:"snapshot"`
}

// AbuseBreakdownView combines the active policy with per-node snapshots sorted by score desc.
type AbuseBreakdownView struct {
	Policy    wire.AbusePolicy     `json:"policy"`
	MaxScore  float64              `json:"maxScore"`
	MaxTier   uint8                `json:"maxTier"`
	Nodes     []NodeAbuseBreakdown `json:"nodes"`
	FetchedAt time.Time            `json:"fetchedAt"`
}

func (m *Master) InspectUserAbuseBreakdown(ctx context.Context, userID string) (AbuseBreakdownView, error) {
	if err := requireHumanMember(ctx); err != nil {
		return AbuseBreakdownView{}, err
	}
	global, err := m.service.Global(ctx)
	if err != nil {
		return AbuseBreakdownView{}, err
	}
	policy := wire.DefaultAbusePolicy()
	if global.AbusePolicy != nil {
		policy = *global.AbusePolicy
	}
	view := AbuseBreakdownView{Policy: policy, Nodes: []NodeAbuseBreakdown{}, FetchedAt: m.service.now()}
	principals, err := m.service.MemberPrincipals(ctx, userID, "")
	if err != nil || len(principals) == 0 {
		return view, nil
	}
	principalID := int(principals[0])
	nodes, err := m.service.repo.XNodeNodes(ctx)
	if err != nil {
		return view, err
	}
	names := map[string]string{}
	for _, n := range nodes {
		names[n.ID] = n.Name
	}
	m.mu.RLock()
	var targets []*agentPeer
	for nodeID, peer := range m.peers {
		if slices.Contains(m.live[nodeID].hello.Capabilities, wire.AbuseBreakdownCapability) {
			targets = append(targets, peer)
		}
	}
	m.mu.RUnlock()

	callCtx, cancel := context.WithTimeout(ctx, 2500*time.Millisecond)
	defer cancel()
	args, _ := json.Marshal(wire.AbuseInspectArgs{UserID: principalID})
	results := make(chan NodeAbuseBreakdown, len(targets))
	for _, peer := range targets {
		go func(p *agentPeer) {
			resp, err := m.sendCommand(callCtx, p, wire.AbuseInspectCommand, args)
			if err != nil {
				return
			}
			var snap wire.AbuseBreakdownSnapshot
			if json.Unmarshal(resp, &snap) == nil {
				results <- NodeAbuseBreakdown{NodeName: names[p.nodeID], Snapshot: snap}
			}
		}(peer)
	}
	for i := 0; i < len(targets); i++ {
		select {
		case item := <-results:
			view.Nodes = append(view.Nodes, item)
			if item.Snapshot.ScoreCurr > view.MaxScore {
				view.MaxScore = item.Snapshot.ScoreCurr
				view.MaxTier = item.Snapshot.Tier
			}
		case <-callCtx.Done():
			i = len(targets)
		}
	}
	sort.Slice(view.Nodes, func(i, j int) bool {
		return view.Nodes[i].Snapshot.ScoreCurr > view.Nodes[j].Snapshot.ScoreCurr
	})
	return view, nil
}

func (m *Master) PushAbusePolicy(policy wire.AbusePolicy) error {
	if err := policy.Validate(); err != nil {
		return ErrInvalid
	}
	m.mu.RLock()
	peers := make([]*agentPeer, 0, len(m.peers))
	for _, peer := range m.peers {
		peers = append(peers, peer)
	}
	m.mu.RUnlock()
	msg := wire.New(wire.AbusePolicyUpdateType, "", policy.PolicyVersion, policy)
	for _, peer := range peers {
		p := peer
		_ = upstreamqueue.Execute(p.ctx, p.queue, func(context.Context) error {
			return p.socket.WriteJSON(msg)
		})
	}
	return nil
}

func (m *Master) SendAbuseOverride(ctx context.Context, userID, action, reason string, durationSeconds int) error {
	principals, err := m.service.MemberPrincipals(ctx, userID, "")
	if err != nil || len(principals) == 0 {
		return ErrNotFound
	}
	if action != wire.AbuseOverrideExempt && action != wire.AbuseOverrideDeescalate && action != wire.AbuseOverrideUnban && action != wire.AbuseOverrideReset {
		return ErrInvalid
	}
	m.mu.RLock()
	peers := make([]*agentPeer, 0, len(m.peers))
	for _, peer := range m.peers {
		peers = append(peers, peer)
	}
	m.mu.RUnlock()
	if len(peers) == 0 {
		return errors.New("no connected nodes")
	}
	for _, principal := range principals {
		args := wire.AbuseOverrideArgs{UserID: int(principal), Action: action, Reason: reason, DurationSeconds: durationSeconds}
		msg := wire.New(wire.AbuseOverrideType, "", 0, args)
		for _, peer := range peers {
			p := peer
			_ = upstreamqueue.Execute(ctx, p.queue, func(context.Context) error {
				return p.socket.WriteJSON(msg)
			})
		}
	}
	if repo, ok := m.service.advancedRepo(); ok {
		_ = repo.RecordXNodeAbuseEvent(ctx, "fleet", "fleet", userID, wire.AbuseOverrideType, map[string]any{"action": action, "reason": reason, "durationSeconds": durationSeconds}, m.service.now())
	}
	return nil
}

func (m *Master) sendCommand(ctx context.Context, peer *agentPeer, name string, args json.RawMessage) (json.RawMessage, error) {
	id := name + "-" + time.Now().UTC().Format("20060102150405.000000000")
	ch := make(chan wire.Message, 4)
	peer.mu.Lock()
	peer.pending[id] = ch
	peer.mu.Unlock()
	defer func() {
		peer.mu.Lock()
		delete(peer.pending, id)
		peer.mu.Unlock()
	}()
	msg := wire.New("command", id, 0, map[string]any{"name": name, "args": args})
	if err := upstreamqueue.Execute(ctx, peer.queue, func(context.Context) error {
		return peer.socket.WriteJSON(msg)
	}); err != nil {
		return nil, err
	}
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case frame := <-ch:
			if frame.Type == "command.result" {
				var res struct {
					Status string          `json:"status"`
					Data   json.RawMessage `json:"data"`
					Error  string          `json:"error"`
				}
				if json.Unmarshal(frame.Data, &res) != nil || res.Status != "completed" {
					return nil, ErrUnavailable
				}
				return res.Data, nil
			}
		}
	}
}
