package facade4assetus

import (
	"context"
	"testing"

	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/assetus/backend/extras4assetus"
	"github.com/sneat-co/sneat-core-modules/core/extra"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

// seedDocument creates a document asset with the given typed extra and returns
// its id.
func seedDocument(t *testing.T, ctx context.Context, spaceID coretypes.SpaceID, name string, docType const4assetus.Type, m map[string]any) string {
	t.Helper()
	m["docType"] = string(docType)
	resp, err := CreateAsset(userCtx(ctx, testUserID), dto4assetus.CreateAssetRequest{
		SpaceRequest: spaceRequest(spaceID),
		Name:         name,
		Category:     const4assetus.CategoryDocument,
		Condition:    const4assetus.ConditionGood,
		Type:         docType,
		WithExtraField: extra.WithExtraField{
			ExtraType: extras4assetus.AssetExtraTypeDocument,
			Extra:     m,
		},
	})
	if err != nil {
		t.Fatalf("seed document %q failed: %v", name, err)
	}
	return resp.ID
}

func TestListExpiringDocuments_FiltersByWindowAndSortsSoonestFirst(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	// "2020-01-01" is always in the past; "2099-01-01" is always far future.
	seedDocument(t, ctx, spaceID, "Licence", const4assetus.TypeDocumentDrivingLicense,
		map[string]any{"number": "DL-1", "expiresOn": "2020-01-01"})
	seedDocument(t, ctx, spaceID, "Policy", const4assetus.TypeDocumentInsurance,
		map[string]any{"number": "POL-1", "expiresOn": "2099-01-01"})

	near, err := ListExpiringDocuments(userCtx(ctx, testUserID), dto4assetus.ExpiringDocumentsRequest{
		SpaceRequest: spaceRequest(spaceID), WithinDays: 30,
	})
	if err != nil {
		t.Fatalf("ListExpiringDocuments(30d) error: %v", err)
	}
	if len(near.Documents) != 1 || near.Documents[0].ExpiresOn != "2020-01-01" {
		t.Fatalf("within 30d: got %+v, want exactly the 2020 licence", near.Documents)
	}

	far, err := ListExpiringDocuments(userCtx(ctx, testUserID), dto4assetus.ExpiringDocumentsRequest{
		SpaceRequest: spaceRequest(spaceID), WithinDays: 40000,
	})
	if err != nil {
		t.Fatalf("ListExpiringDocuments(40000d) error: %v", err)
	}
	if len(far.Documents) != 2 {
		t.Fatalf("within 40000d: got %d docs, want 2", len(far.Documents))
	}
	if far.Documents[0].ExpiresOn != "2020-01-01" || far.Documents[1].ExpiresOn != "2099-01-01" {
		t.Errorf("not sorted soonest-first: %+v", far.Documents)
	}
}

func TestFindInsuranceForAsset_MatchesInsuredAssetID(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)

	veh, err := CreateAsset(userCtx(ctx, testUserID), dto4assetus.CreateAssetRequest{
		SpaceRequest: spaceRequest(spaceID),
		Name:         "Car",
		Category:     const4assetus.CategoryVehicles,
		Condition:    const4assetus.ConditionGood,
	})
	if err != nil {
		t.Fatalf("seed vehicle failed: %v", err)
	}
	seedDocument(t, ctx, spaceID, "Policy", const4assetus.TypeDocumentInsurance,
		map[string]any{"number": "POL-1", "expiresOn": "2027-01-01", "insuredAssetID": veh.ID})
	// An unrelated licence must not match.
	seedDocument(t, ctx, spaceID, "Licence", const4assetus.TypeDocumentDrivingLicense,
		map[string]any{"number": "DL-1", "expiresOn": "2030-01-01"})

	resp, err := FindInsuranceForAsset(userCtx(ctx, testUserID), dto4assetus.InsuranceForAssetRequest{
		SpaceRequest: spaceRequest(spaceID), AssetID: veh.ID,
	})
	if err != nil {
		t.Fatalf("FindInsuranceForAsset error: %v", err)
	}
	if len(resp.Policies) != 1 || resp.Policies[0].ID == "" {
		t.Fatalf("got %+v, want exactly 1 policy for the vehicle", resp.Policies)
	}

	none, err := FindInsuranceForAsset(userCtx(ctx, testUserID), dto4assetus.InsuranceForAssetRequest{
		SpaceRequest: spaceRequest(spaceID), AssetID: "unrelated",
	})
	if err != nil {
		t.Fatalf("FindInsuranceForAsset(unrelated) error: %v", err)
	}
	if len(none.Policies) != 0 {
		t.Fatalf("got %d policies for an unrelated asset, want 0", len(none.Policies))
	}
}
