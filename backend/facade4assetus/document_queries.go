package facade4assetus

import (
	"sort"
	"time"

	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/dbo4assetus"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/assetus/backend/extras4assetus"
	"github.com/sneat-co/sneat-go-core/facade"
)

const defaultExpiringWithinDays = 90

// documentExtra returns the typed document extra of an asset, or false if the
// asset is not a document / carries no document extra.
func documentExtra(asset *dbo4assetus.AssetDbo) (*extras4assetus.AssetDocumentExtra, bool) {
	if asset == nil || asset.Category != const4assetus.CategoryDocument {
		return nil, false
	}
	data, err := asset.GetExtraData()
	if err != nil {
		return nil, false
	}
	doc, ok := data.(*extras4assetus.AssetDocumentExtra)
	return doc, ok
}

// ListExpiringDocuments returns the Space's document assets whose validity
// (expiresOn) is on or before today + WithinDays (default 90), including
// already-expired ones, soonest first. Membership is enforced (via ListAssets).
// Drives renewal reminders and the ReQuoter re-quote prompt (e.g. an insurance
// policy expiring soon).
func ListExpiringDocuments(ctx facade.ContextWithUser, request dto4assetus.ExpiringDocumentsRequest) (response dto4assetus.ExpiringDocumentsResponse, err error) {
	if err = request.Validate(); err != nil {
		return
	}
	withinDays := request.WithinDays
	if withinDays <= 0 {
		withinDays = defaultExpiringWithinDays
	}
	all, err := ListAssets(ctx, dto4assetus.ListAssetsRequest{SpaceRequest: request.SpaceRequest})
	if err != nil {
		return response, err
	}
	cutoff := time.Now().AddDate(0, 0, withinDays).Format("2006-01-02")
	for _, item := range all.Assets {
		doc, ok := documentExtra(item.Asset)
		if !ok || doc.ExpiresOn == "" || doc.ExpiresOn > cutoff {
			continue
		}
		response.Documents = append(response.Documents, dto4assetus.ExpiringDocument{
			ID:        item.ID,
			DocType:   item.Asset.Type,
			ExpiresOn: doc.ExpiresOn,
			Asset:     item.Asset,
		})
	}
	sort.SliceStable(response.Documents, func(i, j int) bool {
		return response.Documents[i].ExpiresOn < response.Documents[j].ExpiresOn
	})
	return response, nil
}

// FindInsuranceForAsset returns the insurance policies covering the given asset
// (the vehicle), matched via the documents' extra.insuredAssetID, latest expiry
// first. Membership is enforced (via ListAssets). This is the ReQuoter
// car → current-policy lookup.
func FindInsuranceForAsset(ctx facade.ContextWithUser, request dto4assetus.InsuranceForAssetRequest) (response dto4assetus.InsuranceForAssetResponse, err error) {
	if err = request.Validate(); err != nil {
		return
	}
	all, err := ListAssets(ctx, dto4assetus.ListAssetsRequest{SpaceRequest: request.SpaceRequest})
	if err != nil {
		return response, err
	}
	type policy struct {
		item      dto4assetus.AssetListItem
		expiresOn string
	}
	var policies []policy
	for _, item := range all.Assets {
		if item.Asset == nil || item.Asset.Type != const4assetus.TypeDocumentInsurance {
			continue
		}
		doc, ok := documentExtra(item.Asset)
		if !ok || doc.CoveredAssetID() != request.AssetID {
			continue
		}
		policies = append(policies, policy{
			item:      dto4assetus.AssetListItem{ID: item.ID, Asset: item.Asset},
			expiresOn: doc.ExpiresOn,
		})
	}
	sort.SliceStable(policies, func(i, j int) bool {
		return policies[i].expiresOn > policies[j].expiresOn
	})
	response.Policies = make([]dto4assetus.AssetListItem, 0, len(policies))
	for _, p := range policies {
		response.Policies = append(response.Policies, p.item)
	}
	return response, nil
}
