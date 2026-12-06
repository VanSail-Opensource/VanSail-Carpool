package database

import "context"

func (s *Store) HostNameOverrides(ctx context.Context, user string) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT host_id,name FROM user_host_names WHERE user_id=$1`, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var id, name string
		if err = rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		out[id] = name
	}
	return out, rows.Err()
}

func (s *Store) SaveHostNameOverride(ctx context.Context, user, host, name string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if name == "" {
		_, err = tx.ExecContext(ctx, `DELETE FROM user_host_names WHERE user_id=$1 AND host_id=$2`, user, host)
	} else {
		_, err = tx.ExecContext(ctx, `INSERT INTO user_host_names(user_id,host_id,name) VALUES($1,$2,$3) ON CONFLICT(user_id,host_id) DO UPDATE SET name=excluded.name`, user, host, name)
	}
	if err != nil {
		return err
	}
	// A delegated rename must still hold its exact bearer at commit time.
	if err = checkAIAssistedWrite(ctx, tx, user); err != nil {
		return err
	}
	return tx.Commit()
}
