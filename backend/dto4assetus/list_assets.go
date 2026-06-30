package dto4assetus

import (
	"github.com/sneat-co/assetus/backend/dbo4assetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
)

// ListAssetsRequest lists all assets owned by a Space.
type ListAssetsRequest struct {
	dto4spaceus.SpaceRequest
}

// Validate validates the request.
func (v ListAssetsRequest) Validate() error {
	return v.SpaceRequest.Validate()
}

// AssetListItem is one asset in a ListAssetsResponse (the asset record plus its id).
type AssetListItem struct {
	ID    string                `json:"id"`
	Asset *dbo4assetus.AssetDbo `json:"asset"`
}

// ListAssetsResponse returns the assets owned by a Space. Consumers filter by
// category/type/extra — e.g. ReQuoter selects the vehicle, its linked insurance
// policy (extra.insuredAssetID == vehicleID) and the driving licence.
type ListAssetsResponse struct {
	Assets []AssetListItem `json:"assets"`
}
