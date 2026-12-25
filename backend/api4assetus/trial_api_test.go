package api4assetus

import (
	"context"
	"encoding/base64"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/assetus/backend/dal4assetus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
)

// Contract: https://github.com/sneat-co/backstage/blob/main/docs/architecture/sneat-server/trial-api.md

const (
	createRoute  = "POST /v0/assetus/create_asset"
	patchRoute   = "POST /v0/assetus/patch_asset"
	removeRoute  = "POST /v0/assetus/remove_asset"
	getRoute     = "GET /v0/assetus/asset"
	listRoute    = "GET /v0/assetus/assets"
	historyRoute = "GET /v0/assetus/asset_history"

	requestID1 = "123e4567-e89b-12d3-a456-426614174000"
	requestID2 = "123e4567-e89b-12d3-a456-426614174001"
)

func newFamilyAPI(t *testing.T) *testAPI {
	api := newTestAPI(t)
	api.setSpace("family1", coretypes.SpaceTypeFamily, "alice", "bob")
	return api
}

func newCar() fields {
	return fields{"spaceID": "family1", "name": "Car", "category": "vehicles", "type": "car", "condition": "good"}
}

func inFamily(assetID any) fields {
	return fields{"spaceID": "family1", "assetID": assetID}
}

func (api *testAPI) assets() []any {
	api.t.Helper()
	return api.want(200, "alice", listRoute, fields{"spaceID": "family1"})["assets"].([]any)
}

func (api *testAPI) historyLength(assetID any) int {
	api.t.Helper()
	return len(api.want(200, "alice", historyRoute, inFamily(assetID))["events"].([]any))
}

func (api *testAPI) stored(assetID string) map[string]any {
	api.t.Helper()
	data := map[string]any{}
	if err := api.db.Get(api.ctx, record.NewRecordWithData(dal4assetus.NewAssetKey("family1", assetID), &data)); err != nil {
		api.t.Fatal(err)
	}
	return data
}

func keys(f fields) string {
	return strings.Join(slices.Sorted(maps.Keys(f)), ",")
}

// An app that sends none of the new fields gets the same answers as before.
func TestOldClient(t *testing.T) {
	api := newFamilyAPI(t)
	created := api.want(201, "alice", createRoute, newCar())
	if got := keys(created); got != "asset,id" {
		t.Errorf("fields of the answer to create_asset = %s", got)
	}
	list := api.want(200, "alice", listRoute, fields{"spaceID": "family1"})
	if got := keys(list); got != "assets" {
		t.Errorf("fields of the list = %s", got)
	}
	if got := keys(list["assets"].([]any)[0].(fields)); got != "asset,id" {
		t.Errorf("fields of an item of the list = %s", got)
	}
	// Every request creates an asset, and none leaves a receipt.
	api.want(201, "alice", createRoute, newCar())
	if got := len(api.assets()); got != 2 {
		t.Errorf("%d assets, want 2", got)
	}
	api.db.writes = 0
	api.want(201, "alice", createRoute, newCar())
	if api.db.writes != 3 {
		t.Errorf("%d writes, want 3: the asset, its history and its brief", api.db.writes)
	}
	// The status of a type that does not fit has always been 500.
	api.want(500, "alice", createRoute, with(newCar(), fields{"type": "house"}))
}

