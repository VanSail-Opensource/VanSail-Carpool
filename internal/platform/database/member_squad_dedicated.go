package database

import (
	"context"
)

// SquadDedicatedIPs returns the local manually-marked dedicated-IP flags for
// the requested squad groups. Unknown groups are omitted.
func (s *Store) SquadDedicatedIPs(ctx context.Context, groups []string) (map[string]bool, error) {
	out := map[string]bool{}
	if len(groups) == 0 {
		return out, nil
	}
	rows, err := s.db.QueryContext(ctx, `SELECT group_id FROM squad_product_overrides WHERE dedicated_ip=1 AND group_id=ANY($1::text[])`, groups)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

// XNodeDedicatedSquads returns every local dedicated-IP squad flag. X-Node
// remains authoritative for the squad identity and membership.
func (s *Store) XNodeDedicatedSquads(ctx context.Context) (map[string]bool, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT group_id FROM squad_product_overrides WHERE dedicated_ip=1 ORDER BY group_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}
