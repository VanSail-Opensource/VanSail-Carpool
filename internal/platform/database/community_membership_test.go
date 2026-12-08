package database

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCommunityMembershipUpdatesOnlyObservedSpace(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := newTestStore(t)
	user := createTestUser(t, store, 22005)
	for _, step := range []struct {
		space                  string
		joined, group, channel bool
	}{
		{space: "group", joined: true, group: true},
		{space: "channel", joined: true, group: true, channel: true},
		{space: "group", joined: false, channel: true},
		{space: "channel", joined: false},
	} {
		updated, err := store.UpdateCommunityMembership(ctx, user.ID, step.space, step.joined)
		if err != nil || updated.GroupJoined != step.group || updated.ChannelJoined != step.channel || updated.OnboardingState != "intro" {
			t.Fatalf("UpdateCommunityMembership(%q, %t) = (%+v, %v)", step.space, step.joined, updated, err)
		}
	}
	if _, err := store.UpdateCommunityMembership(ctx, user.ID, "group_joined", true); !errors.Is(err, ErrConflict) {
		t.Fatalf("unrecognized space = %v, want conflict", err)
	}
	current, err := store.UserByID(ctx, user.ID)
	if err != nil || current.GroupJoined || current.ChannelJoined || current.OnboardingState != "intro" {
		t.Fatalf("invalid space changed membership: (%+v, %v)", current, err)
	}
	if _, err := store.UpdateCommunityMembership(ctx, "missing-user", "group", true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing user = %v, want not found", err)
	}
}

func TestCommunityMembershipPersistsFactsWithoutOnboardingTransition(t *testing.T) {
	t.Parallel()

	store := newTestStore(t)
	user := createTestUser(t, store, 22003)
	updated, err := store.UpdateMembership(context.Background(), user.ID, true, true)
	if err != nil || updated.OnboardingState != "intro" || !updated.GroupJoined || !updated.ChannelJoined {
		t.Fatalf("UpdateMembership() = (%+v, %v)", updated, err)
	}
}

func TestHasPaidTrafficPreservesReturningMemberEvidence(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	store := newTestStore(t)
	user := createTestUser(t, store, 22006)
	if paid, err := store.HasPaidTraffic(ctx, user.ID, user.AccountGeneration); err != nil || paid {
		t.Fatalf("new member paid traffic = %t, %v", paid, err)
	}
	combo := saveTestCombo(t, store, "returning-member", 100, 30)
	now := time.Date(2026, 8, 31, 12, 0, 0, 0, time.UTC)
	if _, err := store.AdjustBalance(ctx, user.ID, 500, "returning-member", "test credit", now); err != nil {
		t.Fatal(err)
	}
	purchase, err := store.CreatePurchase(ctx, PurchaseInput{UserID: user.ID, ComboID: combo.ID, IdempotencyKey: "returning-member"}, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.DB().ExecContext(ctx, `UPDATE purchases SET valid_until=$1 WHERE id=$2`, stamp(now.Add(-time.Hour)), purchase.ID); err != nil {
		t.Fatal(err)
	}
	if paid, err := store.HasPaidTraffic(ctx, user.ID, user.AccountGeneration); err != nil || !paid {
		t.Fatalf("expired purchase lost paid traffic evidence: %t, %v", paid, err)
	}
	if _, err := store.HasPaidTraffic(ctx, " ", 0); !errors.Is(err, ErrConflict) {
		t.Fatalf("empty user = %v, want conflict", err)
	}
}

func TestHasActiveComboUsesStrictCurrentActiveWindow(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	store := newTestStore(t)
	user := createTestUser(t, store, 22004)
	combo := saveTestCombo(t, store, "community-window", 0, 30)
	now := time.Date(2026, 8, 31, 12, 0, 0, 0, time.UTC)
	purchase, err := store.CreatePurchase(ctx, PurchaseInput{UserID: user.ID, ComboID: combo.ID, IdempotencyKey: "community-window"}, now)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name   string
		status string
		from   time.Time
		until  time.Time
		want   bool
	}{
		{name: "active at inclusive start", status: "active", from: now, until: now.Add(time.Hour), want: true},
		{name: "activating denied", status: "activating", from: now.Add(-time.Hour), until: now.Add(time.Hour)},
		{name: "queued denied", status: "queued", from: now.Add(-time.Hour), until: now.Add(time.Hour)},
		{name: "future denied", status: "active", from: now.Add(time.Second), until: now.Add(time.Hour)},
		{name: "expiry boundary denied", status: "active", from: now.Add(-time.Hour), until: now},
	} {
		test := test
		t.Run(test.name, func(t *testing.T) {
			if _, err := store.DB().ExecContext(ctx, `UPDATE purchases SET status=$1,valid_from=$2,valid_until=$3 WHERE id=$4`, test.status, stamp(test.from), stamp(test.until), purchase.ID); err != nil {
				t.Fatal(err)
			}
			got, err := store.HasActiveCombo(ctx, user.ID, now)
			if err != nil || got != test.want {
				t.Fatalf("HasActiveCombo() = (%t, %v), want %t", got, err, test.want)
			}
		})
	}
}

