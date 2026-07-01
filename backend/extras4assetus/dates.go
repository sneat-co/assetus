package extras4assetus

import (
	"github.com/sneat-co/sneat-go-core/validate"
	"github.com/strongo/validation"
)

// validateOptionalDates validates each non-empty value as an ISO date string,
// returning a field-scoped error for the first invalid one.
func validateOptionalDates(dates map[string]string) error {
	for name, value := range dates {
		if value == "" {
			continue
		}
		if _, err := validate.DateString(value); err != nil {
			return validation.NewErrBadRecordFieldValue(name, err.Error())
		}
	}
	return nil
}
