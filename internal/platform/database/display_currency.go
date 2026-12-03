package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/aiassisted"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
)

// SetDisplayCurrency saves one member-facing currency preference.
func (s *Store) SetDisplayCurrency(ctx context.Context, userID, currency string) (model.User, error) {
	save := func(q controlQueryer) (model.User, error) {
		user, err := scanUser(q.QueryRowContext(ctx, `UPDATE users SET display_currency=$1,updated_at=$2 WHERE id=$3 RETURNING `+userColumns, currency, stamp(time.Now().UTC()), userID))
		if err != nil {
			return model.User{}, fmt.Errorf("save display currency: %w", err)
		}
		return user, nil
	}
	if _, delegated := aiassisted.RequestDigest(ctx); !delegated {
		return save(s.db)
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return model.User{}, err
	}
	defer tx.Rollback()
	user, err := save(tx)
	if err != nil {
		return model.User{}, err
	}
	if err := checkAIAssistedWrite(ctx, tx, userID); err != nil {
		return model.User{}, err
	}
	if err := tx.Commit(); err != nil {
		return model.User{}, err
	}
	return user, nil
}
