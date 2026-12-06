package model

import "time"

// HourlyPolicy stores administrator terms for pay-by-hour time billing.
type HourlyPolicy struct {
	SalesEnabled    bool  `json:"salesEnabled"`
	ActivationHours int64 `json:"activationHours"`
}

// DefaultHourlyPolicy leaves sales and unconfigured prices disabled.
func DefaultHourlyPolicy() HourlyPolicy {
	return HourlyPolicy{ActivationHours: 168}
}

// HourlyPolicySnapshot binds a validated policy to its encrypted setting CAS.
type HourlyPolicySnapshot struct {
	Version string       `json:"version"`
	Policy  HourlyPolicy `json:"policy"`
}

// HourlyOffer does not change grandfathered fixed-term merchandising.
// RequiredHours is the minimum enable duration prepaid on activation; zero
// inherits ActivationHours. The existing setting and wire name retain their
// values, including inherited values, without introducing a second threshold.
type HourlyOffer struct {
	GroupID             string    `json:"groupId"`
	Enabled             bool      `json:"enabled"`
	RequiredHours       int64     `json:"requiredHours"`
	HourlyPriceTXBMinor int64     `json:"-"`
	HourlyPrice         Money     `json:"hourlyPrice"`
	Revision            int64     `json:"revision,string"`
	CreatedAt           time.Time `json:"createdAt"`
	UpdatedAt           time.Time `json:"updatedAt"`
}
