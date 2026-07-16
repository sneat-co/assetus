package dbo4assetus

import "fmt"

// ConfirmationMode declares whether a new booking against this asset requires
// vendor confirmation. Mirrors the eventius vocabulary (auto | manual).
// REQ:confirmation-mode (eventius/asset-bookings, owner decision 2026-07-16).
type ConfirmationMode string

const (
	ConfirmationModeAuto   ConfirmationMode = "auto"
	ConfirmationModeManual ConfirmationMode = "manual"
)

// ValidateConfirmationMode returns an error if m is not one of "", "auto" or
// "manual". Empty means unset: the effective default downstream is auto.
func ValidateConfirmationMode(m ConfirmationMode) error {
	switch m {
	case "", ConfirmationModeAuto, ConfirmationModeManual:
		return nil
	default:
		return fmt.Errorf("assetus: invalid confirmationMode: %q (expected empty, %q or %q)",
			m, ConfirmationModeAuto, ConfirmationModeManual)
	}
}
