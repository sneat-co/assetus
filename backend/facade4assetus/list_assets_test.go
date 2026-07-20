package facade4assetus

import (
	"errors"
	"testing"

	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
)

func TestListAssets_MemberListsSpaceAssets(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)

	for _, name := range []string{"Car", "Insurance policy"} {
		if _, err := CreateAsset(userCtx(ctx, testUserID), dto4assetus.CreateAssetRequest{
			SpaceRequest: spaceRequest(spaceID),
			Name:         name,
			Category:     const4assetus.CategoryOther,
			Condition:    const4assetus.ConditionGood,
		}); err != nil {
			t.Fatalf("seed CreateAsset(%q) failed: %v", name, err)
		}
	}

	resp, err := ListAssets(userCtx(ctx, testUserID), dto4assetus.ListAssetsRequest{SpaceRequest: spaceRequest(spaceID)})
	if err != nil {
		t.Fatalf("ListAssets() error: %v", err)
	}
	if len(resp.Assets) != 2 {
		t.Fatalf("ListAssets() returned %d assets, want 2", len(resp.Assets))
	}
	for _, a := range resp.Assets {
		if a.ID == "" || a.Asset == nil {
			t.Errorf("asset list item incomplete: %+v", a)
		}
	}
}

func TestListAssets_NonMemberRejected(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)

	if _, err := ListAssets(userCtx(ctx, "intruder"), dto4assetus.ListAssetsRequest{
		SpaceRequest: spaceRequest(spaceID),
	}); !errors.Is(err, facade.ErrUnauthorized) {
		t.Errorf("expected ErrUnauthorized for non-member, got: %v", err)
	}
}

func TestListAssets_EmptySpace(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)

	resp, err := ListAssets(userCtx(ctx, testUserID), dto4assetus.ListAssetsRequest{SpaceRequest: spaceRequest(spaceID)})
	if err != nil {
		t.Fatalf("ListAssets() error: %v", err)
	}
	if len(resp.Assets) != 0 {
		t.Fatalf("ListAssets() returned %d assets, want 0", len(resp.Assets))
	}
}
