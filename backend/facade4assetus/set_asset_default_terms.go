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

// SetAssetDefaultTermsRequest carries the parameters for setting or clearing
// default PaymentTerms on a bookable asset.
type SetAssetDefaultTermsRequest struct {
	SpaceID coretypes.SpaceID
	AssetID string
	// Terms is the new default; nil clears the existing terms.
	Terms *dbo4assetus.PaymentTerms
}

// Validate returns an error if required fields are missing or Terms are invalid.
func (r SetAssetDefaultTermsRequest) Validate() error {
	if r.SpaceID == "" {
		return fmt.Errorf("spaceID is required")
	}
	if r.AssetID == "" {
		return fmt.Errorf("assetID is required")
	}
	if r.Terms != nil {
		if err := r.Terms.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// SetAssetDefaultTerms sets or clears the default PaymentTerms on an asset.
// The caller must be a member of the owning space; non-members are rejected by
// RunAssetWorker.
func SetAssetDefaultTerms(ctx facade.ContextWithUser, req SetAssetDefaultTermsRequest) error {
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
			asset.DefaultPaymentTerms = req.Terms
			asset.UpdatedAt = params.Started
			asset.UpdatedBy = params.UserID()
			params.AssetUpdates = append(params.AssetUpdates,
				update.ByFieldName("defaultPaymentTerms", req.Terms),
				update.ByFieldName("updatedAt", asset.UpdatedAt),
				update.ByFieldName("updatedBy", asset.UpdatedBy),
			)
			return nil
		})
}
