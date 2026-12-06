package model

import "time"

// HourlySquadView overlays one current native squad without mirroring its data.
type HourlySquadView struct {
	Offer           HourlyOffer       `json:"offer"`
	Squad           SquadProduct      `json:"squad"`
	Enrollment      *HourlyEnrollment `json:"enrollment"`
	Ready           bool              `json:"ready"`
	ReasonCode      string            `json:"reasonCode"`
	CooldownUntil   *time.Time        `json:"cooldownUntil"`
	RequiredBalance *Money            `json:"requiredBalance"`
}

// HourlyAccountView is owner-scoped and contains no native credentials.
type HourlyAccountView struct {
	Policy        HourlyPolicySnapshot `json:"policy"`
	Balance       Money                `json:"balance"`
	LegacyBlocked bool                 `json:"legacyBlocked"`
	Squads        []HourlySquadView    `json:"squads"`
}
