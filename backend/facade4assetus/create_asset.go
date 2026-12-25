package facade4assetus

import (
	"context"
	"fmt"
	"strings"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/dal4assetus"
	"github.com/sneat-co/assetus/backend/dbo4assetus"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	_ "github.com/sneat-co/assetus/backend/extras4assetus" // register typed-extra factories
	"github.com/sneat-co/sneat-core-modules/spaceus/receipts4spaceus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
)

// CreateAsset creates an asset owned by the request's Space. Membership of the
// Space is enforced by the underlying module worker (non-members are rejected
// before any write). The owner is the Space, status defaults to Active,
// condition is set by the creator, and visibility defaults to the Space's
// default visibility unless an override is supplied. A repeated request ID
// creates nothing and returns the asset of the first request.
func CreateAsset(ctx facade.ContextWithUser, request dto4assetus.CreateAssetRequest) (response dto4assetus.CreateAssetResponse, err error) {
	change := newChange(toolAssetCreate, request.RequestID, request)
	request.Name = strings.TrimSpace(request.Name)
	if err = request.Validate(); err != nil {
		return
	}
	assetID := newAssetID()
	err = dal4assetus.RunAssetWorker(ctx, request.SpaceID, assetID,
		func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *dal4assetus.AssetWorkerParams) (err error) {
			response = dto4assetus.CreateAssetResponse{} // the transaction can run more than once
			if err = params.GetRecords(ctx, tx); err != nil {
				return fmt.Errorf("failed to load space module records: %w", err)
			}
			pending, applied, err := receipts4spaceus.Begin(ctx, tx, params.SpaceWorkerParams, change)
			if err != nil {
				return err
			}
			if applied != nil {
				response, err = alreadyCreated(ctx, tx, request.SpaceID, applied)
				return err
			}

			visibility := request.Visibility
			if visibility == "" {
				visibility = const4assetus.DefaultVisibilityForSpaceType(params.Space.Data.Type)
			}

			now := params.Started
			userID := params.UserID()

			status := request.Status
			if status == "" {
				status = const4assetus.StatusActive
			}

			asset := params.Asset.Data
			asset.AssetBase = dbo4assetus.AssetBase{
				Name:            request.Name,
				Description:     request.Description,
				Category:        request.Category,
				Condition:       request.Condition,
				Status:          status,
				Visibility:      visibility,
				AcquisitionDate: request.AcquisitionDate,
				PurchasePrice:   request.PurchasePrice,
				EstimatedValue:  request.EstimatedValue,
				Location:        request.Location,
				Notes:           request.Notes,
				Tags:            request.Tags,

				// Unified (superset) optional fields.
				Type:                request.Type,
				Possession:          request.Possession,
				CountryID:           request.CountryID,
				ParentCategoryID:    request.ParentCategoryID,
				YearOfBuild:         request.YearOfBuild,
				IsRequest:           request.IsRequest,
				Geo:                 request.Geo,
				AssetDates:          request.AssetDates,
				WithCustomFields:    request.WithCustomFields,
				Totals:              request.Totals,
				CanHaveIncome:       request.CanHaveIncome,
				CanHaveExpense:      request.CanHaveExpense,
				FinancialDirection:  request.FinancialDirection,
				Liabilities:         request.Liabilities,
				NotUsedServiceTypes: request.NotUsedServiceTypes,

				WithAssetRelationships: request.WithAssetRelationships,
				WithExtraField:         request.WithExtraField,
			}
			asset.SpaceIDs = []coretypes.SpaceID{request.SpaceID}
			asset.CreatedAt = now
			asset.CreatedBy = userID
			asset.UpdatedAt = now
			asset.UpdatedBy = userID

			if err = asset.Validate(); err != nil {
				if request.RequestID != "" {
					return badAsset(err)
				}
				return fmt.Errorf("formed asset is not valid: %w", err)
			}
			if err = tx.Insert(ctx, params.Asset.Record); err != nil {
				return fmt.Errorf("failed to insert asset record: %w", err)
			}

			// Record the Purchased lifecycle event in the asset's append-only
			// history, in the same transaction as the asset insert.
			purchased := &dbo4assetus.AssetHistoryEventDbo{
				AssetHistoryEventBase: dbo4assetus.AssetHistoryEventBase{
					Type:       const4assetus.HistoryEventPurchased,
					OccurredAt: now,
					ActorRef:   userID,
				},
			}
			if err = dal4assetus.AppendHistoryEvent(ctx, tx, request.SpaceID, assetID, newHistoryEventID(), purchased); err != nil {
				return fmt.Errorf("failed to record Purchased history event: %w", err)
			}

			brief := dbo4assetus.BriefFromAsset(assetID, asset)
			if params.SpaceModuleEntry.Data.Assets == nil {
				params.SpaceModuleEntry.Data.Assets = make(dbo4assetus.AssetBriefs, 1)
			}
			params.SpaceModuleEntry.Data.Assets[assetID] = brief
			if params.SpaceModuleEntry.Record.Exists() {
				params.AddSpaceModuleUpdates(update.ByFieldPath([]string{"assets", assetID}, brief))
			} else {
				params.SpaceModuleEntry.Data.CreatedAt = now
				params.SpaceModuleEntry.Data.CreatedBy = userID
				if err = tx.Insert(ctx, params.SpaceModuleEntry.Record); err != nil {
					return fmt.Errorf("failed to insert assetus module entry: %w", err)
				}
			}

			if err = pending.Save(ctx, tx, assetID); err != nil {
				return err
			}

			response.ID = assetID
			response.Asset = asset
			if request.RequestID != "" {
				response.Revision = asset.Revision()
			}
			return nil
		})
	if err != nil {
		return dto4assetus.CreateAssetResponse{}, err
	}
	return
}

// alreadyCreated is the answer to a repeated request: the asset as it is now,
// or only its ID if it was removed from the Space since.
func alreadyCreated(ctx context.Context, tx dal.ReadwriteTransaction, spaceID coretypes.SpaceID, applied *receipts4spaceus.Applied) (response dto4assetus.CreateAssetResponse, err error) {
	response.ID = applied.ResultIDs[0]
	response.AlreadyApplied = applied
	asset := dal4assetus.NewAssetEntry(spaceID, response.ID)
	if err = dal4assetus.GetAssetForUpdate(ctx, tx, asset); err != nil {
		if record.IsNotFound(err) {
			return response, nil
		}
		return response, fmt.Errorf("failed to get the asset that was created before: %w", err)
	}
	response.Asset = asset.Data
	response.Revision = asset.Data.Revision()
	return response, nil
}
