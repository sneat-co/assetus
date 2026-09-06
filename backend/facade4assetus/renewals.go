package facade4assetus

import (
	"sort"
	"time"

	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/dbo4assetus"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/assetus/backend/extras4assetus"
	"github.com/sneat-co/sneat-core-modules/core/extra"
	"github.com/sneat-co/sneat-go-core/facade"
)

const defaultRenewalsWithinDays = 365

func vehicleExtra(a *dbo4assetus.AssetDbo) (*extras4assetus.AssetVehicleExtra, bool) {
	return typedExtra[*extras4assetus.AssetVehicleExtra](a, extras4assetus.AssetExtraTypeVehicle)
}
func utilityExtra(a *dbo4assetus.AssetDbo) (*extras4assetus.AssetUtilityExtra, bool) {
	return typedExtra[*extras4assetus.AssetUtilityExtra](a, extras4assetus.AssetExtraTypeUtility)
}
func applianceExtra(a *dbo4assetus.AssetDbo) (*extras4assetus.AssetApplianceExtra, bool) {
	return typedExtra[*extras4assetus.AssetApplianceExtra](a, extras4assetus.AssetExtraTypeAppliance)
}
func electronicsExtra(a *dbo4assetus.AssetDbo) (*extras4assetus.AssetElectronicsExtra, bool) {
	return typedExtra[*extras4assetus.AssetElectronicsExtra](a, extras4assetus.AssetExtraTypeElectronics)
}
func digitalAssetExtra(a *dbo4assetus.AssetDbo) (*extras4assetus.AssetDigitalAssetExtra, bool) {
	return typedExtra[*extras4assetus.AssetDigitalAssetExtra](a, extras4assetus.AssetExtraTypeDigitalAsset)
}

// typedExtra resolves an asset's typed extra when its extraType matches.
func typedExtra[T any](a *dbo4assetus.AssetDbo, want extra.Type) (T, bool) {
	var zero T
	if a == nil || a.ExtraType != want {
		return zero, false
	}
	data, err := a.GetExtraData()
	if err != nil {
		return zero, false
	}
	t, ok := data.(T)
	return t, ok
}

// ListRenewals returns the upcoming renewals/expiries across every asset type in
// a Space (documents, utilities, warranties, vehicle NCT/tax/service, appliance
// service …), due on or before today + WithinDays (default 365, incl. overdue),
// soonest first. Membership is enforced (via ListAssets). This is the source a
// Calendarius sync consumes to create renewal happenings (yearly recurrence for
// Period == "yearly").
func ListRenewals(ctx facade.ContextWithUser, request dto4assetus.RenewalsRequest) (response dto4assetus.RenewalsResponse, err error) {
	if err = request.Validate(); err != nil {
		return
	}
	withinDays := request.WithinDays
	if withinDays <= 0 {
		withinDays = defaultRenewalsWithinDays
	}
	all, err := ListAssets(ctx, dto4assetus.ListAssetsRequest{SpaceRequest: request.SpaceRequest})
	if err != nil {
		return response, err
	}
	cutoff := time.Now().AddDate(0, 0, withinDays).Format("2006-01-02")
	for _, item := range all.Assets {
		for _, r := range collectRenewals(item.ID, item.Asset) {
			if r.DueOn == "" || r.DueOn > cutoff {
				continue
			}
			response.Renewals = append(response.Renewals, r)
		}
	}
	sort.SliceStable(response.Renewals, func(i, j int) bool {
		return response.Renewals[i].DueOn < response.Renewals[j].DueOn
	})
	return response, nil
}

// collectRenewals extracts every renewal/expiry date carried by an asset.
func collectRenewals(assetID string, a *dbo4assetus.AssetDbo) []dto4assetus.RenewalItem {
	if a == nil {
		return nil
	}
	mk := func(kind, dueOn string, period dto4assetus.RenewalPeriod) dto4assetus.RenewalItem {
		return dto4assetus.RenewalItem{
			AssetID: assetID, AssetName: a.Name, Category: string(a.Category),
			Kind: kind, DueOn: dueOn, Period: period,
		}
	}
	var out []dto4assetus.RenewalItem
	switch a.ExtraType {
	case extras4assetus.AssetExtraTypeDocument:
		if doc, ok := documentExtra(a); ok && doc.ExpiresOn != "" {
			period := dto4assetus.RenewalPeriodOnce
			if a.Type == const4assetus.TypeDocumentInsurance || a.Type == const4assetus.TypeDocumentHomeInsurance {
				period = dto4assetus.RenewalPeriodYearly
			}
			out = append(out, mk(string(a.Type), doc.ExpiresOn, period))
		}
	case extras4assetus.AssetExtraTypeUtility:
		if u, ok := utilityExtra(a); ok {
			if u.RenewalDate != "" {
				out = append(out, mk("utility", u.RenewalDate, dto4assetus.RenewalPeriodYearly))
			}
			if u.ContractEndsOn != "" {
				out = append(out, mk("contract", u.ContractEndsOn, dto4assetus.RenewalPeriodOnce))
			}
		}
	case extras4assetus.AssetExtraTypeVehicle:
		if v, ok := vehicleExtra(a); ok {
			out = appendDate(out, mk, "nct", v.NctExpires, dto4assetus.RenewalPeriodYearly)
			out = appendDate(out, mk, "tax", v.TaxExpires, dto4assetus.RenewalPeriodYearly)
			out = appendDate(out, mk, "service", v.NextServiceDue, dto4assetus.RenewalPeriodYearly)
			out = appendDate(out, mk, "warranty", v.WarrantyExpiresOn, dto4assetus.RenewalPeriodOnce)
		}
	case extras4assetus.AssetExtraTypeAppliance:
		if ap, ok := applianceExtra(a); ok {
			out = appendDate(out, mk, "warranty", ap.WarrantyExpiresOn, dto4assetus.RenewalPeriodOnce)
			out = appendDate(out, mk, "service", ap.NextServiceDue, dto4assetus.RenewalPeriodYearly)
		}
	case extras4assetus.AssetExtraTypeElectronics:
		if el, ok := electronicsExtra(a); ok {
			out = appendDate(out, mk, "warranty", el.WarrantyExpiresOn, dto4assetus.RenewalPeriodOnce)
		}
	case extras4assetus.AssetExtraTypeDigitalAsset:
		if digital, ok := digitalAssetExtra(a); ok && digital.RenewalDate != "" {
			item := mk("digital_renewal", digital.RenewalDate, dto4assetus.RenewalPeriodYearly)
			item.Amount = digital.RenewalCost
			out = append(out, item)
		}
	}
	return out
}

func appendDate(
	out []dto4assetus.RenewalItem,
	mk func(kind, dueOn string, period dto4assetus.RenewalPeriod) dto4assetus.RenewalItem,
	kind, dueOn string, period dto4assetus.RenewalPeriod,
) []dto4assetus.RenewalItem {
	if dueOn == "" {
		return out
	}
	return append(out, mk(kind, dueOn, period))
}
