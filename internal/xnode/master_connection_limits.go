package xnode

import (
	"math/big"
	"net/netip"
	"strings"
	"time"
)

const (
	limitReasonActiveConnections      = "global_connection_limit"
	limitReasonEstablishedConnections = "global_established_connection_limit"
	limitReasonActiveIPs              = "global_active_ip_limit"
)

func hasAnyBlockLimit(global GlobalConfig) bool {
	return global.ConnectionLimit > 0 || global.EstablishedConnectionLimit > 0 || global.ActiveIPLimit > 0
}

func normalizeActiveIP(raw string) (string, bool) {
	addr, err := netip.ParseAddr(strings.TrimSpace(raw))
	if err != nil || !addr.IsValid() {
		return "", false
	}
	return addr.Unmap().String(), true
}

func (m *Master) collectObservedPrincipals(native map[string]bool, now time.Time, global GlobalConfig) []int {
	observed := map[int]bool{}
	m.mu.RLock()
	for id, peer := range m.peers {
		snapshot := m.live[id]
		if !native[id] || !activityAvailable(snapshot, now, global.Telemetry.ReportSeconds, global.Telemetry.SampleSeconds) {
			continue
		}
		if global.ConnectionLimit > 0 {
			for user, count := range snapshot.report.Users.Connections {
				if count > 0 {
					observed[user] = true
				}
			}
		}
		if global.EstablishedConnectionLimit > 0 && peer.openConnections {
			for user, count := range snapshot.report.Users.TotalConnections {
				if count > 0 {
					observed[user] = true
				}
			}
		}
		if global.ActiveIPLimit > 0 {
			for user, ips := range snapshot.report.Users.ActiveIPs {
				if len(ips) > 0 {
					observed[user] = true
				}
			}
		}
	}
	m.mu.RUnlock()
	ids := make([]int, 0, len(observed))
	for id := range observed {
		ids = append(ids, id)
	}
	return ids
}

func addOwnerCounts(totals map[string]int64, counts map[int]int, paid map[int]string) {
	for user, count := range counts {
		if owner := paid[user]; owner != "" && count > 0 {
			totals[owner] = addConnectionCount(totals[owner], int64(count))
		}
	}
}

func (m *Master) evaluateGlobalBlocks(now time.Time, global GlobalConfig, native map[string]bool, paid map[int]string) []*agentPeer {
	m.mu.Lock()
	defer m.mu.Unlock()
	peers := make([]*agentPeer, 0, len(m.peers))
	for _, peer := range m.peers {
		peers = append(peers, peer)
	}
	if !hasAnyBlockLimit(global) {
		m.globalBlocks = map[int]bool{}
		m.ownerBlocks = map[string]bool{}
		m.ownerBlockReasons = map[string][]string{}
		m.exceededSince = map[string]time.Time{}
		m.blockReleaseAt = map[string]time.Time{}
		return peers
	}
	activeTotals, establishedTotals := map[string]int64{}, map[string]int64{}
	ipSets := map[string]map[string]struct{}{}
	for id, peer := range m.peers {
		snapshot := m.live[id]
		if !native[id] || !activityAvailable(snapshot, now, global.Telemetry.ReportSeconds, global.Telemetry.SampleSeconds) {
			continue
		}
		if global.ConnectionLimit > 0 {
			addOwnerCounts(activeTotals, snapshot.report.Users.Connections, paid)
		}
		if global.EstablishedConnectionLimit > 0 && peer.openConnections {
			addOwnerCounts(establishedTotals, snapshot.report.Users.TotalConnections, paid)
		}
		if global.ActiveIPLimit > 0 {
			addOwnerIPs(ipSets, snapshot.report.Users.ActiveIPs, paid)
		}
	}
	return m.commitOwnerBlockState(now, global, paid, activeTotals, establishedTotals, ipSets, peers)
}

func addOwnerIPs(ipSets map[string]map[string]struct{}, activeIPs map[int][]string, paid map[int]string) {
	for user, ips := range activeIPs {
		owner := paid[user]
		if owner == "" || len(ips) == 0 {
			continue
		}
		set := ipSets[owner]
		if set == nil {
			set = map[string]struct{}{}
			ipSets[owner] = set
		}
		for _, rawIP := range ips {
			if canonical, ok := normalizeActiveIP(rawIP); ok {
				set[canonical] = struct{}{}
			}
		}
	}
}

