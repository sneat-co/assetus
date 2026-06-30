package api4assetus

import (
	"net/http"
	"strconv"

	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/assetus/backend/facade4assetus"
	"github.com/sneat-co/sneat-go-core/apicore"
	"github.com/sneat-co/sneat-go-core/apicore/verify"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

var (
	listExpiringDocuments = facade4assetus.ListExpiringDocuments
	findInsuranceForAsset = facade4assetus.FindInsuranceForAsset
)

// httpGetExpiringDocuments handles
// GET /v0/assetus/expiring_documents?spaceID=&withinDays=.
func httpGetExpiringDocuments(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	request := dto4assetus.ExpiringDocumentsRequest{}
	request.SpaceID = coretypes.SpaceID(query.Get("spaceID"))
	if d := query.Get("withinDays"); d != "" {
		if n, convErr := strconv.Atoi(d); convErr == nil {
			request.WithinDays = n
		}
	}
	ctx, err := apicore.VerifyRequestAndCreateUserContext(w, r, verify.Request(verify.AuthenticationRequired(true)))
	if err != nil {
		return
	}
	if err = request.Validate(); err != nil {
		apicore.ReturnError(ctx, w, r, err)
		return
	}
	response, err := listExpiringDocuments(ctx, request)
	apicore.ReturnJSON(ctx, w, r, http.StatusOK, err, &response)
}

// httpGetInsuranceForAsset handles
// GET /v0/assetus/insurance_for_asset?spaceID=&assetID=.
func httpGetInsuranceForAsset(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	request := dto4assetus.InsuranceForAssetRequest{AssetID: query.Get("assetID")}
	request.SpaceID = coretypes.SpaceID(query.Get("spaceID"))
	ctx, err := apicore.VerifyRequestAndCreateUserContext(w, r, verify.Request(verify.AuthenticationRequired(true)))
	if err != nil {
		return
	}
	if err = request.Validate(); err != nil {
		apicore.ReturnError(ctx, w, r, err)
		return
	}
	response, err := findInsuranceForAsset(ctx, request)
	apicore.ReturnJSON(ctx, w, r, http.StatusOK, err, &response)
}
