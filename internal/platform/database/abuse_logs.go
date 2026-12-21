package database

import (
	"context"
	"encoding/json"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/xnode"
)

// RecordAbuseTierTransition atomically inserts one transition event and prunes
// all records beyond the newest 10 rows for that user in a single SQL CTE.
func (s *Store) RecordAbuseTierTransition(ctx context.Context, entry xnode.AbuseTierLogWrite) error {
	occurred := entry.OccurredAt.UTC()
	if occurred.IsZero() {
		occurred = time.Now().UTC()
	}
	_, err := s.db.ExecContext(ctx, `
		WITH inserted AS (
			INSERT INTO user_abuse_tier_logs (
				user_id, node_id, node_name, direction, from_tier, to_tier, score_bps, action_summary, occurred_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			RETURNING id
		)
		DELETE FROM user_abuse_tier_logs
		WHERE user_id = $1
		  AND id NOT IN (
			SELECT id FROM user_abuse_tier_logs
			WHERE user_id = $1
			ORDER BY occurred_at DESC, id DESC
			LIMIT 10
		  )
	`, entry.UserID, entry.NodeID, entry.NodeName, entry.Direction, entry.FromTier, entry.ToTier, entry.ScoreBps, entry.ActionSummary, occurred)
	return err
}

// UserAbuseTierLogs returns at most the 10 newest tier transitions without exposing internal node_id.
func (s *Store) UserAbuseTierLogs(ctx context.Context, userID string) ([]xnode.AbuseTierLogEntry, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, node_name, direction, from_tier, to_tier, score_bps, action_summary, occurred_at
		FROM user_abuse_tier_logs
		WHERE user_id = $1
		ORDER BY occurred_at DESC, id DESC
		LIMIT 10
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []xnode.AbuseTierLogEntry{}
	for rows.Next() {
		var e xnode.AbuseTierLogEntry
		var scoreBps int
		if err := rows.Scan(&e.ID, &e.NodeName, &e.Direction, &e.FromTier, &e.ToTier, &scoreBps, &e.ActionSummary, &e.OccurredAt); err != nil {
			return nil, err
		}
		e.Score = float64(scoreBps) / 10000.0
		e.OccurredAt = e.OccurredAt.UTC()
		out = append(out, e)
	}
	return out, rows.Err()
}

// RecordXNodeAbuseEvent appends a fleet-level transition or drift event for admin auditing.
func (s *Store) RecordXNodeAbuseEvent(ctx context.Context, nodeID, nodeName, userID, eventType string, detail any, at time.Time) error {
	raw, _ := json.Marshal(detail)
	if len(raw) == 0 {
		raw = []byte("{}")
	}
	var uid *string
	if userID != "" {
		uid = &userID
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO xnode_abuse_events (node_id, node_name, user_id, event_type, detail_json, created_at)
		VALUES ($1, $2, $3, $4, $5::jsonb, $6)
	`, nodeID, nodeName, uid, eventType, string(raw), at.UTC())
	return err
}

// AbuseEventRecord is a fleet-level transition, drift, or override record for admin auditing.
type AbuseEventRecord struct {
	ID         int64           `json:"id"`
	NodeID     string          `json:"nodeId"`
	NodeName   string          `json:"nodeName"`
	UserID     string          `json:"userId,omitempty"`
	EventType  string          `json:"eventType"`
	DetailJSON json.RawMessage `json:"detail"`
	CreatedAt  time.Time       `json:"createdAt"`
}

// ListXNodeAbuseEvents returns the newest fleet abuse/drift/override events.
func (s *Store) ListXNodeAbuseEvents(ctx context.Context, limit int) ([]AbuseEventRecord, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, node_id, node_name, COALESCE(user_id, ''), event_type, detail_json, created_at
		FROM xnode_abuse_events
		ORDER BY created_at DESC, id DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AbuseEventRecord{}
	for rows.Next() {
		var rec AbuseEventRecord
		var raw string
		if err := rows.Scan(&rec.ID, &rec.NodeID, &rec.NodeName, &rec.UserID, &rec.EventType, &raw, &rec.CreatedAt); err != nil {
			return nil, err
		}
		rec.DetailJSON = json.RawMessage(raw)
		rec.CreatedAt = rec.CreatedAt.UTC()
		out = append(out, rec)
	}
	return out, rows.Err()
}

// RecordTrafficBatchDedupe returns true when (nodeID, batchID) is newly recorded,
// and false when it was already processed (idempotent duplicate ACK).
func (s *Store) RecordTrafficBatchDedupe(ctx context.Context, nodeID, batchID string, at time.Time) (bool, error) {
	if batchID == "" {
		return true, nil
	}
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO xnode_traffic_batch_dedupe (node_id, batch_id, received_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (node_id, batch_id) DO NOTHING
	`, nodeID, batchID, at.UTC())
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}
