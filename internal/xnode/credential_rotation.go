package xnode

import (
	"context"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/platform/ids"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/platform/secret"
)

func rotatedCredentialsCipher(vault *secret.Vault, identity Identity) (string, error) {
	if vault == nil {
		return "", ErrUnavailable
	}
	next, err := NewCredentials()
	if err != nil {
		return "", err
	}
	if identity.ServiceName != "" && identity.CredentialsCipher != "" {
		existing, loadErr := loadCredentials(vault, identity)
		if loadErr != nil {
			return "", loadErr
		}
		next.ServiceAccess = existing.ServiceAccess
	}
	return sealCredentials(vault, identity, next)
}

func (s *Service) collectMemberChildRotations(ctx context.Context, owner Identity) ([]CredentialRotation, error) {
	if owner.UserID == "" || owner.ServiceName != "" {
		return nil, nil
	}
	principals, err := s.MemberPrincipals(ctx, owner.UserID, "")
	if err != nil {
		return nil, err
	}
	seen := map[int64]bool{owner.ProxyUserID: true}
	var out []CredentialRotation
	for _, id := range principals {
		if id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		child, err := s.repo.XNodeIdentity(ctx, id)
		if isMissing(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if child.CredentialsCipher == "" {
			continue
		}
		nextCipher, err := rotatedCredentialsCipher(s.vault, child)
		if err != nil {
			return nil, err
		}
		out = append(out, CredentialRotation{
			ProxyUserID:    child.ProxyUserID,
			ExpectedCipher: child.CredentialsCipher,
			NextCipher:     nextCipher,
		})
	}
	return out, nil
}

func (s *Service) notifyCredentialRevocation(ctx context.Context, principalIDs []int64) {
	s.localCompileRevision.Add(1)
	if s.master == nil {
		return
	}
	s.master.wakeState()
	nodes := s.master.connectedNodeIDs()
	if len(nodes) == 0 {
		return
	}
	closeCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	for _, nodeID := range nodes {
		_ = s.master.Sync(closeCtx, nodeID)
		for _, proxyID := range principalIDs {
			if proxyID <= 0 {
				continue
			}
			cmdID, err := ids.New()
			if err != nil {
				continue
			}
			_, _ = s.master.Command(closeCtx, nodeID, "revoke-close-"+cmdID, "connections.close", map[string]any{"user_id": proxyID})
		}
	}
}
