package api4assetus

import (
	"net/http"
	"strconv"

	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/assetus/backend/facade4assetus"
	"github.com/sneat-co/sneat-go-core/apicore"
	"github.com/sneat-co/sneat-go-core/apicore/verify"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/strongo/validation"
)

var listAssets = facade4assetus.ListAssets

// httpGetListAssets handles GET /v0/assetus/assets?spaceID=&limit=&cursor=.
// Without limit and cursor it returns all assets.
func httpGetListAssets(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	request := dto4assetus.ListAssetsRequest{Cursor: query.Get("cursor")}
	request.SpaceID = coretypes.SpaceID(query.Get("spaceID"))
	ctx, err := apicore.VerifyRequestAndCreateUserContext(w, r, verify.Request(verify.AuthenticationRequired(true)))
	if err != nil {
		return
	}
	if limit := query.Get("limit"); limit != "" {
		// Validate reads 0 as "no limit", so a zero in the URL is refused here.
		if request.Limit, err = strconv.Atoi(limit); err != nil || request.Limit == 0 {
			apicore.ReturnError(ctx, w, r, validation.NewErrBadRequestFieldValue("limit", "must be a number from 1 to 100"))
			return
		}
	}
	if err = request.Validate(); err != nil {
		apicore.ReturnError(ctx, w, r, err)
		return
	}
	response, err := listAssets(ctx, request)
	apicore.ReturnJSON(ctx, w, r, http.StatusOK, err, &response)
}
