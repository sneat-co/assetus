package facade4assetus

import (
	"testing"

	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

func TestGetReQuoteBundle_AssemblesVehiclePoliciesAndLicences(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)

	veh, err := CreateAsset(userCtx(ctx, testUserID), dto4assetus.CreateAssetRequest{
		SpaceRequest: spaceRequest(spaceID), Name: "My Car",
		Category: const4assetus.CategoryVehicles, Condition: const4assetus.ConditionGood,
	})
	if err != nil {
		t.Fatalf("seed vehicle failed: %v", err)
	}
	other, err := CreateAsset(userCtx(ctx, testUserID), dto4assetus.CreateAssetRequest{
		SpaceRequest: spaceRequest(spaceID), Name: "Other Car",
		Category: const4assetus.CategoryVehicles, Condition: const4assetus.ConditionGood,
	})
	if err != nil {
		t.Fatalf("seed other vehicle failed: %v", err)
	}

	// Two policies for our car (the 2029 one is the current/latest), one for the
	// other car (must be excluded), plus a driving licence.
	seedDocument(t, ctx, spaceID, "Policy old", const4assetus.TypeDocumentInsurance,
		map[string]any{"number": "P-1", "expiresOn": "2027-01-01", "insuredAssetID": veh.ID})
	seedDocument(t, ctx, spaceID, "Policy new", const4assetus.TypeDocumentInsurance,
		map[string]any{"number": "P-2", "expiresOn": "2029-01-01", "insuredAssetID": veh.ID})
	seedDocument(t, ctx, spaceID, "Other policy", const4assetus.TypeDocumentInsurance,
		map[string]any{"number": "P-X", "expiresOn": "2028-01-01", "insuredAssetID": other.ID})
	seedDocument(t, ctx, spaceID, "Licence", const4assetus.TypeDocumentDrivingLicense,
		map[string]any{"number": "DL-1", "expiresOn": "2030-01-01"})

	bundle, err := GetReQuoteBundle(userCtx(ctx, testUserID), dto4assetus.ReQuoteBundleRequest{
		SpaceRequest: spaceRequest(spaceID), VehicleID: veh.ID,
	})
	if err != nil {
		t.Fatalf("GetReQuoteBundle error: %v", err)
	}
	if bundle.Vehicle == nil || bundle.Vehicle.ID != veh.ID {
		t.Fatalf("bundle.Vehicle = %+v, want the requested vehicle", bundle.Vehicle)
	}
	if len(bundle.Policies) != 2 {
		t.Fatalf("bundle has %d policies, want 2 (the other car's policy excluded)", len(bundle.Policies))
	}
	// Latest expiry first.
	if doc, ok := documentExtra(bundle.Policies[0].Asset); !ok || doc.ExpiresOn != "2029-01-01" {
		t.Errorf("policies not sorted latest-first; first = %+v", bundle.Policies[0].Asset)
	}
	if len(bundle.Licences) != 1 {
		t.Fatalf("bundle has %d licences, want 1", len(bundle.Licences))
	}
}

func TestGetReQuoteBundle_UnknownVehicleHasNoVehicleButStillListsLicences(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	seedDocument(t, ctx, spaceID, "Licence", const4assetus.TypeDocumentDrivingLicense,
		map[string]any{"number": "DL-1", "expiresOn": "2030-01-01"})

	bundle, err := GetReQuoteBundle(userCtx(ctx, testUserID), dto4assetus.ReQuoteBundleRequest{
		SpaceRequest: spaceRequest(spaceID), VehicleID: "does-not-exist",
	})
	if err != nil {
		t.Fatalf("GetReQuoteBundle error: %v", err)
	}
	if bundle.Vehicle != nil {
		t.Errorf("bundle.Vehicle = %+v, want nil for unknown vehicle", bundle.Vehicle)
	}
	if len(bundle.Policies) != 0 {
		t.Errorf("bundle has %d policies, want 0", len(bundle.Policies))
	}
	if len(bundle.Licences) != 1 {
		t.Errorf("bundle has %d licences, want 1", len(bundle.Licences))
	}
}
