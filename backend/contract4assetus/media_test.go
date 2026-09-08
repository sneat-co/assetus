// Copyright 2026 Sneat.app

package contract4assetus

import "testing"

func TestAssetImageTarget_UsesSpaceScopeAndGallerySlot(t *testing.T) {
	target := AssetImageTarget("space1", "asset1", "front")
	if err := ValidateAssetImageTarget(target, MediaRoleAttachment); err != nil {
		t.Fatalf("valid Assetus image target rejected: %v", err)
	}
	if target.ParentID != "front" {
		t.Errorf("ParentID = %q, want gallery slot front", target.ParentID)
	}
}

func TestValidateAssetImageTarget_RejectsNonGalleryAttachment(t *testing.T) {
	target := AssetImageTarget("space1", "asset1", "")
	if err := ValidateAssetImageTarget(target, MediaRoleAttachment); err == nil {
		t.Fatal("expected empty gallery slot to be rejected")
	}
	target = AssetImageTarget("space1", "asset1", "front")
	if err := ValidateAssetImageTarget(target, "avatar"); err == nil {
		t.Fatal("expected an Assetus avatar role to be rejected")
	}
}
