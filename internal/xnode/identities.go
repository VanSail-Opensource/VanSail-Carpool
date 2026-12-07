package xnode

import (
	"context"
	"crypto/sha256"
	"strconv"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/platform/ids"
)

func (s *Service) Identity(ctx context.Context, id string) (Identity, error) {
	number, err := strconv.ParseInt(id, 10, 64)
	if err != nil || number <= 0 || number >= 1<<53 {
		return Identity{}, ErrInvalid
	}
	return s.repo.XNodeIdentity(ctx, number)
}
func (s *Service) IdentityForUser(ctx context.Context, id string) (Identity, error) {
	return s.repo.XNodeIdentityByUser(ctx, id)
}
func (s *Service) IdentityUser(ctx context.Context, identity Identity) (model.User, error) {
	if identity.MemberOwnerID() == "" {
		return model.User{}, ErrNotFound
	}
	return s.repo.UserByID(ctx, identity.MemberOwnerID())
}
func (s *Service) UserByUsername(ctx context.Context, name string) (model.User, error) {
	return s.repo.UserByUsername(ctx, name)
}
func (s *Service) UserByTelegramID(ctx context.Context, id int64) (model.User, error) {
	return s.repo.UserByTelegramID(ctx, id)
}

// EnsureIdentity allocates credentials only for an explicitly provisioned panel account.
// The presence of an identity never grants admission; paid access is checked on compilation.
func (s *Service) EnsureIdentity(ctx context.Context, user model.User) (Identity, error) {
	if user.BotBlocked || user.AccountStatus != "" && user.AccountStatus != "active" {
		return Identity{}, ErrConflict
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ensureIdentity(ctx, user)
}

func (s *Service) ensureIdentity(ctx context.Context, user model.User) (Identity, error) {
	if _, ok := s.memberIdentityRepository(); ok {
		return s.ensureMemberIdentity(ctx, user)
	}
	return s.ensureIdentityWithPersistence(ctx, user, func(_, next Identity) (Identity, error) {
		return s.repo.SaveXNodeIdentity(ctx, next)
	})
}

func (s *Service) ensureIdentityWithPersistence(ctx context.Context, user model.User, persist func(Identity, Identity) (Identity, error)) (Identity, error) {
	existing, err := s.repo.XNodeIdentityByUser(ctx, user.ID)
	if err == nil && existing.SubscriptionCipher != "" && len(existing.SubscriptionHash) == sha256.Size && existing.CredentialsCipher != "" {
		return existing, nil
	}
	if err != nil && !isMissing(err) {
		return Identity{}, err
	}
	if isMissing(err) {
		existing = Identity{UserID: user.ID}
	}
	identity := existing
	if identity.UserID != user.ID || identity.ServiceName != "" {
		return Identity{}, ErrConflict
	}
	if identity.CredentialsCipher == "" {
		if user.AccountGeneration > 0 {
			identity.AccessDisabled = false
		}
		credentials, e := NewCredentials()
		if e != nil {
			return Identity{}, e
		}
		identity.CredentialsCipher, err = sealCredentials(s.vault, identity, credentials)
		if err != nil {
			return identity, err
		}
	}
	if identity.SubscriptionCipher == "" || len(identity.SubscriptionHash) != sha256.Size {
		if err = s.newSubscription(&identity); err != nil {
			return identity, err
		}
	}
	return persist(existing, identity)
}
func (s *Service) newSubscription(identity *Identity) error {
	token, err := ids.Token(32)
	if err != nil {
		return err
	}
	hash := sha256.Sum256([]byte(token))
	identity.SubscriptionHash = hash[:]
	identity.SubscriptionCipher, err = s.vault.Encrypt("xnode.subscription."+identityScope(*identity), token)
	return err
}
func (s *Service) SubscriptionURL(identity Identity) (string, error) {
	if identity.UserID != "" && identity.FirstSyncedAt == nil {
		return "", nil
	}
	token, err := s.vault.Decrypt("xnode.subscription."+identityScope(identity), identity.SubscriptionCipher)
	if err != nil {
		return "", err
	}
	u := *s.publicURL
	u.Path = "/subscription/" + token
	u.RawQuery = ""
	u.Fragment = ""
	return u.String(), nil
}
func (s *Service) RevokeSubscription(ctx context.Context, id string) (string, error) {
	return s.revokeSubscription(ctx, id, "")
}

func (s *Service) revokeSubscription(ctx context.Context, id, actor string) (string, error) {
	var identity Identity
	var principalIDs []int64
	if err := func() error {
		s.mu.Lock()
		defer s.mu.Unlock()
		current, err := s.Identity(ctx, id)
		if err != nil {
			return err
		}
		if isPAYGIdentity(current) || isHourlyIdentity(current) {
			return ErrInvalid
		}
		next := current
		if err = s.newSubscription(&next); err != nil {
			return err
		}
		nextCreds, err := rotatedCredentialsCipher(s.vault, current)
		if err != nil {
			return err
		}
		children, err := s.collectMemberChildRotations(ctx, current)
		if err != nil {
			return err
		}
		identity, err = s.persistSubscriptionRotation(ctx, actor, current, next.SubscriptionHash, next.SubscriptionCipher, nextCreds, children)
		if err != nil {
			return err
		}
		principalIDs = make([]int64, 0, 1+len(children))
		principalIDs = append(principalIDs, identity.ProxyUserID)
		for _, child := range children {
			principalIDs = append(principalIDs, child.ProxyUserID)
		}
		return nil
	}(); err != nil {
		return "", err
	}
	s.notifyCredentialRevocation(ctx, principalIDs)
	return ReadSubscription(ctx, s, identity, func(current Identity) (string, error) {
		return s.SubscriptionURL(current)
	})
}
