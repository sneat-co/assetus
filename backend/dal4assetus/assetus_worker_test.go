package dal4assetus

import (
	"context"
	"errors"
	"testing"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
)

// spaceReadsDB counts the reads of a Space in transactions, and can remove its
// members after the check that is made before the transaction.
type spaceReadsDB struct {
	dal.DB
	removeMembers bool
	reads         int
}

func (db *spaceReadsDB) RunReadwriteTransaction(ctx context.Context, f dal.RWTxWorker, options ...dal.TransactionOption) error {
	return db.DB.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return f(ctx, spaceReadsTx{ReadwriteTransaction: tx, db: db})
	}, options...)
}

type spaceReadsTx struct {
	dal.ReadwriteTransaction
	db *spaceReadsDB
}

func (tx spaceReadsTx) GetMulti(ctx context.Context, records []record.Record) error {
	err := tx.ReadwriteTransaction.GetMulti(ctx, records)
	for _, rec := range records {
		if space, ok := rec.Data().(*dbo4spaceus.SpaceDbo); ok {
			tx.db.reads++
			if tx.db.removeMembers {
				space.UserIDs = nil
			}
		}
	}
	return err
}

func TestRunAssetWorker_ChecksMembershipInTheTransaction(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	for _, removed := range []bool{false, true} {
		ctx, memoryDB := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, "user1")
		db := &spaceReadsDB{DB: memoryDB, removeMembers: removed}
		called := false
		err := RunAssetWorker(facade.NewContextWithUserID(facade.WithSneatDB(ctx, db), "user1"), spaceID, "asset1",
			func(facade.ContextWithUser, dal.ReadwriteTransaction, *AssetWorkerParams) error {
				called = true
				return nil
			})
		if errors.Is(err, facade.ErrUnauthorized) != removed || !removed && err != nil {
			t.Errorf("removed = %v: err = %v", removed, err)
		}
		if called == removed {
			t.Errorf("removed = %v: the worker ran = %v", removed, called)
		}
		if db.reads != 1 {
			t.Errorf("removed = %v: the Space was read %d times in the transaction, want once", removed, db.reads)
		}
	}
}
