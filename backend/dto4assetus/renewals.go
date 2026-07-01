package dto4assetus

import "github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"

// RenewalsRequest lists upcoming renewals across all asset types.
type RenewalsRequest struct {
	dto4spaceus.SpaceRequest
	WithinDays int `json:"withinDays"`
}

// Validate validates the request.
func (v RenewalsRequest) Validate() error {
	return v.SpaceRequest.Validate()
}

// RenewalPeriod is how often a renewal recurs. Insurance/utility/NCT/tax/service
// recur yearly; passport/warranty/one-off expiries are actioned "once". A
// Calendarius sync turns a yearly renewal into a recurring (yearly) happening.
type RenewalPeriod = string

const (
	RenewalPeriodOnce   RenewalPeriod = "once"
	RenewalPeriodYearly RenewalPeriod = "yearly"
)

// RenewalItem is one upcoming renewal/expiry derived from an asset.
type RenewalItem struct {
	AssetID   string        `json:"assetID"`
	AssetName string        `json:"assetName,omitempty"`
	Category  string        `json:"category,omitempty"`
	// Kind: insurance/home_insurance/life_insurance/warranty/nct/tax/service/
	// utility/contract/passport/driving_license/…
	Kind   string        `json:"kind"`
	DueOn  string        `json:"dueOn"` // ISO "YYYY-MM-DD"
	Period RenewalPeriod `json:"period"`
}

// RenewalsResponse returns upcoming renewals, soonest first. It is the source a
// Calendarius sync consumes to create renewal happenings.
type RenewalsResponse struct {
	Renewals []RenewalItem `json:"renewals"`
}
