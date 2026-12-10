package database

import (
	"context"
	"testing"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/providerops"
)

func TestExpiredApprovedOutageKeepsExtensionsAndExecutableSync(t *testing.T) {
	t.Parallel()
	ctx, store := context.Background(), newTestStore(t)
	old := time.Date(2026, 9, 30, 12, 0, 0, 0, time.UTC)
	now := old.Add(8 * 24 * time.Hour)
	combo := saveTestCombo(t, store, "retained-compensation", 100, 30)
	squad := saveTestSquad(t, store, "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee", 10, true)
	actor := createTestUser(t, store, 31931)
	member, purchase := createAdminWorkflowPurchase(t, store, 31932, combo, old, squad.GroupID)
	legacy, _, err := store.CreateProviderOperation(ctx, providerops.CreateInput{
		ActorUserID: actor.ID, OwnerUserID: member.ID, Kind: providerops.KindLegacyOutageSync,
		IdempotencyKey: "legacy-approved", RequestFingerprint: "legacy-approved-fingerprint",
		Items: []providerops.ItemInput{{Key: member.ID, TargetType: "user", TargetID: member.ID}},
	}, old)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.DB().ExecContext(ctx, `UPDATE purchases SET valid_until=$1 WHERE id=$2`, stamp(purchase.ValidUntil.Add(17*time.Minute)), purchase.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = store.CompactAndPrune(ctx, now.Add(-7*24*time.Hour), now.Add(-24*time.Hour), now); err != nil {
		t.Fatal(err)
	}
	updated, err := store.PurchaseByID(ctx, purchase.ID)
	if err != nil || !updated.ValidUntil.Equal(purchase.ValidUntil.Add(17*time.Minute)) {
		t.Fatalf("extension changed=%+v,%v", updated, err)
	}
	operation, err := store.ProviderOperationByID(ctx, legacy.Receipt.ID)
	if err != nil || operation.Receipt.Status != string(providerops.StatusQueued) {
		t.Fatalf("sync operation=%+v,%v", operation, err)
	}
	items, err := store.ProviderOperationItems(ctx, operation.Receipt.ID)
	if err != nil || len(items) != 1 || items[0].TargetType != "user" {
		t.Fatalf("independent targets=%+v,%v", items, err)
	}
	var jobs int
	if err := store.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM outbox_jobs WHERE kind='provider_operation' AND (CASE ((payload)::jsonb #> '{operationId}')::text WHEN 'true' THEN '1' WHEN 'false' THEN '0' ELSE (payload)::jsonb #>> '{operationId}' END)=$1`, operation.Receipt.ID).Scan(&jobs); err != nil || jobs != 1 {
		t.Fatalf("sync job=%d,%v", jobs, err)
	}
}
