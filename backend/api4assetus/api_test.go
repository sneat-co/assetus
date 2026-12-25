package api4assetus

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-go-core/apicore"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/sneat-co/sneat-go-core/sneatauth"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
)

// testAPI calls the registered routes with the real sign-in check, request
// decoding and facades, on an in-memory database.
type testAPI struct {
	t      *testing.T
	db     *recordingDB
	ctx    context.Context
	routes map[string]http.HandlerFunc // by "GET /v0/assetus/assets"
}

func newTestAPI(t *testing.T) *testAPI {
	t.Helper()
	old := apicore.GetAuthTokenFromHttpRequest
	t.Cleanup(func() { apicore.GetAuthTokenFromHttpRequest = old })
	apicore.GetAuthTokenFromHttpRequest = func(r *http.Request, _ bool) (*sneatauth.Token, error) {
		if userID := r.Header.Get("Authorization"); userID != "" {
			return &sneatauth.Token{UID: userID}, nil
		}
		return nil, nil
	}
	api := &testAPI{t: t, db: &recordingDB{DB: sneatcoretesting.NewMemoryDB()}, routes: map[string]http.HandlerFunc{}}
	api.ctx = facade.WithSneatDB(t.Context(), api.db)
	RegisterHttpRoutes(func(method, path string, handler http.HandlerFunc) {
		api.routes[method+" "+path] = handler
	})
	return api
}

func (api *testAPI) setSpace(spaceID coretypes.SpaceID, spaceType coretypes.SpaceType, userIDs ...string) {
	api.t.Helper()
	now := time.Now()
	space := dbo4spaceus.NewSpaceEntry(spaceID)
	space.Data.Type = spaceType
	space.Data.Title = "Test space"
	space.Data.Status = dbmodels.StatusActive
	space.Data.CreatedAt = now
	space.Data.CreatedBy = "seed"
	space.Data.IncreaseVersion(now, "seed")
	space.Data.UserIDs = userIDs
	if err := api.db.DB.RunReadwriteTransaction(api.ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Set(ctx, space.Record)
	}); err != nil {
		api.t.Fatalf("failed to seed a space: %v", err)
	}
}

type fields = map[string]any

// call sends fields as the query of a GET, or as the JSON body of a POST.
func (api *testAPI) call(userID, route string, request fields) (status int, body string) {
	api.t.Helper()
	handler := api.routes[route]
	if handler == nil {
		api.t.Fatalf("%s is not registered", route)
	}
	method, path, _ := strings.Cut(route, " ")
	var r *http.Request
	if method == http.MethodGet {
		query := url.Values{}
		for name, value := range request {
			query.Set(name, value.(string))
		}
		r = httptest.NewRequest(method, path+"?"+query.Encode(), nil)
	} else {
		content, err := json.Marshal(request)
		if err != nil {
			api.t.Fatal(err)
		}
		r = httptest.NewRequest(method, path, strings.NewReader(string(content)))
	}
	if userID != "" {
		r.Header.Set("Authorization", userID)
	}
	w := httptest.NewRecorder()
	handler(w, r.WithContext(api.ctx))
	return w.Code, w.Body.String()
}

// want is call for a request that must be answered with status.
func (api *testAPI) want(status int, userID, route string, request fields) (response fields) {
	api.t.Helper()
	got, body := api.call(userID, route, request)
	if got != status {
		api.t.Fatalf("%s: status = %d, want %d; body = %s", route, got, status, body)
	}
	if status < 300 && status != http.StatusNoContent {
		if err := json.Unmarshal([]byte(body), &response); err != nil {
			api.t.Fatalf("%s: %v in %s", route, err, body)
		}
	}
	return response
}

// with returns a copy of f with other values. A nil value removes a field.
func with(f, changes fields) fields {
	result := maps.Clone(f)
	for name, value := range changes {
		if result[name] = value; value == nil {
			delete(result, name)
		}
	}
	return result
}

// recordingDB counts the writes that were sent in its transactions.
type recordingDB struct {
	dal.DB
	writes int
}

func (db *recordingDB) RunReadwriteTransaction(ctx context.Context, f dal.RWTxWorker, options ...dal.TransactionOption) error {
	return db.DB.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return f(ctx, recordingTx{ReadwriteTransaction: tx, db: db})
	}, options...)
}

type recordingTx struct {
	dal.ReadwriteTransaction
	db *recordingDB
}

func (tx recordingTx) Insert(ctx context.Context, rec record.Record, opts ...dal.InsertOption) error {
	tx.db.writes++
	return tx.ReadwriteTransaction.Insert(ctx, rec, opts...)
}

func (tx recordingTx) InsertMulti(ctx context.Context, records []record.Record, opts ...dal.InsertOption) error {
	tx.db.writes++
	return tx.ReadwriteTransaction.InsertMulti(ctx, records, opts...)
}

func (tx recordingTx) Set(ctx context.Context, rec record.Record) error {
	tx.db.writes++
	return tx.ReadwriteTransaction.Set(ctx, rec)
}

func (tx recordingTx) SetMulti(ctx context.Context, records []record.Record) error {
	tx.db.writes++
	return tx.ReadwriteTransaction.SetMulti(ctx, records)
}

func (tx recordingTx) Update(ctx context.Context, key *record.Key, updates []update.Update, preconditions ...dal.Precondition) error {
	tx.db.writes++
	return tx.ReadwriteTransaction.Update(ctx, key, updates, preconditions...)
}

func (tx recordingTx) UpdateRecord(ctx context.Context, rec record.Record, updates []update.Update, preconditions ...dal.Precondition) error {
	tx.db.writes++
	return tx.ReadwriteTransaction.UpdateRecord(ctx, rec, updates, preconditions...)
}

func (tx recordingTx) UpdateMulti(ctx context.Context, keys []*record.Key, updates []update.Update, preconditions ...dal.Precondition) error {
	tx.db.writes++
	return tx.ReadwriteTransaction.UpdateMulti(ctx, keys, updates, preconditions...)
}

func (tx recordingTx) Delete(ctx context.Context, key *record.Key) error {
	tx.db.writes++
	return tx.ReadwriteTransaction.Delete(ctx, key)
}

func (tx recordingTx) DeleteMulti(ctx context.Context, keys []*record.Key) error {
	tx.db.writes++
	return tx.ReadwriteTransaction.DeleteMulti(ctx, keys)
}