func TestCreateAsset_Repeated(t *testing.T) {
	api := newFamilyAPI(t)
	request := with(newCar(), fields{"requestID": requestID1})
	created := api.want(201, "alice", createRoute, request)
	id := created["id"].(string)
	if got := keys(created); got != "asset,id,revision" {
		t.Errorf("fields of the first answer = %s", got)
	}

	api.db.writes = 0
	repeated := api.want(201, "alice", createRoute, request)
	applied, _ := repeated["alreadyApplied"].(fields)
	if repeated["id"] != id || repeated["revision"] != created["revision"] || applied == nil ||
		fmt.Sprint(applied["resultIDs"]) != "["+id+"]" || applied["appliedAt"] == "" {
		t.Errorf("answer to the repeated request = %v", repeated)
	}
	if api.db.writes != 0 {
		t.Errorf("the repeated request made %d writes", api.db.writes)
	}
	if assets, events := len(api.assets()), api.historyLength(id); assets != 1 || events != 1 {
		t.Errorf("%d assets with %d events, want one each", assets, events)
	}

	// A UUID is the same in capital letters.
	if capitals := api.want(201, "alice", createRoute, with(request, fields{"requestID": strings.ToUpper(requestID1)})); capitals["alreadyApplied"] == nil {
		t.Errorf("answer to the same request ID in capital letters = %v", capitals)
	}

	// Other content with the same ID is refused.
	api.want(409, "alice", createRoute, with(request, fields{"name": "Boat"}))
	// The ID of one person says nothing about another person.
	if other := api.want(201, "bob", createRoute, request); other["id"] == id || other["alreadyApplied"] != nil {
		t.Errorf("answer to another member = %v", other)
	}

	// The answer shows the asset as it is now.
	api.want(200, "bob", patchRoute, with(inFamily(id), fields{"revision": created["revision"], "name": "Old car"}))
	if now := api.want(201, "alice", createRoute, request); now["asset"].(fields)["name"] != "Old car" || now["revision"] == created["revision"] {
		t.Errorf("answer after a change = %v", now)
	}

	// An asset that was deleted stays deleted.
	api.want(204, "bob", removeRoute, with(inFamily(id), fields{"hardDelete": true}))
	gone := api.want(201, "alice", createRoute, request)
	if keys(gone) != "alreadyApplied,id" || gone["id"] != id {
		t.Errorf("answer after the asset was deleted = %v", gone)
	}
	api.want(404, "alice", getRoute, inFamily(id))
}

func TestCreateAsset_RepeatedAtTheSameMoment(t *testing.T) {
	api := newFamilyAPI(t)
	request := with(newCar(), fields{"requestID": requestID1})
	api.ctx = facade.WithSneatDB(api.ctx, api.db.DB) // the counter is not safe for parallel calls
	ids := make([]string, 4)
	var wg sync.WaitGroup
	for i := range ids {
		wg.Go(func() {
			// Like the client, repeat after a 5xx: a lost conflict.
			for range 10 {
				if status, body := api.call("alice", createRoute, request); status == http.StatusCreated {
					_, rest, _ := strings.Cut(body, `"id":"`)
					ids[i], _, _ = strings.Cut(rest, `"`)
					return
				}
			}
		})
	}
	wg.Wait()
	assets := api.assets()
	if len(assets) != 1 {
		t.Fatalf("%d assets, want 1", len(assets))
	}
	for _, id := range ids {
		if id != assets[0].(fields)["id"] {
			t.Errorf("answers name %v, want only %v", ids, assets[0].(fields)["id"])
		}
	}
}

func TestCreateAsset_BadRequestWithRequestID(t *testing.T) {
	api := newFamilyAPI(t)
	api.want(400, "alice", createRoute, with(newCar(), fields{"requestID": "1"}))
	for _, field := range []string{"type", "category", "condition", "visibility", "status"} {
		request := with(newCar(), fields{"requestID": requestID1, field: "SecretText"})
		status, body := api.call("alice", createRoute, request)
		if status != 400 || !strings.Contains(body, "["+field+"]") || strings.Contains(body, "Secret") {
			t.Errorf("bad %s: status = %d, body = %s", field, status, body)
		}
		// Without a request ID the answer is the one of today.
		if field == "category" || field == "condition" {
			if _, body = api.call("alice", createRoute, with(request, fields{"requestID": nil})); !strings.Contains(body, "unknown "+field+` \"SecretText\"`) {
				t.Errorf("bad %s without a request ID: %s", field, body)
			}
		}
	}
	// A failed request leaves no receipt, so its ID can be used again.
	api.want(201, "alice", createRoute, with(newCar(), fields{"requestID": requestID1}))
}

