package dto4assetus

import (
	"strings"

	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/strongo/validation"
)

// ReQuoteBundleRequest asks for everything needed to re-quote a specific vehicle.
type ReQuoteBundleRequest struct {
	dto4spaceus.SpaceRequest
	VehicleID string `json:"vehicleID"`
}

// Validate validates the request.
func (v ReQuoteBundleRequest) Validate() error {
	if err := v.SpaceRequest.Validate(); err != nil {
		return err
	}
	if strings.TrimSpace(v.VehicleID) == "" {
		return validation.NewErrRequestIsMissingRequiredField("vehicleID")
	}
	return nil
}

// ReQuoteBundleResponse is the one-call car re-quote bundle: the vehicle, the
// insurance policies covering it (latest expiry first), and the Space's driving
// licences. ReQuoter (via FillLess) reads this to prefill a fresh quote.
type ReQuoteBundleResponse struct {
	Vehicle  *AssetListItem  `json:"vehicle,omitempty"`
	Policies []AssetListItem `json:"policies"`
	Licences []AssetListItem `json:"licences"`
}
