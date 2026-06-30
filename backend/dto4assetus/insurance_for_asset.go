package dto4assetus

import (
	"strings"

	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/strongo/validation"
)

// InsuranceForAssetRequest finds the insurance policies covering a given asset
// (the vehicle), via the documents' extra.insuredAssetID. The ReQuoter
// car → current-policy lookup.
type InsuranceForAssetRequest struct {
	dto4spaceus.SpaceRequest
	AssetID string `json:"assetID"`
}

// Validate validates the request.
func (v InsuranceForAssetRequest) Validate() error {
	if err := v.SpaceRequest.Validate(); err != nil {
		return err
	}
	if strings.TrimSpace(v.AssetID) == "" {
		return validation.NewErrRequestIsMissingRequiredField("assetID")
	}
	return nil
}

// InsuranceForAssetResponse returns the insurance policies covering the asset,
// latest expiry first (the current policy is element 0 when present).
type InsuranceForAssetResponse struct {
	Policies []AssetListItem `json:"policies"`
}
