package database

import (
	"context"
	"database/sql"
	"errors"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/xnode"
)

// SaveXNodeMemberRoutingTemplates commits encrypted member-owned routing
// templates inside xnode_member_diy under optimistic revision and AI-write fencing.
func (s *Store) retryAttempt_SaveXNodeMemberRoutingTemplates(ctx context.Context, userID string, expectedRevision int64, cipher string) (int64, error) {
	if userID == "" || cipher == "" || expectedRevision < 0 || expectedRevision >= 9007199254740991 {
		return 0, xnode.ErrInvalid
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var owner string
	if err = tx.QueryRowContext(ctx, `SELECT id FROM users WHERE id=$1 FOR UPDATE`, userID).Scan(&owner); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, xnode.ErrNotFound
		}
		return 0, err
	}
	var current int64
	if err = tx.QueryRowContext(ctx, `SELECT COALESCE((SELECT revision FROM xnode_member_diy WHERE user_id=$1 FOR UPDATE),0)`, userID).Scan(&current); err != nil {
		return 0, err
	}
	if current != expectedRevision || current >= 9007199254740991 {
		return 0, xnode.ErrConflict
	}
	nextRev := current + 1
	if _, err = tx.ExecContext(ctx, `INSERT INTO xnode_member_diy(user_id,revision,cipher) VALUES($1,$2,$3)
ON CONFLICT(user_id) DO UPDATE SET revision=excluded.revision,cipher=excluded.cipher`, userID, nextRev, cipher); err != nil {
		return 0, err
	}
	if err = checkAIAssistedWrite(ctx, tx, userID); err != nil {
		return 0, err
	}
	if err = tx.Commit(); err != nil {
		return 0, err
	}
	return nextRev, nil
}
