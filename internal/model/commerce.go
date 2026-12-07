package model

import (
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/squadprofile"
)

// Money is a currency amount encoded without JSON floating point.
type Money struct {
	Currency string `json:"currency"`
	Minor    string `json:"minor"`
	Display  string `json:"display"`
}

// SquadProduct enriches an upstream Proxy internal squad with customer-facing catalog data.
type SquadProduct struct {
	PricingDecision        *PricingDecision      `json:"pricingDecision,omitempty"`
	PAYGState              string                `json:"paygState,omitempty"`
	BillingMode            string                `json:"billingMode,omitempty"`
	PAYGPriceTXBMinor      int64                 `json:"-"`
	PAYGPrice              *Money                `json:"paygPrice,omitempty"`
	ID                     string                `json:"id"`
	GroupID                string                `json:"groupId"`
	Name                   string                `json:"name"`
	Description            string                `json:"description"`
	Features               squadprofile.Features `json:"features"`
	Profile                *squadprofile.Profile `json:"profile"`
	PriceTXBMinor          int64                 `json:"-"`
	Price                  Money                 `json:"price"`
	Visible                bool                  `json:"visible"`
	UpstreamPresent        bool                  `json:"upstreamPresent"`
	DedicatedIP            bool                  `json:"dedicatedIp"`
	StockLimit             *int                  `json:"stockLimit"`
	StockRemaining         *int                  `json:"stockRemaining"`
	StockHeldByCurrentUser bool                  `json:"stockHeldByCurrentUser"`
	ActivationRequired     bool                  `json:"activationRequired"`
	AccessibleNodes        []CatalogNode         `json:"accessibleNodes"`
	CreatedAt              time.Time             `json:"createdAt"`
	UpdatedAt              time.Time             `json:"updatedAt"`
}

// Combo is a time-limited traffic entitlement and its included squads.
type Combo struct {
	Features        squadprofile.Features `json:"features"`
	PricingDecision *PricingDecision      `json:"pricingDecision,omitempty"`

	IPLookupQuota     *int           `json:"ipLookupQuota"`
	ID                string         `json:"id"`
	Name              string         `json:"name"`
	Description       string         `json:"description"`
	PriceTXBMinor     int64          `json:"-"`
	Price             Money          `json:"price"`
	ValidityDays      int            `json:"validityDays"`
	TrafficLimitBytes int64          `json:"-"`
	TrafficLimit      string         `json:"trafficLimitBytes"`
	ResetStrategy     string         `json:"resetStrategy"`
	Active            bool           `json:"active"`
	IncludedSquads    []SquadProduct `json:"includedSquads"`
	CreatedAt         time.Time      `json:"createdAt"`
	UpdatedAt         time.Time      `json:"updatedAt"`
}

// Purchase represents an active, queued, or historical combo term.
type Purchase struct {
	ID                        string    `json:"id"`
	UserID                    string    `json:"-"`
	ComboID                   string    `json:"comboId"`
	ComboName                 string    `json:"comboName"`
	PriceTXBMinor             int64     `json:"-"`
	Price                     Money     `json:"price"`
	GrossPriceTXBMinor        int64     `json:"-"`
	GrossPrice                Money     `json:"grossPrice"`
	CoreGrossTXBMinor         int64     `json:"-"`
	CouponDiscountTXBMinor    int64     `json:"-"`
	CouponDiscount            Money     `json:"couponDiscount"`
	CouponGrantID             *string   `json:"couponGrantId"`
	ValidFrom                 time.Time `json:"validFrom"`
	ValidUntil                time.Time `json:"validUntil"`
	Status                    string    `json:"status"`
	AutoRenewEnabled          bool      `json:"autoRenewEnabled"`
	RecurringDiscountAttached bool      `json:"-"`
	TrafficLimitBytes         int64     `json:"-"`
	TrafficLimit              string    `json:"trafficLimitBytes"`
	ResetStrategy             string    `json:"resetStrategy"`
	PurchasedTermSeconds      *int64    `json:"-"`
	SquadUUIDs                []string  `json:"squadUuids"`
	CreatedAt                 time.Time `json:"createdAt"`
	UpdatedAt                 time.Time `json:"updatedAt"`
}

// CatalogNode is the display-only node identity and compatibility metadata used
// by the member dashboard.
type CatalogNode struct {
	UUID                  string   `json:"uuid"`
	Name                  string   `json:"name"`
	CountryCode           string   `json:"countryCode"`
	ConsumptionMultiplier float64  `json:"consumptionMultiplier"`
	ProviderName          *string  `json:"providerName"`
	ActiveInboundUUIDs    []string `json:"-"`
	ProviderFaviconURL    *string  `json:"-"`
}

// Catalog is the complete customer-visible catalog snapshot.
type Catalog struct {
	AutoRenewalBlockedUntil *time.Time     `json:"autoRenewalBlockedUntil"`
	Combos                  []Combo        `json:"combos"`
	Addons                  []SquadProduct `json:"addons"`
	Nodes                   []CatalogNode  `json:"nodes"`
}

// PurchaseQuote is a server-priced, non-mutating checkout preview.
type PurchaseQuote struct {
	RequiresQuoteVersion bool             `json:"-"`
	QuoteVersion         string           `json:"quoteVersion"`
	QuoteValidUntil      time.Time        `json:"quoteValidUntil"`
	PricingDecision      *PricingDecision `json:"pricingDecision,omitempty"`
	RenewalDecision      *PricingDecision `json:"renewalDecision,omitempty"`
	ComboID              string           `json:"comboId"`
	ComboName            string           `json:"comboName"`
	GrossPriceTXBMinor   int64            `json:"-"`
	DiscountTXBMinor     int64            `json:"-"`
	NetPriceTXBMinor     int64            `json:"-"`
	GrossPrice           Money            `json:"grossPrice"`
	Discount             Money            `json:"discount"`
	NetPrice             Money            `json:"netPrice"`
	EffectiveAt          time.Time        `json:"effectiveAt"`
	ExpiresAt            time.Time        `json:"expiresAt"`
	Queued               bool             `json:"queued"`
	AddonSquadUUIDs      []string         `json:"addonSquadUuids"`
	AccessibleNodes      []ProxyNode      `json:"accessibleNodes"`
}
