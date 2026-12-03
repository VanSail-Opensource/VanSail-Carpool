// Package aiassisted provides member-owned, time-limited delegated credentials.
package aiassisted

import (
	"context"
	"crypto/sha256"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/platform/ids"
)

var (
	ErrCredential = errors.New("invalid AI assisted control credential")
	ErrName       = errors.New("invalid assistant name")
	ErrLimit      = errors.New("AI assisted control limit reached")
)

// Token is the complete public metadata for a single delegation. Its ID is not a credential.
type Token struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	CreatedAt time.Time  `json:"createdAt"`
	RenewedAt *time.Time `json:"renewedAt,omitempty"`
	ExpiresAt time.Time  `json:"expiresAt"`
}

type Issued struct {
	Token string `json:"token"`
	Item  Token  `json:"item"`
}

// Repository enforces the owner generation, current eligibility, and deadlines at the database boundary.
type Repository interface {
	CreateAIAssistedToken(context.Context, string, int64, string, string, []byte) (Token, error)
	RotateAIAssistedToken(context.Context, []byte, []byte) (Token, error)
	AIAssistedPrincipal(context.Context, []byte) (model.User, string, error)
	AIAssistedTokens(context.Context, string, int64) ([]Token, error)
	RevokeAIAssistedToken(context.Context, string, int64, string) error
	PruneAIAssistedTokens(context.Context) (time.Duration, error)
}

// Service owns the process-local challenges and wakes the database expiry worker after issuance.
type Service struct {
	repo   Repository
	now    func() time.Time
	wake   chan struct{}
	mu     sync.Mutex
	codes  map[[32]byte]*challenge
	owners map[string][32]byte
}

func New(repo Repository) *Service {
	return &Service{repo: repo, now: time.Now, wake: make(chan struct{}, 1),
		codes: make(map[[32]byte]*challenge), owners: make(map[string][32]byte)}
}

const bearerPrefix = "vsa_"

func bearerDigest(raw string) ([]byte, error) {
	if len(raw) != len(bearerPrefix)+43 || !strings.HasPrefix(raw, bearerPrefix) {
		return nil, ErrCredential
	}
	sum := sha256.Sum256([]byte(raw))
	return sum[:], nil
}

func newBearer() (string, []byte, error) {
	value, err := ids.Token(32)
	if err != nil {
		return "", nil, err
	}
	raw := bearerPrefix + value
	sum := sha256.Sum256([]byte(raw))
	return raw, sum[:], nil
}

func (s *Service) Exchange(ctx context.Context, code string) (Issued, error) {
	ch, err := s.consume(code)
	if err != nil {
		return Issued{}, err
	}
	raw, hash, err := newBearer()
	if err != nil {
		return Issued{}, err
	}
	id, err := ids.New()
	if err != nil {
		return Issued{}, err
	}
	grantCtx, cancel := context.WithDeadline(ctx, ch.until)
	defer cancel()
	item, err := s.repo.CreateAIAssistedToken(grantCtx, ch.owner, ch.generation, id, ch.name, hash)
	if err != nil {
		return Issued{}, err
	}
	s.signal()
	return Issued{Token: raw, Item: item}, nil
}

// Renew atomically replaces the presented secret while retaining the member-visible delegation ID.
func (s *Service) Renew(ctx context.Context, current string) (Issued, error) {
	old, err := bearerDigest(current)
	if err != nil {
		return Issued{}, err
	}
	raw, hash, err := newBearer()
	if err != nil {
		return Issued{}, err
	}
	item, err := s.repo.RotateAIAssistedToken(ctx, old, hash)
	if err != nil {
		return Issued{}, err
	}
	s.signal()
	return Issued{Token: raw, Item: item}, nil
}

func (s *Service) Authenticate(ctx context.Context, raw string) (Principal, error) {
	hash, err := bearerDigest(raw)
	if err != nil {
		return Principal{}, err
	}
	user, id, err := s.repo.AIAssistedPrincipal(ctx, hash)
	if err != nil {
		return Principal{}, err
	}
	return Principal{User: user, ID: id, hash: hash}, nil
}

func (s *Service) List(ctx context.Context, owner model.User) ([]Token, error) {
	return s.repo.AIAssistedTokens(ctx, owner.ID, owner.AccountGeneration)
}

func (s *Service) Revoke(ctx context.Context, owner model.User, id string) error {
	return s.repo.RevokeAIAssistedToken(ctx, owner.ID, owner.AccountGeneration, id)
}
