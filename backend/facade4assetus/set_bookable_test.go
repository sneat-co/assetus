package facade4assetus

import (
	"context"
	"errors"
	"testing"

	"github.com/dal-go/record"
	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

// TestAC_MemberMarksAssetBookable verifies eventius/asset-bookings#ac:member-marks-asset-bookable:
// a member can set bookable=true; a non-member's attempt is rejected.
func TestAC_MemberMarksAssetBookable(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeCompany, testUserID)

	// Create the escape-room asset.
	created, err := CreateAsset(userCtx(ctx, testUserID), dto4assetus.CreateAssetRequest{
		SpaceRequest: spaceRequest(spaceID),
		Name:         "Escape Room Alpha",
		Category:     const4assetus.CategoryOther,
		Condition:    const4assetus.ConditionGood,
	})
	if err != nil {
		t.Fatalf("create asset: %v", err)
	}

	// Member sets bookable = true.
	if err = SetBookable(userCtx(ctx, testUserID), SetBookableRequest{
		SpaceID:  spaceID,
		AssetID:  created.ID,
		Bookable: true,
	}); err != nil {
		t.Fatalf("member SetBookable(true): %v", err)
	}

	// Verify persisted.
	got, err := GetAsset(userCtx(ctx, testUserID), dto4assetus.GetAssetRequest{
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
	err = SetBookable(userCtx(ctx, nonMember), SetBookableRequest{
		SpaceID:  spaceID,
		AssetID:  created.ID,
		Bookable: false,
	})
	if err == nil {
		t.Fatal("non-member SetBookable: expected error, got nil")
	}
	// Must not be a not-found error — the record exists; the rejection is membership.
	if errors.Is(err, record.ErrRecordNotFound) {
		t.Fatalf("non-member SetBookable: got ErrRecordNotFound, expected auth error")
	}
}

// TestSetBookable_RequestValidation covers the request-validation error branches.
func TestSetBookable_RequestValidation(t *testing.T) {
	ctx := context.Background()
	if err := SetBookable(userCtx(ctx, testUserID), SetBookableRequest{AssetID: "a1"}); err == nil {
		t.Error("missing SpaceID: expected error, got nil")
	}
	if err := SetBookable(userCtx(ctx, testUserID), SetBookableRequest{SpaceID: "space1"}); err == nil {
		t.Error("missing AssetID: expected error, got nil")
	}
}

// TestSetBookable_AssetNotFound covers the not-found branch.
func TestSetBookable_AssetNotFound(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeCompany, testUserID)
	err := SetBookable(userCtx(ctx, testUserID), SetBookableRequest{
		SpaceID: spaceID, AssetID: "no-such-asset", Bookable: true,
	})
	if !errors.Is(err, record.ErrRecordNotFound) {
		t.Errorf("SetBookable on missing asset = %v, want ErrRecordNotFound", err)
	}
}

// TestSetBookable_NoOp covers the idempotent no-op branch: setting the flag to
// its current value succeeds without writing updates.
func TestSetBookable_NoOp(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeCompany, testUserID)
	created, err := CreateAsset(userCtx(ctx, testUserID), dto4assetus.CreateAssetRequest{
		SpaceRequest: spaceRequest(spaceID),
		Name:         "Escape Room Beta",
		Category:     const4assetus.CategoryOther,
		Condition:    const4assetus.ConditionGood,
	})
	if err != nil {
		t.Fatalf("create asset: %v", err)
	}
	// Bookable defaults to false; setting false again is a no-op.
	if err = SetBookable(userCtx(ctx, testUserID), SetBookableRequest{
		SpaceID: spaceID, AssetID: created.ID, Bookable: false,
	}); err != nil {
		t.Fatalf("no-op SetBookable(false): %v", err)
	}
	got, err := GetAsset(userCtx(ctx, testUserID), dto4assetus.GetAssetRequest{
		SpaceRequest: spaceRequest(spaceID), AssetID: created.ID,
	})
	if err != nil {
		t.Fatalf("get asset: %v", err)
	}
	if got.Asset.Bookable {
		t.Error("asset.Bookable = true after no-op false set, want false")
	}
}
