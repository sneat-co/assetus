package botservice4assetus

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/contract4assetus"
	"github.com/sneat-co/assetus/backend/dbo4assetus"
	"github.com/sneat-co/assetus/backend/extras4assetus"
	"github.com/sneat-co/sneat-core-modules/core/extra"
	"github.com/sneat-co/sneat-ext-contracts/contactus/contract4contactus"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
)

func stringPointer(value string) *string { return &value }
func intPointer(value int) *int          { return &value }

func testAssetBase(category const4assetus.Category, assetType const4assetus.Type) dbo4assetus.AssetBase {
	return dbo4assetus.AssetBase{
		Name: "Asset", Category: category, Type: assetType,
		Condition: const4assetus.ConditionGood,
		Status:    const4assetus.StatusActive, Visibility: const4assetus.VisibilityPrivate,
	}
}

func setTestExtra(t *testing.T, asset *dbo4assetus.AssetDbo, extraType extra.Type, value extra.Data) {
	t.Helper()
	if err := asset.SetExtra(extraType, value); err != nil {
		t.Fatal(err)
	}
}

func TestApplyAssetPatchAndProjectionCoversTypedCategories(t *testing.T) {
	tests := []struct {
		name     string
		asset    *dbo4assetus.AssetDbo
		patch    contract4assetus.AssetPatch
		assert   func(*testing.T, contract4assetus.Asset)
		preserve func(*testing.T, *dbo4assetus.AssetDbo)
	}{
		{
			name: "document",
			asset: &dbo4assetus.AssetDbo{AssetBase: testAssetBase(
				const4assetus.CategoryDocument, const4assetus.TypeDocumentPassport,
			)},
			patch: contract4assetus.AssetPatch{
				Name: stringPointer("  Passport  "), Description: stringPointer("  Identity document  "),
				Condition: stringPointer("excellent"), Notes: stringPointer("  Safe  "),
				Type: stringPointer("passport"), CountryID: stringPointer("ie"),
				YearOfBuild: intPointer(2024), Identifier: stringPointer("P1"),
				IssuedBy: stringPointer("DFA"), IssuedOn: stringPointer("2024-01-01"),
				EffectiveFrom: stringPointer("2024-01-02"), ExpiresOn: stringPointer("2034-01-01"),
			},
			assert: func(t *testing.T, got contract4assetus.Asset) {
				if got.Name != "Passport" || got.Description != "Identity document" ||
					got.Condition != "excellent" || got.Notes != "Safe" ||
					got.Metadata.CountryID != "IE" || got.Metadata.YearOfBuild != 2024 ||
					got.Metadata.Identifier != "P1" || got.Metadata.IssuedBy != "DFA" ||
					got.Metadata.IssuedOn != "2024-01-01" ||
					got.Metadata.EffectiveFrom != "2024-01-02" ||
					got.Metadata.ExpiresOn != "2034-01-01" {
					t.Fatalf("document projection = %#v", got)
				}
			},
		},
		{
			name: "vehicle",
			asset: func() *dbo4assetus.AssetDbo {
				asset := &dbo4assetus.AssetDbo{AssetBase: testAssetBase(
					const4assetus.CategoryVehicles, const4assetus.TypeVehicleCar,
				)}
				setTestExtra(t, asset, extras4assetus.AssetExtraTypeVehicle, &extras4assetus.AssetVehicleExtra{
					LengthM: 4.8,
				})
				return asset
			}(),
			patch: contract4assetus.AssetPatch{
				Identifier: stringPointer("241-D-1"), Make: stringPointer("Tesla"),
				Model: stringPointer("Model 3"), VIN: stringPointer("VIN1"),
				WarrantyExpiresOn: stringPointer("2028-01-01"),
				NextServiceDue:    stringPointer("2027-01-01"),
				TaxExpires:        stringPointer("2027-02-01"),
				InspectionDue:     stringPointer("2028-02-01"),
			},
			assert: func(t *testing.T, got contract4assetus.Asset) {
				if got.Metadata.Identifier != "241-D-1" || got.Metadata.Make != "Tesla" ||
					got.Metadata.Model != "Model 3" || got.Metadata.VIN != "VIN1" ||
					got.Metadata.WarrantyExpiresOn != "2028-01-01" ||
					got.Metadata.NextServiceDue != "2027-01-01" ||
					got.Metadata.TaxExpires != "2027-02-01" ||
					got.Metadata.InspectionDue != "2028-02-01" {
					t.Fatalf("vehicle projection = %#v", got.Metadata)
				}
			},
			preserve: func(t *testing.T, asset *dbo4assetus.AssetDbo) {
				value, _ := asset.GetExtraData()
				if value.(*extras4assetus.AssetVehicleExtra).LengthM != 4.8 {
					t.Fatal("vehicle update lost unmanaged length")
				}
			},
		},
		{
			name: "electronics",
			asset: func() *dbo4assetus.AssetDbo {
				asset := &dbo4assetus.AssetDbo{AssetBase: testAssetBase(
					const4assetus.CategoryElectronics, const4assetus.TypeElectronicsPhone,
				)}
				setTestExtra(t, asset, extras4assetus.AssetExtraTypeElectronics, &extras4assetus.AssetElectronicsExtra{
					StorageCapacity: "512 GB",
				})
				return asset
			}(),
			patch: contract4assetus.AssetPatch{
				Make: stringPointer("Apple"), Model: stringPointer("iPhone"),
				SerialNumber: stringPointer("SERIAL"), IMEI: stringPointer("IMEI"),
				WarrantyExpiresOn: stringPointer("2028-01-01"),
			},
			assert: func(t *testing.T, got contract4assetus.Asset) {
				if got.Metadata.Make != "Apple" || got.Metadata.Model != "iPhone" ||
					got.Metadata.SerialNumber != "SERIAL" || got.Metadata.IMEI != "IMEI" ||
					got.Metadata.WarrantyExpiresOn != "2028-01-01" {
					t.Fatalf("electronics projection = %#v", got.Metadata)
				}
			},
			preserve: func(t *testing.T, asset *dbo4assetus.AssetDbo) {
				value, _ := asset.GetExtraData()
				if value.(*extras4assetus.AssetElectronicsExtra).StorageCapacity != "512 GB" {
					t.Fatal("electronics update lost storage capacity")
				}
			},
		},
		{
			name: "appliance",
			asset: func() *dbo4assetus.AssetDbo {
				asset := &dbo4assetus.AssetDbo{AssetBase: testAssetBase(
					const4assetus.CategoryAppliances, const4assetus.TypeApplianceFridge,
				)}
				setTestExtra(t, asset, extras4assetus.AssetExtraTypeAppliance, &extras4assetus.AssetApplianceExtra{
					EnergyRating: "A",
				})
				return asset
			}(),
			patch: contract4assetus.AssetPatch{
				Make: stringPointer("Bosch"), Model: stringPointer("Series 8"),
				SerialNumber: stringPointer("SERIAL"), InstalledOn: stringPointer("2026-01-01"),
				WarrantyExpiresOn: stringPointer("2030-01-01"),
				NextServiceDue:    stringPointer("2027-01-01"),
			},
			assert: func(t *testing.T, got contract4assetus.Asset) {
				if got.Metadata.Make != "Bosch" || got.Metadata.Model != "Series 8" ||
					got.Metadata.SerialNumber != "SERIAL" ||
					got.Metadata.InstalledOn != "2026-01-01" ||
					got.Metadata.WarrantyExpiresOn != "2030-01-01" ||
					got.Metadata.NextServiceDue != "2027-01-01" {
					t.Fatalf("appliance projection = %#v", got.Metadata)
				}
			},
			preserve: func(t *testing.T, asset *dbo4assetus.AssetDbo) {
				value, _ := asset.GetExtraData()
				if value.(*extras4assetus.AssetApplianceExtra).EnergyRating != "A" {
					t.Fatal("appliance update lost energy rating")
				}
			},
		},
		{
			name: "sports equipment",
			asset: func() *dbo4assetus.AssetDbo {
				asset := &dbo4assetus.AssetDbo{AssetBase: testAssetBase(
					const4assetus.CategorySportsEquipment, const4assetus.TypeSportsBicycle,
				)}
				setTestExtra(t, asset, extras4assetus.AssetExtraTypeSportsEquipment, &extras4assetus.AssetSportsEquipmentExtra{})
				return asset
			}(),
			patch: contract4assetus.AssetPatch{
				Make: stringPointer("Trek"), Model: stringPointer("Domane"),
				Identifier: stringPointer("FRAME"), BicycleKind: stringPointer("road"),
			},
			assert: func(t *testing.T, got contract4assetus.Asset) {
				if got.Metadata.Make != "Trek" || got.Metadata.Model != "Domane" ||
					got.Metadata.Identifier != "FRAME" || got.Metadata.BicycleKind != "road" {
					t.Fatalf("sports projection = %#v", got.Metadata)
				}
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := applyAssetPatch(test.asset, test.patch); err != nil {
				t.Fatalf("applyAssetPatch: %v", err)
			}
			got, err := toContractAsset("asset1", test.asset)
			if err != nil {
				t.Fatalf("toContractAsset: %v", err)
			}
			test.assert(t, got)
			if test.preserve != nil {
				test.preserve(t, test.asset)
			}
		})
	}
}