func TestPatchAsset(t *testing.T) {
	api := newFamilyAPI(t)
	created := api.want(201, "alice", createRoute, with(newCar(), fields{
		"description": "Blue", "notes": "Parked outside", "tags": []string{"family"}, "dateInsuredTill": "2027-03-01",
		"visibility": "private", "extraType": "vehicle", "extra": fields{"make": "Toyota", "model": "Corolla"},
		"purchasePrice": fields{"currency": "EUR", "value": 12000.5},
	}))
	id := created["id"].(string)
	// A field that this version does not know must survive as well.
	if err := api.db.RunReadwriteTransaction(api.ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Update(ctx, dal4assetus.NewAssetKey("family1", id), []update.Update{update.ByFieldName("fromTheFuture", "kept")})
	}); err != nil {
		t.Fatal(err)
	}
	before := api.stored(id)
	read := api.want(200, "alice", getRoute, inFamily(id))

	patched := api.want(200, "bob", patchRoute, with(inFamily(id), fields{
		"revision": read["revision"], "requestID": requestID1,
		"name": " Our car ", "condition": "fair", "location": "Garage", "description": "", "dateInsuredTill": "2028-03-01",
	}))
	if keys(patched) != "asset,id,revision" || patched["id"] != id || patched["revision"] == read["revision"] {
		t.Errorf("answer = %v", patched)
	}
	after := api.want(200, "alice", getRoute, inFamily(id))
	if fmt.Sprint(patched["asset"]) != fmt.Sprint(after["asset"]) || patched["revision"] != after["revision"] {
		t.Errorf("the answer is not what is stored:\n%v\n%v", patched, after)
	}

	stored := api.stored(id)
	if stored["updatedBy"] != "bob" || fmt.Sprint(stored["updatedAt"]) == fmt.Sprint(before["updatedAt"]) {
		t.Errorf("updated by %v at %v", stored["updatedBy"], stored["updatedAt"])
	}
	want := with(before, fields{
		"name": "Our car", "condition": "fair", "location": "Garage", "description": nil, "dateInsuredTill": "2028-03-01",
		"updatedBy": stored["updatedBy"], "updatedAt": stored["updatedAt"],
	})
	if fmt.Sprint(stored) != fmt.Sprint(want) {
		t.Errorf("stored asset:\n%v\nwant:\n%v", stored, want)
	}
	if got := api.historyLength(id); got != 1 {
		t.Errorf("%d history events, want 1", got)
	}
	module := map[string]any{}
	if err := api.db.Get(api.ctx, record.NewRecordWithData(dal4assetus.NewAssetKey("family1", id).Parent(), &module)); err != nil {
		t.Fatal(err)
	}
	if brief := module["assets"].(fields)[id].(fields); brief["name"] != "Our car" || brief["condition"] != "fair" {
		t.Errorf("brief = %v", brief)
	}
}

func TestPatchAsset_ClearsOptionalFields(t *testing.T) {
	api := newFamilyAPI(t)
	optional := fields{
		"description": "a", "type": "car", "condition": "good", "location": "b", "notes": "c",
		"dateOfPurchase": "2027-01-01", "dateInsuredTill": "2027-01-02", "dateCertifiedTill": "2027-01-03",
	}
	created := api.want(201, "alice", createRoute, with(with(newCar(), optional), fields{"requestID": requestID1}))
	request := with(inFamily(created["id"]), fields{"revision": created["revision"]})
	for name := range optional {
		request[name] = ""
	}
	asset := api.want(200, "alice", patchRoute, request)["asset"].(fields)
	for name := range optional {
		if value, _ := asset[name].(string); value != "" {
			t.Errorf("%s = %q after it was cleared", name, value)
		}
	}
	if asset["name"] != "Car" || asset["category"] != "vehicles" {
		t.Errorf("asset = %v", asset)
	}
}

