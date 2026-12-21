package xnode

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/aiassisted"
)

const (
	warningTokenTTL       = 10 * time.Minute
	warningMinReadSeconds = 5 * time.Second
)

type AdvancedAccountTooNewError struct {
	EligibleAt time.Time
}

func (e *AdvancedAccountTooNewError) Error() string { return "ADVANCED_ACCOUNT_TOO_NEW" }

type AdvancedCooldownError struct {
	Until time.Time
}

func (e *AdvancedCooldownError) Error() string { return "ADVANCED_COOLDOWN_ACTIVE" }

// requireHumanMember enforces that AI-assisted delegated sessions can never read
// or mutate Advanced Features, DIY Center, or custom routing templates.
func requireHumanMember(ctx context.Context) error {
	if _, isAI := aiassisted.RequestDigest(ctx); isAI {
		return ErrAIAssistedForbidden
	}
	return nil
}

type warningTokenPayload struct {
	UserID   string `json:"u"`
	Nonce    string `json:"n"`
	IssuedAt int64  `json:"i"`
}

type warningTokenManager struct {
	mu       sync.Mutex
	secret   []byte
	consumed map[string]time.Time
}

func newWarningTokenManager() *warningTokenManager {
	secret := make([]byte, 32)
	_, _ = rand.Read(secret)
	return &warningTokenManager{
		secret:   secret,
		consumed: map[string]time.Time{},
	}
}

func (m *warningTokenManager) Issue(userID string, now time.Time) (string, time.Time) {
	var nonceRaw [16]byte
	_, _ = rand.Read(nonceRaw[:])
	payload := warningTokenPayload{
		UserID:   userID,
		Nonce:    hex.EncodeToString(nonceRaw[:]),
		IssuedAt: now.UTC().Unix(),
	}
	raw, _ := json.Marshal(payload)
	encoded := base64.RawURLEncoding.EncodeToString(raw)
	mac := hmac.New(sha256.New, m.secret)
	_, _ = mac.Write([]byte(encoded))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return encoded + "." + sig, now.UTC().Add(warningTokenTTL)
}

func (m *warningTokenManager) Consume(userID, token string, now time.Time) error {
	encoded, sig, ok := strings.Cut(token, ".")
	if !ok || encoded == "" || sig == "" {
		return ErrWarningTokenInvalid
	}
	mac := hmac.New(sha256.New, m.secret)
	_, _ = mac.Write([]byte(encoded))
	expected := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(sig), []byte(expected)) {
		return ErrWarningTokenInvalid
	}
	raw, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return ErrWarningTokenInvalid
	}
	var payload warningTokenPayload
	if json.Unmarshal(raw, &payload) != nil || payload.UserID != userID || payload.Nonce == "" {
		return ErrWarningTokenInvalid
	}
	issuedAt := time.Unix(payload.IssuedAt, 0).UTC()
	if now.UTC().After(issuedAt.Add(warningTokenTTL)) {
		return ErrWarningTokenInvalid
	}
	if now.UTC().Sub(issuedAt) < warningMinReadSeconds {
		return ErrWarningTooFast
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, exp := range m.consumed {
		if now.After(exp) {
			delete(m.consumed, k)
		}
	}
	if _, used := m.consumed[payload.Nonce]; used {
		return ErrWarningTokenInvalid
	}
	m.consumed[payload.Nonce] = issuedAt.Add(warningTokenTTL)
	return nil
}

func (s *Service) MemberAbuseLogs(ctx context.Context, userID string) (MemberAbuseLogsView, error) {
	repo, ok := s.advancedRepo()
	if !ok {
		return MemberAbuseLogsView{Logs: []AbuseTierLogEntry{}, FetchedAt: s.now()}, ErrUnavailable
	}
	logs, err := repo.UserAbuseTierLogs(ctx, userID)
	if err != nil {
		return MemberAbuseLogsView{}, err
	}
	view := MemberAbuseLogsView{Logs: logs, FetchedAt: s.now()}
	if s.master != nil {
		if m, err := s.master.UserMetrics(ctx, userID); err == nil {
			view.MaxScore = m.MaxAbuseScore
			view.MaxTier = m.MaxAbuseTier
			view.NodeName = m.MaxAbuseNodeName
			view.Available = m.AbuseScoreAvailable
		}
	}
	return view, nil
}
