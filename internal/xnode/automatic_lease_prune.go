package xnode

import (
	"container/heap"
	"time"
)

// pruneStaleOwnerLeases removes this owner's associations for leases whose
// address has stopped appearing in fresh active-IP reports. The master cannot
// revoke an agent grant early, but dropping the stale association keeps its
// member lease list and future accounting from retaining an IP that no longer
// reports. Leases with other owners keep their grant until the normal deadline.
func (m *automaticLeaseManager) pruneStaleOwnerLeases(principals []int64, observed map[string]struct{}, now time.Time, staleAfter time.Duration) (removed int) {
	if len(principals) == 0 {
		return 0
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.expireLocked(now)
	owned := make(map[int64]struct{}, len(principals))
	for _, principal := range principals {
		owned[principal] = struct{}{}
	}
	for ip, item := range m.leases {
		if _, reported := observed[ip.String()]; reported {
			continue
		}
		// A short grace keeps an offline node or a missed report from deleting
		// a lease whose owner is still active on another node.
		if now.Sub(item.last) < staleAfter {
			continue
		}
		found := false
		for principal := range owned {
			if _, ok := item.owners[principal]; ok {
				delete(item.owners, principal)
				m.ownerAssociations--
				removed++
				found = true
			}
		}
		if !found || len(item.owners) > 0 {
			continue
		}
		if item.index >= 0 && item.index < len(m.expiry) && m.expiry[item.index] == item {
			heap.Remove(&m.expiry, item.index)
		}
		delete(m.leases, ip)
		delete(m.pendingBans, ip)
		m.revision++
		m.snapshot, m.snapshotAt = nil, 0
	}
	return removed
}