func TestPatchAsset_Repeated(t *testing.T) {
	api := newFamilyAPI(t)
	created := api.want(201, "alice", createRoute, with(newCar(), fields{"requestID": requestID1}))
	id := created["id"].(string)
	request := with(inFamily(id), fields{"revision": created["revision"], "requestID": requestID2, "notes": "Winter tyres"})
	first := api.want(200, "alice", patchRoute, request)

	// Somebody else has changed the note since. The repeat must not undo it.
	second := api.want(200, "bob", patchRoute, with(inFamily(id), fields{"revision": first["revision"], "notes": "Summer tyres"}))
	api.db.writes = 0
	repeated := api.want(200, "alice", patchRoute, request)
	applied, _ := repeated["alreadyApplied"].(fields)
	if applied == nil || fmt.Sprint(applied["resultIDs"]) != "["+id+"]" ||
		repeated["asset"].(fields)["notes"] != "Summer tyres" || repeated["revision"] != second["revision"] {
		t.Errorf("answer to the repeated request = %v", repeated)
	}
	if api.db.writes != 0 {
		t.Errorf("the repeated request made %d writes", api.db.writes)
	}

	// A UUID is the same in capital letters.
	if capitals := api.want(200, "alice", patchRoute, with(request, fields{"requestID": strings.ToUpper(requestID2)})); capitals["alreadyApplied"] == nil {
		t.Errorf("answer to the same request ID in capital letters = %v", capitals)
	}

	// The revision and the set of sent fields are part of the content.
	for name, changes := range map[string]fields{
		"other value":         {"notes": "x"},
		"other revision":      {"revision": second["revision"]},
		"another empty field": {"location": ""},
	} {
		t.Run(name, func(t *testing.T) {
			if status, body := api.call("alice", patchRoute, with(request, changes)); status != 409 {
				t.Errorf("status = %d, want 409; body = %s", status, body)
			}
		})
	}

	// Asset is gone: the first answer again, and a new request finds nothing.
	api.want(204, "bob", removeRoute, with(inFamily(id), fields{"hardDelete": true}))
	if gone := api.want(200, "alice", patchRoute, request); keys(gone) != "alreadyApplied,id" || gone["id"] != id {
		t.Errorf("answer after the asset was deleted = %v", gone)
	}
	api.want(404, "alice", patchRoute, with(request, fields{"requestID": nil}))
}

func TestPatchAsset_OldRevision(t *testing.T) {
	api := newFamilyAPI(t)
	created := api.want(201, "alice", createRoute, with(newCar(), fields{"requestID": requestID1}))
	request := with(inFamily(created["id"]), fields{"revision": created["revision"], "notes": "From Alice"})
	current := api.want(200, "bob", patchRoute, with(request, fields{"notes": "SecretNote"}))["revision"].(string)
	api.db.writes = 0
	for _, requestID := range []any{nil, requestID2} {
		status, body := api.call("alice", patchRoute, with(request, fields{"requestID": requestID}))
		if status != 409 || strings.Contains(body, current) || strings.Contains(body, "Secret") {
			t.Errorf("status = %d, body = %s, want 409 without the current state", status, body)
		}
	}
	if api.db.writes != 0 {
		t.Errorf("%d writes", api.db.writes)
	}
	// The refused request left no receipt. With the new revision it works.
	api.want(200, "alice", patchRoute, with(request, fields{"requestID": requestID2, "revision": current}))
}

func TestPatchAsset_BadRequest(t *testing.T) {
	api := newFamilyAPI(t)
	created := api.want(201, "alice", createRoute, with(newCar(), fields{"requestID": requestID1}))
	good := with(inFamily(created["id"]), fields{"revision": created["revision"], "notes": "x"})
	before := fmt.Sprint(api.stored(created["id"].(string)))
	api.db.writes = 0
	for name, changes := range map[string]fields{
		"no space":                       {"spaceID": nil},
		"no asset":                       {"assetID": nil},
		"no revision":                    {"revision": nil},
		"nothing to change":              {"notes": nil},
		"request ID is no UUID":          {"requestID": "SecretID"},
		"empty name":                     {"name": " "},
		"empty category":                 {"category": ""},
		"unknown category":               {"category": "SecretCategory"},
		"unknown condition":              {"condition": "SecretCondition"},
		"unknown type":                   {"type": "SecretType"},
		"type of another category":       {"type": "house"},
		"category that needs other type": {"category": "dwelling"},
		"bad date of purchase":           {"dateOfPurchase": "SecretDay1"},
		"bad date of insurance":          {"dateInsuredTill": "2027-02-30"},
		"bad date of certificate":        {"dateCertifiedTill": "tomorrow"},
	} {
		t.Run(name, func(t *testing.T) {
			status, body := api.call("alice", patchRoute, with(good, changes))
			if status != 400 || strings.Contains(body, "Secret") {
				t.Errorf("status = %d, body = %s, want 400 without the sent text", status, body)
			}
		})
	}
	if after := fmt.Sprint(api.stored(created["id"].(string))); after != before || api.db.writes != 0 {
		t.Errorf("a refused change was written (%d writes): %s", api.db.writes, after)
	}
	api.want(200, "alice", patchRoute, with(good, fields{"category": "dwelling", "type": "house"}))
}

