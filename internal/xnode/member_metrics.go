package xnode

import (
	"context"
	"errors"
	"time"

	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

func (m *Master) UserMetrics(ctx context.Context, userID string) (UserMetrics, error) {
	identity, err := m.service.repo.XNodeIdentityByUser(ctx, userID)
	if err != nil {
		if !errors.Is(err, ErrNotFound) {
			return UserMetrics{}, err
		}
		identity = Identity{UserID: userID}
	}
	nodes, reasons, err := m.service.metricNodeScope(ctx, identity)
	if err != nil {
		if !errors.Is(err, ErrNotFound) {
			return UserMetrics{}, err
		}
		nodes, reasons = map[string]bool{}, nil
	}
	if reasons == nil {
		reasons = []UserLimit{}
	}
	result := UserMetrics{
		ActivityStatus: "unavailable",
		Reasons:        reasons,
		Limited:        len(reasons) > 0,
		FetchedAt:      m.service.now(),
	}
	principals, err := m.service.MemberPrincipals(ctx, userID, "")
	if err != nil {
		if !errors.Is(err, ErrNotFound) {
			return result, err
		}
		principals = nil
	}
	var offlineExpiry, onlineExpiry time.Time
	onlineOpenNodes, onlineLegacyNodes := 0, 0
	maxScore := -1.0
	var maxTier uint8
	maxScoreNodeID := ""
	onlineFreshNodes := 0

	m.mu.RLock()
	defer m.mu.RUnlock()
	for nodeID := range nodes {
		peer := m.peers[nodeID]
		snapshot := m.live[nodeID]
		l1Seconds := wire.DefaultTelemetryL1Seconds
		if peer != nil && peer.telemetryL1Seconds > 0 {
			l1Seconds = peer.telemetryL1Seconds
		}
		if !nodes[nodeID] || peer == nil || !activityAvailable(snapshot, result.FetchedAt, l1Seconds, 1) {
			result.Incomplete = true
			continue
		}
		onlineFreshNodes++
		hasTotals := peer.openConnections
		if hasTotals {
			onlineOpenNodes++
		} else {
			onlineLegacyNodes++
		}
		for _, principal := range principals {
			id := int(principal)
			rate := snapshot.report.Users.Rates[id]
			online := snapshot.report.Users.Connections[id] > 0 || rate.UploadBytesPerSecond > 0 || rate.DownloadBytesPerSecond > 0
			if hasTotals {
				online = snapshot.report.Users.TotalConnections[id] > 0
			}
			expires := activityExpiry(snapshot, l1Seconds, 1)
			if offlineExpiry.IsZero() || expires.Before(offlineExpiry) {
				offlineExpiry = expires
			}
			if online && expires.After(onlineExpiry) {
				onlineExpiry = expires
			}
			result.UploadBytesPerSecond = addMetricRate(result.UploadBytesPerSecond, rate.UploadBytesPerSecond)
			result.DownloadBytesPerSecond = addMetricRate(result.DownloadBytesPerSecond, rate.DownloadBytesPerSecond)
			if abuse, ok := snapshot.report.Users.Abuse[id]; ok {
				score := float64(abuse.ScoreBps) / 10000.0
				if score > maxScore {
					maxScore = score
					maxTier = abuse.Tier
					maxScoreNodeID = nodeID
				}
			}
			status := snapshot.report.Users.Status[id]
			if status.Limited {
				result.Reasons = append(result.Reasons, UserLimit{NodeID: nodeID, Reason: status.Reason, Scope: status.Scope})
				result.Limited = true
			}
		}
	}
	if onlineFreshNodes > 0 && len(principals) > 0 {
		result.AbuseScoreAvailable = true
		if maxScore < 0 {
			zero := 0.0
			result.MaxAbuseScore = &zero
			result.MaxAbuseTier = 0
		} else {
			score := maxScore
			result.MaxAbuseScore = &score
			result.MaxAbuseTier = maxTier
			if maxScoreNodeID != "" {
				if node, nErr := m.service.repo.XNodeNode(ctx, maxScoreNodeID); nErr == nil {
					result.MaxAbuseNodeName = node.Name
				}
			}
		}
	}
	totalsAvailable := onlineOpenNodes > 0 && onlineLegacyNodes == 0
	if !onlineExpiry.IsZero() {
		result.ActivityStatus, result.ActivityExpiresAt = "online", &onlineExpiry
	} else if totalsAvailable && !result.Incomplete && !offlineExpiry.IsZero() {
		result.ActivityStatus, result.ActivityExpiresAt = "offline", &offlineExpiry
	}
	result.ExceededReasons = []string{}
	return result, nil
}
