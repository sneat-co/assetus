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
