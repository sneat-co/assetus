package facade4assetus

import (
	"fmt"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/assetus/backend/dal4assetus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
)

// SetBookableRequest carries the parameters for marking an asset bookable.
type SetBookableRequest struct {
	SpaceID  coretypes.SpaceID
	AssetID  string
	Bookable bool
}

// Validate returns an error if the request is missing required fields.
func (r SetBookableRequest) Validate() error {
	if r.SpaceID == "" {
		return fmt.Errorf("spaceID is required")
	}
	if r.AssetID == "" {
		return fmt.Errorf("assetID is required")
	}
	return nil
}

// SetBookable sets or clears the bookable flag on an asset. The caller must be
// a member of the owning space; non-members are rejected by RunAssetWorker.
func SetBookable(ctx facade.ContextWithUser, req SetBookableRequest) error {
	if err := req.Validate(); err != nil {
		return err
	}
	return dal4assetus.RunAssetWorker(ctx, req.SpaceID, req.AssetID,
		func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *dal4assetus.AssetWorkerParams) error {
			if !params.Asset.Record.Exists() {
				return fmt.Errorf("%w: asset %q not found in space %q",
					record.ErrRecordNotFound, req.AssetID, req.SpaceID)
			}
			asset := params.Asset.Data
			if asset.Bookable == req.Bookable {
				return nil // no-op
			}
			asset.Bookable = req.Bookable
			asset.UpdatedAt = params.Started
			asset.UpdatedBy = params.UserID()
			params.AssetUpdates = append(params.AssetUpdates,
				update.ByFieldName("bookable", req.Bookable),
				update.ByFieldName("updatedAt", asset.UpdatedAt),
				update.ByFieldName("updatedBy", asset.UpdatedBy),
			)
			return nil
		})
}