func (m *Master) commitOwnerBlockState(now time.Time, global GlobalConfig, paid map[int]string, activeTotals, establishedTotals map[string]int64, ipSets map[string]map[string]struct{}, peers []*agentPeer) []*agentPeer {
	owners := map[string]struct{}{}
	for _, owner := range paid {
		if owner != "" {
			owners[owner] = struct{}{}
		}
	}
	for owner := range m.exceededSince {
		owners[owner] = struct{}{}
	}
	for owner := range m.ownerBlocks {
		owners[owner] = struct{}{}
	}
	for owner := range m.blockReleaseAt {
		owners[owner] = struct{}{}
	}
	principalsByOwner := map[string][]int64{}
	for principal, owner := range paid {
		if owner != "" {
			principalsByOwner[owner] = append(principalsByOwner[owner], int64(principal))
		}
	}
	nextExceededSince := map[string]time.Time{}
	nextOwnerBlocks := map[string]bool{}
	nextOwnerReasons := map[string][]string{}
	nextReleaseAt := map[string]time.Time{}
	delay := time.Duration(global.BlockNewAfterSeconds) * time.Second
	staleAfter := time.Duration(max(30, global.Telemetry.ReportSeconds*5)) * time.Second
	for owner := range owners {
		if global.ActiveIPLimit > 0 && len(ipSets[owner]) > global.ActiveIPLimit {
			// Drop lease records whose address no longer appears in a fresh
			// report. The reported count still decides whether the block holds.
			m.automaticLeases.pruneStaleOwnerLeases(principalsByOwner[owner], ipSets[owner], now, staleAfter)
		}
		reasons := evaluateOwnerLimitReasons(global, activeTotals[owner], establishedTotals[owner], len(ipSets[owner]))
		if len(reasons) > 0 {
			if m.ownerBlocks[owner] {
				nextOwnerBlocks[owner] = true
				nextOwnerReasons[owner] = reasons
				continue
			}
			since, ok := m.exceededSince[owner]
			if !ok || now.Before(since) {
				since = now
			}
			nextExceededSince[owner] = since
			if delay <= 0 || now.Sub(since) >= delay {
				nextOwnerBlocks[owner] = true
				nextOwnerReasons[owner] = reasons
			}
			continue
		}
		// Every parameter is within its limit. A previously blocked owner
		// keeps the temporary block for one configured interval, then releases.
		if !m.ownerBlocks[owner] {
			continue
		}
		if delay <= 0 {
			continue
		}
		releaseAt, ok := m.blockReleaseAt[owner]
		if !ok {
			releaseAt = now.Add(delay)
		}
		if now.Before(releaseAt) {
			nextOwnerBlocks[owner] = true
			nextReleaseAt[owner] = releaseAt
			nextOwnerReasons[owner] = append([]string(nil), m.ownerBlockReasons[owner]...)
		}
	}
	blocks := map[int]bool{}
	for id, owner := range paid {
		if nextOwnerBlocks[owner] {
			blocks[id] = true
		}
	}
	m.exceededSince = nextExceededSince
	m.ownerBlocks = nextOwnerBlocks
	m.ownerBlockReasons = nextOwnerReasons
	m.blockReleaseAt = nextReleaseAt
	m.globalBlocks = blocks
	return peers
}

func evaluateOwnerLimitReasons(global GlobalConfig, active, established int64, activeIPs int) []string {
	reasons := make([]string, 0, 3)
	if global.ConnectionLimit > 0 && active > int64(global.ConnectionLimit) {
		reasons = append(reasons, limitReasonActiveConnections)
	}
	if global.EstablishedConnectionLimit > 0 && established > int64(global.EstablishedConnectionLimit) {
		reasons = append(reasons, limitReasonEstablishedConnections)
	}
	if global.ActiveIPLimit > 0 && activeIPs > global.ActiveIPLimit {
		reasons = append(reasons, limitReasonActiveIPs)
	}
	return reasons
}

func exceededMemberLimitReasons(global GlobalConfig, active int64, total *big.Int, totalsAvailable bool, activeIPs int) []string {
	var established int64
	if totalsAvailable && total != nil && global.EstablishedConnectionLimit > 0 {
		if total.IsInt64() {
			established = total.Int64()
		} else {
			established = int64(global.EstablishedConnectionLimit) + 1
		}
	}
	return evaluateOwnerLimitReasons(global, active, established, activeIPs)
}

func (m *Master) isMemberBlockedLocked(userID string, principals []int64) bool {
	if m.ownerBlocks[userID] {
		return true
	}
	for _, principal := range principals {
		if m.globalBlocks[int(principal)] {
			return true
		}
	}
	return false
}

func (m *Master) memberBlockReasonsLocked(userID string) []string {
	if reasons := m.ownerBlockReasons[userID]; len(reasons) > 0 {
		out := make([]string, len(reasons))
		copy(out, reasons)
		return out
	}
	return []string{limitReasonActiveConnections}
}
