package httpapi

import "github.com/VanSail-Opensource/VanSail-Carpool/internal/model"

// Presence is part of a complete policy replacement. Missing/null fields must
// not silently clear activation bounds or pause offers.
type adminHourlyPolicyInput struct {
	Version *string `json:"version"`
	Policy  *struct {
		SalesEnabled    *bool  `json:"salesEnabled"`
		ActivationHours *int64 `json:"activationHours"`
	} `json:"policy"`
}

func (input adminHourlyPolicyInput) snapshot() (model.HourlyPolicySnapshot, bool) {
	p := input.Policy
	if input.Version == nil || p == nil || p.SalesEnabled == nil || p.ActivationHours == nil {
		return model.HourlyPolicySnapshot{}, false
	}
	return model.HourlyPolicySnapshot{Version: *input.Version, Policy: model.HourlyPolicy{
		SalesEnabled:    *p.SalesEnabled,
		ActivationHours: *p.ActivationHours,
	}}, true
}

type adminHourlyOfferInput struct {
	Revision            *int64 `json:"revision,string"`
	Enabled             *bool  `json:"enabled"`
	HourlyPriceTXBMinor *int64 `json:"hourlyPriceTXBMinor,string"`
	RequiredHours       *int64 `json:"requiredHours"`
}

func (input adminHourlyOfferInput) complete() bool {
	return input.Revision != nil && input.Enabled != nil && input.HourlyPriceTXBMinor != nil && input.RequiredHours != nil
}
