package xnode

import (
	"context"
	"errors"
	"math/big"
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
	global, err := m.service.Global(ctx)
	if err != nil {
		return UserMetrics{}, err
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
	allNodes, _ := m.service.repo.XNodeNodes(ctx)
	nodeNames := map[string]string{}
	for _, n := range allNodes {
		nodeNames[n.ID] = n.Name
	}
	principals, err := m.service.MemberPrincipals(ctx, userID, "")
	if err != nil {
		if !errors.Is(err, ErrNotFound) {
			return result, err
		}
		principals = nil
	}
	var offlineExpiry, onlineExpiry time.Time
	var totalConnections big.Int
	var activeConnections int64
	onlineOpenNodes, onlineLegacyNodes := 0, 0
	maxScore := -1.0
	var maxTier uint8
	maxScoreNodeName := ""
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
			activeConnections = addConnectionCount(activeConnections, int64(snapshot.report.Users.Connections[id]))
			rate := snapshot.report.Users.Rates[id]
			online := snapshot.report.Users.Connections[id] > 0 || rate.UploadBytesPerSecond > 0 || rate.DownloadBytesPerSecond > 0
			if hasTotals {
				count := snapshot.report.Users.TotalConnections[id]
				totalConnections.Add(&totalConnections, big.NewInt(int64(count)))
				online = count > 0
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
					maxScoreNodeName = nodeNames[nodeID]
				}
			}
			status := snapshot.report.Users.Status[id]
			if status.Limited {
				if status.Reason == "block_new" && m.isMemberBlockedLocked(userID, principals) {
					for _, reason := range m.memberBlockReasonsLocked(userID) {
						result.Reasons = append(result.Reasons, UserLimit{NodeID: nodeID, Reason: reason, Scope: status.Scope})
					}
				} else {
					result.Reasons = append(result.Reasons, UserLimit{NodeID: nodeID, Reason: status.Reason, Scope: status.Scope})
				}
				result.Limited = true
			}
		}
	}
	if onlineFreshNodes > 0 {
		result.AbuseScoreAvailable = true
		if maxScore < 0 {
			zero := 0.0
			result.MaxAbuseScore = &zero
			result.MaxAbuseTier = 0
		} else {
			score := maxScore
			result.MaxAbuseScore = &score
			result.MaxAbuseTier = maxTier
			result.MaxAbuseNodeName = maxScoreNodeName
		}
	}
	totalsAvailable := onlineOpenNodes > 0 && onlineLegacyNodes == 0
	if !onlineExpiry.IsZero() {
		result.ActivityStatus, result.ActivityExpiresAt = "online", &onlineExpiry
	} else if totalsAvailable && !result.Incomplete && !offlineExpiry.IsZero() {
		result.ActivityStatus, result.ActivityExpiresAt = "offline", &offlineExpiry
	}
	userBlocked := m.isMemberBlockedLocked(userID, principals)
	exceeded := exceededMemberLimitReasons(global, activeConnections, &totalConnections, totalsAvailable)
	var blockPending *int
	if userBlocked {
		result.Limited = true
		if len(result.Reasons) == 0 {
			for _, reason := range m.memberBlockReasonsLocked(userID) {
				result.Reasons = append(result.Reasons, UserLimit{Reason: reason, Scope: "new_connection"})
			}
		}
		if releaseAt, ok := m.blockReleaseAt[userID]; ok && global.BlockNewAfterSeconds > 0 && releaseAt.After(result.FetchedAt) {
			remaining := releaseAt.Sub(result.FetchedAt)
			sec := min(global.BlockNewAfterSeconds, int((remaining+time.Second-1)/time.Second))
			if sec > 0 {
				result.LimitCountdown = &LimitCountdown{Kind: "release", RemainingSeconds: sec, TotalSeconds: global.BlockNewAfterSeconds}
			}
		}
	} else if len(exceeded) > 0 && global.BlockNewAfterSeconds > 0 {
		delay := time.Duration(global.BlockNewAfterSeconds) * time.Second
		remaining := delay
		if since, ok := m.exceededSince[userID]; ok && !result.FetchedAt.Before(since) {
			remaining = delay - result.FetchedAt.Sub(since)
		}
		if remaining > 0 {
			sec := min(global.BlockNewAfterSeconds, int((remaining+time.Second-1)/time.Second))
			if sec > 0 {
				blockPending = &sec
				result.LimitCountdown = &LimitCountdown{Kind: "block_pending", RemainingSeconds: sec, TotalSeconds: global.BlockNewAfterSeconds}
			}
		}
	}
	result.ExceededReasons = exceeded
	result.BlockPendingSeconds = blockPending
	return result, nil
}
