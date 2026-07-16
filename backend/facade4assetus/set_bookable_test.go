package facade4assetus

import (
	"errors"
	"testing"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

// TestAC_MemberMarksAssetBookable verifies eventius/asset-bookings#ac:member-marks-asset-bookable:
// a member can set bookable=true; a non-member's attempt is rejected.
func TestAC_MemberMarksAssetBookable(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeCompany, testUserID)

	// Create the escape-room asset.
	created, err := CreateAsset(userCtx(testUserID), dto4assetus.CreateAssetRequest{
		SpaceRequest: spaceRequest(spaceID),
		Name:         "Escape Room Alpha",
		Category:     const4assetus.CategoryOther,
		Condition:    const4assetus.ConditionGood,
	})
	if err != nil {
		t.Fatalf("create asset: %v", err)
	}

	// Member sets bookable = true.
	if err = SetBookable(userCtx(testUserID), SetBookableRequest{
		SpaceID:  spaceID,
		AssetID:  created.ID,
		Bookable: true,
	}); err != nil {
		t.Fatalf("member SetBookable(true): %v", err)
	}

	// Verify persisted.
	got, err := GetAsset(userCtx(testUserID), dto4assetus.GetAssetRequest{
		SpaceRequest: spaceRequest(spaceID), AssetID: created.ID,
	})
	if err != nil {
		t.Fatalf("get asset after SetBookable: %v", err)
	}
	if !got.Asset.Bookable {
		t.Errorf("asset.Bookable = false, want true after member set")
	}

	// Non-member attempt is rejected (use a different userID not in the space).
	const nonMember = "user-not-in-space"
	err = SetBookable(userCtx(nonMember), SetBookableRequest{
		SpaceID:  spaceID,
		AssetID:  created.ID,
		Bookable: false,
	})
	if err == nil {
		t.Fatal("non-member SetBookable: expected error, got nil")
	}
	// Must not be a not-found error — the record exists; the rejection is membership.
	if errors.Is(err, dal.ErrRecordNotFound) {
		t.Fatalf("non-member SetBookable: got ErrRecordNotFound, expected auth error")
	}
}
