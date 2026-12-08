package xnode

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"sort"
	"time"
)

// UserNodeMetric is a memory-only, owner-scoped activity projection.
type UserNodeMetric struct {
	NodeID                 string                 `json:"nodeId"`
	Name                   string                 `json:"name"`
	CountryCode            string                 `json:"countryCode"`
	Available              bool                   `json:"available"`
	CurrentUse             bool                   `json:"currentUse"`
	Connections            string                 `json:"connections"`
	UploadBytesPerSecond   float64                `json:"uploadBytesPerSecond"`
	DownloadBytesPerSecond float64                `json:"downloadBytesPerSecond"`
	UploadBytes            string                 `json:"uploadBytes"`
	DownloadBytes          string                 `json:"downloadBytes"`
	WeightedBytes          string                 `json:"weightedBytes"`
	NativeWeightedBytes    string                 `json:"nativeWeightedBytes"`
	ActiveIPStatus         string                 `json:"activeIpStatus"`
	SampledAt              *time.Time             `json:"sampledAt"`
	ActiveIPs              []ProfileIPObservation `json:"activeIps"`
	ActiveIPsTruncated     bool                   `json:"activeIpsTruncated"`
}

type ProfileMetrics struct {
	UserMetrics
	Nodes                []UserNodeMetric `json:"nodes"`
	Usage                []ProfileUsage   `json:"usage"`
	UsedTrafficBytes     string           `json:"usedTrafficBytes"`
	LifetimeTrafficBytes string           `json:"lifetimeTrafficBytes"`
	PAYGHistory          PAYGNodeHistory  `json:"paygHistory"`
}

// MarshalJSON overrides promoted UserMetrics.MarshalJSON so profile fields are preserved.
func (m ProfileMetrics) MarshalJSON() ([]byte, error) {
	type userAlias UserMetrics
	var activeLeases *int
	if m.UserMetrics.includeActiveLeases {
		value := m.UserMetrics.ActiveLeases
		activeLeases = &value
	}
	nodes := m.Nodes
	if nodes == nil {
		nodes = []UserNodeMetric{}
	}
	usage := m.Usage
	if usage == nil {
		usage = []ProfileUsage{}
	}
	return json.Marshal(struct {
		userAlias
		ActiveLeases         *int             `json:"activeLeases,omitempty"`
		Nodes                []UserNodeMetric `json:"nodes"`
		Usage                []ProfileUsage   `json:"usage"`
		UsedTrafficBytes     string           `json:"usedTrafficBytes"`
		LifetimeTrafficBytes string           `json:"lifetimeTrafficBytes"`
		PAYGHistory          PAYGNodeHistory  `json:"paygHistory"`
	}{
		userAlias:            userAlias(m.UserMetrics),
		ActiveLeases:         activeLeases,
		Nodes:                nodes,
		Usage:                usage,
		UsedTrafficBytes:     m.UsedTrafficBytes,
		LifetimeTrafficBytes: m.LifetimeTrafficBytes,
		PAYGHistory:          m.PAYGHistory,
	})
}

// UserNodeMetrics never substitutes source-provider data for unavailable agents.
func (m *Master) UserNodeMetrics(ctx context.Context, userID string) ([]UserNodeMetric, error) {
	identity, err := m.service.repo.XNodeIdentityByUser(ctx, userID)
	if errors.Is(err, ErrNotFound) {
		return []UserNodeMetric{}, nil
	}
	if err != nil {
		return nil, err
	}
	scope, _, err := m.service.metricNodeScope(ctx, identity)
	if err != nil {
		return nil, err
	}
	nodes, err := m.service.Nodes(ctx)
	if err != nil {
		return nil, err
	}
	global, err := m.service.Global(ctx)
	if err != nil {
		return nil, err
	}
	principals, err := m.service.MemberPrincipals(ctx, userID, "")
	if err != nil && !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	now := m.service.now()
	result := []UserNodeMetric{}
	ipBudget := maxProfileIPObservations
	type observation struct {
		snapshot liveSnapshot
		peer     *agentPeer
	}
	captured := make(map[string]observation, len(scope))
	m.mu.RLock()
	for id := range scope {
		captured[id] = observation{m.live[id], m.peers[id]}
	}
	m.mu.RUnlock()
	// Report banks and negotiated peer capabilities are immutable after
	// publication. IP selection must not hold the master lock during sorting.
	for _, node := range nodes {
		owned, included := scope[node.ID]
		if !included {
			continue
		}
		live := captured[node.ID]
		snapshot := live.snapshot
		item := UserNodeMetric{NodeID: node.ID, Name: node.Name, CountryCode: node.CountryCode, Connections: "0", UploadBytes: "0", DownloadBytes: "0", WeightedBytes: "0", NativeWeightedBytes: "0", ActiveIPStatus: "unavailable", ActiveIPs: []ProfileIPObservation{}}
		item.Available = owned && node.Enabled && live.peer != nil && activityAvailable(snapshot, now, global.Telemetry.ReportSeconds, global.Telemetry.SampleSeconds)
		profileNodeActivity(&item, snapshot, live.peer, principals, now, ipBudget)
		ipBudget -= len(item.ActiveIPs)
		if item.Available {
			var count big.Int
			for _, principal := range principals {
				id := int(principal)
				count.Add(&count, big.NewInt(int64(snapshot.report.Users.Connections[id])))
				rate := snapshot.report.Users.Rates[id]
				item.UploadBytesPerSecond = addMetricRate(item.UploadBytesPerSecond, rate.UploadBytesPerSecond)
				item.DownloadBytesPerSecond = addMetricRate(item.DownloadBytesPerSecond, rate.DownloadBytesPerSecond)
			}
			item.Connections = count.String()
			item.CurrentUse = count.Sign() > 0 || item.UploadBytesPerSecond > 0 || item.DownloadBytesPerSecond > 0
		}
		result = append(result, item)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result, nil
}

// ProfileMetrics combines live native observations with existing exact accounting.
func (m *Master) ProfileMetrics(ctx context.Context, userID string) (ProfileMetrics, error) {
	live, err := m.UserMetrics(ctx, userID)
	if err != nil {
		return ProfileMetrics{}, err
	}
	nodes, err := m.UserNodeMetrics(ctx, userID)
	if err != nil {
		return ProfileMetrics{}, err
	}
	result := ProfileMetrics{UserMetrics: live, Nodes: nodes, Usage: []ProfileUsage{}}
	result.PAYGHistory, err = m.service.profilePAYGHistory(ctx, userID)
	if err != nil {
		return result, err
	}
	return m.service.profileAccounting(ctx, userID, result)
}
