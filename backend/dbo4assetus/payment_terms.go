package dbo4assetus

import (
	"fmt"
	"time"

	"github.com/crediterra/money"
)

// PrepayMode mirrors paymentus.PrepayMode (identical string type):
// optional | required.
type PrepayMode string

const (
	PrepayOptional PrepayMode = "optional"
	PrepayRequired PrepayMode = "required"
)

// PaymentTerms mirrors paymentus.PaymentTerms field-for-field (import decision:
// assetus mirrors rather than imports paymentus to avoid cross-module coupling
// between two dalgo-only backends; field names and types are identical so
// eventius/backend's resolution ladder can map them as a unit without reflection).
//
// Mapping: PerAsset money.Amount, PerPerson money.Amount, Prepay PrepayMode,
// Deadline *time.Time.
type PaymentTerms struct {
	PerAsset  money.Amount `json:"perAsset" firestore:"perAsset"`
	PerPerson money.Amount `json:"perPerson" firestore:"perPerson"`
	Prepay    PrepayMode   `json:"prepay" firestore:"prepay"`
	Deadline  *time.Time   `json:"deadline,omitempty" firestore:"deadline,omitempty"`
}

// Validate checks that the terms are well-formed:
// - each amount >= 0
// - not both zero (an unpriced thing must not carry PaymentTerms)
// - same currency when both non-zero
// - Prepay is optional or required
func (t PaymentTerms) Validate() error {
	if t.PerAsset.Value < 0 {
		return fmt.Errorf("assetus: perAsset must not be negative: %v", t.PerAsset.Value)
	}
	if t.PerPerson.Value < 0 {
		return fmt.Errorf("assetus: perPerson must not be negative: %v", t.PerPerson.Value)
	}
	if t.PerAsset.Value == 0 && t.PerPerson.Value == 0 {
		return fmt.Errorf("assetus: both perAsset and perPerson are zero; unpriced asset must not carry PaymentTerms")
	}
	if t.PerAsset.Value != 0 {
		if err := t.PerAsset.Validate(); err != nil {
			return fmt.Errorf("assetus: invalid perAsset: %w", err)
		}
	}
	if t.PerPerson.Value != 0 {
		if err := t.PerPerson.Validate(); err != nil {
			return fmt.Errorf("assetus: invalid perPerson: %w", err)
		}
	}
	if t.PerAsset.Value != 0 && t.PerPerson.Value != 0 &&
		t.PerAsset.Currency != t.PerPerson.Currency {
		return fmt.Errorf("assetus: perAsset currency %q != perPerson currency %q",
			t.PerAsset.Currency, t.PerPerson.Currency)
	}
	switch t.Prepay {
	case PrepayOptional, PrepayRequired:
	default:
		return fmt.Errorf("assetus: invalid prepay: %q", t.Prepay)
	}
	return nil
}