func TestTypedPatchRejectsIncompatibleFieldsForEveryCategory(t *testing.T) {
	tests := []struct {
		category const4assetus.Category
		patch    contract4assetus.AssetPatch
	}{
		{category: const4assetus.CategoryDocument, patch: contract4assetus.AssetPatch{Make: stringPointer("")}},
		{category: const4assetus.CategoryVehicles, patch: contract4assetus.AssetPatch{IssuedBy: stringPointer("")}},
		{category: const4assetus.CategoryElectronics, patch: contract4assetus.AssetPatch{VIN: stringPointer("")}},
		{category: const4assetus.CategoryAppliances, patch: contract4assetus.AssetPatch{IMEI: stringPointer("")}},
		{category: const4assetus.CategorySportsEquipment, patch: contract4assetus.AssetPatch{TaxExpires: stringPointer("")}},
		{category: const4assetus.CategoryTools, patch: contract4assetus.AssetPatch{Identifier: stringPointer("")}},
	}
	for _, test := range tests {
		asset := &dbo4assetus.AssetDbo{AssetBase: testAssetBase(test.category, "")}
		if err := applyAssetPatch(asset, test.patch); err == nil ||
			!strings.Contains(err.Error(), "not supported") {
			t.Errorf("category %q error = %v", test.category, err)
		}
	}
}

