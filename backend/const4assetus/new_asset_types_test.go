package const4assetus

import "testing"

// TestValuablesAndDigitalAssetCategoriesAreValid covers the two categories
// added for jewelry/valuables and domain/digital assets.
func TestValuablesAndDigitalAssetCategoriesAreValid(t *testing.T) {
	for _, c := range []Category{CategoryValuables, CategoryDigitalAsset} {
		if !IsValidCategory(c) {
			t.Errorf("category %q should be valid", c)
		}
	}
}

func TestValuablesAndDigitalAssetSubtypesValidatePerCategory(t *testing.T) {
	ok := []struct {
		cat Category
		typ Type
	}{
		{CategoryValuables, TypeValuableJewelry},
		{CategoryValuables, TypeValuableWatch},
		{CategoryValuables, TypeValuableArt},
		{CategoryValuables, TypeValuableCollectible},
		{CategoryValuables, TypeValuableAntique},
		{CategoryValuables, TypeValuableOther},
		{CategoryDigitalAsset, TypeDigitalDomain},
		{CategoryDigitalAsset, TypeDigitalSoftwareLicense},
		{CategoryDigitalAsset, TypeDigitalCollectible},
		{CategoryDigitalAsset, TypeDigitalOther},
	}
	for _, c := range ok {
		if err := ValidateType(c.cat, c.typ); err != nil {
			t.Errorf("ValidateType(%q, %q) = %v, want nil", c.cat, c.typ, err)
		}
	}
	// Cross-category subtypes are rejected.
	if err := ValidateType(CategoryValuables, TypeDigitalDomain); err == nil {
		t.Error("digital-asset subtype should be rejected for valuables")
	}
	if err := ValidateType(CategoryDigitalAsset, TypeValuableJewelry); err == nil {
		t.Error("valuables subtype should be rejected for digital assets")
	}
	if err := ValidateType(CategoryVehicles, TypeValuableJewelry); err == nil {
		t.Error("valuables subtype should be rejected for vehicles")
	}
}

// TestBicycleRemainsValidSportsEquipmentSubtype guards the pre-existing
// sports_equipment/bicycle taxonomy entry (now getting its own typed extra +
// add-form) against regression.
func TestBicycleRemainsValidSportsEquipmentSubtype(t *testing.T) {
	if err := ValidateType(CategorySportsEquipment, TypeSportsBicycle); err != nil {
		t.Errorf("bicycle should remain valid for sports_equipment: %v", err)
	}
}
