package database

import (
	"context"
	"time"
)

const retentionBatchSize = 4096

// PruneV11Storage performs bounded LIMIT 4096 batched retention cleanup across
// operational, telemetry, audit, and expired token tables (never touching financial ledgers).
func (s *Store) PruneV11Storage(ctx context.Context, now time.Time) (map[string]int64, error) {
	removed := map[string]int64{}
	jobs := []struct {
		name  string
		query string
		arg   any
	}{
		{
			name:  "xnode_traffic_batch_dedupe",
			query: `DELETE FROM xnode_traffic_batch_dedupe WHERE (node_id, batch_id) IN (SELECT node_id, batch_id FROM xnode_traffic_batch_dedupe WHERE received_at < $1 LIMIT $2)`,
			arg:   now.Add(-7 * 24 * time.Hour),
		},
		{
			name:  "xnode_abuse_events",
			query: `DELETE FROM xnode_abuse_events WHERE id IN (SELECT id FROM xnode_abuse_events WHERE created_at < $1 LIMIT $2)`,
			arg:   now.Add(-30 * 24 * time.Hour),
		},
		{
			name:  "audit_events",
			query: `DELETE FROM audit_events WHERE id IN (SELECT id FROM audit_events WHERE created_at < $1 LIMIT $2)`,
			arg:   stamp(now.Add(-90 * 24 * time.Hour)),
		},
		{
			name:  "ip_lookup_reports",
			query: `DELETE FROM ip_lookup_reports WHERE id IN (SELECT r.id FROM ip_lookup_reports r WHERE r.created_at < $1 AND NOT EXISTS (SELECT 1 FROM ip_lookup_checks c WHERE c.report_id = r.id) LIMIT $2)`,
			arg:   stamp(now.Add(-14 * 24 * time.Hour)),
		},
		{
			name:  "xnode_ddns_changes",
			query: `DELETE FROM xnode_ddns_changes WHERE (node_id, job_id) IN (SELECT node_id, job_id FROM xnode_ddns_changes WHERE phase IN ('settled','obsolete') AND observed_at < $1 LIMIT $2)`,
			arg:   stamp(now.Add(-14 * 24 * time.Hour)),
		},
		{
			name:  "ai_assisted_tokens",
			query: `DELETE FROM ai_assisted_tokens WHERE id IN (SELECT id FROM ai_assisted_tokens WHERE expires_at < $1 LIMIT $2)`,
			arg:   now.Add(-7 * 24 * time.Hour),
		},
		{
			name:  "admin_api_tokens",
			query: `DELETE FROM admin_api_tokens WHERE id IN (SELECT id FROM admin_api_tokens WHERE (revoked_at IS NOT NULL AND revoked_at < $1) OR (expires_at IS NOT NULL AND expires_at < $1) LIMIT $2)`,
			arg:   stamp(now.Add(-7 * 24 * time.Hour)),
		},
		{
			name:  "usdt_quotes",
			query: `DELETE FROM usdt_quotes WHERE order_id IN (SELECT q.order_id FROM usdt_quotes q WHERE q.expires_at < $1 AND NOT EXISTS (SELECT 1 FROM payment_orders o WHERE o.id = q.order_id AND o.status = 'paid') LIMIT $2)`,
			arg:   stamp(now.Add(-7 * 24 * time.Hour)),
		},
	}
	for _, job := range jobs {
		var total int64
		for i := 0; i < 64; i++ {
			res, err := s.db.ExecContext(ctx, job.query, job.arg, retentionBatchSize)
			if err != nil {
				return removed, err
			}
			n, _ := res.RowsAffected()
			total += n
			if n < retentionBatchSize {
				break
			}
			select {
			case <-ctx.Done():
				return removed, ctx.Err()
			case <-time.After(50 * time.Millisecond):
			}
		}
		removed[job.name] = total
	}
	// Safety sweep enforcing strictly at most 10 rolling abuse log rows per user.
	res, err := s.db.ExecContext(ctx, `
		DELETE FROM user_abuse_tier_logs
		WHERE id IN (
			SELECT id FROM (
				SELECT id, ROW_NUMBER() OVER (PARTITION BY user_id ORDER BY occurred_at DESC, id DESC) AS rn
				FROM user_abuse_tier_logs
			) ranked
			WHERE rn > 10
			LIMIT $1
		)`, retentionBatchSize)
	if err == nil {
		removed["user_abuse_tier_logs"], _ = res.RowsAffected()
	}
	return removed, nil
}
