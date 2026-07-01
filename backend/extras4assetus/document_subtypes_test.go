package extras4assetus

import (
	"testing"

	"github.com/sneat-co/assetus/backend/const4assetus"
)

func TestPassportAndLicenceRequireMandatoryExpiry(t *testing.T) {
	for _, dt := range []const4assetus.Type{
		const4assetus.TypeDocumentPassport,
		const4assetus.TypeDocumentDrivingLicense,
	} {
		def, ok := DocTypeSchema(dt)
		if !ok {
			t.Fatalf("no schema for %q", dt)
		}
		if def.Fields.ValidTill == nil || !def.Fields.ValidTill.Required {
			t.Errorf("%q must require validTill (mandatory expiry)", dt)
		}
		// And validation rejects a doc of that type without an expiry.
		bad := &AssetDocumentExtra{DocType: dt, Number: "N-1"}
		if err := bad.Validate(); err == nil {
			t.Errorf("%q without expiresOn should be rejected", dt)
		}
	}
}

func TestNewDocumentSchemas(t *testing.T) {
	// warranty: validTill required (renewal), no number required.
	if def, ok := DocTypeSchema(const4assetus.TypeDocumentWarranty); !ok ||
		def.Fields.ValidTill == nil || !def.Fields.ValidTill.Required {
		t.Error("warranty must require validTill")
	}
	// home insurance: number + validTill required.
	if def, ok := DocTypeSchema(const4assetus.TypeDocumentHomeInsurance); !ok ||
		def.Fields.Number == nil || !def.Fields.Number.Required ||
		def.Fields.ValidTill == nil || !def.Fields.ValidTill.Required {
		t.Error("home_insurance must require number + validTill")
	}
	// life insurance: number required, no mandatory validity.
	def, ok := DocTypeSchema(const4assetus.TypeDocumentLifeInsurance)
	if !ok || def.Fields.Number == nil || !def.Fields.Number.Required {
		t.Error("life_insurance must require number")
	}
	if def.Fields.ValidTill != nil && def.Fields.ValidTill.Required {
		t.Error("life_insurance must NOT require validTill (whole-life has no end)")
	}
}

func TestWarrantyValidate(t *testing.T) {
	good := &AssetDocumentExtra{
		DocType:       const4assetus.TypeDocumentWarranty,
		ExpiresOn:     "2030-01-01",
		CoversAssetID: "laptop1",
	}
	if err := good.Validate(); err != nil {
		t.Errorf("valid warranty rejected: %v", err)
	}
	bad := &AssetDocumentExtra{DocType: const4assetus.TypeDocumentWarranty}
	if err := bad.Validate(); err == nil {
		t.Error("warranty without validity (expiresOn) should be rejected")
	}
}

func TestCoveredAssetIDFallsBackToInsured(t *testing.T) {
	if got := (&AssetDocumentExtra{CoversAssetID: "a1"}).CoveredAssetID(); got != "a1" {
		t.Errorf("CoveredAssetID = %q, want a1", got)
	}
	if got := (&AssetDocumentExtra{InsuredAssetID: "a2"}).CoveredAssetID(); got != "a2" {
		t.Errorf("CoveredAssetID fallback = %q, want a2", got)
	}
	if got := (&AssetDocumentExtra{CoversAssetID: "a1", InsuredAssetID: "a2"}).CoveredAssetID(); got != "a1" {
		t.Errorf("CoveredAssetID = %q, want a1 (coversAssetID preferred)", got)
	}
}
