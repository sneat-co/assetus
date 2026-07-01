package extras4assetus

import (
	"github.com/crediterra/money"
	"github.com/sneat-co/sneat-core-modules/core/extra"
	"github.com/strongo/validation"
)

func init() {
	RegisterAssetExtraFactory(AssetExtraTypeValuable, func() AssetExtra {
		return new(AssetValuableExtra)
	})
}

var _ extra.Data = (*AssetValuableExtra)(nil)

// AssetValuableExtra is the typed extra for jewelry/valuables/collectibles
// (CategoryValuables). The kind (jewelry/watch/art/collectible/antique) is
// carried by the asset's Type, not this extra; here we carry the material and
// the appraisal — the two facts that make a valuable insurable/sellable.
type AssetValuableExtra struct {
	Material          string        `json:"material,omitempty" firestore:"material,omitempty"`
	AppraisedValue    *money.Amount `json:"appraisedValue,omitempty" firestore:"appraisedValue,omitempty"`
	AppraisalDate     string        `json:"appraisalDate,omitempty" firestore:"appraisalDate,omitempty"` // ISO "YYYY-MM-DD"
	CertificateNumber string        `json:"certificateNumber,omitempty" firestore:"certificateNumber,omitempty"`
	// InsuredValue is the amount the item is insured for, when it differs from
	// the appraised value (e.g. an insurer-imposed cap).
	InsuredValue *money.Amount `json:"insuredValue,omitempty" firestore:"insuredValue,omitempty"`
}

// RequiredFields implements extra.Data.
func (v *AssetValuableExtra) RequiredFields() []string { return nil }

// IndexedFields implements extra.Data.
func (v *AssetValuableExtra) IndexedFields() []string {
	return []string{"material", "appraisalDate", "certificateNumber"}
}

// GetBrief implements extra.Data.
func (v *AssetValuableExtra) GetBrief() extra.Data {
	return &AssetValuableExtra{
		Material:       v.Material,
		AppraisedValue: v.AppraisedValue,
		AppraisalDate:  v.AppraisalDate,
	}
}

// Validate implements extra.Data.
func (v *AssetValuableExtra) Validate() error {
	if err := validateOptionalDates(map[string]string{
		"appraisalDate": v.AppraisalDate,
	}); err != nil {
		return err
	}
	if v.AppraisedValue != nil {
		if err := v.AppraisedValue.Validate(); err != nil {
			return validation.NewErrBadRecordFieldValue("appraisedValue", err.Error())
		}
	}
	if v.InsuredValue != nil {
		if err := v.InsuredValue.Validate(); err != nil {
			return validation.NewErrBadRecordFieldValue("insuredValue", err.Error())
		}
	}
	return nil
}
