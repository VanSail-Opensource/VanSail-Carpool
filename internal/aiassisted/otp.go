package aiassisted

import (
	"crypto/sha256"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/platform/ids"
)

const otpLifetime = 5 * time.Minute

type OTP struct {
	Code      string    `json:"otp"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type challenge struct {
	owner, name string
	generation  int64
	until       time.Time
	timer       *time.Timer
}

// IssueOTP replaces the owner's previous code. Only a digest and the delegation binding live in memory.
func (s *Service) IssueOTP(owner model.User, name string) (OTP, error) {
	if owner.ID == "" || owner.AccountStatus != "active" || owner.BotBlocked || owner.OnboardingState != "complete" {
		return OTP{}, ErrCredential
	}
	name = strings.TrimSpace(name)
	if utf8.RuneCountInString(name) > 80 || strings.ContainsFunc(name, unicode.IsControl) {
		return OTP{}, ErrName
	}
	if name == "" {
		name = "AI assistant"
	}
	raw, err := ids.Token(16)
	if err != nil {
		return OTP{}, err
	}
	key := sha256.Sum256([]byte(raw))
	s.mu.Lock()
	defer s.mu.Unlock()
	if previous, ok := s.owners[owner.ID]; ok {
		s.removeLocked(previous)
	} else if len(s.codes) >= 4096 {
		return OTP{}, ErrLimit
	}
	entry := &challenge{owner: owner.ID, generation: owner.AccountGeneration, name: name, until: s.now().UTC().Add(otpLifetime)}
	entry.timer = time.AfterFunc(otpLifetime, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.removeLocked(key)
	})
	s.codes[key], s.owners[owner.ID] = entry, key
	return OTP{Code: raw, ExpiresAt: entry.until}, nil
}

func (s *Service) removeLocked(key [32]byte) {
	if ch := s.codes[key]; ch != nil {
		ch.timer.Stop()
		delete(s.owners, ch.owner)
		delete(s.codes, key)
	}
}

func (s *Service) consume(raw string) (*challenge, error) {
	if len(raw) != 22 {
		return nil, ErrCredential
	}
	key := sha256.Sum256([]byte(raw))
	s.mu.Lock()
	defer s.mu.Unlock()
	ch := s.codes[key]
	if ch == nil {
		return nil, ErrCredential
	}
	s.removeLocked(key)
	if !s.now().Before(ch.until) {
		return nil, ErrCredential
	}
	return ch, nil
}
