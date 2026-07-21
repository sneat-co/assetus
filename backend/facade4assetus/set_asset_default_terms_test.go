package facade4assetus

import (
	"context"
	"errors"
	"testing"

	"github.com/crediterra/money"

	"github.com/dal-go/record"
	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/dbo4assetus"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/strongo/decimal"
)

// TestAC_AssetDefaultTermsSetAndReadable verifies AC: asset-default-terms-set-and-readable.
// It uses the escape-room fixture: a bookable asset with default terms set to
// EUR 20.00 per asset + EUR 10.00 per person, prepay optional.
// After setting, reading back must return the same values, and the computed total
// for 3 participants must be EUR 50.00 (20 + 10*3).
// A non-member attempt must be rejected.
func TestAC_AssetDefaultTermsSetAndReadable(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeCompany, testUserID)

	// Create the escape-room asset.
	created, err := CreateAsset(userCtx(ctx, testUserID), dto4assetus.CreateAssetRequest{
		SpaceRequest: spaceRequest(spaceID),
		Name:         "Escape Room Alpha",
		Category:     const4assetus.CategoryOther,
		Condition:    const4assetus.ConditionGood,
	})
	if err != nil {
		t.Fatalf("create asset: %v", err)
	}

	// EUR 20.00 per asset (value 2000 = 20 * 100), EUR 10.00 per person (value 1000).
	terms := &dbo4assetus.PaymentTerms{
		PerAsset:  money.Amount{Currency: "EUR", Value: decimal.Decimal64p2(2000)},
		PerPerson: money.Amount{Currency: "EUR", Value: decimal.Decimal64p2(1000)},
		Prepay:    dbo4assetus.PrepayOptional,
	}

	// Member sets default terms.
	if err = SetAssetDefaultTerms(userCtx(ctx, testUserID), SetAssetDefaultTermsRequest{
		SpaceID: spaceID,
		AssetID: created.ID,
		Terms:   terms,
	}); err != nil {
		t.Fatalf("member SetAssetDefaultTerms: %v", err)
	}

	// Read back and verify.
	got, err := GetAsset(userCtx(ctx, testUserID), dto4assetus.GetAssetRequest{
		SpaceRequest: spaceRequest(spaceID), AssetID: created.ID,
	})
	if err != nil {
		t.Fatalf("get asset after SetAssetDefaultTerms: %v", err)
	}
	if got.Asset.DefaultPaymentTerms == nil {
		t.Fatal("asset.DefaultPaymentTerms = nil, want non-nil")
	}
	dpt := got.Asset.DefaultPaymentTerms
	if dpt.PerAsset.Currency != "EUR" || dpt.PerAsset.Value != 2000 {
		t.Errorf("PerAsset = {%q, %v}, want {EUR, 2000}", dpt.PerAsset.Currency, dpt.PerAsset.Value)
	}
	if dpt.PerPerson.Currency != "EUR" || dpt.PerPerson.Value != 1000 {
		t.Errorf("PerPerson = {%q, %v}, want {EUR, 1000}", dpt.PerPerson.Currency, dpt.PerPerson.Value)
	}
	if dpt.Prepay != dbo4assetus.PrepayOptional {
		t.Errorf("Prepay = %q, want %q", dpt.Prepay, dbo4assetus.PrepayOptional)
	}

	// Computed total for 3 participants: PerAsset + PerPerson*3 = 2000 + 3000 = 5000 (EUR 50.00).
	const participants = 3
	total := dpt.PerAsset.Value + dpt.PerPerson.Value*decimal.Decimal64p2(participants)
	if total != 5000 {
		t.Errorf("total for %d participants = %v, want 5000 (EUR 50.00)", participants, total)
	}

	// Non-member attempt is rejected.
	const nonMember = "user-not-in-space"
	err = SetAssetDefaultTerms(userCtx(ctx, nonMember), SetAssetDefaultTermsRequest{
		SpaceID: spaceID,
		AssetID: created.ID,
		Terms:   terms,
	})
	if err == nil {
		t.Fatal("non-member SetAssetDefaultTerms: expected error, got nil")
	}
	// Must not be a not-found error — the record exists; the rejection is membership.
	if errors.Is(err, record.ErrRecordNotFound) {
		t.Fatalf("non-member SetAssetDefaultTerms: got ErrRecordNotFound, expected auth error")
	}
}

