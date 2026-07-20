package facade4assetus

import (
	"context"
	"testing"

	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/assetus/backend/extras4assetus"
	"github.com/sneat-co/sneat-core-modules/core/extra"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

func seedExtraAsset(
	t *testing.T, ctx context.Context, spaceID coretypes.SpaceID, name string,
	cat const4assetus.Category, typ const4assetus.Type,
	extraType extra.Type, m map[string]any,
) string {
	t.Helper()
	resp, err := CreateAsset(userCtx(ctx, testUserID), dto4assetus.CreateAssetRequest{
		SpaceRequest: spaceRequest(spaceID),
		Name:         name,
		Category:     cat,
		Condition:    const4assetus.ConditionGood,
		Type:         typ,
		WithExtraField: extra.WithExtraField{
			ExtraType: extraType,
			Extra:     m,
		},
	})
	if err != nil {
		t.Fatalf("seed %q failed: %v", name, err)
	}
	return resp.ID
}

func TestListRenewals_SpansAssetTypesWithPeriodsAndSort(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)

	// Distinct past dates so cutoff includes them and order is deterministic.
	seedExtraAsset(t, ctx, spaceID, "Car", const4assetus.CategoryVehicles, "",
		extras4assetus.AssetExtraTypeVehicle,
		map[string]any{"make": "Toyota", "model": "Corolla", "nctExpires": "2020-01-01"})
	seedExtraAsset(t, ctx, spaceID, "Boiler", const4assetus.CategoryAppliances, "",
		extras4assetus.AssetExtraTypeAppliance,
		map[string]any{"warrantyExpiresOn": "2020-02-01"})
	seedDocument(t, ctx, spaceID, "Policy", const4assetus.TypeDocumentInsurance,
		map[string]any{"number": "P1", "expiresOn": "2020-03-01"})
	seedExtraAsset(t, ctx, spaceID, "Electricity", const4assetus.CategoryUtility, "",
		extras4assetus.AssetExtraTypeUtility,
		map[string]any{"provider": "Electric Ireland", "renewalDate": "2020-06-01"})
	// Far-future — excluded by a short window.
	seedExtraAsset(t, ctx, spaceID, "Laptop", const4assetus.CategoryElectronics, "",
		extras4assetus.AssetExtraTypeElectronics,
		map[string]any{"warrantyExpiresOn": "2099-01-01"})

	resp, err := ListRenewals(userCtx(ctx, testUserID), dto4assetus.RenewalsRequest{
		SpaceRequest: spaceRequest(spaceID), WithinDays: 30,
	})
	if err != nil {
		t.Fatalf("ListRenewals error: %v", err)
	}
	if len(resp.Renewals) != 4 {
		t.Fatalf("got %d renewals, want 4 (the 2099 laptop excluded): %+v", len(resp.Renewals), resp.Renewals)
	}
	// Sorted soonest-first: nct, appliance warranty, insurance, utility.
	wantOrder := []struct{ kind, dueOn, period string }{
		{"nct", "2020-01-01", dto4assetus.RenewalPeriodYearly},
		{"warranty", "2020-02-01", dto4assetus.RenewalPeriodOnce},
		{"insurance", "2020-03-01", dto4assetus.RenewalPeriodYearly},
		{"utility", "2020-06-01", dto4assetus.RenewalPeriodYearly},
	}
	for i, w := range wantOrder {
		got := resp.Renewals[i]
		if got.Kind != w.kind || got.DueOn != w.dueOn || got.Period != w.period {
			t.Errorf("renewal[%d] = {%s %s %s}, want {%s %s %s}",
				i, got.Kind, got.DueOn, got.Period, w.kind, w.dueOn, w.period)
		}
	}
}

func TestListRenewals_NonMemberRejected(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	if _, err := ListRenewals(userCtx(ctx, "intruder"), dto4assetus.RenewalsRequest{
		SpaceRequest: spaceRequest(spaceID),
	}); err == nil {
		t.Error("expected non-member to be rejected")
	}
}
