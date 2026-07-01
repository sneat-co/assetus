package const4assetus

import "testing"

func TestNewCategoriesAreValid(t *testing.T) {
	for _, c := range []Category{CategoryAppliances, CategoryUtility, CategoryElectronics} {
		if !IsValidCategory(c) {
			t.Errorf("category %q should be valid", c)
		}
	}
}

func TestNewSubtypesValidatePerCategory(t *testing.T) {
	ok := []struct {
		cat Category
		typ Type
	}{
		{CategoryAppliances, TypeApplianceBoiler},
		{CategoryAppliances, TypeApplianceWashingMachine},
		{CategoryElectronics, TypeElectronicsLaptop},
		{CategoryElectronics, TypeElectronicsPhone},
		{CategoryUtility, TypeUtilityElectricity},
		{CategoryUtility, TypeUtilityBroadband},
		{CategoryDocument, TypeDocumentWarranty},
		{CategoryDocument, TypeDocumentHomeInsurance},
		{CategoryDocument, TypeDocumentLifeInsurance},
	}
	for _, c := range ok {
		if err := ValidateType(c.cat, c.typ); err != nil {
			t.Errorf("ValidateType(%q, %q) = %v, want nil", c.cat, c.typ, err)
		}
	}
	// Cross-category subtypes are rejected.
	if err := ValidateType(CategoryDocument, TypeApplianceBoiler); err == nil {
		t.Error("appliance subtype should be rejected for a document")
	}
	if err := ValidateType(CategoryElectronics, TypeUtilityGas); err == nil {
		t.Error("utility subtype should be rejected for electronics")
	}
}
