package xnode

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/platform/upstreamqueue"
	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

type terminalRouteCache struct {
	mu        sync.Mutex
	updatedAt time.Time
	byEntry   map[string][]string
}

var reverseTerminalCache terminalRouteCache

func (m *Master) activeTerminalsForEntry(ctx context.Context, entryNodeID string) []string {
	now := m.service.now()
	reverseTerminalCache.mu.Lock()
	if !reverseTerminalCache.updatedAt.IsZero() && now.Sub(reverseTerminalCache.updatedAt) < 5*time.Second {
		ids := append([]string(nil), reverseTerminalCache.byEntry[entryNodeID]...)
		reverseTerminalCache.mu.Unlock()
		return ids
	}
	reverseTerminalCache.mu.Unlock()

	nodes, err := m.service.repo.XNodeNodes(ctx)
	if err != nil {
		return nil
	}
	byEntry := make(map[string][]string)
	for _, n := range nodes {
		if n.Mode == NodeModeReverseProxy && n.EntryNodeID != "" && n.Enabled && n.RetiredAt == nil && n.RemovingAt == nil {
			byEntry[n.EntryNodeID] = append(byEntry[n.EntryNodeID], n.ID)
		}
	}
	reverseTerminalCache.mu.Lock()
	reverseTerminalCache.updatedAt = now
	reverseTerminalCache.byEntry = byEntry
	ids := append([]string(nil), byEntry[entryNodeID]...)
	reverseTerminalCache.mu.Unlock()
	return ids
}

// receiveAdaptiveFingerprint relays a transient 64B client SYN fingerprint from
// an entry node to its bound reverse-proxy terminal(s) purely in memory.
func (m *Master) receiveAdaptiveFingerprint(ctx context.Context, peer *agentPeer, message wire.Message) error {
	var report wire.AdaptiveFingerprintReport
	if err := wire.Decode(message.Data, &report); err != nil {
		return ErrInvalid
	}
	if err := report.Validate(); err != nil {
		return ErrInvalid
	}
	terminalIDs := m.activeTerminalsForEntry(ctx, peer.nodeID)
	if len(terminalIDs) == 0 {
		return nil
	}
	msg := wire.New(wire.AdaptiveFingerprintSyncType, "", 0, report)
	for _, tid := range terminalIDs {
		m.mu.RLock()
		target := m.peers[tid]
		caps := m.live[tid].hello.Capabilities
		m.mu.RUnlock()
		if target == nil || !slices.Contains(caps, wire.AdaptiveFingerprintCapability) {
			continue
		}
		_ = upstreamqueue.Execute(target.ctx, target.queue, func(context.Context) error {
			return target.socket.WriteJSON(msg)
		})
	}
	return nil
}

// downgradeUnsupportedFingerprintFields protects older agents during rolling
// upgrades from rejecting state.sync on newly introduced fields or profiles.
func downgradeUnsupportedFingerprintFields(config wire.Config, caps []string) wire.Config {
	if len(config.ReverseBridgePolicies) > 0 && !slices.Contains(caps, wire.ReverseBridgePolicyCapability) {
		config.ReverseBridgePolicies = nil
	}
	hasAdaptive := slices.Contains(caps, wire.AdaptiveFingerprintCapability)
	if !hasAdaptive {
		var users []wire.User
		for i, u := range config.Users {
			norm := wire.NormalizeFingerprintProfile(u.FingerprintProfile)
			if wire.IsAdaptiveFingerprintProfile(norm) {
				if users == nil {
					users = slices.Clone(config.Users)
				}
				users[i].FingerprintProfile = wire.FingerprintOff
			} else if norm != u.FingerprintProfile {
				if users == nil {
					users = slices.Clone(config.Users)
				}
				users[i].FingerprintProfile = norm
			}
		}
		if users != nil {
			config.Users = users
		}
	}
	return config
}

func (m *Master) nodeAdvancedCounts() (total, fpCapable, eimCapable int) {
	modes := map[string]string{}
	if m.service != nil && m.service.repo != nil {
		if nodes, err := m.service.repo.XNodeNodes(context.Background()); err == nil {
			for _, n := range nodes {
				modes[n.ID] = n.Mode
			}
		}
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	for nodeID, snap := range m.live {
		total++
		isReverse := modes[nodeID] == NodeModeReverseProxy
		hasReversePolicy := !isReverse || slices.Contains(snap.hello.Capabilities, wire.ReverseBridgePolicyCapability)
		if hasReversePolicy && slices.Contains(snap.hello.Capabilities, wire.FingerprintCapability) {
			fpCapable++
		}
		if hasReversePolicy && slices.Contains(snap.hello.Capabilities, wire.PerUserEIMNATCapability) {
			eimCapable++
		}
	}
	return total, fpCapable, eimCapable
}
