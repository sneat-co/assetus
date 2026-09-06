package dto4assetus

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/crediterra/money"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
)

const (
	MaxFinancialRenewalsPageSize  = 64
	MaxFinancialRenewalWindowDays = 366
)

// RenewalsRequest lists upcoming renewals across all asset types.
type RenewalsRequest struct {
	dto4spaceus.SpaceRequest
	WithinDays int `json:"withinDays"`
}

// Validate validates the request.
func (v RenewalsRequest) Validate() error {
	return v.SpaceRequest.Validate()
}

// RenewalPeriod is how often a renewal recurs. Insurance/utility/NCT/tax/service
// recur yearly; passport/warranty/one-off expiries are actioned "once". A
// Calendarius sync turns a yearly renewal into a recurring (yearly) happening.
type RenewalPeriod = string

const (
	RenewalPeriodOnce   RenewalPeriod = "once"
	RenewalPeriodYearly RenewalPeriod = "yearly"
)

// RenewalItem is one upcoming renewal/expiry derived from an asset.
type RenewalItem struct {
	AssetID   string `json:"assetID"`
	AssetName string `json:"assetName,omitempty"`
	Category  string `json:"category,omitempty"`
	// Kind: insurance/home_insurance/life_insurance/warranty/nct/tax/service/
	// utility/contract/passport/driving_license/…
	Kind   string        `json:"kind"`
	DueOn  string        `json:"dueOn"` // ISO "YYYY-MM-DD"
	Period RenewalPeriod `json:"period"`
	// Amount is present only when Assetus owns an authoritative renewal cost.
	Amount *money.Amount `json:"amount,omitempty"`
	// TemporalBasis distinguishes a projected due date from a stale recorded
	// reminder. A recorded overdue date is not evidence of an unpaid bill.
	TemporalBasis string `json:"temporalBasis,omitempty"`
}

// RenewalsResponse returns upcoming renewals, soonest first. It is the source a
// Calendarius sync consumes to create renewal happenings.
type RenewalsResponse struct {
	Renewals []RenewalItem `json:"renewals"`
}

// FinancialRenewalsRequest scans one bounded page of Space assets and returns
// renewal occurrences derived for the exact inclusive date window.
type FinancialRenewalsRequest struct {
	dto4spaceus.SpaceRequest
	FromDate string `json:"fromDate"`
	ToDate   string `json:"toDate"`
	PageSize int    `json:"pageSize"`
	Cursor   string `json:"cursor,omitempty"`
}

func (v FinancialRenewalsRequest) Validate() error {
	if err := v.SpaceRequest.Validate(); err != nil {
		return err
	}
	from, err := time.Parse(time.DateOnly, v.FromDate)
	if err != nil || from.Format(time.DateOnly) != v.FromDate {
		return fmt.Errorf("fromDate must be a real ISO date")
	}
	to, err := time.Parse(time.DateOnly, v.ToDate)
	if err != nil || to.Format(time.DateOnly) != v.ToDate || to.Before(from) {
		return fmt.Errorf("toDate must be a real ISO date on or after fromDate")
	}
	if int(to.Sub(from).Hours()/24)+1 > MaxFinancialRenewalWindowDays {
		return fmt.Errorf("financial renewal window exceeds %d days", MaxFinancialRenewalWindowDays)
	}
	if v.PageSize < 1 || v.PageSize > MaxFinancialRenewalsPageSize {
		return fmt.Errorf("pageSize must be between 1 and %d", MaxFinancialRenewalsPageSize)
	}
	if len(v.Cursor) > 1024 || !utf8.ValidString(v.Cursor) || strings.TrimSpace(v.Cursor) != v.Cursor || strings.ContainsAny(v.Cursor, "\r\n") {
		return fmt.Errorf("cursor is invalid")
	}
	return nil
}

// FinancialRenewalsResponse can claim a consistent snapshot only when the
// bounded query finishes on its first page. Traversing multiple pages can
// observe asset mutations, even after the final page is reached.
type FinancialRenewalsResponse struct {
	Renewals           []RenewalItem `json:"renewals"`
	OverdueRenewals    []RenewalItem `json:"overdueRenewals"`
	HasMore            bool          `json:"hasMore"`
	NextCursor         string        `json:"nextCursor,omitempty"`
	SnapshotConsistent bool          `json:"snapshotConsistent"`
	IncompleteReason   string        `json:"incompleteReason,omitempty"`
}
