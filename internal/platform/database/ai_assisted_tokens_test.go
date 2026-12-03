package database

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/aiassisted"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/preferences"
)

func aiTestUser(t *testing.T, store *Store, id int64) model.User {
	t.Helper()
	user := createTestUser(t, store, id)
	if _, err := store.db.Exec(`UPDATE users SET onboarding_state='complete' WHERE id=$1`, user.ID); err != nil {
		t.Fatal(err)
	}
	user.OnboardingState = "complete"
	return user
}

func aiTestGrant(t *testing.T, service *aiassisted.Service, user model.User) aiassisted.Issued {
	t.Helper()
	code, err := service.IssueOTP(user, "test assistant")
	if err != nil {
		t.Fatal(err)
	}
	grant, err := service.Exchange(context.Background(), code.Code)
	if err != nil {
		t.Fatal(err)
	}
	return grant
}

func TestAIAssistedOwnerAndRotationBoundary(t *testing.T) {
	ctx, store := context.Background(), newTestStore(t)
	owner, other := aiTestUser(t, store, 81781), aiTestUser(t, store, 81782)
	service := aiassisted.New(store)
	first := aiTestGrant(t, service, owner)
	var stored []byte
	if err := store.db.QueryRow(`SELECT token_hash FROM ai_assisted_tokens WHERE id=$1`, first.Item.ID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256([]byte(first.Token))
	if !bytes.Equal(stored, hash[:]) || first.Item.ExpiresAt.Sub(first.Item.CreatedAt) != 24*time.Hour {
		t.Fatal("unexpected verifier or expiry")
	}
	// Normal process restart preserves the grant. Ownership is resolved by the store.
	service = aiassisted.New(store)
	principal, err := service.Authenticate(ctx, first.Token)
	if err != nil || principal.User.ID != owner.ID {
		t.Fatal("owner mapping", err)
	}
	if items, err := service.List(ctx, other); err != nil || len(items) != 0 {
		t.Fatal("foreign token listed", err)
	}
	if err := service.Revoke(ctx, other, first.Item.ID); err != nil {
		t.Fatal(err)
	}
	oldRequest := principal.Bind(ctx)
	if _, err := store.SetDisplayCurrency(oldRequest, other.ID, "CNY"); !errors.Is(err, aiassisted.ErrCredential) {
		t.Fatal("foreign member write admitted", err)
	}
	type attempt struct {
		issued aiassisted.Issued
		err    error
	}
	results := make(chan attempt, 6)
	for i := 0; i < cap(results); i++ {
		go func() {
			issued, err := service.Renew(ctx, first.Token)
			results <- attempt{issued, err}
		}()
	}
	var renewed aiassisted.Issued
	var successes int
	for i := 0; i < cap(results); i++ {
		result := <-results
		if result.err == nil {
			successes++
			renewed = result.issued
		} else if !errors.Is(result.err, aiassisted.ErrCredential) {
			t.Fatal(result.err)
		}
	}
	if successes != 1 || renewed.Item.ID != first.Item.ID || renewed.Item.RenewedAt == nil || renewed.Item.ExpiresAt.Sub(*renewed.Item.RenewedAt) != 24*time.Hour {
		t.Fatal("renewal was not single-winner and bounded")
	}
	if _, err := service.Authenticate(ctx, first.Token); !errors.Is(err, aiassisted.ErrCredential) {
		t.Fatal("rotated secret accepted", err)
	}
	if _, err := store.SetDisplayCurrency(oldRequest, owner.ID, "CNY"); !errors.Is(err, aiassisted.ErrCredential) {
		t.Fatal("rotated in-flight currency write accepted", err)
	}
	active, err := service.Authenticate(ctx, renewed.Token)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Revoke(ctx, owner, first.Item.ID); err != nil {
		t.Fatal(err)
	}
	show := false
	if _, err := store.UpdateUserPreferences(active.Bind(ctx), owner.ID, preferences.Patch{IncludeNodePrices: &show}, time.Now()); !errors.Is(err, aiassisted.ErrCredential) {
		t.Fatal("revoked in-flight preference write accepted", err)
	}
	snapshot, err := store.UserPreferences(ctx, owner.ID)
	if err != nil || !snapshot.IncludeNodePrices {
		t.Fatal("revoked patch changed stored preferences", err)
	}
	var count int
	if err := store.db.QueryRow(`SELECT count(*) FROM ai_assisted_tokens`).Scan(&count); err != nil || count != 0 {
		t.Fatal("revoked token was not physically deleted", count, err)
	}
}

func TestAIAssistedExpiryAndAccountGeneration(t *testing.T) {
	ctx, store := context.Background(), newTestStore(t)
	user := aiTestUser(t, store, 81783)
	service := aiassisted.New(store)
	issued := aiTestGrant(t, service, user)
	// Give a persisted grant a near deadline and start a fresh process's worker.
	_, err := store.db.Exec(`UPDATE ai_assisted_tokens SET expires_at=statement_timestamp()+interval '200 milliseconds',
		created_at=statement_timestamp()+interval '200 milliseconds'-interval '24 hours' WHERE id=$1`, issued.Item.ID)
	if err != nil {
		t.Fatal(err)
	}
	workerCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() { defer close(done); aiassisted.New(store).RunExpiry(workerCtx, slog.Default()) }()
	defer func() { cancel(); <-done }()
	end := time.Now().Add(5 * time.Second)
	for {
		var count int
		if err = store.db.QueryRow(`SELECT count(*) FROM ai_assisted_tokens WHERE id=$1`, issued.Item.ID).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count == 0 {
			break
		}
		if time.Now().After(end) {
			t.Fatal("idle grant survived its deadline")
		}
		time.Sleep(10 * time.Millisecond)
	}
	next := aiTestGrant(t, service, user)
	if _, err = store.db.Exec(`UPDATE ai_assisted_tokens SET expires_at=statement_timestamp()-interval '1 second',
		created_at=statement_timestamp()-interval '1 second'-interval '24 hours' WHERE id=$1`, next.Item.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = service.Authenticate(ctx, next.Token); !errors.Is(err, aiassisted.ErrCredential) {
		t.Fatal("expired grant authenticated before physical cleanup", err)
	}
	if _, err = service.Renew(ctx, next.Token); !errors.Is(err, aiassisted.ErrCredential) {
		t.Fatal("expired grant renewed", err)
	}
	live := aiTestGrant(t, service, user)
	code, err := service.IssueOTP(user, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.db.Exec(`UPDATE users SET account_generation=account_generation+1 WHERE id=$1`, user.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = service.Authenticate(ctx, live.Token); !errors.Is(err, aiassisted.ErrCredential) {
		t.Fatal("old account generation kept token", err)
	}
	if _, err = service.Exchange(ctx, code.Code); !errors.Is(err, aiassisted.ErrCredential) {
		t.Fatal("old account generation minted grant", err)
	}
}
