package api4assetus

import (
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sneat-co/sneat-go-core/coretypes"
)

const (
	accessRequestCreate = "123e4567-e89b-12d3-a456-426614174000"
	accessRequestPatch  = "123e4567-e89b-12d3-a456-426614174001"
)

// accessFixture is a family with a car, its insurance and its history, and a
// club to which the car can be transferred.
type accessFixture struct {
	*testAPI
	carID, revision string
	secrets         []string // must not appear in the answer to a refused call
}

func newAccessFixture(t *testing.T) *accessFixture {
	api := newTestAPI(t)
	api.setSpace("family1", coretypes.SpaceTypeFamily, "member", "removed", "sourceOnly")
	api.setSpace("club1", coretypes.SpaceTypeClub, "member", "destinationOnly")
	const create = "POST /v0/assetus/create_asset"
	soon := time.Now().AddDate(0, 0, 7).Format(time.DateOnly)
	// The person who is removed later has made both repeat-safe changes.
	car := api.want(201, "removed", create, accessCreate("family1"))
	carID := car["id"].(string)
	api.want(200, "removed", "POST /v0/assetus/patch_asset", accessPatch("family1", carID, car["revision"]))
	policy := api.want(201, "member", create, fields{
		"spaceID": "family1", "name": "SecretPolicy", "category": "document", "type": "insurance", "condition": "good",
		"extraType": "document", "extra": fields{"docType": "insurance", "number": "SecretNumber", "expiresOn": soon, "insuredAssetID": carID},
	})
	api.want(201, "member", "POST /v0/assetus/record_history_event", fields{
		"spaceID": "family1", "assetID": carID, "type": "repaired", "note": "SecretNote",
	})
	revision := api.want(200, "member", "GET /v0/assetus/asset", fields{"spaceID": "family1", "assetID": carID})["revision"].(string)
	api.setSpace("family1", coretypes.SpaceTypeFamily, "member", "sourceOnly")
	api.db.writes = 0
	return &accessFixture{testAPI: api, carID: carID, revision: revision,
		secrets: []string{"Secret", policy["id"].(string), revision, soon, "alreadyApplied", "resultIDs", "vehicles"}}
}

func accessCreate(spaceID string) fields {
	return fields{"spaceID": spaceID, "requestID": accessRequestCreate, "name": "SecretCar", "category": "vehicles", "condition": "good"}
}

func accessPatch(spaceID, assetID string, revision any) fields {
	return fields{"spaceID": spaceID, "requestID": accessRequestPatch, "assetID": assetID, "revision": revision, "notes": "SecretPatch"}
}

// accessTable has every route of Assetus, with a request that a member may make.
var accessTable = map[string]struct {
	status  int // the answer to a member
	writes  bool
	request func(f *accessFixture, spaceID, assetID string) fields
	// refused are callers besides those that every route refuses.
	refused []string
}{
	"POST /v0/assetus/create_asset": {status: 201, writes: true, request: func(_ *accessFixture, spaceID, _ string) fields {
		return accessCreate(spaceID)
	}},
	"GET /v0/assetus/asset":  {status: 200, request: accessAsset("assetID")},
	"GET /v0/assetus/assets": {status: 200, request: accessSpace},
	"POST /v0/assetus/update_asset": {status: 200, writes: true, request: accessAsset("assetID", fields{
		"name": "SecretName", "category": "vehicles", "condition": "good", "visibility": "private",
	})},
	"POST /v0/assetus/patch_asset": {status: 200, writes: true, request: func(f *accessFixture, spaceID, assetID string) fields {
		return accessPatch(spaceID, assetID, f.revision)
	}},
	"POST /v0/assetus/remove_asset":          {status: 204, writes: true, request: accessAsset("assetID", fields{"hardDelete": true})},
	"POST /v0/assetus/transfer_asset":        {status: 200, writes: true, request: accessAsset("assetID", fields{"toSpaceID": "club1"}), refused: []string{"sourceOnly", "destinationOnly"}},
	"POST /v0/assetus/record_history_event":  {status: 201, writes: true, request: accessAsset("assetID", fields{"type": "repaired"})},
	"GET /v0/assetus/asset_history":          {status: 200, request: accessAsset("assetID")},
	"GET /v0/assetus/expiring_documents":     {status: 200, request: accessSpace},
	"GET /v0/assetus/renewals":               {status: 200, request: accessSpace},
	"GET /v0/assetus/insurance_for_asset":    {status: 200, request: accessAsset("assetID")},
	"GET /v0/assetus/requote_bundle":         {status: 200, request: accessAsset("vehicleID")},
	"POST /v0/assetus/create_vehicle_record": {status: 201, writes: true, request: accessAsset("assetID", fields{"mileage": 1000, "mileageUnit": "km"})},
}

func accessSpace(_ *accessFixture, spaceID, _ string) fields {
	return fields{"spaceID": spaceID}
}

func accessAsset(idField string, more ...fields) func(*accessFixture, string, string) fields {
	return func(_ *accessFixture, spaceID, assetID string) fields {
		request := fields{"spaceID": spaceID, idField: assetID}
		for _, m := range more {
			maps.Copy(request, m)
		}
		return request
	}
}

func TestAccess_TableHasEveryRoute(t *testing.T) {
	registered := slices.Sorted(maps.Keys(newTestAPI(t).routes))
	tested := slices.Sorted(maps.Keys(accessTable))
	if !slices.Equal(registered, tested) {
		t.Errorf("the access table does not match the routes:\nregistered: %v\nin table:   %v", registered, tested)
	}
}

func TestAccess_MemberMay(t *testing.T) {
	for route, tt := range accessTable {
		t.Run(route, func(t *testing.T) {
			f := newAccessFixture(t)
			f.want(tt.status, "member", route, tt.request(f, "family1", f.carID))
			if wrote := f.db.writes > 0; wrote != tt.writes {
				t.Errorf("wrote = %v, want %v", wrote, tt.writes)
			}
		})
	}
}

func TestAccess_OthersAreRefused(t *testing.T) {
	for route, tt := range accessTable {
		for _, caller := range append([]string{"removed", "outsider", "destinationOnly", ""}, tt.refused...) {
			t.Run(route+" by "+caller, func(t *testing.T) {
				f := newAccessFixture(t)
				status, body := f.call(caller, route, tt.request(f, "family1", f.carID))
				if status != http.StatusUnauthorized {
					t.Errorf("status = %d, want 401; body = %s", status, body)
				}
				for _, secret := range f.secrets {
					if strings.Contains(body, secret) {
						t.Errorf("the answer shows %q: %s", secret, body)
					}
				}
				// It does not tell whether the Space or the asset exists. A
				// member of the source may know about its assets.
				if caller != "sourceOnly" {
					for _, other := range []fields{
						tt.request(f, "family1", "nosuchasset"),
						tt.request(f, "nosuchspace", f.carID),
					} {
						if otherStatus, otherBody := f.call(caller, route, other); otherStatus != status || otherBody != body {
							t.Errorf("the answer for something that does not exist differs: %d %s, want %d %s", otherStatus, otherBody, status, body)
						}
					}
				}
				if f.db.writes != 0 {
					t.Errorf("%d writes", f.db.writes)
				}
			})
		}
	}
}
