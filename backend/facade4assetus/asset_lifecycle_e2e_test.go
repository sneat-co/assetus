package facade4assetus

import (
	"errors"
	"testing"

	"github.com/dal-go/record"
	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/assetus/backend/extras4assetus"
	"github.com/sneat-co/sneat-core-modules/core/extra"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

// Full create → list → details → delete lifecycle for every asset type, through
// the real facades (the API-layer e2e). Verifies each typed extra persists and
// round-trips, the asset is listed while active, its details are readable, and a
// hard delete removes it from both details and the list.
func TestAssetLifecycle_PerAssetType(t *testing.T) {
	cases := []struct {
		name      string
		category  const4assetus.Category
		typ       const4assetus.Type
		extraType extra.Type
		extra     map[string]any
		assertKey string // a raw extra key to assert round-tripped ("" to skip)
		assertVal string
	}{
		{
			name: "vehicle", category: const4assetus.CategoryVehicles,
			typ: const4assetus.TypeVehicleCar, extraType: extras4assetus.AssetExtraTypeVehicle,
			extra:     map[string]any{"make": "Toyota", "model": "Corolla", "nctExpires": "2027-01-01"},
			assertKey: "make", assertVal: "Toyota",
		},
		{
			name: "dwelling", category: const4assetus.CategoryDwelling,
			typ: const4assetus.TypeDwellingHouse, extraType: extras4assetus.AssetExtraTypeDwelling,
			extra: map[string]any{"numberOfBedrooms": 3},
		},
		{
			name: "document", category: const4assetus.CategoryDocument,
			typ: const4assetus.TypeDocumentInsurance, extraType: extras4assetus.AssetExtraTypeDocument,
			extra:     map[string]any{"docType": "insurance", "number": "POL-1", "expiresOn": "2027-01-01"},
			assertKey: "number", assertVal: "POL-1",
		},
		{
			name: "appliance", category: const4assetus.CategoryAppliances,
			typ: const4assetus.TypeApplianceBoiler, extraType: extras4assetus.AssetExtraTypeAppliance,
			extra:     map[string]any{"make": "Worcester", "nextServiceDue": "2027-01-01"},
			assertKey: "make", assertVal: "Worcester",
		},
		{
			name: "electronics", category: const4assetus.CategoryElectronics,
			typ: const4assetus.TypeElectronicsLaptop, extraType: extras4assetus.AssetExtraTypeElectronics,
			extra:     map[string]any{"make": "Apple", "serialNumber": "C02X"},
			assertKey: "serialNumber", assertVal: "C02X",
		},
		{
			name: "utility", category: const4assetus.CategoryUtility,
			typ: const4assetus.TypeUtilityElectricity, extraType: extras4assetus.AssetExtraTypeUtility,
			extra:     map[string]any{"provider": "Electric Ireland", "renewalDate": "2027-01-01"},
			assertKey: "provider", assertVal: "Electric Ireland",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			const spaceID coretypes.SpaceID = "space1"
			ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)

			// CREATE
			created, err := CreateAsset(userCtx(ctx, testUserID), dto4assetus.CreateAssetRequest{
				SpaceRequest: spaceRequest(spaceID),
				Name:         tc.name + " under test",
				Category:     tc.category,
				Condition:    const4assetus.ConditionGood,
				Type:         tc.typ,
				WithExtraField: extra.WithExtraField{
					ExtraType: tc.extraType,
					Extra:     tc.extra,
				},
			})
			if err != nil {
				t.Fatalf("create %s failed: %v", tc.name, err)
			}
			id := created.ID
			if id == "" {
				t.Fatalf("create %s returned empty id", tc.name)
			}

			// LIST — present and active.
			list, err := ListAssets(userCtx(ctx, testUserID), dto4assetus.ListAssetsRequest{SpaceRequest: spaceRequest(spaceID)})
			if err != nil {
				t.Fatalf("list after create %s: %v", tc.name, err)
			}
			if !listContains(list.Assets, id) {
				t.Fatalf("%s %q not in list after create", tc.name, id)
			}

			// DETAILS — readable, typed extra round-tripped.
			got, err := GetAsset(userCtx(ctx, testUserID), dto4assetus.GetAssetRequest{
				SpaceRequest: spaceRequest(spaceID), AssetID: id,
			})
			if err != nil {
				t.Fatalf("get %s details: %v", tc.name, err)
			}
			if got.Asset == nil {
				t.Fatalf("%s details returned nil asset", tc.name)
			}
			if got.Asset.Category != tc.category {
				t.Errorf("%s category = %q, want %q", tc.name, got.Asset.Category, tc.category)
			}
			if string(got.Asset.ExtraType) != string(tc.extraType) {
				t.Errorf("%s extraType = %q, want %q", tc.name, got.Asset.ExtraType, tc.extraType)
			}
			if got.Asset.Status != const4assetus.StatusActive {
				t.Errorf("%s status = %q, want active", tc.name, got.Asset.Status)
			}
			if tc.assertKey != "" {
				if v, _ := got.Asset.Extra[tc.assertKey].(string); v != tc.assertVal {
					t.Errorf("%s extra[%q] = %v, want %q", tc.name, tc.assertKey, got.Asset.Extra[tc.assertKey], tc.assertVal)
				}
			}

			// DELETE — hard delete removes it from details and the list.
			if err = RemoveAsset(userCtx(ctx, testUserID), dto4assetus.RemoveAssetRequest{
				SpaceRequest: spaceRequest(spaceID), AssetID: id, HardDelete: true,
			}); err != nil {
				t.Fatalf("delete %s: %v", tc.name, err)
			}
			if _, err = GetAsset(userCtx(ctx, testUserID), dto4assetus.GetAssetRequest{
				SpaceRequest: spaceRequest(spaceID), AssetID: id,
			}); !errors.Is(err, record.ErrRecordNotFound) {
				t.Errorf("get %s after delete = %v, want ErrRecordNotFound", tc.name, err)
			}
			list, err = ListAssets(userCtx(ctx, testUserID), dto4assetus.ListAssetsRequest{SpaceRequest: spaceRequest(spaceID)})
			if err != nil {
				t.Fatalf("list after delete %s: %v", tc.name, err)
			}
			if listContains(list.Assets, id) {
				t.Errorf("%s %q still in list after hard delete", tc.name, id)
			}
		})
	}
}

