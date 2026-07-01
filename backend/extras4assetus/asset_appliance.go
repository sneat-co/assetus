package extras4assetus

import (
	"github.com/sneat-co/sneat-core-modules/core/extra"
)

func init() {
	RegisterAssetExtraFactory(AssetExtraTypeAppliance, func() AssetExtra {
		return new(AssetApplianceExtra)
	})
}

var _ extra.Data = (*AssetApplianceExtra)(nil)

// AssetApplianceExtra is the typed extra for appliance assets (boiler, washing
// machine, HVAC, …). It carries the identity + service/warranty dates that feed
// the maintenance schedule and renewals: nextServiceDue and warrantyExpiresOn.
type AssetApplianceExtra struct {
	Make              string `json:"make,omitempty" firestore:"make,omitempty"`
	Model             string `json:"model,omitempty" firestore:"model,omitempty"`
	SerialNumber      string `json:"serialNumber,omitempty" firestore:"serialNumber,omitempty"`
	InstalledOn       string `json:"installedOn,omitempty" firestore:"installedOn,omitempty"`             // ISO "YYYY-MM-DD"
	WarrantyExpiresOn string `json:"warrantyExpiresOn,omitempty" firestore:"warrantyExpiresOn,omitempty"` // ISO
	NextServiceDue    string `json:"nextServiceDue,omitempty" firestore:"nextServiceDue,omitempty"`       // ISO
	EnergyRating      string `json:"energyRating,omitempty" firestore:"energyRating,omitempty"`
}

// RequiredFields implements extra.Data.
func (v *AssetApplianceExtra) RequiredFields() []string { return nil }

// IndexedFields implements extra.Data.
func (v *AssetApplianceExtra) IndexedFields() []string {
	return []string{"make", "model", "serialNumber", "warrantyExpiresOn", "nextServiceDue"}
}

// GetBrief implements extra.Data.
func (v *AssetApplianceExtra) GetBrief() extra.Data {
	return &AssetApplianceExtra{
		Make:              v.Make,
		Model:             v.Model,
		SerialNumber:      v.SerialNumber,
		WarrantyExpiresOn: v.WarrantyExpiresOn,
		NextServiceDue:    v.NextServiceDue,
	}
}

// Validate implements extra.Data.
func (v *AssetApplianceExtra) Validate() error {
	return validateOptionalDates(map[string]string{
		"installedOn":       v.InstalledOn,
		"warrantyExpiresOn": v.WarrantyExpiresOn,
		"nextServiceDue":    v.NextServiceDue,
	})
}
