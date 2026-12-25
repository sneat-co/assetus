package api4assetus

import (
	"net/http"

	"github.com/sneat-co/sneat-go-core/extension"
)

// RegisterHttpRoutes registers assetus HTTP routes. Capability handlers
// (create/manage/remove/transfer/get) are added here as they land.
func RegisterHttpRoutes(handle extension.HTTPHandleFunc) {
	handle(http.MethodPost, "/v0/assetus/create_asset", httpPostCreateAsset)
	handle(http.MethodGet, "/v0/assetus/asset", httpGetAsset)
	handle(http.MethodGet, "/v0/assetus/assets", httpGetListAssets)
	handle(http.MethodPost, "/v0/assetus/update_asset", httpPostUpdateAsset)
	handle(http.MethodPost, "/v0/assetus/patch_asset", httpPostPatchAsset)
	handle(http.MethodPost, "/v0/assetus/remove_asset", httpPostRemoveAsset)
	handle(http.MethodPost, "/v0/assetus/transfer_asset", httpPostTransferAsset)
	handle(http.MethodPost, "/v0/assetus/record_history_event", httpPostRecordHistoryEvent)
	handle(http.MethodGet, "/v0/assetus/asset_history", httpGetHistory)
	handle(http.MethodGet, "/v0/assetus/expiring_documents", httpGetExpiringDocuments)
	handle(http.MethodGet, "/v0/assetus/renewals", httpGetRenewals)
	handle(http.MethodGet, "/v0/assetus/insurance_for_asset", httpGetInsuranceForAsset)
	handle(http.MethodGet, "/v0/assetus/requote_bundle", httpGetReQuoteBundle)
	handle(http.MethodPost, "/v0/assetus/create_vehicle_record", httpPostCreateVehicleRecord)
}