func TestAssetPatchValidationEdgeCases(t *testing.T) {
	asset := &dbo4assetus.AssetDbo{AssetBase: testAssetBase(const4assetus.CategoryOther, "")}
	if err := applyAssetPatch(asset, contract4assetus.AssetPatch{YearOfBuild: intPointer(-1)}); err == nil {
		t.Fatal("negative year accepted")
	}
	if err := applyAssetPatch(asset, contract4assetus.AssetPatch{YearOfBuild: intPointer(0)}); err != nil ||
		asset.YearOfBuild != nil {
		t.Fatalf("clear year = %v, %#v", err, asset.YearOfBuild)
	}
	if hasAssetPatch(contract4assetus.AssetPatch{}) {
		t.Fatal("empty patch reported as non-empty")
	}
}

type failingContactService struct{ err error }

func (s failingContactService) CreateContact(context.Context, contract4contactus.CreateContactRequest) (contract4contactus.Contact, error) {
	return contract4contactus.Contact{}, s.err
}

func (s failingContactService) ListContacts(context.Context, string) ([]contract4contactus.Contact, error) {
	return nil, s.err
}

func (s failingContactService) DeleteContact(context.Context, string, string) error {
	return s.err
}

func TestListAssignableContactsSortsAndPropagatesErrors(t *testing.T) {
	service := Service{contacts: fakeContactService{contacts: []contract4contactus.Contact{
		{ID: "z", Name: "Zoe"}, {ID: "a", Name: "alice"},
	}}}
	contacts, err := service.ListAssignableContacts(context.Background(), "space1")
	if err != nil || len(contacts) != 2 || contacts[0].Name != "alice" {
		t.Fatalf("contacts = %#v, %v", contacts, err)
	}
	wantErr := errors.New("contacts unavailable")
	if _, err = (Service{contacts: failingContactService{err: wantErr}}).
		ListAssignableContacts(context.Background(), "space1"); !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
}

