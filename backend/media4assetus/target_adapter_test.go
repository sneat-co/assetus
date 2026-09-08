// Copyright 2026 Sneat.app

package media4assetus

import (
	"context"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/contract4assetus"
	"github.com/sneat-co/assetus/backend/dal4assetus"
	"github.com/sneat-co/assetus/backend/dbo4assetus"
	"github.com/sneat-co/sneat-ext-contracts/media/models4media"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/strongo/strongoapp/with"
)

func seedAsset(t *testing.T, db dal.DB, spaceID coretypes.SpaceID, assetID string) {
	t.Helper()
	now := time.Now().UTC()
	asset := dal4assetus.NewAssetEntry(spaceID, assetID)
	asset.Data = &dbo4assetus.AssetDbo{
		AssetBase: dbo4assetus.AssetBase{
			Name: "Passport", Category: const4assetus.CategoryDocument,
			Condition: const4assetus.ConditionGood, Status: const4assetus.StatusActive,
			Visibility: const4assetus.VisibilityPrivate,
		},
		WithSpaceIDs: dbmodels.WithSpaceIDs{SpaceIDs: []coretypes.SpaceID{spaceID}},
		WithModified: dbmodels.WithModified{
			CreatedFields: with.CreatedFields{
				CreatedAtField: with.CreatedAtField{CreatedAt: now},
				CreatedByField: with.CreatedByField{CreatedBy: "user1"},
			},
			UpdatedFields: with.UpdatedFields{UpdatedAt: now, UpdatedBy: "user1"},
		},
	}
	asset.Record = record.NewRecordWithData(asset.Key, asset.Data)
	if err := db.RunReadwriteTransaction(context.Background(), func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Insert(ctx, asset.Record)
	}); err != nil {
		t.Fatalf("seed Assetus asset: %v", err)
	}
}

func TestAssetTargetAdapter_SetCurrentAndClearGallerySlot(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	const assetID = "passport1"
	db := sneatcoretesting.NewMemoryDB()
	seedAsset(t, db, spaceID, assetID)
	adapter := AssetTargetAdapter{}
	target := contract4assetus.AssetImageTarget(string(spaceID), assetID, "scan-front")
	ref := &models4media.Ref{MediaID: "m_passport_front"}

	if err := db.RunReadwriteTransaction(context.Background(), func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return adapter.Set(ctx, tx, target, contract4assetus.MediaRoleAttachment, ref)
	}); err != nil {
		t.Fatalf("set gallery reference: %v", err)
	}
	if err := db.RunReadwriteTransaction(context.Background(), func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		got, err := adapter.Current(ctx, tx, target, contract4assetus.MediaRoleAttachment)
		if err != nil {
			return err
		}
		if got == nil || got.MediaID != ref.MediaID {
			t.Fatalf("Current() = %#v, want %q", got, ref.MediaID)
		}
		return adapter.Set(ctx, tx, target, contract4assetus.MediaRoleAttachment, nil)
	}); err != nil {
		t.Fatalf("read then clear gallery reference: %v", err)
	}
	asset := dal4assetus.NewAssetEntry(spaceID, assetID)
	if err := db.Get(context.Background(), asset.Record); err != nil {
		t.Fatalf("read cleared Assetus asset: %v", err)
	}
	if len(asset.Data.ImageMedia) != 0 {
		t.Errorf("ImageMedia = %#v, want empty after unlink", asset.Data.ImageMedia)
	}
}

func TestAssetTargetAdapter_RejectsNonAttachmentRole(t *testing.T) {
	adapter := AssetTargetAdapter{}
	target := contract4assetus.AssetImageTarget("space1", "asset1", "front")
	db := sneatcoretesting.NewMemoryDB()
	if err := db.RunReadwriteTransaction(context.Background(), func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		_, err := adapter.Current(ctx, tx, target, "avatar")
		return err
	}); err == nil {
		t.Fatal("expected avatar role to be rejected before database access")
	}
}