func TestHasActiveComboHonorsAnyMemberTXBConsumption(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	store := newTestStore(t)
	now := time.Date(2026, 8, 31, 12, 0, 0, 0, time.UTC)

	// Paid combo user remains eligible even after combo expires.
	paidUser := createTestUser(t, store, 22011)
	combo := saveTestCombo(t, store, "paid-expiry", 100, 30)
	if _, err := store.AdjustBalance(ctx, paidUser.ID, 500, "paid-expiry-credit", "credit", now); err != nil {
		t.Fatal(err)
	}
	purchase, err := store.CreatePurchase(ctx, PurchaseInput{UserID: paidUser.ID, ComboID: combo.ID, IdempotencyKey: "paid-expiry"}, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.DB().ExecContext(ctx, `UPDATE purchases SET status='expired',valid_until=$1 WHERE id=$2`, stamp(now.Add(-time.Hour)), purchase.ID); err != nil {
		t.Fatal(err)
	}
	if ok, err := store.HasActiveCombo(ctx, paidUser.ID, now); err != nil || !ok {
		t.Fatalf("expired paid combo user lost eligibility: %t %v", ok, err)
	}

	// Non-traffic TXB spend (e.g. hourly_charge, ip_lookup, activity_bet_stake) unlocks full access.
	for index, kind := range []string{"hourly_charge", "ip_lookup", "activity_bet_stake"} {
		spender := createTestUser(t, store, 22020+int64(index))
		tx, err := store.DB().BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := insertLedgerTx(ctx, tx, spender.ID, -50, 450, kind, "ref-"+kind, "", now); err != nil {
			_ = tx.Rollback()
			t.Fatal(err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
		if ok, err := store.HasActiveCombo(ctx, spender.ID, now); err != nil || !ok {
			t.Fatalf("%s spender denied activeCombo: %t %v", kind, ok, err)
		}
		if paid, err := store.HasPaidTraffic(ctx, spender.ID, spender.AccountGeneration); err != nil || !paid {
			t.Fatalf("%s spender denied paidTraffic: %t %v", kind, paid, err)
		}
		snap, err := store.UserPreferenceSnapshot(ctx, spender.ID, now)
		if err != nil || !snap.ActiveCombo || !snap.ShowAroundTX || !snap.ShowActivity {
			t.Fatalf("%s spender preference snapshot = %+v, %v", kind, snap, err)
		}
	}

	// Non-consumption debits must NOT unlock eligibility.
	for index, kind := range []string{"admin_adjustment", "payment_reversal", "account_closure", "telegram_deduct", "activity_raffle_reserve"} {
		nonSpender := createTestUser(t, store, 22040+int64(index))
		tx, err := store.DB().BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := insertLedgerTx(ctx, tx, nonSpender.ID, -50, 0, kind, "ref-"+kind, "", now); err != nil {
			_ = tx.Rollback()
			t.Fatal(err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
		if ok, err := store.HasActiveCombo(ctx, nonSpender.ID, now); err != nil || ok {
			t.Fatalf("%s wrongly unlocked eligibility: %t %v", kind, ok, err)
		}
	}
}
