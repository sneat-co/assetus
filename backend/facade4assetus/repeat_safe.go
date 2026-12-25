package facade4assetus

import (
	"encoding/json"
	"errors"

	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/receipts4spaceus"
	"github.com/strongo/validation"
)

// Names of the changes in their receipts. With another name, a request that is
// repeated across a deployment would be applied twice.
const (
	toolAssetCreate = "asset_create"
	toolAssetPatch  = "asset_patch"
)

// newChange describes a change for its receipt. It is called before the
// transaction with the request as it was received, and encodes it once: the
// transaction can run more than once, and every attempt must see the same
// content. The request must not contain the request ID: the receipt compares
// that one without regard to letter case, and the content exactly.
func newChange(tool, requestID string, request any) receipts4spaceus.Change {
	change := receipts4spaceus.Change{
		ExtID:     const4assetus.ExtensionID,
		Tool:      tool,
		RequestID: requestID,
		Content:   request,
	}
	// A request that cannot be encoded stays as it is, and Begin reports it.
	if content, err := json.Marshal(request); err == nil {
		change.Content = json.RawMessage(content)
	}
	return change
}

// badAsset tells the caller which field makes the asset invalid, for example a
// type that does not fit the category. It leaves out the value, because errors
// are logged.
func badAsset(err error) error {
	field := "asset"
	if bad, ok := errors.AsType[validation.ErrBadFieldValue](err); ok {
		field = bad.Field
	}
	return validation.NewErrBadRequestFieldValue(field, "has an invalid value or does not fit the rest of the asset")
}
