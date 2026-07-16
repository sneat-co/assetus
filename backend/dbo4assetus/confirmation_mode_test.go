package dbo4assetus

import "testing"

// TestValidateConfirmationMode covers the accepted values ("", auto, manual)
// and rejection of out-of-set values.
func TestValidateConfirmationMode(t *testing.T) {
	for _, m := range []ConfirmationMode{"", ConfirmationModeAuto, ConfirmationModeManual} {
		if err := ValidateConfirmationMode(m); err != nil {
			t.Errorf("ValidateConfirmationMode(%q) = %v, want nil", m, err)
		}
	}
	for _, m := range []ConfirmationMode{"instant", "AUTO", "Manual", "none"} {
		if err := ValidateConfirmationMode(m); err == nil {
			t.Errorf("ValidateConfirmationMode(%q) = nil, want error", m)
		}
	}
}

// TestAssetBase_Validate_ConfirmationMode covers the AssetBase.Validate branch
// for the optional ConfirmationMode field.
func TestAssetBase_Validate_ConfirmationMode(t *testing.T) {
	a := validAssetBase()

	// Unset is valid.
	if err := a.Validate(); err != nil {
		t.Fatalf("valid base (unset mode): %v", err)
	}

	// auto and manual are valid.
	for _, m := range []ConfirmationMode{ConfirmationModeAuto, ConfirmationModeManual} {
		a.ConfirmationMode = m
		if err := a.Validate(); err != nil {
			t.Errorf("base with ConfirmationMode=%q: %v, want nil", m, err)
		}
	}

	// Out-of-set value is rejected.
	a.ConfirmationMode = "instant"
	if err := a.Validate(); err == nil {
		t.Error("base with ConfirmationMode=instant: expected error, got nil")
	}
}
