package facade4assetus

import (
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
