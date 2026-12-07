package xnode

import (
	"context"
	"errors"
	"math/big"
	"time"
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
		// An account without an X-Node identity has no node scope or limits yet.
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
		ActivityStatus:             "unavailable",
		Reasons:                    reasons,
		Limited:                    len(reasons) > 0,
		ConnectionLimit:            global.ConnectionLimit,
		EstablishedConnectionLimit: global.EstablishedConnectionLimit,
		ActiveIPLimit:              global.ActiveIPLimit,
		FetchedAt:                  m.service.now(),
	}
	var offlineExpiry, onlineExpiry time.Time
	var totalConnections big.Int
	onlineOpenNodes, onlineLegacyNodes := 0, 0
	activeIPs := map[string]struct{}{}
	principals, err := m.service.MemberPrincipals(ctx, userID, "")
	if err != nil {
		// An unprovisioned member simply has no principals to report.
		if !errors.Is(err, ErrNotFound) {
			return result, err
		}
		principals = nil
	}
	if m.automaticLeases != nil && global.AutomaticWhitelist != nil && global.AutomaticWhitelist.Enabled {
		result.includeActiveLeases = true
		result.ActiveLeases = m.automaticLeases.memberLeaseCount(principals, result.FetchedAt)
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	for nodeID := range nodes {
		snapshot := m.live[nodeID]
		if !nodes[nodeID] || m.peers[nodeID] == nil || !activityAvailable(snapshot, result.FetchedAt, global.Telemetry.ReportSeconds, global.Telemetry.SampleSeconds) {
			result.Incomplete = true
			continue
		}
		hasTotals := m.peers[nodeID].openConnections
		if hasTotals {
			onlineOpenNodes++
		} else {
			onlineLegacyNodes++
		}
		for _, principal := range principals {
			id := int(principal)
			result.Connections = addConnectionCount(result.Connections, int64(snapshot.report.Users.Connections[id]))
			for _, rawIP := range snapshot.report.Users.ActiveIPs[id] {
				if canonical, ok := normalizeActiveIP(rawIP); ok {
					activeIPs[canonical] = struct{}{}
				}
			}
			rate := snapshot.report.Users.Rates[id]
			online := snapshot.report.Users.Connections[id] > 0 || rate.UploadBytesPerSecond > 0 || rate.DownloadBytesPerSecond > 0
			if hasTotals {
				count := snapshot.report.Users.TotalConnections[id]
				totalConnections.Add(&totalConnections, big.NewInt(int64(count)))
				online = count > 0
			}
			expires := activityExpiry(snapshot, global.Telemetry.ReportSeconds, global.Telemetry.SampleSeconds)
			if offlineExpiry.IsZero() || expires.Before(offlineExpiry) {
				offlineExpiry = expires
			}
			if online {
				if expires.After(onlineExpiry) {
					onlineExpiry = expires
				}
			}
			result.UploadBytesPerSecond = addMetricRate(result.UploadBytesPerSecond, rate.UploadBytesPerSecond)
			result.DownloadBytesPerSecond = addMetricRate(result.DownloadBytesPerSecond, rate.DownloadBytesPerSecond)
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
	totalsAvailable := onlineOpenNodes > 0 && onlineLegacyNodes == 0
	result.ActiveIPs = len(activeIPs)
	if !onlineExpiry.IsZero() {
		result.ActivityStatus, result.ActivityExpiresAt = "online", &onlineExpiry
	} else if totalsAvailable && !result.Incomplete && !offlineExpiry.IsZero() {
		result.ActivityStatus, result.ActivityExpiresAt = "offline", &offlineExpiry
	}
	if totalsAvailable {
		count := totalConnections.String()
		result.TotalConnections = &count
	}
	userBlocked := m.isMemberBlockedLocked(userID, principals)
	exceeded := exceededMemberLimitReasons(global, result.Connections, &totalConnections, totalsAvailable, result.ActiveIPs)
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
			sec := int((remaining + time.Second - 1) / time.Second)
			if sec > global.BlockNewAfterSeconds {
				sec = global.BlockNewAfterSeconds
			}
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