func TestProjectionAndExtraTypeErrors(t *testing.T) {
	if _, err := toContractAsset("missing", nil); err == nil {
		t.Fatal("nil asset projected")
	}
	asset := &dbo4assetus.AssetDbo{AssetBase: testAssetBase(const4assetus.CategoryDocument, "")}
	setTestExtra(t, asset, extras4assetus.AssetExtraTypeVehicle, &extras4assetus.AssetVehicleExtra{})
	expiry := "2030-01-01"
	if err := applyAssetPatch(asset, contract4assetus.AssetPatch{ExpiresOn: &expiry}); err == nil ||
		!strings.Contains(err.Error(), "want document") {
		t.Fatalf("wrong extra error = %v", err)
	}
}

func TestCloneAssetNil(t *testing.T) {
	if got := cloneAsset(nil); got != nil {
		t.Fatalf("cloneAsset(nil) = %#v, want nil", got)
	}
}

func TestRemoveStringAndMember(t *testing.T) {
	slice := []string{"a", "b", "c"}
	res := removeString(slice, "b")
	if len(res) != 2 || res[0] != "a" || res[1] != "c" {
		t.Fatalf("removeString = %#v", res)
	}
	res2 := removeString(slice, "z")
	if len(res2) != 3 {
		t.Fatalf("removeString not found = %#v", res2)
	}

	base := testAssetBase(const4assetus.CategoryOther, "")
	base.WithAssetRelationships = dbo4assetus.WithAssetRelationships{
		MemberIDs: []string{"m1", "m2"},
		MembersInfo: []dbo4assetus.TitledRecord{
			{ID: "m1", Title: "Member 1"},
			{ID: "m2", Title: "Member 2"},
		},
	}
	asset := &dbo4assetus.AssetDbo{AssetBase: base}
	removeAssetMember(asset, "m1")
	if len(asset.MemberIDs) != 1 || asset.MemberIDs[0] != "m2" || len(asset.MembersInfo) != 1 || asset.MembersInfo[0].ID != "m2" {
		t.Fatalf("removeAssetMember failed: %#v", asset)
	}
}

func TestAssetAssignmentsAndRoles(t *testing.T) {
	base := testAssetBase(const4assetus.CategoryOther, "")
	base.WithAssetRelationships = dbo4assetus.WithAssetRelationships{
		MemberIDs: []string{"c1", "c2"},
		MembersInfo: []dbo4assetus.TitledRecord{
			{ID: "c1", Title: "SameName"},
			{ID: "c2", Title: "SameName"},
		},
	}
	asset := &dbo4assetus.AssetDbo{AssetBase: base}
	addAssetRole(asset, "c1", "user")
	addAssetRole(asset, "c2", "admin")

	asset.FieldsStr[assetContactRoleFieldPrefix+"c3"] = dbmodels.ByLang{customFieldLanguageID: ""}
	if roles := assetRoleValues(asset.WithCustomFields, "c3"); roles != nil {
		t.Fatalf("expected nil roles for empty field, got %#v", roles)
	}

	assignments := assetAssignments(asset)
	if len(assignments) != 2 {
		t.Fatalf("expected 2 assignments, got %d", len(assignments))
	}
	if assignments[0].Role != "admin" || assignments[1].Role != "user" {
		t.Fatalf("unexpected sort order: %#v", assignments)
	}

	base2 := testAssetBase(const4assetus.CategoryOther, "")
	base2.WithAssetRelationships = dbo4assetus.WithAssetRelationships{
		MemberIDs: []string{"anon"},
	}
	asset2 := &dbo4assetus.AssetDbo{AssetBase: base2}
	assign2 := assetAssignments(asset2)
	if len(assign2) != 1 || assign2[0].DisplayName != "anon" || assign2[0].Role != "linked" {
		t.Fatalf("unexpected assign2: %#v", assign2)
	}
	base3 := testAssetBase(const4assetus.CategoryOther, "")
	base3.WithAssetRelationships = dbo4assetus.WithAssetRelationships{
		MemberIDs: []string{"c1", "c2"},
		MembersInfo: []dbo4assetus.TitledRecord{
			{ID: "c1", Title: "Zara"},
			{ID: "c2", Title: "Adam"},
		},
	}
	asset3 := &dbo4assetus.AssetDbo{AssetBase: base3}
	addAssetRole(asset3, "c1", "user")
	addAssetRole(asset3, "c2", "user")
	assign3 := assetAssignments(asset3)
	if len(assign3) != 2 || assign3[0].DisplayName != "Adam" || assign3[1].DisplayName != "Zara" {
		t.Fatalf("unexpected assign3 sorting: %#v", assign3)
	}
}

