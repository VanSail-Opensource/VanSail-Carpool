package accounts

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
)

type purgeFixture struct {
	target            *model.AccountPurge
	closeErr          error
	completed, closed int
}

func (f *purgeFixture) AccountPurge(context.Context, string, int64) (*model.AccountPurge, error) {
	return f.target, nil
}
func (f *purgeFixture) CompleteAccountPurge(context.Context, string, int64, time.Time) error {
	f.completed++
	f.target = nil
	return nil
}
func (f *purgeFixture) AccountCleanupAdmissionValid(context.Context, string, int64, time.Time) (bool, error) {
	return true, nil
}
func (f *purgeFixture) AccountCleanupAdmissionReason(context.Context, string, int64, time.Time) (string, error) {
	return "", nil
}
func (f *purgeFixture) AccountPurgeDependency(context.Context, string, int64, time.Time) (string, error) {
	return "", nil
}
func (f *purgeFixture) FenceAccountPurge(context.Context, string, int64, time.Time) error {
	return nil
}
func (f *purgeFixture) CloseAccountPeriods(context.Context, model.AccountPurge, string) error {
	f.closed++
	return f.closeErr
}

func TestPurgeWorkerWaitsForReliableCleanupBeforeCompleting(t *testing.T) {
	for _, test := range []struct {
		name             string
		busy, nativeFail bool
	}{
		{name: "success"}, {name: "earlier mutation", busy: true},
		{name: "native accounting pending", nativeFail: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := &purgeFixture{target: &model.AccountPurge{UserID: "member", Generation: 1, Busy: test.busy}}
			if test.nativeFail {
				f.closeErr = errors.New("offline journal")
			}
			w := PurgeWorker{Repository: f, Native: f}
			job := model.OutboxJob{ID: "purge-job", Payload: `{"userId":"member","generation":1}`}
			err := w.HandleOutbox(context.Background(), job)
			if test.name == "success" {
				if err != nil || f.completed != 1 || f.closed != 1 {
					t.Fatal(f, err)
				}
				if err = w.HandleOutbox(context.Background(), job); err != nil || f.completed != 1 || f.closed != 1 {
					t.Fatal("cleanup replayed", err)
				}
			} else if err == nil || f.completed != 0 {
				t.Fatal("incomplete cleanup declared complete", f, err)
			}
			if test.busy && f.closed != 0 {
				t.Fatal("native journal closure overtook pending work")
			}
		})
	}
}
