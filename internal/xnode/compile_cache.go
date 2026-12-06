package xnode

import (
	"context"
	"time"

	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

type compileVersionRepository interface {
	XNodeCompileVersion(context.Context, time.Time) (int64, time.Time, error)
}

type compiledState struct {
	version        int64
	localVersion   int64
	until          time.Time
	config         wire.Config
	fingerprint    [32]byte
	firstSync      map[int64]FirstSyncSubject
	routeAddresses map[string]bool // Read-only native address references, guarded by syncMu.
}

type compileFailure struct {
	version, local int64
	at, boundary   time.Time
	delay          time.Duration
	err            error
}

// cachedConfiguration never persists telemetry or admission decisions. The
// repository epoch changes in the same transaction as authoritative inputs.
func (m *Master) cachedConfiguration(ctx context.Context, peer *agentPeer, _ bool) (wire.Config, error) {
	repo, supported := m.service.repo.(compileVersionRepository)
	if !supported {
		config, subjects, diagnostic, err := m.service.compileWithFirstSync(ctx, peer.nodeID)
		if err == nil {
			peer.compiled = &compiledState{config: config, firstSync: subjects}
			m.publishDDNSDiagnostic(peer, diagnostic)
		}
		return config, err
	}
	now := m.service.now()
	localVersion := m.service.localCompileRevision.Load()
	version, next, err := repo.XNodeCompileVersion(ctx, now)
	if err != nil {
		return wire.Config{}, err
	}
	// The epoch lookup itself may wait on storage across an access boundary.
	// Neither a cached candidate nor a fresh compile may reuse that old window.
	now = m.service.now()
	if !next.IsZero() && !now.Before(next) {
		return wire.Config{}, ErrConflict
	}
	// A full-state resend does not change the authoritative inputs. Reuse the
	// candidate even when the agent requests a baseline after a reconnect gap.
	if saved := peer.compiled; saved != nil && saved.version == version && saved.localVersion == localVersion && (saved.until.IsZero() || now.Before(saved.until)) {
		return saved.config, nil
	}
	failed := peer.compileFailure
	sameFailure := failed != nil && failed.version == version && failed.local == localVersion && (failed.boundary.IsZero() || now.Before(failed.boundary))
	if sameFailure && now.Before(failed.at) {
		return wire.Config{}, failed.err
	}
	config, subjects, diagnostic, err := m.service.compileWithFirstSync(ctx, peer.nodeID)
	if err != nil {
		if m.compileMayBackoff() {
			delay := time.Second
			if sameFailure {
				delay = min(time.Minute, failed.delay*2)
			}
			peer.compileFailure = &compileFailure{version: version, local: localVersion, at: m.service.now().Add(delay), boundary: next, delay: delay, err: err}
		}
		return config, err
	}
	for _, user := range config.Users {
		if user.ValidUntil != nil && user.ValidUntil.After(now) && (next.IsZero() || user.ValidUntil.Before(next)) {
			next = *user.ValidUntil
		}
	}
	if config.Firewall.SourceGeoIP != nil {
		if refresh := m.service.policyRefreshAt(); !refresh.IsZero() && (next.IsZero() || refresh.Before(next)) {
			next = refresh
		}
	}
	if refresh := m.service.routingRefreshAt(); !refresh.IsZero() && (next.IsZero() || refresh.Before(next)) {
		next = refresh
	}
	if refresh := m.service.routingPeerRefreshAt(); !refresh.IsZero() && (next.IsZero() || refresh.Before(next)) {
		next = refresh
	}
	// Never publish a candidate compiled across a concurrently committed change.
	after, _, err := repo.XNodeCompileVersion(ctx, m.service.now())
	if err != nil {
		return wire.Config{}, err
	}
	if after != version || m.service.localCompileRevision.Load() != localVersion || !next.IsZero() && !m.service.now().Before(next) {
		return wire.Config{}, ErrConflict
	}
	m.publishDDNSDiagnostic(peer, diagnostic)
	fingerprint := compiledFingerprint(config)
	if saved := peer.compiled; saved != nil && saved.fingerprint == fingerprint {
		// A coarse database epoch changed, but this node's effective dependencies
		// did not. Preserve the prepared wire candidate and native proof.
		saved.version, saved.localVersion, saved.until = version, localVersion, next
		saved.firstSync = subjects
		peer.compileFailure = nil
		return saved.config, nil
	}
	peer.compiled = &compiledState{version: version, localVersion: localVersion, until: next, config: config, fingerprint: fingerprint, firstSync: subjects}
	peer.compileFailure = nil
	return config, nil
}

func (m *Master) compileMayBackoff() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.ctx == nil || m.ctx.Err() == nil
}

func (m *Master) connectionControls(config wire.Config) map[int]bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if len(m.globalBlocks) == 0 {
		return nil
	}
	var controls map[int]bool
	for _, user := range config.Users {
		if m.globalBlocks[user.ID] {
			if controls == nil {
				controls = make(map[int]bool)
			}
			controls[user.ID] = true
		}
	}
	return controls
}
