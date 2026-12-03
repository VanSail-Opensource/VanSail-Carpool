package database

import (
	"context"
	"database/sql"
	"errors"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/aiassisted"
)

// CreateAIAssistedToken serializes concurrent grants against the owner's current generation and token limit.
func (s *Store) CreateAIAssistedToken(ctx context.Context, owner string, generation int64, id, name string, hash []byte) (aiassisted.Token, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return aiassisted.Token{}, err
	}
	defer tx.Rollback()
	var active bool
	err = tx.QueryRowContext(ctx, `SELECT (`+aiEligible+`) FROM users WHERE id=$1 AND account_generation=$2 FOR UPDATE`, owner, generation).Scan(&active)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !active) {
		return aiassisted.Token{}, aiassisted.ErrCredential
	}
	if err != nil {
		return aiassisted.Token{}, err
	}
	var count int
	if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM ai_assisted_tokens WHERE user_id=$1 AND expires_at>statement_timestamp()`, owner).Scan(&count); err != nil {
		return aiassisted.Token{}, err
	}
	if count >= 50 {
		return aiassisted.Token{}, aiassisted.ErrLimit
	}
	item, err := scanAIAssistedToken(tx.QueryRowContext(ctx, `WITH tick AS MATERIALIZED (SELECT clock_timestamp() AS at)
		INSERT INTO ai_assisted_tokens(id,user_id,account_generation,name,token_hash,created_at,expires_at)
		SELECT $1,$2,$3,$4,$5,at,at+INTERVAL '24 hours' FROM tick
		RETURNING `+aiTokenColumns, id, owner, generation, name, hash))
	if err != nil {
		return aiassisted.Token{}, err
	}
	if err = tx.Commit(); err != nil {
		return aiassisted.Token{}, err
	}
	return item, nil
}

// RotateAIAssistedToken checks the old secret and expiry after acquiring the row.
// Only one concurrent renewal succeeds. A revoke can never be undone by renewal.
func (s *Store) RotateAIAssistedToken(ctx context.Context, oldHash, newHash []byte) (aiassisted.Token, error) {
	return scanAIAssistedToken(s.db.QueryRowContext(ctx, `WITH locked AS MATERIALIZED (
		SELECT t.id FROM ai_assisted_tokens t JOIN users ON users.id=t.user_id AND users.account_generation=t.account_generation
		WHERE t.token_hash=$1 AND `+aiEligible+` FOR UPDATE OF t),
		tick AS MATERIALIZED (SELECT id,clock_timestamp() AS at FROM locked)
		UPDATE ai_assisted_tokens AS token SET token_hash=$2,renewed_at=tick.at,expires_at=tick.at+INTERVAL '24 hours'
		FROM tick WHERE token.id=tick.id AND token.token_hash=$1 AND token.expires_at>tick.at
		RETURNING token.id,token.name,token.created_at,token.renewed_at,token.expires_at`, oldHash, newHash))
}
