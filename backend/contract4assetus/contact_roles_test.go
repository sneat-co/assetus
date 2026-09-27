package contract4assetus

import "testing"

func TestContactRolesAreCategoryAndSubtypeSpecific(t *testing.T) {
	tests := []struct {
		category, assetType, role string
	}{
		{category: "document", assetType: "passport", role: "holder"},
		{category: "document", assetType: "marriage_cert", role: "spouse"},
		{category: "document", assetType: "birth_cert", role: "parent"},
		{category: "document", assetType: "insurance", role: "insured"},
		{category: "vehicles", assetType: "car", role: "primary_driver"},
		{category: "electronics", assetType: "laptop", role: "user"},
	}
	for _, test := range tests {
		if err := ValidateContactRole(test.category, test.assetType, test.role); err != nil {
			t.Errorf("ValidateContactRole(%q, %q, %q): %v",
				test.category, test.assetType, test.role, err)
		}
	}
	if err := ValidateContactRole("document", "passport", "driver"); err == nil {
		t.Fatal("document accepted vehicle-only role")
	}
}
