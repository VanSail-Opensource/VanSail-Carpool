package model

import "time"

const (
	HourlyPreparing        = "preparing"
	HourlyActive           = "active"
	HourlyFundingSuspended = "funding_suspended"
	HourlyDisabled         = "disabled"
	HourlyClosed           = "closed"
)

// HourlyEnrollment owns one principal/period for one explicit activation.
type HourlyEnrollment struct {
	ID                string     `json:"id"`
	OwnerID           string     `json:"-"`
	AccountGeneration int64      `json:"-"`
	GroupID           string     `json:"groupId"`
	ActivationKey     string     `json:"-"`
	Fingerprint       string     `json:"-"`
	Status            string     `json:"status"`
	ActivatedAt       *time.Time `json:"activatedAt"`
	PaidThrough       *time.Time `json:"paidThrough"`
	DisabledAt        *time.Time `json:"disabledAt"`
	CooldownUntil     *time.Time `json:"cooldownUntil"`
	ProxyUserID       int64      `json:"-"`
	PeriodID          string     `json:"-"`
	CreatedAt         time.Time  `json:"createdAt"`
	UpdatedAt         time.Time  `json:"updatedAt"`
}

// HourlySettlement records an immutable purchased interval. MinimumHours is
// positive only for the initial minimum enable prepayment; zero retains the
// ordinary UTC-hour settlement semantics and all historical receipts.
type HourlySettlement struct {
	ID                  string    `json:"id"`
	EnrollmentID        string    `json:"enrollmentId"`
	HourStart           time.Time `json:"hourStart"`
	ChargedFrom         time.Time `json:"chargedFrom"`
	PaidUntil           time.Time `json:"paidUntil"`
	HourlyPriceTXBMinor int64     `json:"-"`
	ChargedTXBMinor     int64     `json:"-"`
	HourlyPrice         Money     `json:"hourlyPrice"`
	Charged             Money     `json:"charged"`
	OfferRevision       int64     `json:"offerRevision,string"`
	PolicyVersion       string    `json:"-"`
	LedgerID            string    `json:"-"`
	CreatedAt           time.Time `json:"createdAt"`
	MinimumHours        int64     `json:"-"`
}
