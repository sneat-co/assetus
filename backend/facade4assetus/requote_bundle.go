package facade4assetus

import (
	"sort"

	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/sneat-go-core/facade"
)

// GetReQuoteBundle returns, in one call, everything ReQuoter needs to re-quote a
// vehicle: the vehicle asset, the insurance policies covering it (matched via
// extra.insuredAssetID, latest expiry first), and the Space's driving licences.
// Membership is enforced (via ListAssets). Assetus is the read-only source;
// ReQuoter/FillLess consume this and never write back.
func GetReQuoteBundle(ctx facade.ContextWithUser, request dto4assetus.ReQuoteBundleRequest) (response dto4assetus.ReQuoteBundleResponse, err error) {
	if err = request.Validate(); err != nil {
		return
	}
	all, err := ListAssets(ctx, dto4assetus.ListAssetsRequest{SpaceRequest: request.SpaceRequest})
	if err != nil {
		return response, err
	}
	response.Policies = make([]dto4assetus.AssetListItem, 0)
	response.Licences = make([]dto4assetus.AssetListItem, 0)

	type policy struct {
		item      dto4assetus.AssetListItem
		expiresOn string
	}
	var policies []policy

	for _, item := range all.Assets {
		if item.Asset == nil {
			continue
		}
		if item.ID == request.VehicleID && item.Asset.Category == const4assetus.CategoryVehicles {
			vehicle := item
			response.Vehicle = &vehicle
		}
		switch item.Asset.Type {
		case const4assetus.TypeDocumentInsurance:
			if doc, ok := documentExtra(item.Asset); ok && doc.CoveredAssetID() == request.VehicleID {
				policies = append(policies, policy{item: item, expiresOn: doc.ExpiresOn})
			}
		case const4assetus.TypeDocumentDrivingLicense:
			response.Licences = append(response.Licences, item)
		}
	}

	sort.SliceStable(policies, func(i, j int) bool {
		return policies[i].expiresOn > policies[j].expiresOn
	})
	for _, p := range policies {
		response.Policies = append(response.Policies, p.item)
	}
	return response, nil
}
