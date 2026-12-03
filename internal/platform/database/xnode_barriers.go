package database

import (
	"context"
	"database/sql"
	"errors"
	"slices"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/xnode"
)

func (s *Store) UserByUsername(ctx context.Context, name string) (model.User, error) {
	return scanUser(s.db.QueryRowContext(ctx, userSelect+` WHERE CAST(users.telegram_id AS TEXT)=$1`, name))
}
func (s *Store) XNodePeriods(ctx context.Context, user int64) ([]xnode.Period, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM xnode_periods WHERE proxy_user_id=$1 ORDER BY started_at,id`, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	keys := []string{}
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		keys = append(keys, id)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if err = rows.Close(); err != nil {
		return nil, err
	}
	out := []xnode.Period{}
	for _, id := range keys {
		item, err := s.XNodePeriod(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, nil
}

// TrackXNodePeriodNode records a single participant using the same admission
// checks as a complete publication.
func (s *Store) TrackXNodePeriodNode(ctx context.Context, period, node string) error {
	return s.TrackXNodePeriodNodes(ctx, []string{period}, node)
}

// Register every participant before publishing a configuration. A node lock
// fences retirement; ordered period locks serialize closure with admission.
func (s *Store) retryAttempt_TrackXNodePeriodNodes(ctx context.Context, periods []string, node string) error {
	if len(periods) == 0 {
		return nil
	}
	periods = slices.Clone(periods)
	slices.Sort(periods)
	periods = slices.Compact(periods)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var admitting bool
	nodeErr := tx.QueryRowContext(ctx, `SELECT removing_at IS NULL AND retired_at IS NULL FROM xnode_nodes WHERE id=$1 FOR KEY SHARE`, node).Scan(&admitting)
	if nodeErr != nil && !errors.Is(nodeErr, sql.ErrNoRows) {
		return nodeErr
	}
	// Lock the node first, but preserve the closure error for a stale
	// publication even if its proposed participant has already disappeared.
	var found, open int
	err = tx.QueryRowContext(ctx, `SELECT COUNT(*), COUNT(*) FILTER (WHERE status='open') FROM (
		SELECT status FROM xnode_periods WHERE id=ANY($1::text[]) ORDER BY id FOR UPDATE
	) locked`, periods).Scan(&found, &open)
	if err != nil {
		return err
	}
	if found != len(periods) {
		return xnode.ErrNotFound
	}
	if open != found {
		return xnode.ErrConflict
	}
	if nodeErr != nil {
		return nodeErr
	}
	if !admitting {
		return xnode.ErrConflict
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO xnode_period_nodes(period_id,node_id)
		SELECT id,$2 FROM unnest($1::text[]) AS period(id) ON CONFLICT DO NOTHING`, periods, node); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) XNodePeriodNodes(ctx context.Context, period string) ([]xnode.PeriodNode, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT node_id,flushed_sequence FROM xnode_period_nodes WHERE period_id=$1 ORDER BY node_id`, period)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []xnode.PeriodNode{}
	for rows.Next() {
		var item xnode.PeriodNode
		var sequence sql.NullInt64
		if err = rows.Scan(&item.NodeID, &sequence); err != nil {
			return nil, err
		}
		item.Flushed = sequence.Valid
		item.Sequence = uint64(sequence.Int64)
		out = append(out, item)
	}
	return out, rows.Err()
}
func (s *Store) retryAttempt_ReopenXNodePeriod(ctx context.Context, id string) error {

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `UPDATE xnode_periods SET status='open',ended_at=NULL WHERE id=$1 AND status IN('closed','closing')`, id)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return xnode.ErrConflict
	}
	if _, err = tx.ExecContext(ctx, `UPDATE xnode_period_nodes p SET flushed_sequence=NULL,flushed_stream_id='',flushed_legacy_sequence=0 WHERE p.period_id=$1 AND NOT EXISTS(SELECT 1 FROM xnode_nodes n WHERE n.id=p.node_id AND n.enabled=0 AND (n.removing_at IS NOT NULL OR n.retired_at IS NOT NULL) AND p.flushed_sequence IS NOT NULL)`, id); err != nil {
		return err
	}
	return tx.Commit()
}
