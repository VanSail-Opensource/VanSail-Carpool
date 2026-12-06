package database

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/aiassisted"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
)

const aiTokenColumns = "id,name,created_at,renewed_at,expires_at"
const aiEligible = `users.account_status='active' AND users.bot_blocked=0 AND users.onboarding_state='complete'
	AND NOT EXISTS (SELECT 1 FROM admin_temporary_bans b WHERE b.user_id=users.id AND b.restored_at IS NULL)
	AND NOT EXISTS (SELECT 1 FROM xnode_identities i WHERE i.user_id=users.id AND i.access_disabled=1)`

func scanAIAssistedToken(row rowScanner) (aiassisted.Token, error) {
	var item aiassisted.Token
	err := row.Scan(&item.ID, &item.Name, &item.CreatedAt, &item.RenewedAt, &item.ExpiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return item, aiassisted.ErrCredential
	}
	return item, err
}

// AIAssistedPrincipal checks the live account and expiry for every call. No token authority is cached.
func (s *Store) AIAssistedPrincipal(ctx context.Context, hash []byte) (model.User, string, error) {
	var id string
	user, err := scanUserWith(s.db.QueryRowContext(ctx, `SELECT `+userColumns+`,t.id FROM users
		JOIN ai_assisted_tokens t ON t.user_id=users.id AND t.account_generation=users.account_generation
		WHERE t.token_hash=$1 AND t.expires_at>clock_timestamp() AND `+aiEligible, hash), &id)
	if errors.Is(err, ErrNotFound) {
		return model.User{}, "", aiassisted.ErrCredential
	}
	return user, id, err
}

func (s *Store) AIAssistedTokens(ctx context.Context, owner string, generation int64) ([]aiassisted.Token, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+aiTokenColumns+` FROM ai_assisted_tokens
		WHERE user_id=$1 AND account_generation=$2 AND expires_at>statement_timestamp() ORDER BY created_at DESC,id`, owner, generation)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []aiassisted.Token{}
	for rows.Next() {
		item, err := scanAIAssistedToken(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// RevokeAIAssistedToken physically deletes the owner's row. Repeats and unknown IDs reveal nothing.
func (s *Store) RevokeAIAssistedToken(ctx context.Context, owner string, generation int64, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM ai_assisted_tokens WHERE user_id=$1 AND account_generation=$2 AND id=$3`, owner, generation, id)
	return err
}

// PruneAIAssistedTokens removes expired hashes and obtains the next deadline using a single cutoff.
func (s *Store) PruneAIAssistedTokens(ctx context.Context) (time.Duration, error) {
	var micros sql.NullInt64
	err := s.db.QueryRowContext(ctx, `WITH expired AS (
		DELETE FROM ai_assisted_tokens WHERE expires_at<=statement_timestamp())
		SELECT (extract(epoch FROM MIN(expires_at)-clock_timestamp())*1000000)::bigint
		FROM ai_assisted_tokens WHERE expires_at>statement_timestamp()`).Scan(&micros)
	if err != nil || !micros.Valid {
		return -1, err // No rows: wait for issuance or shutdown.
	}
	return time.Duration(max(micros.Int64, 0)) * time.Microsecond, nil
}

// checkAIAssistedWrite binds the mutation's commit to the exact bearer and current
// account generation. Call after potentially blocking work, while the business
// transaction still holds its owner lock. Ordinary member sessions need no extra query.
func checkAIAssistedWrite(ctx context.Context, tx *sql.Tx, owner string) error {
	hash, delegated := aiassisted.RequestDigest(ctx)
	if !delegated {
		return nil
	}
	var authorized bool
	err := tx.QueryRowContext(ctx, `WITH locked AS MATERIALIZED (
		SELECT t.expires_at FROM users JOIN ai_assisted_tokens t ON t.user_id=users.id
			AND t.account_generation=users.account_generation
		WHERE t.user_id=$1 AND t.token_hash=$2 AND `+aiEligible+` FOR SHARE OF users,t)
		SELECT EXISTS(SELECT 1 FROM locked WHERE expires_at>clock_timestamp())`, owner, hash).Scan(&authorized)
	if err == nil && !authorized {
		return aiassisted.ErrCredential
	}
	return err
}
