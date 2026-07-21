package facade4assetus

import (
	"fmt"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/assetus/backend/dal4assetus"
	"github.com/sneat-co/assetus/backend/dbo4assetus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
)

// SetConfirmationModeRequest carries the parameters for setting or clearing
// the asset-level default booking-confirmation mode.
type SetConfirmationModeRequest struct {
	SpaceID coretypes.SpaceID
	AssetID string
	// Mode is the new confirmation mode; empty clears back to unset
	// (the effective default downstream is auto).
	Mode dbo4assetus.ConfirmationMode
}

// Validate returns an error if required fields are missing or Mode is invalid.
func (r SetConfirmationModeRequest) Validate() error {
	if r.SpaceID == "" {
		return fmt.Errorf("spaceID is required")
	}
	if r.AssetID == "" {
		return fmt.Errorf("assetID is required")
	}
	if err := dbo4assetus.ValidateConfirmationMode(r.Mode); err != nil {
		return err
	}
	return nil
}

// SetConfirmationMode sets or clears the asset-level default booking
// confirmation mode. The caller must be a member of the owning space;
// non-members are rejected by RunAssetWorker.
func SetConfirmationMode(ctx facade.ContextWithUser, req SetConfirmationModeRequest) error {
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
			asset.ConfirmationMode = req.Mode
			asset.UpdatedAt = params.Started
			asset.UpdatedBy = params.UserID()
			params.AssetUpdates = append(params.AssetUpdates,
				update.ByFieldName("confirmationMode", req.Mode),
				update.ByFieldName("updatedAt", asset.UpdatedAt),
				update.ByFieldName("updatedBy", asset.UpdatedBy),
			)
			return nil
		})
}
