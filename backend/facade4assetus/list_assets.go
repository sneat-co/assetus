package facade4assetus

import (
	"fmt"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/assetus/backend/dal4assetus"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/sneat-go-core/facade"
)

// ListAssets returns all assets owned by a Space. Membership of the owning Space
// is enforced (non-members are rejected with facade.ErrUnauthorized). The owner
// of every asset is the Space itself, so no per-asset owner is returned here.
// Consumers (e.g. ReQuoter assembling a car re-quote) filter the result by
// category/type/extra: the vehicle, its linked insurance policy
// (extra.insuredAssetID == vehicleID) and the driving licence.
func ListAssets(ctx facade.ContextWithUser, request dto4assetus.ListAssetsRequest) (response dto4assetus.ListAssetsResponse, err error) {
	if err = request.Validate(); err != nil {
		return
	}
	// Enforce membership of the Space (assetID "" → no asset load, just the gate).
	err = dal4assetus.RunAssetWorker(ctx, request.SpaceID, "",
		func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *dal4assetus.AssetWorkerParams) error {
			return nil
		})
	if err != nil {
		return
	}
	db, err := facade.GetSneatDB(ctx)
	if err != nil {
		return response, fmt.Errorf("failed to get db: %w", err)
	}
	assets, err := dal4assetus.ListAssets(ctx, db, request.SpaceID)
	if err != nil {
		return response, err
	}
	response.Assets = make([]dto4assetus.AssetListItem, 0, len(assets))
	for _, a := range assets {
		response.Assets = append(response.Assets, dto4assetus.AssetListItem{ID: a.ID, Asset: a.Dbo})
	}
	return response, nil
}
