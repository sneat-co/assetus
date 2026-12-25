package dto4assetus

import (
	"strings"

	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/dbo4assetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/sneat-co/sneat-core-modules/spaceus/receipts4spaceus"
	"github.com/sneat-co/sneat-go-core/validate"
	"github.com/strongo/validation"
)

// PatchAssetRequest changes only the fields that are sent. A field that is left
// out, or is null, keeps its value. An empty text clears an optional field.
type PatchAssetRequest struct {
	dto4spaceus.SpaceRequest
	receipts4spaceus.WithRequestID
	AssetID string `json:"assetID"`

	// Revision is the one that the caller got when it read the asset.
	Revision string `json:"revision"`

	Name              *string                  `json:"name,omitempty"`
	Description       *string                  `json:"description,omitempty"`
	Category          *const4assetus.Category  `json:"category,omitempty"`
	Type              *const4assetus.Type      `json:"type,omitempty"`
	Condition         *const4assetus.Condition `json:"condition,omitempty"`
	Location          *string                  `json:"location,omitempty"`
	Notes             *string                  `json:"notes,omitempty"`
	DateOfPurchase    *string                  `json:"dateOfPurchase,omitempty"`
	DateInsuredTill   *string                  `json:"dateInsuredTill,omitempty"`
	DateCertifiedTill *string                  `json:"dateCertifiedTill,omitempty"`
}

// Validate checks everything that does not depend on the stored asset. Its
// messages do not repeat what was sent, because errors are logged.
func (v PatchAssetRequest) Validate() error {
	if err := v.SpaceRequest.Validate(); err != nil {
		return err
	}
	if err := v.ValidateRequestID(); err != nil {
		return err
	}
	if err := validate.RecordID(v.AssetID); err != nil {
		return validation.NewErrBadRequestFieldValue("assetID", "must be the ID of an asset")
	}
	if strings.TrimSpace(v.Revision) == "" {
		return validation.NewErrRequestIsMissingRequiredField("revision")
	}
	if v.Name == nil && v.Description == nil && v.Category == nil && v.Type == nil && v.Condition == nil &&
		v.Location == nil && v.Notes == nil &&
		v.DateOfPurchase == nil && v.DateInsuredTill == nil && v.DateCertifiedTill == nil {
		return validation.NewBadRequestError(validation.NewValidationError("at least one field to change is required"))
	}
	if v.Name != nil && strings.TrimSpace(*v.Name) == "" {
		return validation.NewErrBadRequestFieldValue("name", "is required and cannot be cleared")
	}
	if v.Category != nil && const4assetus.ValidateCategory(*v.Category) != nil {
		return validation.NewErrBadRequestFieldValue("category", "is required and must be a known category")
	}
	if v.Condition != nil && const4assetus.ValidateConditionOptional(*v.Condition) != nil {
		return validation.NewErrBadRequestFieldValue("condition", "must be a known condition or empty")
	}
	for _, date := range []struct {
		field string
		value *string
	}{
		{"dateOfPurchase", v.DateOfPurchase},
		{"dateInsuredTill", v.DateInsuredTill},
		{"dateCertifiedTill", v.DateCertifiedTill},
	} {
		if date.value == nil || *date.value == "" {
			continue
		}
		if _, err := validate.DateString(*date.value); err != nil {
			return validation.NewErrBadRequestFieldValue(date.field, "must be a date like 2027-01-31 or empty")
		}
	}
	return nil
}

// PatchAssetResponse returns the asset as it is now.
type PatchAssetResponse struct {
	ID string `json:"id"`
	// Asset and Revision are left out only if the change had been made before
	// and the asset was removed since.
	Asset    *dbo4assetus.AssetDbo `json:"asset,omitempty"`
	Revision string                `json:"revision,omitempty"`
	// AlreadyApplied is set if an earlier request with this ID made the change.
	AlreadyApplied *receipts4spaceus.Applied `json:"alreadyApplied,omitempty"`
}
