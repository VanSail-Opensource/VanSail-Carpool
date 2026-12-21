package database

import (
	"context"
	"time"
)

// TableStorageStat reports live PostgreSQL relation size and vacuum health.
type TableStorageStat struct {
	Table          string     `json:"table"`
	TotalBytes     string     `json:"totalBytes"`
	LiveTuples     string     `json:"liveTuples"`
	DeadTuples     string     `json:"deadTuples"`
	DeadRatioPct   float64    `json:"deadRatioPct"`
	LastAutovacuum *time.Time `json:"lastAutovacuum,omitempty"`
	NeedsAttention bool       `json:"needsAttention"`
}

// StorageHealthSnapshot summarizes database storage efficiency for the admin console.
type StorageHealthSnapshot struct {
	LZ4Enabled bool               `json:"lz4Enabled"`
	BRINCount  int                `json:"brinCount"`
	Tables     []TableStorageStat `json:"tables"`
	FetchedAt  time.Time          `json:"fetchedAt"`
}

func (s *Store) StorageHealth(ctx context.Context) (StorageHealthSnapshot, error) {
	out := StorageHealthSnapshot{Tables: []TableStorageStat{}, FetchedAt: time.Now().UTC()}
	var pgVer int
	if err := s.db.QueryRowContext(ctx, `SELECT current_setting('server_version_num')::int`).Scan(&pgVer); err == nil {
		out.LZ4Enabled = pgVer >= 140000
	}
	_ = s.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM pg_indexes
		WHERE schemaname = 'public' AND indexdef ILIKE '%USING brin%'
	`).Scan(&out.BRINCount)
	rows, err := s.db.QueryContext(ctx, `
		SELECT
			relname,
			pg_total_relation_size(relid)::text,
			n_live_tup::text,
			n_dead_tup::text,
			CASE WHEN (n_live_tup + n_dead_tup) > 0
				THEN ROUND((n_dead_tup::numeric * 100.0) / (n_live_tup + n_dead_tup), 2)::float8
				ELSE 0 END,
			last_autovacuum,
			(pg_total_relation_size(relid) > 52428800 AND (n_live_tup + n_dead_tup) > 0 AND (n_dead_tup::numeric / (n_live_tup + n_dead_tup)) > 0.20)
		FROM pg_stat_user_tables
		ORDER BY pg_total_relation_size(relid) DESC
		LIMIT 10
	`)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var stat TableStorageStat
		if err := rows.Scan(&stat.Table, &stat.TotalBytes, &stat.LiveTuples, &stat.DeadTuples, &stat.DeadRatioPct, &stat.LastAutovacuum, &stat.NeedsAttention); err != nil {
			return out, err
		}
		out.Tables = append(out.Tables, stat)
	}
	return out, rows.Err()
}
