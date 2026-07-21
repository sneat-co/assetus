package facade4assetus

import (
	"context"
	"errors"
	"testing"

	"github.com/dal-go/record"
	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/dbo4assetus"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

// TestSetConfirmationMode_SetAndReadable verifies REQ:confirmation-mode
// (eventius/asset-bookings): a member sets the asset-level default
// confirmation mode to manual and it is readable back; a non-member's attempt
// is rejected.
func TestSetConfirmationMode_SetAndReadable(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeCompany, testUserID)

	created, err := CreateAsset(userCtx(ctx, testUserID), dto4assetus.CreateAssetRequest{
		SpaceRequest: spaceRequest(spaceID),
		Name:         "Escape Room Alpha",
		Category:     const4assetus.CategoryOther,
		Condition:    const4assetus.ConditionGood,
	})
	if err != nil {
		t.Fatalf("create asset: %v", err)
	}

	// Member sets confirmation mode to manual.
	if err = SetConfirmationMode(userCtx(ctx, testUserID), SetConfirmationModeRequest{
		SpaceID: spaceID,
		AssetID: created.ID,
		Mode:    dbo4assetus.ConfirmationModeManual,
	}); err != nil {
		t.Fatalf("member SetConfirmationMode(manual): %v", err)
	}

	// Read back and verify.
	got, err := GetAsset(userCtx(ctx, testUserID), dto4assetus.GetAssetRequest{
		SpaceRequest: spaceRequest(spaceID), AssetID: created.ID,
	})
	if err != nil {
		t.Fatalf("get asset after SetConfirmationMode: %v", err)
	}
	if got.Asset.ConfirmationMode != dbo4assetus.ConfirmationModeManual {
		t.Errorf("asset.ConfirmationMode = %q, want %q",
			got.Asset.ConfirmationMode, dbo4assetus.ConfirmationModeManual)
	}

	// Non-member attempt is rejected.
	const nonMember = "user-not-in-space"
	err = SetConfirmationMode(userCtx(ctx, nonMember), SetConfirmationModeRequest{
		SpaceID: spaceID,
		AssetID: created.ID,
		Mode:    dbo4assetus.ConfirmationModeAuto,
	})
	if err == nil {
		t.Fatal("non-member SetConfirmationMode: expected error, got nil")
	}
	// Must not be a not-found error — the record exists; the rejection is membership.
	if errors.Is(err, record.ErrRecordNotFound) {
		t.Fatalf("non-member SetConfirmationMode: got ErrRecordNotFound, expected auth error")
	}
}

// TestSetConfirmationMode_Clear verifies that setting a mode then clearing it
// (Mode="") succeeds and the asset ends up with an unset confirmation mode.
func TestSetConfirmationMode_Clear(t *testing.T) {
	const spaceID coretypes.SpaceID = "space2"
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

	// Set manual.
	if err = SetConfirmationMode(userCtx(ctx, testUserID), SetConfirmationModeRequest{
		SpaceID: spaceID, AssetID: created.ID, Mode: dbo4assetus.ConfirmationModeManual,
	}); err != nil {
		t.Fatalf("SetConfirmationMode (set): %v", err)
	}

	// Clear back to unset (empty = defaults to auto downstream).
	if err = SetConfirmationMode(userCtx(ctx, testUserID), SetConfirmationModeRequest{
		SpaceID: spaceID, AssetID: created.ID, Mode: "",
	}); err != nil {
		t.Fatalf("SetConfirmationMode (clear): %v", err)
	}

	got, err := GetAsset(userCtx(ctx, testUserID), dto4assetus.GetAssetRequest{
		SpaceRequest: spaceRequest(spaceID), AssetID: created.ID,
	})
	if err != nil {
		t.Fatalf("get asset after clear: %v", err)
	}
	if got.Asset.ConfirmationMode != "" {
		t.Errorf("asset.ConfirmationMode = %q after clear, want empty", got.Asset.ConfirmationMode)
	}
}

// TestSetConfirmationMode_RequestValidation covers missing-field and
// invalid-mode error branches.
func TestSetConfirmationMode_RequestValidation(t *testing.T) {
	ctx := context.Background()
	if err := SetConfirmationMode(userCtx(ctx, testUserID), SetConfirmationModeRequest{AssetID: "a1"}); err == nil {
		t.Error("missing SpaceID: expected error, got nil")
	}
	if err := SetConfirmationMode(userCtx(ctx, testUserID), SetConfirmationModeRequest{SpaceID: "space1"}); err == nil {
		t.Error("missing AssetID: expected error, got nil")
	}
	if err := SetConfirmationMode(userCtx(ctx, testUserID), SetConfirmationModeRequest{
		SpaceID: "space1", AssetID: "a1", Mode: "instant",
	}); err == nil {
		t.Error("invalid mode: expected error, got nil")
	}
}

// TestSetConfirmationMode_AssetNotFound covers the not-found branch.
func TestSetConfirmationMode_AssetNotFound(t *testing.T) {
	const spaceID coretypes.SpaceID = "space3"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeCompany, testUserID)
	err := SetConfirmationMode(userCtx(ctx, testUserID), SetConfirmationModeRequest{
		SpaceID: spaceID,
		AssetID: "no-such-asset",
		Mode:    dbo4assetus.ConfirmationModeManual,
	})
	if !errors.Is(err, record.ErrRecordNotFound) {
		t.Errorf("SetConfirmationMode on missing asset = %v, want ErrRecordNotFound", err)
	}
}
