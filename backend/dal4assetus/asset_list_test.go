package dal4assetus

import (
	"context"
	"testing"

	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

func TestListAssets_ReturnsSeededAssets(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	db := sneatcoretesting.NewMemoryDB()
	seedAsset(t, db, spaceID, "asset1")
	seedAsset(t, db, spaceID, "asset2")

	assets, err := ListAssets(context.Background(), db, spaceID)
	if err != nil {
		t.Fatalf("ListAssets() error: %v", err)
	}
	if len(assets) != 2 {
		t.Fatalf("ListAssets() returned %d assets, want 2", len(assets))
	}
	ids := map[string]bool{}
	for _, a := range assets {
		ids[a.ID] = true
		if a.Dbo == nil {
			t.Errorf("asset %q has nil Dbo", a.ID)
		}
	}
	if !ids["asset1"] || !ids["asset2"] {
		t.Errorf("ListAssets() missing seeded ids, got %v", ids)
	}
}

func TestListAssets_EmptySpaceReturnsNoAssets(t *testing.T) {
	const spaceID coretypes.SpaceID = "empty"
	db := sneatcoretesting.NewMemoryDB()
	assets, err := ListAssets(context.Background(), db, spaceID)
	if err != nil {
		t.Fatalf("ListAssets() error: %v", err)
	}
	if len(assets) != 0 {
		t.Fatalf("ListAssets() returned %d assets, want 0", len(assets))
	}
}
