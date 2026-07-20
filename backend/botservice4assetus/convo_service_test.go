package botservice4assetus

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/assetus/backend/contract4assetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
)

func TestServiceRequiresUserContext(t *testing.T) {
	service := New()
	ctx := context.Background()

	if _, err := service.CreateAsset(ctx, contract4assetus.CreateAssetRequest{}); err == nil || !strings.Contains(err.Error(), "user context") {
		t.Fatalf("CreateAsset() error = %v, want user-context error", err)
	}
	if _, err := service.ListAssets(ctx, "space1"); err == nil || !strings.Contains(err.Error(), "user context") {
		t.Fatalf("ListAssets() error = %v, want user-context error", err)
	}
	if err := service.ArchiveAsset(ctx, "space1", "asset1"); err == nil || !strings.Contains(err.Error(), "user context") {
		t.Fatalf("ArchiveAsset() error = %v, want user-context error", err)
	}
}

func TestServiceCreatesListsAndArchives(t *testing.T) {
	const (
		userID  = "user1"
		spaceID = coretypes.SpaceID("space1")
	)
	db := sneatcoretesting.NewMemoryDB()
	space := dbo4spaceus.NewSpaceEntry(spaceID)
	now := time.Now()
	space.Data.Type = coretypes.SpaceTypeFamily
	space.Data.Title = "Test family"
	space.Data.Status = dbmodels.StatusActive
	space.Data.CreatedAt = now
	space.Data.CreatedBy = "seed"
	space.Data.IncreaseVersion(now, "seed")
	space.Data.UserIDs = []string{userID}
	if err := db.RunReadwriteTransaction(context.Background(), func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Insert(ctx, space.Record)
	}); err != nil {
		t.Fatal(err)
	}
	previousGetSneatDB := facade.GetSneatDB
	facade.GetSneatDB = func(context.Context) (dal.DB, error) { return db, nil }
	t.Cleanup(func() { facade.GetSneatDB = previousGetSneatDB })
	ctx := facade.NewContextWithUserID(context.Background(), userID)
	service := New()

	created, err := service.CreateAsset(ctx, contract4assetus.CreateAssetRequest{
		SpaceID: string(spaceID), Name: "MacBook Pro", Category: "electronics",
	})
	if err != nil {
		t.Fatalf("CreateAsset: %v", err)
	}
	if created.ID == "" || created.Name != "MacBook Pro" || created.Category != "electronics" {
		t.Fatalf("created = %#v", created)
	}
	assets, err := service.ListAssets(ctx, string(spaceID))
	if err != nil || len(assets) != 1 || assets[0] != created {
		t.Fatalf("ListAssets = %#v, %v", assets, err)
	}
	if err := service.ArchiveAsset(ctx, string(spaceID), created.ID); err != nil {
		t.Fatalf("ArchiveAsset: %v", err)
	}
}
