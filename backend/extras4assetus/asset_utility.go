package extras4assetus

import (
	"github.com/crediterra/money"
	"github.com/sneat-co/sneat-core-modules/core/extra"
)

func init() {
	RegisterAssetExtraFactory(AssetExtraTypeUtility, func() AssetExtra {
		return new(AssetUtilityExtra)
	})
}

var _ extra.Data = (*AssetUtilityExtra)(nil)

// AssetUtilityExtra is the typed extra for a utility/service account or contract
// (electricity, gas, broadband, mobile, …). The service kind is the asset's
// Type (subtype); this carries the provider, account, tariff, cost and — the
// point — the renewalDate that drives renewals & the ReQuoter switch prompt.
type AssetUtilityExtra struct {
	Provider       string        `json:"provider,omitempty" firestore:"provider,omitempty"`
	AccountNumber  string        `json:"accountNumber,omitempty" firestore:"accountNumber,omitempty"`
	Tariff         string        `json:"tariff,omitempty" firestore:"tariff,omitempty"`
	MonthlyCost    *money.Amount `json:"monthlyCost,omitempty" firestore:"monthlyCost,omitempty"`
	RenewalDate    string        `json:"renewalDate,omitempty" firestore:"renewalDate,omitempty"`       // ISO "YYYY-MM-DD"
	ContractEndsOn string        `json:"contractEndsOn,omitempty" firestore:"contractEndsOn,omitempty"` // ISO
}

// RequiredFields implements extra.Data.
func (v *AssetUtilityExtra) RequiredFields() []string { return nil }

// IndexedFields implements extra.Data.
func (v *AssetUtilityExtra) IndexedFields() []string {
	return []string{"provider", "renewalDate", "contractEndsOn"}
}

// GetBrief implements extra.Data.
func (v *AssetUtilityExtra) GetBrief() extra.Data {
	return &AssetUtilityExtra{
		Provider:    v.Provider,
		Tariff:      v.Tariff,
		RenewalDate: v.RenewalDate,
	}
}

// Validate implements extra.Data.
func (v *AssetUtilityExtra) Validate() error {
	return validateOptionalDates(map[string]string{
		"renewalDate":    v.RenewalDate,
		"contractEndsOn": v.ContractEndsOn,
	})
}