// TestAssetLifecycle_SoftArchive verifies the default remove (soft-archive) sets
// status Archived while preserving the record (details still readable).
func TestAssetLifecycle_SoftArchive(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	created, err := CreateAsset(userCtx(ctx, testUserID), dto4assetus.CreateAssetRequest{
		SpaceRequest: spaceRequest(spaceID), Name: "Archive me",
		Category: const4assetus.CategoryOther, Condition: const4assetus.ConditionGood,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err = RemoveAsset(userCtx(ctx, testUserID), dto4assetus.RemoveAssetRequest{
		SpaceRequest: spaceRequest(spaceID), AssetID: created.ID, // HardDelete false → soft-archive
	}); err != nil {
		t.Fatalf("soft-archive: %v", err)
	}
	got, err := GetAsset(userCtx(ctx, testUserID), dto4assetus.GetAssetRequest{
		SpaceRequest: spaceRequest(spaceID), AssetID: created.ID,
	})
	if err != nil {
		t.Fatalf("get after soft-archive (record should be preserved): %v", err)
	}
	if got.Asset.Status != const4assetus.StatusArchived {
		t.Errorf("status after soft-archive = %q, want archived", got.Asset.Status)
	}
}

func listContains(items []dto4assetus.AssetListItem, id string) bool {
	for _, it := range items {
		if it.ID == id {
			return true
		}
	}
	return false
}
