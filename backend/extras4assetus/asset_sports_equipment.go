package extras4assetus

import (
	"slices"

	"github.com/sneat-co/sneat-core-modules/core/extra"
	"github.com/strongo/validation"
)

func init() {
	RegisterAssetExtraFactory(AssetExtraTypeSportsEquipment, func() AssetExtra {
		return new(AssetSportsEquipmentExtra)
	})
}

var _ extra.Data = (*AssetSportsEquipmentExtra)(nil)

// BicycleKind is the closed set of bicycle sub-kinds a bicycle-type sports
// asset can carry. Only meaningful when the asset's Type is
// const4assetus.TypeSportsBicycle.
type BicycleKind string

const (
	BicycleKindRoad     BicycleKind = "road"
	BicycleKindMountain BicycleKind = "mountain"
	BicycleKindEBike    BicycleKind = "e_bike"
	BicycleKindKids     BicycleKind = "kids"
	BicycleKindHybrid   BicycleKind = "hybrid"
	BicycleKindGravel   BicycleKind = "gravel"
	BicycleKindOther    BicycleKind = "other"
)

// BicycleKinds is the closed set of valid BicycleKind values.
var BicycleKinds = []BicycleKind{
	BicycleKindRoad, BicycleKindMountain, BicycleKindEBike,
	BicycleKindKids, BicycleKindHybrid, BicycleKindGravel, BicycleKindOther,
}

// AssetSportsEquipmentExtra is the typed extra for CategorySportsEquipment
// assets. It carries make/model/frame-or-serial-number for any sports gear
// item, plus the bicycle-specific BicycleKind (road/mountain/e-bike/kids/…)
// used when the asset's Type is "bicycle".
type AssetSportsEquipmentExtra struct {
	Make  string `json:"make,omitempty" firestore:"make,omitempty"`
	Model string `json:"model,omitempty" firestore:"model,omitempty"`
	// FrameNumber is the bicycle frame number / equipment serial number.
	FrameNumber string      `json:"frameNumber,omitempty" firestore:"frameNumber,omitempty"`
	BicycleKind BicycleKind `json:"bicycleKind,omitempty" firestore:"bicycleKind,omitempty"`
}

// RequiredFields implements extra.Data.
func (v *AssetSportsEquipmentExtra) RequiredFields() []string { return nil }

// IndexedFields implements extra.Data.
func (v *AssetSportsEquipmentExtra) IndexedFields() []string {
	return []string{"make", "model", "frameNumber"}
}

// GetBrief implements extra.Data.
func (v *AssetSportsEquipmentExtra) GetBrief() extra.Data {
	return &AssetSportsEquipmentExtra{
		Make:  v.Make,
		Model: v.Model,
	}
}

// Validate implements extra.Data.
func (v *AssetSportsEquipmentExtra) Validate() error {
	if v.BicycleKind != "" && !slices.Contains(BicycleKinds, v.BicycleKind) {
		return validation.NewErrBadRecordFieldValue("bicycleKind",
			"unknown bicycle kind: "+string(v.BicycleKind))
	}
	return nil
}
