package database

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
)

func TestHourlyActivationAndConcurrentWalletSpendingCannotOverdraw(t *testing.T) {
	t.Parallel()
	s, policy, input := hourlyBillingFixture(t)
	prepared := prepareHourlyBillingFixture(t, s, input, policy)
	minimum, err := model.HourlyActivationMinimum(policy.Policy, 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	start, committed, spent := make(chan struct{}), make(chan error, 1), make(chan error, 1)
	go func() {
		<-start
		_, err := s.CommitHourlyActivation(ctx, prepared, policy, time.Now())
		committed <- err
	}()
	go func() {
		<-start
		_, err := s.DeductBalance(ctx, input.OwnerID, 100000, "concurrent-hourly-spend", "fixture", time.Now())
		spent <- err
	}()
	close(start)
	commitErr, spendErr := <-committed, <-spent
	if commitErr == nil {
		if !errors.Is(spendErr, ErrInsufficientBalance) || hourlyBillingBalance(t, s, input.OwnerID) != 100000-minimum {
			t.Fatalf("spending ignored already-paid minimum: commit=%v spend=%v", commitErr, spendErr)
		}
	} else if spendErr == nil {
		if !errors.Is(commitErr, ErrInsufficientBalance) || hourlyBillingBalance(t, s, input.OwnerID) != 0 {
			t.Fatalf("activation ignored concurrent wallet spend: commit=%v spend=%v", commitErr, spendErr)
		}
	} else {
		t.Fatalf("neither valid serialized spend succeeded: commit=%v spend=%v", commitErr, spendErr)
	}
}
