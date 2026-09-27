package extras4assetus

import (
	"testing"

	"github.com/crediterra/money"
	"github.com/sneat-co/sneat-core-modules/core/extra"
)

func TestValuableExtra(t *testing.T) {
	v := &AssetValuableExtra{
		Material:          "gold",
		AppraisedValue:    &money.Amount{Currency: "USD", Value: 500000},
		AppraisalDate:     "2026-01-15",
		CertificateNumber: "CERT-1",
	}
	if err := v.Validate(); err != nil {
		t.Fatalf("valid valuable rejected: %v", err)
	}
	if bad := (&AssetValuableExtra{AppraisalDate: "nope"}).Validate(); bad == nil {
		t.Error("invalid appraisalDate should be rejected")
	}
	if bad := (&AssetValuableExtra{AppraisedValue: &money.Amount{Value: 1}}).Validate(); bad == nil {
		t.Error("appraisedValue with no currency should be rejected")
	}
	idx := v.IndexedFields()
	if !contains(idx, "material") || !contains(idx, "appraisalDate") {
		t.Errorf("valuable IndexedFields missing keys: %v", idx)
	}
	brief := v.GetBrief().(*AssetValuableExtra)
	if brief.Material != "gold" {
		t.Errorf("valuable brief dropped material: %+v", brief)
	}
}

func TestDigitalAssetExtra(t *testing.T) {
	d := &AssetDigitalAssetExtra{
		Registrar:   "Namecheap",
		Identifier:  "example.com",
		RenewalDate: "2027-05-01",
		AutoRenew:   true,
		RenewalCost: &money.Amount{Currency: "EUR", Value: 1500},
	}
	if err := d.Validate(); err != nil {
		t.Fatalf("valid digital asset rejected: %v", err)
	}
	if bad := (&AssetDigitalAssetExtra{RenewalDate: "nope"}).Validate(); bad == nil {
		t.Error("invalid renewalDate should be rejected")
	}
	idx := d.IndexedFields()
	if !contains(idx, "registrar") || !contains(idx, "identifier") || !contains(idx, "renewalDate") {
		t.Errorf("digital asset IndexedFields missing keys: %v", idx)
	}
	brief := d.GetBrief().(*AssetDigitalAssetExtra)
	if brief.Registrar != "Namecheap" || brief.Identifier != "example.com" {
		t.Errorf("digital asset brief dropped registrar/identifier: %+v", brief)
	}
}

func TestSportsEquipmentExtra(t *testing.T) {
	s := &AssetSportsEquipmentExtra{
		Make: "Trek", Model: "Domane", FrameNumber: "FR-123",
		BicycleKind: BicycleKindRoad,
	}
	if err := s.Validate(); err != nil {
		t.Fatalf("valid sports-equipment extra rejected: %v", err)
	}
	if bad := (&AssetSportsEquipmentExtra{BicycleKind: "unicycle"}).Validate(); bad == nil {
		t.Error("unknown bicycleKind should be rejected")
	}
	idx := s.IndexedFields()
	if !contains(idx, "frameNumber") {
		t.Errorf("sports-equipment IndexedFields missing frameNumber: %v", idx)
	}
}

func TestVehicleExtraBoatFields(t *testing.T) {
	v := &AssetVehicleExtra{
		WithMakeModelRegNumberFields: WithMakeModelRegNumberFields{
			WithMakeModelFields: WithMakeModelFields{Make: "Beneteau", Model: "Oceanis"},
		},
		LengthM:          12.5,
		HullOrTailNumber: "HIN-12345",
	}
	if err := v.Validate(); err != nil {
		t.Fatalf("valid boat vehicle extra rejected: %v", err)
	}
	if bad := (&AssetVehicleExtra{
		WithMakeModelRegNumberFields: WithMakeModelRegNumberFields{
			WithMakeModelFields: WithMakeModelFields{Make: "Beneteau", Model: "Oceanis"},
		},
		LengthM: -1,
	}).Validate(); bad == nil {
		t.Error("negative lengthM should be rejected")
	}
}

func TestExtras_RequiredFieldsAndBriefs(t *testing.T) {
	if rf := (&AssetApplianceExtra{}).RequiredFields(); rf != nil {
		t.Errorf("expected nil RequiredFields, got %v", rf)
	}
	if rf := (&AssetDigitalAssetExtra{}).RequiredFields(); rf != nil {
		t.Errorf("expected nil RequiredFields, got %v", rf)
	}
	elec := &AssetElectronicsExtra{Make: "Apple", Model: "MacBook", SerialNumber: "123", Imei: "456", WarrantyExpiresOn: "2027-01-01"}
	if rf := elec.RequiredFields(); rf != nil {
		t.Errorf("expected nil RequiredFields, got %v", rf)
	}
	elecBrief := elec.GetBrief().(*AssetElectronicsExtra)
	if elecBrief.Make != "Apple" || elecBrief.Model != "MacBook" {
		t.Errorf("unexpected elec brief: %+v", elecBrief)
	}
	sports := &AssetSportsEquipmentExtra{Make: "Trek", Model: "Domane"}
	if rf := sports.RequiredFields(); rf != nil {
		t.Errorf("expected nil RequiredFields, got %v", rf)
	}
	sportsBrief := sports.GetBrief().(*AssetSportsEquipmentExtra)
	if sportsBrief.Make != "Trek" || sportsBrief.Model != "Domane" {
		t.Errorf("unexpected sports brief: %+v", sportsBrief)
	}
	if rf := (&AssetUtilityExtra{}).RequiredFields(); rf != nil {
		t.Errorf("expected nil RequiredFields, got %v", rf)
	}
	if rf := (&AssetValuableExtra{}).RequiredFields(); rf != nil {
		t.Errorf("expected nil RequiredFields, got %v", rf)
	}
}

func TestExtras_ValidationErrors(t *testing.T) {
	if bad := (&AssetValuableExtra{InsuredValue: &money.Amount{Currency: "invalid"}}).Validate(); bad == nil {
		t.Error("insuredValue with invalid currency should be rejected")
	}
	if bad := (&AssetDigitalAssetExtra{RenewalCost: &money.Amount{Currency: "invalid"}}).Validate(); bad == nil {
		t.Error("renewalCost with invalid currency should be rejected")
	}
}

func TestNewAssetExtra_AllTypes(t *testing.T) {
	types := []extra.Type{
		AssetExtraTypeDigitalAsset,
		AssetExtraTypeSportsEquipment,
		AssetExtraTypeValuable,
		AssetExtraTypeVehicle,
		AssetExtraTypeDwelling,
		AssetExtraTypeDocument,
		AssetExtraTypeAppliance,
		AssetExtraTypeElectronics,
		AssetExtraTypeUtility,
	}
	for _, typ := range types {
		if ex := NewAssetExtra(typ); ex == nil {
			t.Errorf("NewAssetExtra(%q) returned nil", typ)
		}
		if d := extra.NewExtraData(typ); d == nil {
			t.Errorf("extra.NewExtraData(%q) returned nil", typ)
		}
	}
}

