package database

import (
	"context"
	"testing"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
)

func TestCleanupBotEpochAndUnavailableFailClosed(t *testing.T) {
	ctx, s := context.Background(), newTestStore(t)
	u := createTestUser(t, s, 497621)
	at := time.Now().UTC().Truncate(time.Microsecond)
	p := cleanupTestProbe(t, s, u, at, false)
	if _, err := s.SetAccountCleanupBot(ctx, 0, at); err != nil {
		t.Fatal(err)
	}
	if r := cleanupTestComplete(t, s, p, model.AccountCleanupObservation{SendAction: "blocked", GetChat: "private"}, at); r.Accepted || r.Admitted {
		t.Fatal("unverified bot authorized evidence", r)
	}
	h, err := s.SetAccountCleanupBot(ctx, p.BotID+1, at)
	if err != nil || h.Epoch == p.Epoch {
		t.Fatal(h, err)
	}
	if r := cleanupTestComplete(t, s, p, model.AccountCleanupObservation{SendAction: "blocked", GetChat: "private"}, at); r.Accepted {
		t.Fatal("foreign bot evidence accepted", r)
	}
}

func TestCleanupCorrelatedUnknownSurgePausesAdmissionWithoutAccountFailures(t *testing.T) {
	ctx, s := context.Background(), newTestStore(t)
	at := time.Now().UTC().Truncate(time.Microsecond)
	for i := int64(0); i < 5; i++ {
		u := createTestUser(t, s, 497630+i)
		p := cleanupTestProbe(t, s, u, at, false)
		cleanupTestComplete(t, s, p, model.AccountCleanupObservation{SendAction: "unknown", GetChat: "unknown"}, at)
	}
	var paused bool
	var failures int
	if err := s.DB().QueryRowContext(ctx, `SELECT paused_until>$1 FROM account_cleanup_health`, at).Scan(&paused); err != nil || !paused {
		t.Fatal(paused, err)
	}
	if err := s.DB().QueryRowContext(ctx, `SELECT SUM(failure_count) FROM account_cleanup_checks`).Scan(&failures); err != nil || failures != 0 {
		t.Fatal("unknown surge became purge authorization", failures, err)
	}
}

func TestCleanupSameAccountCannotManufactureGlobalSurge(t *testing.T) {
	ctx, s := context.Background(), newTestStore(t)
	u := createTestUser(t, s, 497640)
	at := time.Now().UTC().Truncate(time.Microsecond)
	for i := 0; i < 6; i++ {
		now := at.Add(time.Duration(i) * time.Second)
		p := cleanupTestProbe(t, s, u, now, false)
		cleanupTestComplete(t, s, p, model.AccountCleanupObservation{SendAction: "unknown", GetChat: "unknown"}, now)
	}
	var checked int
	if err := s.DB().QueryRowContext(ctx, `SELECT checked_count FROM account_cleanup_health`).Scan(&checked); err != nil || checked != 1 {
		t.Fatal(checked, err)
	}
}

func TestCleanupRepeatFailuresDoNotPauseOrDiluteRealSurge(t *testing.T) {
	ctx, s := context.Background(), newTestStore(t)
	surgeAt := time.Now().UTC().Truncate(time.Microsecond)
	later := surgeAt.Add(-25 * time.Hour)
	start := later.Add(-26 * time.Hour)
	blocked := model.AccountCleanupObservation{SendAction: "blocked", GetChat: "private"}
	users := make([]model.User, 5)
	for i := range users {
		users[i] = createTestUser(t, s, 497680+int64(i))
		at := start.Add(time.Duration(i) * 20 * time.Minute)
		cleanupTestComplete(t, s, cleanupTestProbe(t, s, users[i], at, false), blocked, at)
	}
	var beforeWindow time.Time
	var beforeChecked, beforeUnhealthy int
	if err := s.DB().QueryRowContext(ctx, `SELECT window_start,checked_count,unhealthy_count FROM account_cleanup_health`).Scan(&beforeWindow, &beforeChecked, &beforeUnhealthy); err != nil {
		t.Fatal(err)
	}
	for _, u := range users {
		cleanupTestComplete(t, s, cleanupTestProbe(t, s, u, later, false), blocked, later)
	}
	var afterWindow time.Time
	var afterChecked, afterUnhealthy int
	var paused bool
	if err := s.DB().QueryRowContext(ctx, `SELECT window_start,checked_count,unhealthy_count,COALESCE(paused_until>$1,false) FROM account_cleanup_health`, later).Scan(&afterWindow, &afterChecked, &afterUnhealthy, &paused); err != nil || paused || !afterWindow.Equal(beforeWindow) || afterChecked != beforeChecked || afterUnhealthy != beforeUnhealthy {
		t.Fatal(afterWindow, afterChecked, afterUnhealthy, paused, err)
	}
	for _, u := range users {
		cleanupTestComplete(t, s, cleanupTestProbe(t, s, u, surgeAt, false), blocked, surgeAt)
	}
	for i := int64(0); i < 3; i++ {
		u := createTestUser(t, s, 497690+i)
		cleanupTestComplete(t, s, cleanupTestProbe(t, s, u, surgeAt, false), model.AccountCleanupObservation{SendAction: "unknown", GetChat: "unknown"}, surgeAt)
	}
	if err := s.DB().QueryRowContext(ctx, `SELECT checked_count,unhealthy_count,COALESCE(paused_until>$1,false) FROM account_cleanup_health`, surgeAt).Scan(&afterChecked, &afterUnhealthy, &paused); err != nil || paused || afterChecked != 3 || afterUnhealthy != 3 {
		t.Fatal("repeat failures polluted surge window", afterChecked, afterUnhealthy, paused, err)
	}
}

