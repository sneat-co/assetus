package dal4assetus

import (
	"fmt"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/dbo4assetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dal4spaceus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
)

// AssetWorkerParams is passed to an AssetWorker: the membership-gated module
// space params plus the loaded asset and a slot to accumulate asset updates.
type AssetWorkerParams struct {
	*dal4spaceus.ModuleSpaceWorkerParams[*dbo4assetus.AssetusSpaceDbo]
	Asset        AssetEntry
	AssetUpdates []update.Update
}

// AssetWorker is the unit of work run inside RunAssetWorker.
type AssetWorker = func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *AssetWorkerParams) (err error)

// RunAssetWorker runs worker inside a membership-gated read-write transaction
// for a single asset. Non-members of the owning Space are rejected with
// facade.ErrUnauthorized before the worker runs: first by
// dal4spaceus.RunModuleSpaceWorkerWithUserCtx, and again by what the transaction
// reads, for a member who was removed in between. The Space and its module
// entry are loaded by then, so a worker does not call params.GetRecords. The
// asset is loaded for update; a not-found asset is left as a non-existing
// record for the worker to handle (e.g. create).
func RunAssetWorker(ctx facade.ContextWithUser, spaceID coretypes.SpaceID, assetID string, worker AssetWorker) (err error) {
	return dal4spaceus.RunModuleSpaceWorkerWithUserCtx(ctx, spaceID, const4assetus.ExtensionID, new(dbo4assetus.AssetusSpaceDbo),
		func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, spaceWorkerParams *dal4spaceus.ModuleSpaceWorkerParams[*dbo4assetus.AssetusSpaceDbo]) (err error) {
			if err = spaceWorkerParams.AuthorizeSpaceAccess(ctx, tx); err != nil {
				return err
			}
			params := AssetWorkerParams{
				ModuleSpaceWorkerParams: spaceWorkerParams,
				Asset:                   NewAssetEntry(spaceID, assetID),
			}
			if assetID != "" {
				if err = GetAssetForUpdate(ctx, tx, params.Asset); err != nil && !record.IsNotFound(err) {
					return fmt.Errorf("failed to get asset for update: %w", err)
				}
			}
			if err = worker(ctx, tx, &params); err != nil {
				return err
			}
			if updateCount := len(params.AssetUpdates); updateCount > 0 {
				if err = tx.Update(ctx, params.Asset.Key, params.AssetUpdates); err != nil {
					return fmt.Errorf("failed to apply %d asset updates: %w", updateCount, err)
				}
			}
			return nil
		})
}
