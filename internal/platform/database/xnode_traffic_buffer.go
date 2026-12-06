package database

import (
	"context"
	"database/sql"
	"errors"
	"math"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/xnode"
)

type nativeUsageKey struct {
	user               int64
	node, period, date string
}
type nativeUsageValue struct{ upload, download, weighted, remainder int64 }
type nativePeriodValue struct {
	owner                  int64
	status                 string
	used                   int64
	payg                   bool
	historyOwner, purchase string
	hourlyEnrollment       string
	hourlyOwner            string
	hourlyGeneration       int64
}

// These maps live only inside one serializable transaction. Financial/admission
// state is never cached between commits. Each report stages independently so a
// savepoint rollback cannot leave partial counters in Go memory.
type nativeTrafficBuffer struct {
	hourlyScopes map[hourlyUsageKey]hourlyUsageScope
	usageHistory usageMinutes
	paygHistory  paygNodeMinutes
	periods      map[string]nativePeriodValue
	daily        map[nativeUsageKey]nativeUsageValue
	known        map[nativeUsageKey]bool
	changed      map[nativeUsageKey]nativeUsageValue
	used         map[string]int64
}
type nativeReportBuffer struct {
	usageHistory usageMinutes
	paygHistory  paygNodeMinutes
	parent       *nativeTrafficBuffer
	daily        map[nativeUsageKey]nativeUsageValue
	used         map[string]int64
}

func (b *nativeTrafficBuffer) fork() *nativeReportBuffer {
	return &nativeReportBuffer{parent: b, daily: map[nativeUsageKey]nativeUsageValue{}, used: map[string]int64{}}
}
func (b *nativeReportBuffer) accept() {
	if len(b.usageHistory) > 0 && b.parent.usageHistory == nil {
		b.parent.usageHistory = usageMinutes{}
	}
	for key, value := range b.usageHistory {
		b.parent.usageHistory.add(key, value)
	}
	if len(b.paygHistory) > 0 && b.parent.paygHistory == nil {
		b.parent.paygHistory = paygNodeMinutes{}
	}
	for key, value := range b.paygHistory {
		b.parent.paygHistory.add(key, &value.upload, &value.download)
	}
	for key, value := range b.daily {
		b.parent.changed[key] = value
	}
	for period, bytes := range b.used {
		b.parent.used[period] += bytes
	}
}

func nativePeriodTx(ctx context.Context, tx *sql.Tx, b *nativeReportBuffer, id string) (nativePeriodValue, error) {
	if b != nil {
		value, exists := b.parent.periods[id]
		if !exists {
			return value, xnode.NewTrafficPeriodMissing(id)
		}
		return value, nil
	}
	var value nativePeriodValue
	err := tx.QueryRowContext(ctx, `SELECT p.proxy_user_id,p.status,p.used_bytes,EXISTS(SELECT 1 FROM xnode_payg_accounts a WHERE a.period_id=p.id),COALESCE(CASE WHEN i.user_id=c.user_id THEN c.user_id END,''),COALESCE(p.purchase_id,''),COALESCE(he.id,''),COALESCE(he.owner_id,''),COALESCE(he.account_generation,-1) FROM xnode_periods p LEFT JOIN purchases c ON c.id=p.purchase_id LEFT JOIN xnode_identities i ON i.proxy_user_id=p.proxy_user_id LEFT JOIN hourly_enrollments he ON he.period_id=p.id AND he.proxy_user_id=p.proxy_user_id WHERE p.id=$1`, id).Scan(&value.owner, &value.status, &value.used, &value.payg, &value.historyOwner, &value.purchase, &value.hourlyEnrollment, &value.hourlyOwner, &value.hourlyGeneration)
	if errors.Is(err, sql.ErrNoRows) {
		err = xnode.NewTrafficPeriodMissing(id)
	}
	return value, err
}

func nativeUsageTx(ctx context.Context, tx *sql.Tx, b *nativeReportBuffer, key nativeUsageKey) (nativeUsageValue, error) {
	if b != nil {
		if value, exists := b.daily[key]; exists {
			return value, nil
		}
		if value, exists := b.parent.changed[key]; exists {
			return value, nil
		}
		if b.parent.known[key] {
			return b.parent.daily[key], nil
		}
	}
	var value nativeUsageValue
	err := tx.QueryRowContext(ctx, `SELECT upload_bytes,download_bytes,weighted_bytes,weight_remainder FROM xnode_daily_usage WHERE proxy_user_id=$1 AND node_id=$2 AND period_id=$3 AND date=$4`, key.user, key.node, key.period, key.date).Scan(&value.upload, &value.download, &value.weighted, &value.remainder)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	if err == nil && b != nil {
		b.parent.daily[key], b.parent.known[key] = value, true
	}
	return value, err
}

func (b *nativeReportBuffer) stage(key nativeUsageKey, value nativeUsageValue, weighted int64) error {
	base := b.parent.periods[key.period].used
	prior := b.parent.used[key.period]
	local := b.used[key.period]
	if base > math.MaxInt64-prior || base+prior > math.MaxInt64-local || base+prior+local > math.MaxInt64-weighted {
		return xnode.ErrInvalid
	}
	b.daily[key] = value
	if weighted > 0 {
		b.used[key.period] = local + weighted
	}
	return nil
}
