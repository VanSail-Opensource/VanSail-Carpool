package database

import (
	"context"
	"crypto/sha256"
	"database/sql"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/xnode"
)

// Subscription rotation replaces both the bearer token and proxy credentials
// while retaining accounting pointers and readiness proof. A replaced snapshot must retry.
func (s *Store) retryAttempt_RotateXNodeSubscription(ctx context.Context, expected xnode.Identity, hash []byte, cipher, nextCreds string, children []xnode.CredentialRotation) (xnode.Identity, error) {
	if expected.ProxyUserID <= 0 || expected.ProxyUserID >= 1<<53 || len(hash) != sha256.Size || cipher == "" || nextCreds == "" {
		return xnode.Identity{}, xnode.ErrInvalid
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return xnode.Identity{}, err
	}
	defer tx.Rollback()
	if owner := expected.MemberOwnerID(); owner != "" {
		if err = lockNativeMemberIdentityTx(ctx, tx, owner, 0, false); err != nil {
			return xnode.Identity{}, err
		}
	}
	current, err := rotateXNodeSubscriptionTx(ctx, tx, expected, hash, cipher, nextCreds)
	if err != nil {
		return xnode.Identity{}, err
	}
	if expected.UserID != "" && expected.ServiceName == "" {
		if err = rotateMemberChildCredentialsTx(ctx, tx, expected.UserID, expected.ProxyUserID, children); err != nil {
			return xnode.Identity{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return xnode.Identity{}, err
	}
	return current, nil
}

// RotateXNodeMemberSubscription binds a member's request to its authenticated
// account generation as well as the exact native material it intends to revoke.
func (s *Store) retryAttempt_RotateXNodeMemberSubscription(ctx context.Context, expected xnode.Identity, generation int64, hash []byte, cipher, nextCreds string, children []xnode.CredentialRotation) (xnode.Identity, error) {
	if expected.UserID == "" || expected.ServiceName != "" || generation < 0 || expected.ProxyUserID <= 0 || expected.ProxyUserID >= 1<<53 || len(hash) != sha256.Size || cipher == "" || nextCreds == "" {
		return xnode.Identity{}, xnode.ErrInvalid
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return xnode.Identity{}, err
	}
	defer tx.Rollback()
	if err = lockNativeMemberIdentityTx(ctx, tx, expected.UserID, generation, true); err != nil {
		return xnode.Identity{}, err
	}
	current, err := rotateXNodeSubscriptionTx(ctx, tx, expected, hash, cipher, nextCreds)
	if err != nil {
		return xnode.Identity{}, err
	}
	if err = rotateMemberChildCredentialsTx(ctx, tx, expected.UserID, expected.ProxyUserID, children); err != nil {
		return xnode.Identity{}, err
	}
	if err = tx.Commit(); err != nil {
		return xnode.Identity{}, err
	}
	return current, nil
}

func rotateXNodeSubscriptionTx(ctx context.Context, tx *sql.Tx, expected xnode.Identity, hash []byte, cipher, nextCreds string) (xnode.Identity, error) {
	result, err := tx.ExecContext(ctx, `UPDATE xnode_identities SET subscription_hash=$1,subscription_cipher=$2,credentials_cipher=$3
WHERE proxy_user_id=$4 AND user_id IS NOT DISTINCT FROM $5 AND service_name IS NOT DISTINCT FROM $6
 AND credentials_cipher=$7 AND subscription_hash IS NOT DISTINCT FROM $8 AND subscription_cipher=$9`,
		hash, cipher, nextCreds, expected.ProxyUserID, nullText(expected.UserID), nullText(expected.ServiceName),
		expected.CredentialsCipher, expected.SubscriptionHash, expected.SubscriptionCipher)
	if err != nil {
		return xnode.Identity{}, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return xnode.Identity{}, err
	}
	if affected != 1 {
		return xnode.Identity{}, xnode.ErrConflict
	}
	return scanXNodeIdentity(tx.QueryRowContext(ctx, xnodeIdentitySelect+` WHERE p.proxy_user_id=$1`, expected.ProxyUserID))
}

func rotateMemberChildCredentialsTx(ctx context.Context, tx *sql.Tx, ownerUserID string, ownerProxyUserID int64, children []xnode.CredentialRotation) error {
	rows, err := tx.QueryContext(ctx, `SELECT i.proxy_user_id,i.credentials_cipher
FROM xnode_identities i
WHERE i.credentials_cipher<>''
  AND i.proxy_user_id<>$2
  AND (
    i.proxy_user_id IN (
      SELECT a.proxy_user_id FROM xnode_payg_accounts a
      JOIN balances b ON b.user_id=a.user_id
      WHERE a.user_id=$1
    )
    OR i.proxy_user_id IN (
      SELECT e.proxy_user_id FROM hourly_enrollments e
      JOIN users u ON u.id=e.owner_id AND u.account_generation=e.account_generation
      WHERE e.owner_id=$1 AND e.proxy_user_id IS NOT NULL
        AND e.status IN ('preparing','active','funding_suspended')
        AND NOT EXISTS(
          SELECT 1 FROM hourly_enrollments newer
          WHERE newer.owner_id=e.owner_id
            AND newer.account_generation=e.account_generation
            AND newer.group_id=e.group_id
            AND (newer.created_at,newer.id)>(e.created_at,e.id)
        )
    )
  )
FOR UPDATE OF i`, ownerUserID, ownerProxyUserID)
	if err != nil {
		return err
	}
	actual := map[int64]string{}
	for rows.Next() {
		var id int64
		var cipher string
		if err = rows.Scan(&id, &cipher); err != nil {
			rows.Close()
			return err
		}
		actual[id] = cipher
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	if len(actual) != len(children) {
		return xnode.ErrConflict
	}
	seen := make(map[int64]bool, len(children))
	for _, child := range children {
		if child.ProxyUserID <= 0 || child.NextCipher == "" || seen[child.ProxyUserID] {
			return xnode.ErrInvalid
		}
		seen[child.ProxyUserID] = true
		existing, ok := actual[child.ProxyUserID]
		if !ok || existing != child.ExpectedCipher {
			return xnode.ErrConflict
		}
		result, execErr := tx.ExecContext(ctx, `UPDATE xnode_identities SET credentials_cipher=$1 WHERE proxy_user_id=$2 AND credentials_cipher=$3`,
			child.NextCipher, child.ProxyUserID, child.ExpectedCipher)
		if execErr != nil {
			return execErr
		}
		affected, affErr := result.RowsAffected()
		if affErr != nil {
			return affErr
		}
		if affected != 1 {
			return xnode.ErrConflict
		}
	}
	return nil
}