func TestExtraHelpers(t *testing.T) {
	aEmpty := &dbo4assetus.AssetDbo{}
	if v, err := vehicleExtra(aEmpty); err != nil || v == nil {
		t.Fatalf("vehicleExtra empty = %#v, %v", v, err)
	}
	if e, err := electronicsExtra(aEmpty); err != nil || e == nil {
		t.Fatalf("electronicsExtra empty = %#v, %v", e, err)
	}
	if ap, err := applianceExtra(aEmpty); err != nil || ap == nil {
		t.Fatalf("applianceExtra empty = %#v, %v", ap, err)
	}
	if s, err := sportsExtra(aEmpty); err != nil || s == nil {
		t.Fatalf("sportsExtra empty = %#v, %v", s, err)
	}

	makeCorrupt := func(extraType extra.Type) *dbo4assetus.AssetDbo {
		corruptBase := testAssetBase(const4assetus.CategoryOther, "")
		corruptBase.WithExtraField = extra.WithExtraField{
			ExtraType: extraType,
			Extra:     map[string]any{"make": 12345, "expiresOn": 12345},
		}
		return &dbo4assetus.AssetDbo{AssetBase: corruptBase}
	}

	if _, err := vehicleExtra(makeCorrupt(extras4assetus.AssetExtraTypeVehicle)); err == nil {
		t.Fatal("vehicleExtra expected unmarshal error")
	}
	if _, err := documentExtra(makeCorrupt(extras4assetus.AssetExtraTypeDocument)); err == nil {
		t.Fatal("documentExtra expected unmarshal error")
	}
	if _, err := electronicsExtra(makeCorrupt(extras4assetus.AssetExtraTypeElectronics)); err == nil {
		t.Fatal("electronicsExtra expected unmarshal error")
	}
	if _, err := applianceExtra(makeCorrupt(extras4assetus.AssetExtraTypeAppliance)); err == nil {
		t.Fatal("applianceExtra expected unmarshal error")
	}
	if _, err := sportsExtra(makeCorrupt(extras4assetus.AssetExtraTypeSportsEquipment)); err == nil {
		t.Fatal("sportsExtra expected unmarshal error")
	}

	aWrong := &dbo4assetus.AssetDbo{AssetBase: testAssetBase(const4assetus.CategoryOther, "")}
	setTestExtra(t, aWrong, extras4assetus.AssetExtraTypeDocument, &extras4assetus.AssetDocumentExtra{})
	if _, err := vehicleExtra(aWrong); err == nil || !strings.Contains(err.Error(), "want vehicle") {
		t.Fatalf("vehicleExtra wrong type err = %v", err)
	}
	if _, err := electronicsExtra(aWrong); err == nil || !strings.Contains(err.Error(), "want electronics") {
		t.Fatalf("electronicsExtra wrong type err = %v", err)
	}
	if _, err := applianceExtra(aWrong); err == nil || !strings.Contains(err.Error(), "want appliance") {
		t.Fatalf("applianceExtra wrong type err = %v", err)
	}
	if _, err := sportsExtra(aWrong); err == nil || !strings.Contains(err.Error(), "want sports equipment") {
		t.Fatalf("sportsExtra wrong type err = %v", err)
	}
}

