package xnode

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"sort"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/platform/upstreamqueue"
	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

// NodeAbuseBreakdown is one node's raw abuse scoring snapshot for a member.
type NodeAbuseBreakdown struct {
	NodeName string                      `json:"nodeName"`
	Snapshot wire.AbuseBreakdownSnapshot `json:"snapshot"`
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

	callCtx, cancel := context.WithTimeout(ctx, 900*time.Millisecond)
	defer cancel()
	totalCalls := len(targets) * len(principals)
	results := make(chan NodeAbuseBreakdown, totalCalls)
	for _, peer := range targets {
		for _, principal := range principals {
			args, _ := json.Marshal(wire.AbuseInspectArgs{UserID: int(principal)})
			go func(p *agentPeer, payload []byte) {
				resp, err := m.sendCommand(callCtx, p, wire.AbuseInspectCommand, payload)
				if err != nil {
					results <- NodeAbuseBreakdown{}
					return
				}
				var snap wire.AbuseBreakdownSnapshot
				if json.Unmarshal(resp, &snap) == nil {
					results <- NodeAbuseBreakdown{NodeName: names[p.nodeID], Snapshot: snap}
					return
				}
				results <- NodeAbuseBreakdown{}
			}(peer, args)
		}
	}
	bestByNode := make(map[string]NodeAbuseBreakdown, len(targets))
	for i := 0; i < totalCalls; i++ {
		select {
		case item := <-results:
			if item.NodeName == "" {
				continue
			}
			prev, exists := bestByNode[item.NodeName]
			if !exists || betterBreakdown(item.Snapshot, prev.Snapshot) {
				bestByNode[item.NodeName] = item
			}
		case <-callCtx.Done():
			i = totalCalls
		}
	}
	for _, item := range bestByNode {
		view.Nodes = append(view.Nodes, item)
		if item.Snapshot.ScoreCurr > view.MaxScore {
			view.MaxScore = item.Snapshot.ScoreCurr
			view.MaxTier = item.Snapshot.Tier
		}
	}
	sort.Slice(view.Nodes, func(i, j int) bool {
		return view.Nodes[i].Snapshot.ScoreCurr > view.Nodes[j].Snapshot.ScoreCurr
	})
	return view, nil
}

func betterBreakdown(candidate, current wire.AbuseBreakdownSnapshot) bool {
	if candidate.Active != current.Active {
		return candidate.Active
	}
	if candidate.ScoreCurr != current.ScoreCurr {
		return candidate.ScoreCurr > current.ScoreCurr
	}
	return candidate.SampleAttempts > current.SampleAttempts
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

var commandSeq atomic.Uint64

func (m *Master) sendCommand(ctx context.Context, peer *agentPeer, name string, args json.RawMessage) (json.RawMessage, error) {
	id := name + "-" + strconv.FormatUint(commandSeq.Add(1), 10) + "-" + time.Now().UTC().Format("20060102150405.000000000")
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
