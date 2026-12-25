package facade4assetus

import (
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/assetus/backend/dal4assetus"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/strongo/validation"
)

// ListAssets returns the assets owned by a Space, archived ones included: all
// of them, or one page if the request has a limit or a cursor. Membership of
// the owning Space is enforced (non-members are rejected with
// facade.ErrUnauthorized). The owner of every asset is the Space itself, so no
// per-asset owner is returned here. Consumers (e.g. ReQuoter assembling a car
// re-quote) filter the result by category/type/extra: the vehicle, its linked
// insurance policy (extra.insuredAssetID == vehicleID) and the driving licence.
func ListAssets(ctx facade.ContextWithUser, request dto4assetus.ListAssetsRequest) (response dto4assetus.ListAssetsResponse, err error) {
	if err = request.Validate(); err != nil {
		return
	}
	after, err := decodeAssetsCursor(request)
	if err != nil {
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
	if request.Limit > 0 || request.Cursor != "" {
		return listAssetsPage(ctx, db, request, after)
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

// listAssetsPage reads one page in the order of the asset IDs. An ID never
// changes, so an asset cannot move to another page: each one is returned once,
// whatever is added, changed or removed between two pages.
func listAssetsPage(ctx facade.ContextWithUser, db dal.DB, request dto4assetus.ListAssetsRequest, after string) (response dto4assetus.ListAssetsResponse, err error) {
	limit := request.Limit
	if limit == 0 {
		limit = dto4assetus.MaxAssetsPageSize
	}
	assets, hasMore, err := dal4assetus.ListAssetsPage(ctx, db, request.SpaceID, limit, after)
	if err != nil {
		return response, err
	}
	response.Assets = make([]dto4assetus.AssetListItem, 0, len(assets))
	for _, a := range assets {
		response.Assets = append(response.Assets, dto4assetus.AssetListItem{ID: a.ID, Asset: a.Dbo, Revision: a.Dbo.Revision()})
	}
	if hasMore {
		response.NextCursor = encodeAssetsCursor(request.SpaceID, assets[len(assets)-1].ID)
	}
	return response, nil
}

type assetsCursor struct {
	Version int               `json:"v"`
	SpaceID coretypes.SpaceID `json:"spaceID"`
	AfterID string            `json:"afterID"`
}

func encodeAssetsCursor(spaceID coretypes.SpaceID, afterID string) string {
	payload, _ := json.Marshal(assetsCursor{Version: 1, SpaceID: spaceID, AfterID: afterID})
	return base64.RawURLEncoding.EncodeToString(payload)
}

// decodeAssetsCursor returns the ID of the last asset of the page before.
func decodeAssetsCursor(request dto4assetus.ListAssetsRequest) (afterID string, err error) {
	if request.Cursor == "" {
		return "", nil
	}
	errBadCursor := validation.NewErrBadRequestFieldValue("cursor", "must be the nextCursor of the page before, with the same other parameters")
	payload, err := base64.RawURLEncoding.DecodeString(request.Cursor)
	if err != nil {
		return "", errBadCursor
	}
	var cursor assetsCursor
	if err = json.Unmarshal(payload, &cursor); err != nil || cursor.Version != 1 || cursor.SpaceID != request.SpaceID || cursor.AfterID == "" {
		return "", errBadCursor
	}
	if _, err = dal.NewDocumentIDCursor(cursor.AfterID); err != nil {
		return "", errBadCursor
	}
	return cursor.AfterID, nil
}
