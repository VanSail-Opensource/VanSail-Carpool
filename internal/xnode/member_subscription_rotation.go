package xnode

import (
	"context"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
)

// RevokeSubscriptionForMember resolves the authenticated owner and binds the
// rotation to its admitted lifecycle generation inside the storage transaction.
// Mutable legacy proxy links never select the credential to rotate.
func (s *Service) RevokeSubscriptionForMember(ctx context.Context, user model.User) (string, error) {
	if user.ID == "" || user.AccountGeneration < 0 {
		return "", ErrInvalid
	}
	var identity Identity
	var principalIDs []int64
	if err := func() error {
		s.mu.Lock()
		defer s.mu.Unlock()
		current, err := s.IdentityForUser(ctx, user.ID)
		if err != nil {
			return err
		}
		if current.UserID != user.ID || current.ServiceName != "" {
			return ErrConflict
		}
		repo, ok := s.repo.(interface {
			RotateXNodeMemberSubscription(context.Context, Identity, int64, []byte, string, string, []CredentialRotation) (Identity, error)
		})
		if !ok {
			return ErrUnavailable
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
		identity, err = repo.RotateXNodeMemberSubscription(ctx, current, user.AccountGeneration, next.SubscriptionHash, next.SubscriptionCipher, nextCreds, children)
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
