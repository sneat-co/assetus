package extras4assetus

import (
	"github.com/sneat-co/sneat-core-modules/core/extra"
)

func init() {
	RegisterAssetExtraFactory(AssetExtraTypeElectronics, func() AssetExtra {
		return new(AssetElectronicsExtra)
	})
}

var _ extra.Data = (*AssetElectronicsExtra)(nil)

// AssetElectronicsExtra is the typed extra for electronics (laptop, phone,
// camera, TV, …). serialNumber/imei matter for insurance & theft; the
// warrantyExpiresOn drives the renewal/replace prompt.
type AssetElectronicsExtra struct {
	Make              string `json:"make,omitempty" firestore:"make,omitempty"`
	Model             string `json:"model,omitempty" firestore:"model,omitempty"`
	SerialNumber      string `json:"serialNumber,omitempty" firestore:"serialNumber,omitempty"`
	Imei              string `json:"imei,omitempty" firestore:"imei,omitempty"`
	StorageCapacity   string `json:"storageCapacity,omitempty" firestore:"storageCapacity,omitempty"`
	WarrantyExpiresOn string `json:"warrantyExpiresOn,omitempty" firestore:"warrantyExpiresOn,omitempty"` // ISO "YYYY-MM-DD"
}

// RequiredFields implements extra.Data.
func (v *AssetElectronicsExtra) RequiredFields() []string { return nil }

// IndexedFields implements extra.Data.
func (v *AssetElectronicsExtra) IndexedFields() []string {
	return []string{"make", "model", "serialNumber", "imei", "warrantyExpiresOn"}
}

// GetBrief implements extra.Data.
func (v *AssetElectronicsExtra) GetBrief() extra.Data {
	return &AssetElectronicsExtra{
		Make:              v.Make,
		Model:             v.Model,
		SerialNumber:      v.SerialNumber,
		Imei:              v.Imei,
		WarrantyExpiresOn: v.WarrantyExpiresOn,
	}
}

// Validate implements extra.Data.
func (v *AssetElectronicsExtra) Validate() error {
	return validateOptionalDates(map[string]string{
		"warrantyExpiresOn": v.WarrantyExpiresOn,
	})
}
