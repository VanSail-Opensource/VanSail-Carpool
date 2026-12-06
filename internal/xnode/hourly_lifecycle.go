package xnode

import (
	"context"
	"errors"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
)

// Ordinary idle closure names its terminal enrollment and closes its period once
// no newer benefit appears under the shared users-row lock. Bare Purge is
// rejected: account cleanup requires admitted evidence and the durable cursor.
type HourlyLifecycleIntent struct {
	OwnerID, EnrollmentID                string
	CurrentGeneration, ThroughGeneration int64
	Purge, Resume                        bool
}

type hourlyLifecycleRepository interface {
	WithHourlyOwnerLifecycle(context.Context, HourlyLifecycleIntent, func() error) ([]HourlyPrincipal, bool, error)
}

func (s *Service) CloseHourlyOwnerIfIdle(ctx context.Context, owner string, generation int64, enrollment string) error {
	return s.closeHourlyOwner(ctx, HourlyLifecycleIntent{OwnerID: owner, CurrentGeneration: generation, ThroughGeneration: generation, EnrollmentID: enrollment})
}

func (s *Service) CloseHourlyOwnerForPurge(ctx context.Context, owner string, currentGeneration, throughGeneration int64, jobID string) error {
	return s.CloseAccountPeriods(ctx, model.AccountPurge{UserID: owner, Generation: currentGeneration, ThroughGeneration: throughGeneration}, jobID)
}

func (s *Service) closeHourlyOwner(ctx context.Context, intent HourlyLifecycleIntent) error {
	repo, ok := s.repo.(hourlyLifecycleRepository)
	if !ok {
		return ErrUnavailable
	}
	principals, _, err := repo.WithHourlyOwnerLifecycle(ctx, intent, nil)
	if err != nil {
		return err
	}
	var pending error
	for _, principal := range principals {
		if principal.PeriodID == "" {
			continue
		}
		period, e := s.repo.XNodePeriod(ctx, principal.PeriodID)
		if e == nil && period.ProxyUserID != principal.ProxyUserID {
			e = ErrConflict
		}
		if e == nil {
			e = s.closePeriod(ctx, period)
		}
		pending = errors.Join(pending, e)
	}
	return pending
}

func (s *Service) ResumeHourlyOwner(ctx context.Context, owner string, generation int64) error {
	repo, ok := s.repo.(hourlyLifecycleRepository)
	if !ok {
		return ErrUnavailable
	}
	_, resumed, err := repo.WithHourlyOwnerLifecycle(ctx, HourlyLifecycleIntent{OwnerID: owner, CurrentGeneration: generation, ThroughGeneration: generation, Resume: true}, nil)
	if err == nil && !resumed {
		return ErrConflict
	}
	return err
}
