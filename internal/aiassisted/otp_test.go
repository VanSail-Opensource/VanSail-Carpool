package aiassisted

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
)

func TestOTPReplacementDeadlineAndSingleConsumer(t *testing.T) {
	service := New(nil)
	now := time.Now().UTC()
	service.now = func() time.Time { return now }
	owner := model.User{ID: "a", AccountGeneration: 3, AccountStatus: "active", OnboardingState: "complete"}
	old, err := service.IssueOTP(owner, "")
	if err != nil {
		t.Fatal(err)
	}
	code, err := service.IssueOTP(owner, "  my assistant  ")
	if err != nil || code.Code == old.Code || code.ExpiresAt.Sub(now) != 5*time.Minute {
		t.Fatal("replacement or deadline incorrect", err)
	}
	if _, err := service.consume(old.Code); !errors.Is(err, ErrCredential) {
		t.Fatal("old code survived replacement")
	}
	if _, err := New(nil).consume(code.Code); !errors.Is(err, ErrCredential) {
		t.Fatal("code survived process replacement")
	}
	var winners atomic.Int32
	var group sync.WaitGroup
	for i := 0; i < 16; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			ch, err := service.consume(code.Code)
			if err == nil {
				winners.Add(1)
				if ch.owner != owner.ID || ch.generation != 3 || ch.name != "my assistant" {
					t.Error("code lost owner, generation or name")
				}
			} else if !errors.Is(err, ErrCredential) {
				t.Error(err)
			}
		}()
	}
	group.Wait()
	if winners.Load() != 1 || len(service.codes) != 0 || len(service.owners) != 0 {
		t.Fatal("consumed code was not removed exactly once")
	}
	fresh, err := service.IssueOTP(owner, "")
	if err != nil {
		t.Fatal(err)
	}
	now = fresh.ExpiresAt
	if _, err := service.consume(fresh.Code); !errors.Is(err, ErrCredential) {
		t.Fatal("accepted code at exact expiry")
	}
}
