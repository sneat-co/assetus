package api4assetus

import (
	"net/http"

	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/assetus/backend/facade4assetus"
	"github.com/sneat-co/sneat-go-core/apicore"
	"github.com/sneat-co/sneat-go-core/apicore/verify"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

var getReQuoteBundle = facade4assetus.GetReQuoteBundle

// httpGetReQuoteBundle handles
// GET /v0/assetus/requote_bundle?spaceID=&vehicleID=.
func httpGetReQuoteBundle(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	request := dto4assetus.ReQuoteBundleRequest{VehicleID: query.Get("vehicleID")}
	request.SpaceID = coretypes.SpaceID(query.Get("spaceID"))
	ctx, err := apicore.VerifyRequestAndCreateUserContext(w, r, verify.Request(verify.AuthenticationRequired(true)))
	if err != nil {
		return
	}
	if err = request.Validate(); err != nil {
		apicore.ReturnError(ctx, w, r, err)
		return
	}
	response, err := getReQuoteBundle(ctx, request)
	apicore.ReturnJSON(ctx, w, r, http.StatusOK, err, &response)
}
