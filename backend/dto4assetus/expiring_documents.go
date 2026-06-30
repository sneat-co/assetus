package dto4assetus

import (
	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/dbo4assetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
)

// ExpiringDocumentsRequest lists a Space's document assets whose validity
// (expiresOn) is on or before today + WithinDays. WithinDays <= 0 defaults to 90.
type ExpiringDocumentsRequest struct {
	dto4spaceus.SpaceRequest
	WithinDays int `json:"withinDays"`
}

// Validate validates the request.
func (v ExpiringDocumentsRequest) Validate() error {
	return v.SpaceRequest.Validate()
}

// ExpiringDocument is a document asset that is expiring (or already expired).
type ExpiringDocument struct {
	ID        string                `json:"id"`
	DocType   const4assetus.Type    `json:"docType,omitempty"`
	ExpiresOn string                `json:"expiresOn"`
	Asset     *dbo4assetus.AssetDbo `json:"asset"`
}

// ExpiringDocumentsResponse returns the expiring documents, soonest first.
type ExpiringDocumentsResponse struct {
	Documents []ExpiringDocument `json:"documents"`
}
