package extras4assetus

import (
	"github.com/crediterra/money"
	"github.com/sneat-co/sneat-core-modules/core/extra"
	"github.com/strongo/validation"
)

func init() {
	RegisterAssetExtraFactory(AssetExtraTypeDigitalAsset, func() AssetExtra {
		return new(AssetDigitalAssetExtra)
	})
}

var _ extra.Data = (*AssetDigitalAssetExtra)(nil)

// AssetDigitalAssetExtra is the typed extra for domain names / software
// licences / other digital assets (CategoryDigitalAsset). The kind (domain/
// software_license/digital_collectible) is carried by the asset's Type; this
// extra carries the registrar and the renewalDate that feeds renewals & the
// ReQuoter switch prompt, the same way AssetUtilityExtra does for utilities.
type AssetDigitalAssetExtra struct {
	Registrar string `json:"registrar,omitempty" firestore:"registrar,omitempty"`
	// Identifier is the domain name / account handle / licence key identifying
	// this specific digital asset.
	Identifier  string        `json:"identifier,omitempty" firestore:"identifier,omitempty"`
	RenewalDate string        `json:"renewalDate,omitempty" firestore:"renewalDate,omitempty"` // ISO "YYYY-MM-DD"
	AutoRenew   bool          `json:"autoRenew,omitempty" firestore:"autoRenew,omitempty"`
	RenewalCost *money.Amount `json:"renewalCost,omitempty" firestore:"renewalCost,omitempty"`
}

// RequiredFields implements extra.Data.
func (v *AssetDigitalAssetExtra) RequiredFields() []string { return nil }

// IndexedFields implements extra.Data.
func (v *AssetDigitalAssetExtra) IndexedFields() []string {
	return []string{"registrar", "identifier", "renewalDate"}
}

// GetBrief implements extra.Data.
func (v *AssetDigitalAssetExtra) GetBrief() extra.Data {
	return &AssetDigitalAssetExtra{
		Registrar:   v.Registrar,
		Identifier:  v.Identifier,
		RenewalDate: v.RenewalDate,
	}
}

// Validate implements extra.Data.
func (v *AssetDigitalAssetExtra) Validate() error {
	if err := validateOptionalDates(map[string]string{
		"renewalDate": v.RenewalDate,
	}); err != nil {
		return err
	}
	if v.RenewalCost != nil {
		if err := v.RenewalCost.Validate(); err != nil {
			return validation.NewErrBadRecordFieldValue("renewalCost", err.Error())
		}
	}
	return nil
}
