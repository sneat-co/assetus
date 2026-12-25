package facade4assetus

import (
	"fmt"
	"strings"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/assetus/backend/dal4assetus"
	"github.com/sneat-co/assetus/backend/dbo4assetus"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/receipts4spaceus"
	"github.com/sneat-co/sneat-go-core/facade"
)

// PatchAsset changes only the fields that are sent, if the asset still has the
// revision that the caller has read. Every other stored field and the history
// are untouched. Membership of the owning Space is enforced.
func PatchAsset(ctx facade.ContextWithUser, request dto4assetus.PatchAssetRequest) (response dto4assetus.PatchAssetResponse, err error) {
	if err = request.Validate(); err != nil {
		return
	}
	change := newChange(toolAssetPatch, request.RequestID, request)
	err = dal4assetus.RunAssetWorker(ctx, request.SpaceID, request.AssetID,
		func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *dal4assetus.AssetWorkerParams) (err error) {
			response = dto4assetus.PatchAssetResponse{} // the transaction can run more than once
			if err = params.GetRecords(ctx, tx); err != nil {
				return fmt.Errorf("failed to load module entry: %w", err)
			}
			// The receipt comes before the other checks: a repeated request
			// always has an old revision, and the asset can be gone by now.
			pending, applied, err := receipts4spaceus.Begin(ctx, tx, params.SpaceWorkerParams, change)
			if err != nil {
				return err
			}
			asset := params.Asset.Data
			exists := params.Asset.Record.Exists()
			if applied != nil {
				response.ID = request.AssetID
				response.AlreadyApplied = applied
				if exists {
					response.Asset = asset
					response.Revision = asset.Revision()
				}
				return nil
			}
			if !exists {
				return fmt.Errorf("%w: %w: asset %q not found in space %q", facade.ErrNotFound, record.ErrRecordNotFound, request.AssetID, request.SpaceID)
			}
			if request.Revision != asset.Revision() {
				return fmt.Errorf("%w: the asset has changed since this revision, read it again", facade.ErrConflict)
			}

			params.AssetUpdates = applyPatch(asset, request)
			// The time as it is stored, so that this answer equals the next read.
			asset.UpdatedAt = params.Started.UTC().Truncate(time.Microsecond)
			asset.UpdatedBy = params.UserID()
			params.AssetUpdates = append(params.AssetUpdates,
				update.ByFieldName("updatedAt", asset.UpdatedAt),
				update.ByFieldName("updatedBy", asset.UpdatedBy),
			)
			if err = asset.Validate(); err != nil {
				return badAsset(err)
			}

			// Keep the denormalized brief on the module entry in sync.
			if params.SpaceModuleEntry.Record.Exists() {
				brief := dbo4assetus.BriefFromAsset(request.AssetID, asset)
				if params.SpaceModuleEntry.Data.Assets == nil {
					params.SpaceModuleEntry.Data.Assets = make(dbo4assetus.AssetBriefs, 1)
				}
				params.SpaceModuleEntry.Data.Assets[request.AssetID] = brief
				params.AddSpaceModuleUpdates(update.ByFieldPath([]string{"assets", request.AssetID}, brief))
			}
			if err = pending.Save(ctx, tx, request.AssetID); err != nil {
				return err
			}
			response.ID = request.AssetID
			response.Asset = asset
			response.Revision = asset.Revision()
			return nil
		})
	if err != nil {
		return dto4assetus.PatchAssetResponse{}, err
	}
	return
}

// applyPatch sets the sent fields on asset and returns the same changes for the
// stored record.
func applyPatch(asset *dbo4assetus.AssetDbo, request dto4assetus.PatchAssetRequest) (updates []update.Update) {
	if request.Name != nil {
		name := strings.TrimSpace(*request.Name)
		request.Name = &name
	}
	updates = patchField(updates, "name", &asset.Name, request.Name)
	updates = patchField(updates, "description", &asset.Description, request.Description)
	updates = patchField(updates, "category", &asset.Category, request.Category)
	updates = patchField(updates, "type", &asset.Type, request.Type)
	updates = patchField(updates, "condition", &asset.Condition, request.Condition)
	updates = patchField(updates, "location", &asset.Location, request.Location)
	updates = patchField(updates, "notes", &asset.Notes, request.Notes)
	updates = patchField(updates, "dateOfPurchase", &asset.DateOfPurchase, request.DateOfPurchase)
	updates = patchField(updates, "dateInsuredTill", &asset.DateInsuredTill, request.DateInsuredTill)
	updates = patchField(updates, "dateCertifiedTill", &asset.DateCertifiedTill, request.DateCertifiedTill)
	return updates
}

func patchField[T ~string](updates []update.Update, name string, field, sent *T) []update.Update {
	if sent == nil {
		return updates
	}
	*field = *sent
	if *sent == "" {
		return append(updates, update.ByFieldName(name, update.DeleteField))
	}
	return append(updates, update.ByFieldName(name, string(*sent)))
}