func TestCleanupNeverStartedUnreachableDoesNotVoteButPriorReachableDoes(t *testing.T) {
	ctx, s := context.Background(), newTestStore(t)
	at := time.Now().UTC().Truncate(time.Microsecond).Add(-20 * time.Minute)
	unreachable := model.AccountCleanupObservation{SendAction: "unreachable", GetChat: "unreachable"}
	for i := int64(0); i < 5; i++ {
		u := createTestUser(t, s, 497700+i)
		cleanupTestComplete(t, s, cleanupTestProbe(t, s, u, at, false), unreachable, at)
	}
	var checked, unhealthy, failures int
	var paused bool
	if err := s.DB().QueryRowContext(ctx, `SELECT checked_count,unhealthy_count,COALESCE(paused_until>$1,false) FROM account_cleanup_health`, at).Scan(&checked, &unhealthy, &paused); err != nil || paused || checked != 0 || unhealthy != 0 {
		t.Fatal(checked, unhealthy, paused, err)
	}
	if err := s.DB().QueryRowContext(ctx, `SELECT SUM(failure_count) FROM account_cleanup_checks`).Scan(&failures); err != nil || failures != 0 {
		t.Fatal(failures, err)
	}
	started := createTestUser(t, s, 497710)
	cleanupTestComplete(t, s, cleanupTestProbe(t, s, started, at, false), model.AccountCleanupObservation{SendAction: "reachable", GetChat: "private"}, at)
	later := at.Add(15 * time.Minute)
	cleanupTestComplete(t, s, cleanupTestProbe(t, s, started, later, false), unreachable, later)
	if err := s.DB().QueryRowContext(ctx, `SELECT checked_count,unhealthy_count FROM account_cleanup_health`).Scan(&checked, &unhealthy); err != nil || checked != 1 || unhealthy != 1 {
		t.Fatal(checked, unhealthy, err)
	}
}

func TestCleanupMatureFinalBacklogAdmitsWithoutSelfPause(t *testing.T) {
	ctx, s := context.Background(), newTestStore(t)
	end := time.Now().UTC().Truncate(time.Microsecond)
	base := end.Add(-7*24*time.Hour - 2*time.Hour)
	blocked := model.AccountCleanupObservation{SendAction: "blocked", GetChat: "private"}
	users := make([]model.User, 5)
	for i := range users {
		users[i] = createTestUser(t, s, 497720+int64(i))
	}
	for _, delta := range []time.Duration{0, 24 * time.Hour, 7 * 24 * time.Hour} {
		for i, u := range users {
			at := base.Add(delta + time.Duration(i)*20*time.Minute)
			cleanupTestComplete(t, s, cleanupTestProbe(t, s, u, at, false), blocked, at)
		}
	}
	for _, u := range users {
		r := cleanupTestComplete(t, s, cleanupTestProbe(t, s, u, end, true), blocked, end)
		if !r.Admitted || r.Generation != 1 {
			t.Fatal("backlogged candidate failed final admission", r)
		}
	}
	var paused bool
	if err := s.DB().QueryRowContext(ctx, `SELECT COALESCE(paused_until>$1,false) FROM account_cleanup_health`, end).Scan(&paused); err != nil || paused {
		t.Fatal("final backlog tripped pause", paused, err)
	}
}

func TestCleanupNewQualifyingFailureSurgeStillPauses(t *testing.T) {
	ctx, s := context.Background(), newTestStore(t)
	at := time.Now().UTC().Truncate(time.Microsecond)
	blocked := model.AccountCleanupObservation{SendAction: "blocked", GetChat: "private"}
	for i := int64(0); i < 5; i++ {
		u := createTestUser(t, s, 497730+i)
		cleanupTestComplete(t, s, cleanupTestProbe(t, s, u, at, false), blocked, at)
	}
	var paused bool
	var checked, unhealthy int
	if err := s.DB().QueryRowContext(ctx, `SELECT checked_count,unhealthy_count,COALESCE(paused_until>$1,false) FROM account_cleanup_health`, at).Scan(&checked, &unhealthy, &paused); err != nil || !paused || checked != 5 || unhealthy != 5 {
		t.Fatal(checked, unhealthy, paused, err)
	}
}
