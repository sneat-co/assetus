package dto4assetus

import (
	"github.com/sneat-co/assetus/backend/dbo4assetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/strongo/validation"
)

// MaxAssetsPageSize is the largest page of assets, and the size of a page if a
// request has only a cursor.
const MaxAssetsPageSize = 100

// ListAssetsRequest lists the assets owned by a Space: all of them, or one page
// if there is a limit or a cursor.
type ListAssetsRequest struct {
	dto4spaceus.SpaceRequest
	Limit  int    `json:"limit,omitempty"`
	Cursor string `json:"cursor,omitempty"`
}

// Validate validates the request.
func (v ListAssetsRequest) Validate() error {
	if err := v.SpaceRequest.Validate(); err != nil {
		return err
	}
	if v.Limit < 0 || v.Limit > MaxAssetsPageSize {
		return validation.NewErrBadRequestFieldValue("limit", "must be a number from 1 to 100")
	}
	return nil
}

// AssetListItem is one asset in a ListAssetsResponse (the asset record plus its id).
type AssetListItem struct {
	ID    string                `json:"id"`
	Asset *dbo4assetus.AssetDbo `json:"asset"`
	// Revision is returned only in a page. See GetAssetResponse.
	Revision string `json:"revision,omitempty"`
}

// ListAssetsResponse returns the assets owned by a Space. Consumers filter by
// category/type/extra — e.g. ReQuoter selects the vehicle, its linked insurance
// policy (extra.insuredAssetID == vehicleID) and the driving licence.
type ListAssetsResponse struct {
	Assets []AssetListItem `json:"assets"`
	// NextCursor is set if there is a next page.
	NextCursor string `json:"nextCursor,omitempty"`
}