func TestApplyTypedPatchBranches(t *testing.T) {
	emptyPatch := contract4assetus.AssetPatch{}
	categories := []const4assetus.Category{
		const4assetus.CategoryDocument,
		const4assetus.CategoryVehicles,
		const4assetus.CategoryElectronics,
		const4assetus.CategoryAppliances,
		const4assetus.CategorySportsEquipment,
	}
	for _, cat := range categories {
		a := &dbo4assetus.AssetDbo{AssetBase: testAssetBase(cat, "")}
		if err := applyTypedPatch(a, emptyPatch); err != nil {
			t.Fatalf("applyTypedPatch empty for %v = %v", cat, err)
		}
	}

	makeVal := "Ford"
	patch := contract4assetus.AssetPatch{Make: &makeVal}
	corruptVehBase := testAssetBase(const4assetus.CategoryVehicles, "")
	corruptVehBase.WithExtraField = extra.WithExtraField{
		ExtraType: extras4assetus.AssetExtraTypeVehicle,
		Extra:     map[string]any{"make": 12345},
	}
	corruptVeh := &dbo4assetus.AssetDbo{AssetBase: corruptVehBase}
	if err := applyTypedPatch(corruptVeh, patch); err == nil {
		t.Fatal("expected error on corrupt vehicle patch")
	}

	corruptElecBase := testAssetBase(const4assetus.CategoryElectronics, "")
	corruptElecBase.WithExtraField = extra.WithExtraField{
		ExtraType: extras4assetus.AssetExtraTypeElectronics,
		Extra:     map[string]any{"make": 12345},
	}
	corruptElec := &dbo4assetus.AssetDbo{AssetBase: corruptElecBase}
	if err := applyTypedPatch(corruptElec, patch); err == nil {
		t.Fatal("expected error on corrupt electronics patch")
	}

	corruptAppBase := testAssetBase(const4assetus.CategoryAppliances, "")
	corruptAppBase.WithExtraField = extra.WithExtraField{
		ExtraType: extras4assetus.AssetExtraTypeAppliance,
		Extra:     map[string]any{"make": 12345},
	}
	corruptApp := &dbo4assetus.AssetDbo{AssetBase: corruptAppBase}
	if err := applyTypedPatch(corruptApp, patch); err == nil {
		t.Fatal("expected error on corrupt appliance patch")
	}

	corruptSportsBase := testAssetBase(const4assetus.CategorySportsEquipment, "")
	corruptSportsBase.WithExtraField = extra.WithExtraField{
		ExtraType: extras4assetus.AssetExtraTypeSportsEquipment,
		Extra:     map[string]any{"make": 12345},
	}
	corruptSports := &dbo4assetus.AssetDbo{AssetBase: corruptSportsBase}
	if err := applyTypedPatch(corruptSports, patch); err == nil {
		t.Fatal("expected error on corrupt sports patch")
	}
}

func TestToContractAssetEdgeCases(t *testing.T) {
	corruptBase := testAssetBase(const4assetus.CategoryDocument, "")
	corruptBase.WithExtraField = extra.WithExtraField{
		ExtraType: extras4assetus.AssetExtraTypeDocument,
		Extra:     map[string]any{"expiresOn": 12345},
	}
	corrupt := &dbo4assetus.AssetDbo{AssetBase: corruptBase}
	if _, err := toContractAsset("id1", corrupt); err == nil {
		t.Fatal("expected toContractAsset to fail on corrupt extra")
	}

	docAsset := &dbo4assetus.AssetDbo{
		AssetBase: testAssetBase(const4assetus.CategoryDocument, const4assetus.TypeDocumentPassport),
	}
	docExtra := &extras4assetus.AssetDocumentExtra{}
	docExtra.RegNumber = "REG123"
	setTestExtra(t, docAsset, extras4assetus.AssetExtraTypeDocument, docExtra)
	res, err := toContractAsset("id2", docAsset)
	if err != nil {
		t.Fatalf("toContractAsset failed: %v", err)
	}
	if res.Metadata.Identifier != "REG123" {
		t.Fatalf("Metadata.Identifier = %q, want REG123", res.Metadata.Identifier)
	}
}

func TestResolveContactFailures(t *testing.T) {
	s := Service{contacts: nil}
	if _, err := s.resolveContact(context.Background(), "s1", "c1"); err == nil || !strings.Contains(err.Error(), "not configured") {
		t.Fatalf("resolveContact nil contacts error = %v", err)
	}

	s2 := Service{contacts: failingContactService{err: errors.New("boom")}}
	if _, err := s2.resolveContact(context.Background(), "s1", "c1"); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("resolveContact error = %v", err)
	}
}