// TestSetAssetDefaultTerms_Clear verifies that setting terms then clearing them
// (Terms=nil) succeeds and the asset ends up with no DefaultPaymentTerms.
func TestSetAssetDefaultTerms_Clear(t *testing.T) {
	const spaceID coretypes.SpaceID = "space2"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeCompany, testUserID)

	created, err := CreateAsset(userCtx(ctx, testUserID), dto4assetus.CreateAssetRequest{
		SpaceRequest: spaceRequest(spaceID),
		Name:         "Escape Room Beta",
		Category:     const4assetus.CategoryOther,
		Condition:    const4assetus.ConditionGood,
	})
	if err != nil {
		t.Fatalf("create asset: %v", err)
	}

	terms := &dbo4assetus.PaymentTerms{
		PerAsset:  money.Amount{Currency: "EUR", Value: decimal.Decimal64p2(2000)},
		PerPerson: money.Amount{Currency: "EUR", Value: decimal.Decimal64p2(1000)},
		Prepay:    dbo4assetus.PrepayRequired,
	}

	// Set terms.
	if err = SetAssetDefaultTerms(userCtx(ctx, testUserID), SetAssetDefaultTermsRequest{
		SpaceID: spaceID,
		AssetID: created.ID,
		Terms:   terms,
	}); err != nil {
		t.Fatalf("SetAssetDefaultTerms (set): %v", err)
	}

	// Clear terms by passing nil.
	if err = SetAssetDefaultTerms(userCtx(ctx, testUserID), SetAssetDefaultTermsRequest{
		SpaceID: spaceID,
		AssetID: created.ID,
		Terms:   nil,
	}); err != nil {
		t.Fatalf("SetAssetDefaultTerms (clear): %v", err)
	}

	got, err := GetAsset(userCtx(ctx, testUserID), dto4assetus.GetAssetRequest{
		SpaceRequest: spaceRequest(spaceID), AssetID: created.ID,
	})
	if err != nil {
		t.Fatalf("get asset after clear: %v", err)
	}
	if got.Asset.DefaultPaymentTerms != nil {
		t.Errorf("asset.DefaultPaymentTerms = %+v after clear, want nil", got.Asset.DefaultPaymentTerms)
	}
}

// TestSetAssetDefaultTerms_RequestValidation covers missing required field errors.
func TestSetAssetDefaultTerms_RequestValidation(t *testing.T) {
	ctx := context.Background()
	if err := SetAssetDefaultTerms(userCtx(ctx, testUserID), SetAssetDefaultTermsRequest{AssetID: "a1"}); err == nil {
		t.Error("missing SpaceID: expected error, got nil")
	}
	if err := SetAssetDefaultTerms(userCtx(ctx, testUserID), SetAssetDefaultTermsRequest{SpaceID: "space1"}); err == nil {
		t.Error("missing AssetID: expected error, got nil")
	}
}

// TestSetAssetDefaultTerms_AssetNotFound covers the not-found branch.
func TestSetAssetDefaultTerms_AssetNotFound(t *testing.T) {
	const spaceID coretypes.SpaceID = "space3"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeCompany, testUserID)
	err := SetAssetDefaultTerms(userCtx(ctx, testUserID), SetAssetDefaultTermsRequest{
		SpaceID: spaceID,
		AssetID: "no-such-asset",
		Terms: &dbo4assetus.PaymentTerms{
			PerAsset: money.Amount{Currency: "EUR", Value: decimal.Decimal64p2(1000)},
			Prepay:   dbo4assetus.PrepayOptional,
		},
	})
	if !errors.Is(err, record.ErrRecordNotFound) {
		t.Errorf("SetAssetDefaultTerms on missing asset = %v, want ErrRecordNotFound", err)
	}
}