func TestListAssets_Pages(t *testing.T) {
	api := newFamilyAPI(t)
	revisions := map[string]any{}
	for range 5 {
		created := api.want(201, "alice", createRoute, newCar())
		revisions[created["id"].(string)] = nil
	}
	ids := slices.Sorted(maps.Keys(revisions))
	// Archived assets are in the full list, so they are in the pages too.
	api.want(204, "alice", removeRoute, inFamily(ids[0]))
	for id := range revisions {
		revisions[id] = api.want(200, "alice", getRoute, inFamily(id))["revision"]
	}

	page := fields{"spaceID": "family1", "limit": "2"}
	var got []string
	for pages := 1; ; pages++ {
		response := api.want(200, "alice", listRoute, page)
		for _, item := range response["assets"].([]any) {
			item := item.(fields)
			id := item["id"].(string)
			if got = append(got, id); item["revision"] != revisions[id] {
				t.Errorf("revision in the list = %v, want %v", item["revision"], revisions[id])
			}
		}
		if pages == 1 {
			// The last asset of a page is removed and one of the next is
			// changed: no asset is repeated or left out.
			api.want(204, "alice", removeRoute, with(inFamily(ids[1]), fields{"hardDelete": true}))
			changed := api.want(200, "alice", patchRoute, with(inFamily(ids[3]), fields{"revision": revisions[ids[3]], "name": "A"}))
			revisions[ids[3]] = changed["revision"]
		}
		if response["nextCursor"] == nil {
			if pages != 3 {
				t.Errorf("%d pages, want 3", pages)
			}
			break
		}
		page["cursor"] = response["nextCursor"]
	}
	if !slices.Equal(got, ids) {
		t.Errorf("assets in the pages = %v, want %v", got, ids)
	}

	// A cursor without a limit continues with a page of the default size.
	delete(page, "limit")
	if rest := api.want(200, "alice", listRoute, page)["assets"].([]any); len(rest) != 1 {
		t.Errorf("%d assets after the last cursor, want 1", len(rest))
	}
	if all := api.want(200, "alice", listRoute, fields{"spaceID": "family1", "limit": "100"}); len(all["assets"].([]any)) != 4 || all["nextCursor"] != nil {
		t.Errorf("page of 100 = %v", all)
	}
}

func TestListAssets_BadPage(t *testing.T) {
	api := newFamilyAPI(t)
	api.setSpace("family2", coretypes.SpaceTypeFamily, "alice")
	api.want(201, "alice", createRoute, newCar())
	api.want(201, "alice", createRoute, newCar())
	cursor := api.want(200, "alice", listRoute, fields{"spaceID": "family1", "limit": "1"})["nextCursor"]
	encode := base64.RawURLEncoding.EncodeToString
	for name, request := range map[string]fields{
		"limit 0":                 {"limit": "0"},
		"negative limit":          {"limit": "-1"},
		"limit 101":               {"limit": "101"},
		"limit is no number":      {"limit": "all"},
		"cursor of another Space": {"spaceID": "family2", "cursor": cursor},
		"cursor is not encoded":   {"cursor": "%"},
		"cursor is no JSON":       {"cursor": encode([]byte("x"))},
		"cursor without an ID":    {"cursor": encode([]byte(`{"v":1,"spaceID":"family1"}`))},
		"cursor with a bad ID":    {"cursor": encode([]byte(`{"v":1,"spaceID":"family1","afterID":"a%b"}`))},
	} {
		t.Run(name, func(t *testing.T) {
			if status, body := api.call("alice", listRoute, with(fields{"spaceID": "family1"}, request)); status != 400 {
				t.Errorf("status = %d, want 400; body = %s", status, body)
			}
		})
	}
}
