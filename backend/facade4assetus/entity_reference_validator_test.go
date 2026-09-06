package facade4assetus

import (
	"context"
	"errors"
	"testing"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/assetus/backend/dal4assetus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/entityreferences"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
)

func TestEntityReferenceValidatorChecksAssetRecords(t *testing.T) {
	ctx, db := sneatcoretesting.ContextWithMemoryDB(context.Background())
	space := coretypes.SpaceID("space1")
	if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Set(ctx, record.NewRecordWithData(dal4assetus.NewAssetKey(space, "asset1"), map[string]any{"name": "Asset"}))
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return EntityReferenceValidator{}.ValidateExisting(ctx, tx, entityreferences.ValidationRequest{SpaceID: space, IDs: []string{"asset1"}})
	}); err != nil {
		t.Fatal(err)
	}
	err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return EntityReferenceValidator{}.ValidateExisting(ctx, tx, entityreferences.ValidationRequest{SpaceID: space, IDs: []string{"missing"}})
	})
	if !errors.Is(err, entityreferences.ErrReferenceNotFound) {
		t.Fatalf("err=%v", err)
	}
	err = db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return EntityReferenceValidator{}.ValidateExisting(ctx, tx, entityreferences.ValidationRequest{SpaceID: "otherSpace", IDs: []string{"asset1"}})
	})
	if !errors.Is(err, entityreferences.ErrReferenceNotFound) {
		t.Fatalf("foreign Space reference err=%v", err)
	}
}
