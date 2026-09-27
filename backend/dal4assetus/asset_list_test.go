package dal4assetus

import (
	"context"
	"testing"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/assetus/backend/dbo4assetus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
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

type errDB struct {
	dal.DB
	err error
}

func (m errDB) ExecuteQueryToRecordsReader(ctx context.Context, q dal.Query) (dal.RecordsReader, error) {
	return nil, m.err
}

func TestListAssets_QueryError(t *testing.T) {
	memDB := sneatcoretesting.NewMemoryDB()
	edb := errDB{DB: memDB, err: context.Canceled}
	_, err := ListAssets(context.Background(), edb, "space1")
	if err == nil {
		t.Fatal("expected query error")
	}
}

func TestListAssetsPage(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	db := sneatcoretesting.NewMemoryDB()
	seedAsset(t, db, spaceID, "asset1")
	seedAsset(t, db, spaceID, "asset2")
	seedAsset(t, db, spaceID, "asset3")

	// Page 1 with limit 2
	assets, hasMore, err := ListAssetsPage(context.Background(), db, spaceID, 2, "")
	if err != nil {
		t.Fatalf("ListAssetsPage() error: %v", err)
	}
	if !hasMore {
		t.Fatal("expected hasMore to be true")
	}
	if len(assets) != 2 {
		t.Fatalf("expected 2 assets, got %d", len(assets))
	}

	// Page 2 with after = assets[1].ID
	page2, hasMore2, err := ListAssetsPage(context.Background(), db, spaceID, 2, assets[1].ID)
	if err != nil {
		t.Fatalf("ListAssetsPage() page 2 error: %v", err)
	}
	if hasMore2 {
		t.Fatal("expected hasMore to be false on last page")
	}
	if len(page2) != 1 {
		t.Fatalf("expected 1 asset on page 2, got %d", len(page2))
	}

	// Query error
	edb := errDB{DB: db, err: context.Canceled}
	_, _, err = ListAssetsPage(context.Background(), edb, spaceID, 2, "")
	if err == nil {
		t.Fatal("expected query error in ListAssetsPage")
	}

	// Invalid after cursor (contains reserved escape marker %)
	_, _, err = ListAssetsPage(context.Background(), db, spaceID, 2, "invalid%cursor")
	if err == nil {
		t.Fatal("expected invalid cursor error")
	}

	// Invalid ID in returned record
	_, _, err = ListAssetsPage(context.Background(), invalidIDExecutor{DB: db}, spaceID, 2, "")
	if err == nil {
		t.Fatal("expected invalid document ID error")
	}
}

type invalidIDExecutor struct {
	dal.DB
}

func (m invalidIDExecutor) ExecuteQueryToRecordsReader(ctx context.Context, q dal.Query) (dal.RecordsReader, error) {
	rec := record.NewRecordWithData(record.NewKeyWithID(dbo4assetus.AssetsCollection, 123), &dbo4assetus.AssetDbo{})
	return dal.NewRecordsReader([]record.Record{rec}), nil
}


