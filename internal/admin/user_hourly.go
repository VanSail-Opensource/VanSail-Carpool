package admin

import (
	"context"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/platform/database"
)

// adminHourlyRepository is the optional store surface used only by the
// administrator hourly projection. Narrow assertion keeps existing test doubles
// compatible while the store remains the single accounting owner.
type adminHourlyRepository interface {
	UserByID(context.Context, string) (model.User, error)
	Balance(context.Context, string) (model.Money, error)
	ListAdminHourlyEnrollments(context.Context, string, int64) ([]database.AdminHourlyEnrollment, error)
}

// AdminHourlySquad is one administrator-visible enrollment without native
// credentials, proxy/period references, generations, or fingerprints. The
// enrollment ID is the safe target for the administrator disable endpoint.
type AdminHourlySquad struct {
	EnrollmentID  string      `json:"enrollmentId"`
	GroupID       string      `json:"groupId"`
	Name          string      `json:"name"`
	HourlyPrice   model.Money `json:"hourlyPrice"`
	OfferEnabled  bool        `json:"offerEnabled"`
	Status        string      `json:"status"`
	PaidThrough   *time.Time  `json:"paidThrough"`
	CooldownUntil *time.Time  `json:"cooldownUntil"`
	ActivatedAt   *time.Time  `json:"activatedAt"`
	DisabledAt    *time.Time  `json:"disabledAt"`
	CreatedAt     time.Time   `json:"createdAt"`
}

// AdminHourlyView is the owner-scoped administrator projection: policy, wallet,
// and every enrollment status.
type AdminHourlyView struct {
	Policy  model.HourlyPolicySnapshot `json:"policy"`
	Balance model.Money                `json:"balance"`
	Squads  []AdminHourlySquad         `json:"squads"`
}

// AdminHourly builds the projection from existing accounting reads without
// exposing credential material.
func (s *Service) AdminHourly(ctx context.Context, userID string) (AdminHourlyView, error) {
	repository, ok := s.repository.(adminHourlyRepository)
	if !ok || s.settings == nil {
		return AdminHourlyView{}, ErrHourlyPolicyUnavailable
	}
	user, err := repository.UserByID(ctx, userID)
	if err != nil {
		return AdminHourlyView{}, err
	}
	view := AdminHourlyView{Squads: []AdminHourlySquad{}}
	if view.Policy, err = s.settings.HourlyPolicy(ctx); err != nil {
		return AdminHourlyView{}, err
	}
	if err = model.ValidateHourlyPolicy(view.Policy.Policy); err != nil {
		return AdminHourlyView{}, ErrHourlyPolicyUnavailable
	}
	if view.Balance, err = repository.Balance(ctx, user.ID); err != nil {
		return AdminHourlyView{}, err
	}
	enrollments, err := repository.ListAdminHourlyEnrollments(ctx, user.ID, user.AccountGeneration)
	if err != nil {
		return AdminHourlyView{}, err
	}
	for _, item := range enrollments {
		view.Squads = append(view.Squads, AdminHourlySquad{EnrollmentID: item.EnrollmentID, GroupID: item.GroupID,
			Name: item.Name, HourlyPrice: model.TXBMoney(item.HourlyPriceTXBMinor), OfferEnabled: item.OfferEnabled,
			Status: item.Status, PaidThrough: item.PaidThrough, CooldownUntil: item.CooldownUntil,
			ActivatedAt: item.ActivatedAt, DisabledAt: item.DisabledAt, CreatedAt: item.CreatedAt})
	}
	return view, nil
}
