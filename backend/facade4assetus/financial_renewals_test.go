package facade4assetus

import (
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"

	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/assetus/backend/extras4assetus"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

func TestListFinancialRenewalsProjectsYearlyDatesAndKeepsOneOffDatesLiteral(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	seedExtraAsset(t, ctx, spaceID, "Car", const4assetus.CategoryVehicles, "",
		extras4assetus.AssetExtraTypeVehicle,
		map[string]any{"make": "Toyota", "model": "Corolla", "nctExpires": "2020-02-29", "warrantyExpiresOn": "2020-02-28"})

	response, err := ListFinancialRenewals(userCtx(ctx, testUserID), dto4assetus.FinancialRenewalsRequest{
		SpaceRequest: spaceRequest(spaceID), FromDate: "2026-02-01", ToDate: "2026-03-01", PageSize: 64,
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.Renewals == nil || response.HasMore || response.NextCursor != "" {
		t.Fatalf("unexpected page metadata: %+v", response)
	}
	if len(response.Renewals) != 1 || response.Renewals[0].Kind != "nct" || response.Renewals[0].DueOn != "2026-02-28" {
		t.Fatalf("renewals = %+v, want the clamped yearly NCT only", response.Renewals)
	}
	if len(response.OverdueRenewals) != 2 {
		t.Fatalf("overdue source reminders = %+v", response.OverdueRenewals)
	}
	for _, overdue := range response.OverdueRenewals {
		if overdue.TemporalBasis != "recorded_overdue" || overdue.Amount != nil {
			t.Fatalf("overdue reminder asserted payment state or amount: %+v", overdue)
		}
	}
}

func TestListFinancialRenewalsNeverProjectsBeforeSourceAnchor(t *testing.T) {
	item := dto4assetus.RenewalItem{AssetID: "car", Kind: "tax", DueOn: "2027-09-15", Period: dto4assetus.RenewalPeriodYearly}
	from := mustDate(t, "2026-09-01")
	to := mustDate(t, "2026-09-30")
	if got := renewalOccurrencesInWindow(item, from, to); len(got) != 0 {
		t.Fatalf("invented a pre-anchor renewal: %+v", got)
	}
}

func TestListFinancialRenewalsReturnsAuthoritativeDigitalRenewalCost(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	seedExtraAsset(t, ctx, spaceID, "example.com", const4assetus.CategoryDigitalAsset, const4assetus.TypeDigitalDomain,
		extras4assetus.AssetExtraTypeDigitalAsset,
		map[string]any{"identifier": "example.com", "renewalDate": "2026-11-10", "renewalCost": map[string]any{"currency": "EUR", "value": 1500}})
	response, err := ListFinancialRenewals(userCtx(ctx, testUserID), dto4assetus.FinancialRenewalsRequest{
		SpaceRequest: spaceRequest(spaceID), FromDate: "2026-11-01", ToDate: "2026-11-30", PageSize: 64,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(response.Renewals) != 1 || response.Renewals[0].Amount == nil || response.Renewals[0].Amount.Value != 1500 || response.Renewals[0].Amount.Currency != "EUR" {
		t.Fatalf("digital renewal = %+v", response.Renewals)
	}
}

func TestListFinancialRenewalsUsesBoundedAssetCursorPages(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	for _, name := range []string{"Car A", "Car B"} {
		seedExtraAsset(t, ctx, spaceID, name, const4assetus.CategoryVehicles, "",
			extras4assetus.AssetExtraTypeVehicle, map[string]any{"make": "Toyota", "model": "Corolla", "taxExpires": "2020-09-15"})
	}
	request := dto4assetus.FinancialRenewalsRequest{
		SpaceRequest: spaceRequest(spaceID), FromDate: "2026-09-01", ToDate: "2026-09-30", PageSize: 1,
	}
	first, err := ListFinancialRenewals(userCtx(ctx, testUserID), request)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Renewals) != 1 || !first.HasMore || first.NextCursor == "" {
		t.Fatalf("first page = %+v", first)
	}
	if first.SnapshotConsistent || first.IncompleteReason == "" {
		t.Fatalf("paged response made a false snapshot claim: %+v", first)
	}
	request.Cursor = first.NextCursor
	mismatched := request
	mismatched.FromDate = "2026-08-01"
	if _, err := ListFinancialRenewals(userCtx(ctx, testUserID), mismatched); err == nil {
		t.Fatal("cursor was accepted for a different query window")
	}
	second, err := ListFinancialRenewals(userCtx(ctx, testUserID), request)
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Renewals) != 1 || second.HasMore || second.NextCursor != "" {
		t.Fatalf("second page = %+v", second)
	}
	if first.Renewals[0].AssetID == second.Renewals[0].AssetID {
		t.Fatal("asset cursor repeated the first asset")
	}
}

func mustDate(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

func TestListFinancialRenewalsDisclosesEmptyAssetPageWithMore(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	seedExtraAsset(t, ctx, spaceID, "Car", const4assetus.CategoryVehicles, "",
		extras4assetus.AssetExtraTypeVehicle, map[string]any{"make": "Toyota", "model": "Corolla", "taxExpires": "2020-09-15"})
	for _, name := range []string{"Book A", "Book B", "Book C"} {
		if _, err := CreateAsset(userCtx(ctx, testUserID), dto4assetus.CreateAssetRequest{
			SpaceRequest: spaceRequest(spaceID), Name: name, Category: const4assetus.CategoryBooks,
		}); err != nil {
			t.Fatal(err)
		}
	}
	request := dto4assetus.FinancialRenewalsRequest{
		SpaceRequest: spaceRequest(spaceID), FromDate: "2026-09-01", ToDate: "2026-09-30", PageSize: 1,
	}
	sawEmptyWithMore := false
	for {
		page, err := ListFinancialRenewals(userCtx(ctx, testUserID), request)
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Renewals) == 0 && page.HasMore {
			sawEmptyWithMore = true
		}
		if !page.HasMore {
			break
		}
		request.Cursor = page.NextCursor
	}
	if !sawEmptyWithMore {
		t.Fatal("test did not observe an empty asset page that truthfully disclosed more pages")
	}
}

func TestListFinancialRenewalsRejectsNonMemberAndUnboundedWindow(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	request := dto4assetus.FinancialRenewalsRequest{
		SpaceRequest: spaceRequest(spaceID), FromDate: "2026-01-01", ToDate: "2026-12-31", PageSize: 64,
	}
	if _, err := ListFinancialRenewals(userCtx(ctx, "intruder"), request); err == nil {
		t.Fatal("non-member read was accepted")
	}
	request.ToDate = "2027-01-02"
	if _, err := ListFinancialRenewals(userCtx(ctx, testUserID), request); err == nil {
		t.Fatal("unbounded renewal window was accepted")
	}
}

// A cursor is bound to one authorized query. Changing its Space or window must
// not turn an authorized first page into an unrelated continuation.
func TestFinancialRenewalsRejectsReboundAndMalformedCursors(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	request := dto4assetus.FinancialRenewalsRequest{
		SpaceRequest: spaceRequest(spaceID), FromDate: "2026-09-01", ToDate: "2026-09-30", PageSize: 1,
	}
	cursor, err := encodeFinancialRenewalCursor(request, "asset-a")
	if err != nil {
		t.Fatal(err)
	}
	request.Cursor = cursor
	cases := []struct {
		name   string
		change func(*dto4assetus.FinancialRenewalsRequest)
	}{
		{"other Space", func(r *dto4assetus.FinancialRenewalsRequest) { r.SpaceID = "private-space" }},
		{"different end", func(r *dto4assetus.FinancialRenewalsRequest) { r.ToDate = "2026-10-01" }},
		{"different page size", func(r *dto4assetus.FinancialRenewalsRequest) { r.PageSize = 2 }},
		{"invalid encoding", func(r *dto4assetus.FinancialRenewalsRequest) { r.Cursor = "!" }},
		{"invalid JSON", func(r *dto4assetus.FinancialRenewalsRequest) {
			r.Cursor = base64.RawURLEncoding.EncodeToString([]byte("{"))
		}},
		{"reserved document escape", func(r *dto4assetus.FinancialRenewalsRequest) {
			payload, marshalErr := json.Marshal(financialRenewalCursor{Version: 1, AssetID: "other%2Fasset", QuerySum: financialRenewalQuerySum(*r)})
			if marshalErr != nil {
				t.Fatal(marshalErr)
			}
			r.Cursor = base64.RawURLEncoding.EncodeToString(payload)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changed := request
			tc.change(&changed)
			response, err := ListFinancialRenewals(userCtx(ctx, testUserID), changed)
			if err == nil || len(response.Renewals) != 0 || response.SnapshotConsistent {
				t.Fatalf("invalid continuation returned trusted data: response=%+v error=%v", response, err)
			}
		})
	}
}

func TestFinancialRenewalsEmptyMaximumWindowIsComplete(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	response, err := ListFinancialRenewals(userCtx(ctx, testUserID), dto4assetus.FinancialRenewalsRequest{
		SpaceRequest: spaceRequest(spaceID), FromDate: "2024-01-01", ToDate: "2024-12-31", PageSize: 64,
	})
	if err != nil || !response.SnapshotConsistent || response.HasMore || response.Renewals == nil || response.OverdueRenewals == nil {
		t.Fatalf("366-day empty query must be complete: response=%+v error=%v", response, err)
	}
}
