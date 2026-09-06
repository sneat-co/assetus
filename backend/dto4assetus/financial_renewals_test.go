package dto4assetus

import (
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"strings"
	"testing"
)

func TestFinancialRenewalsValidatesExactInclusiveWindowAndRequestBounds(t *testing.T) {
	valid := FinancialRenewalsRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: "space1"}, FromDate: "2024-01-01", ToDate: "2024-12-31", PageSize: 64,
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("366-day inclusive window rejected: %v", err)
	}
	cases := []struct {
		name   string
		change func(*FinancialRenewalsRequest)
	}{
		{"missing Space", func(r *FinancialRenewalsRequest) { r.SpaceID = "" }},
		{"invalid start", func(r *FinancialRenewalsRequest) { r.FromDate = "2024-02-30" }},
		{"invalid end", func(r *FinancialRenewalsRequest) { r.ToDate = "2024-13-01" }},
		{"reversed", func(r *FinancialRenewalsRequest) { r.ToDate = "2023-12-31" }},
		{"367 days", func(r *FinancialRenewalsRequest) { r.ToDate = "2025-01-01" }},
		{"zero page", func(r *FinancialRenewalsRequest) { r.PageSize = 0 }},
		{"oversized page", func(r *FinancialRenewalsRequest) { r.PageSize = 65 }},
		{"oversized cursor", func(r *FinancialRenewalsRequest) { r.Cursor = strings.Repeat("a", 1025) }},
		{"cursor whitespace", func(r *FinancialRenewalsRequest) { r.Cursor = " a " }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := valid
			tc.change(&request)
			if err := request.Validate(); err == nil {
				t.Fatal("invalid financial query accepted")
			}
		})
	}
}
