package xnode

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"time"

	"slices"
	"strings"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

const maxPAYGAgentClockOffset = 2 * time.Minute
const paygRenewalInterval = 20 * time.Second
const paygLeaseLifetime = time.Minute

// A node keeps its renewal slot across reconnects and master restarts. Only
// the slot moves: a freshly funded lease has the same 40–60s agent-time horizon.
func paygLeaseUntil(nodeID string, now time.Time, live liveSnapshot) time.Time {
	digest := sha256.Sum256([]byte(nodeID))
	slot := binary.BigEndian.Uint32(digest[:4]) % uint32(paygRenewalInterval/time.Second)
	phase := time.Duration(slot) * time.Second
	base := paygAgentTime(now, live)
	return base.Add(-phase).Truncate(paygRenewalInterval).Add(phase + paygLeaseLifetime).UTC()
}

func paygAgentTime(at time.Time, live liveSnapshot) time.Time {
	offset := live.report.Time.Sub(live.receivedAt)
	if offset > 0 && offset <= maxPAYGAgentClockOffset {
		return at.Add(offset)
	}
	return at
}

func paygCapabilities(caps []string) bool {
	for _, capability := range []string{"traffic_periods_v1", "traffic_period_barriers_v1", "volatile_connection_controls_v1", "measured_user_rates", "authorization_expiry", "member_outbound_guards"} {
		if !slices.Contains(caps, capability) {
			return false
		}
	}
	return true
}

// Called under peer.syncMu. Only authorization is copied; the validated native
// document and its cached parser proof remain unchanged across lease renewals.
func (m *Master) overlayPAYG(ctx context.Context, peer *agentPeer, config wire.Config, caps []string) (wire.Config, error) {
	peer.paygHeld = false
	r, ok := m.service.paygRepository()
	if !ok {
		return config, nil
	}
	accounts, err := fundedPAYGAccounts(ctx, r, peer.nodeID)
	if err != nil {
		return config, err
	}
	if len(accounts) == 0 && !slices.ContainsFunc(config.Users, func(user wire.User) bool { return isPAYGPeriod(user.AccountingPeriod) }) {
		return config, nil
	}
	now := m.service.now()
	m.mu.RLock()
	live := m.live[peer.nodeID]
	current := m.peers[peer.nodeID] == peer
	m.mu.RUnlock()
	peer.mu.Lock()
	ready := peer.paygReady
	queued := peer.paygRecoveryQueued && now.Sub(peer.paygRecoveryAt) < 30*time.Second
	peer.mu.Unlock()
	usable := current && paygCapabilities(caps) && live.report.Ready && live.report.Synchronized && live.firewallPending == ""
	healthy := usable && freshSnapshot(live, now, config.Telemetry.ReportSeconds)
	hold := usable && !healthy && !live.receivedAt.IsZero()
	byID := make(map[int]*PAYGFunding, len(accounts))
	for i := range accounts {
		byID[int(accounts[i].ProxyUserID)] = &accounts[i]
	}
	admissions := map[string]bool{}
	if healthy && !ready && !queued {
		raw, _ := json.Marshal(map[string]string{"nodeId": peer.nodeID, "bootId": peer.bootID})
		if err = r.EnqueueOutbox(ctx, PAYGRecoveryJob, string(raw), now); err != nil {
			return config, err
		}
		peer.mu.Lock()
		peer.paygRecoveryQueued = true
		peer.paygRecoveryAt = now
		peer.mu.Unlock()
	}
	agentNow := paygAgentTime(now, live)
	until := paygLeaseUntil(peer.nodeID, now, live)
	users := make([]wire.User, 0, len(config.Users))
	hash := sha256.New()
	var keyMaterial [20]byte
	for _, u := range config.Users {
		a, payg := byID[u.ID]
		if !payg && !isPAYGPeriod(u.AccountingPeriod) {
			users = append(users, u)
			continue
		}
		if !payg || !ready || a.Disabled || !a.Funded(now) {
			continue
		}
		if healthy && !a.HasCredit(now) {
			if admission, ok := r.(interface {
				PricingPAYGAdmission(context.Context, string, string, time.Time) (bool, error)
			}); ok {
				safe, seen := admissions[a.GroupID]
				if !seen {
					safe, err = admission.PricingPAYGAdmission(ctx, a.GroupID, a.NodeID, now)
					if err != nil {
						return config, err
					}
					admissions[a.GroupID] = safe
				}
				if !safe {
					continue
				}
			}
		}
		validUntil := &until
		if !healthy {
			lease, exists := peer.paygPublished[u.ID]
			if !hold || !exists || lease.period != u.AccountingPeriod || !lease.until.After(agentNow) {
				continue
			}
			validUntil = &lease.until
		}
		if a.BalanceMinor < a.UnitPriceMinor && a.HasCredit(now) {
			creditUntil := paygAgentTime(a.CreditStartedAt.Add(PAYGWindow), live)
			if creditUntil.Before(*validUntil) {
				validUntil = &creditUntil
			}
		}
		peer.paygHeld = peer.paygHeld || !healthy
		u.ValidUntil = validUntil
		// This fingerprint is local to the prepared wire cache. Fixed-width
		// encoding retains exact expiry without formatting it for every user.
		binary.LittleEndian.PutUint64(keyMaterial[:8], uint64(u.ID))
		binary.LittleEndian.PutUint64(keyMaterial[8:16], uint64(validUntil.Unix()))
		binary.LittleEndian.PutUint32(keyMaterial[16:], uint32(validUntil.Nanosecond()))
		_, _ = hash.Write(keyMaterial[:])
		users = append(users, u)
	}
	config.Users = users
	var key [sha256.Size]byte
	hash.Sum(key[:0])
	if key != peer.paygOverlayKey {
		peer.wireState = nil
		peer.paygOverlayKey = key
	}
	return config, nil
}

func (m *Master) recoverPAYG(ctx context.Context, job model.OutboxJob) error {
	var input struct {
		NodeID string `json:"nodeId"`
		BootID string `json:"bootId"`
	}
	if json.Unmarshal([]byte(job.Payload), &input) != nil || input.NodeID == "" || input.BootID == "" {
		return ErrInvalid
	}
	m.mu.RLock()
	peer := m.peers[input.NodeID]
	m.mu.RUnlock()
	if peer == nil || peer.bootID != input.BootID {
		return nil
	}
	if err := m.Sync(ctx, input.NodeID); err != nil {
		return err
	}
	if err := m.WaitApplied(ctx, input.NodeID); err != nil {
		return err
	}
	peer.mu.Lock()
	failureVersion := peer.paygFailureVersion
	peer.mu.Unlock()
	if _, err := m.Flush(ctx, input.NodeID, 0, false); err != nil {
		return err
	}
	return m.completePAYGRecovery(peer, failureVersion)
}

func (m *Master) completePAYGRecovery(peer *agentPeer, failureVersion uint64) error {
	m.mu.RLock()
	same := m.peers[peer.nodeID] == peer
	m.mu.RUnlock()
	if !same {
		return nil
	}
	peer.mu.Lock()
	if peer.paygFailureVersion != failureVersion {
		peer.mu.Unlock()
		return ErrUnavailable
	}
	peer.paygReady = true
	peer.paygRecoveryQueued = false
	peer.mu.Unlock()
	m.requestSync(peer)
	return nil
}

func isPAYGPeriod(id string) bool { return strings.HasPrefix(id, "payg-") }
