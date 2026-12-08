package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/activity"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/platform/ids"
	"math"
	"strings"
	"time"
)

func (s *Store) retryAttempt_claimDailyActivity(ctx context.Context, userID, localDate, timezone string, minimumMinor, maximumMinor int64, boostCount int, rng activity.RandomSource, now time.Time) (activity.DailyCheckIn, error) {
	location, err := time.LoadLocation(timezone)
	if err != nil || minimumMinor < 0 || maximumMinor < minimumMinor || maximumMinor-minimumMinor == math.MaxInt64 || strings.TrimSpace(userID) == "" {
		return activity.DailyCheckIn{}, activity.ErrInvalidInput
	}
	if _, err := time.Parse(time.DateOnly, localDate); err != nil || now.In(location).Format(time.DateOnly) != localDate {
		return activity.DailyCheckIn{}, activity.ErrInvalidInput
	}

	now = now.UTC()
	var options *sql.TxOptions

	options = &sql.TxOptions{Isolation: sql.LevelReadCommitted}

	tx, err := s.db.BeginTx(ctx, options)
	if err != nil {
		return activity.DailyCheckIn{}, err
	}
	defer func() { _ = tx.Rollback() }()
	// Under READ COMMITTED, a waiting claimant sees the winner's receipt before
	// sampling. The balance lock also preserves debit/credit atomicity.

	if _, err = balanceTx(ctx, tx, userID); err != nil {
		return activity.DailyCheckIn{}, err
	}

	if existing, loadErr := dailyCheckInByDateTx(ctx, tx, userID, localDate); loadErr == nil {
		existing.AlreadyClaimed = true
		return existing, nil
	} else if !errors.Is(loadErr, ErrNotFound) {
		return activity.DailyCheckIn{}, loadErr
	}
	rewardMinor := minimumMinor
	if maximumMinor > minimumMinor {
		if rng == nil {
			return activity.DailyCheckIn{}, activity.ErrInvalidInput
		}
		offset, randomErr := rng.Int63n(maximumMinor - minimumMinor + 1)
		if randomErr != nil {
			return activity.DailyCheckIn{}, randomErr
		}
		rewardMinor += offset
	}
	baseMinor := rewardMinor
	rewardMinor, err = activity.BoostRewardMinor(rewardMinor, boostCount)
	if err != nil {
		return activity.DailyCheckIn{}, err
	}
	checkInID, err := ids.New()
	if err != nil {
		return activity.DailyCheckIn{}, err
	}
	balance, err := changeBalanceTx(ctx, tx, userID, rewardMinor, now)
	if err != nil {
		return activity.DailyCheckIn{}, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO activity_daily_checkins(id,user_id,local_date,timezone,reward_minor,balance_after_minor,created_at) VALUES($1,$2,$3,$4,$5,$6,$7)`,
		checkInID, userID, localDate, timezone, rewardMinor, balance, stamp(now))
	if err != nil {
		return activity.DailyCheckIn{}, fmt.Errorf("record daily activity: %w", err)
	}
	if _, err := insertLedgerTx(ctx, tx, userID, rewardMinor, balance, "activity_daily_checkin", checkInID, localDate, now); err != nil {
		return activity.DailyCheckIn{}, err
	}
	if err := tx.Commit(); err != nil {
		return activity.DailyCheckIn{}, err
	}
	claimed, err := s.dailyCheckInByID(ctx, checkInID)
	if err != nil {
		return activity.DailyCheckIn{}, err
	}
	claimed.BaseRewardMinor = baseMinor
	claimed.BoostCount = boostCount
	return claimed, nil
}
