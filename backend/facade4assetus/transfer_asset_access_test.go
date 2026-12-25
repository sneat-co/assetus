package facade4assetus

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/dbo4assetus"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dal4spaceus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-go-core/apicore"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

func httpStatus(ctx context.Context, err error) int {
	w := httptest.NewRecorder()
	apicore.ReturnJSON(ctx, w, httptest.NewRequest(http.MethodPost, "/", nil), http.StatusOK, err, nil)
	return w.Code
}

// A member of the owning Space who is not a member of the destination Space
// must be refused, whether or not the destination exists, with nothing changed.
func TestTransferAsset_RefusesDestinationNonMember(t *testing.T) {
	const spaceA, spaceB coretypes.SpaceID = "family1", "club1"
	for name, dest := range map[string]coretypes.SpaceID{
		"existing destination": spaceB,
		"missing destination":  "nosuchspace",
	} {
		t.Run(name, func(t *testing.T) {
			ctx, db := newTestDBWithSpace(t, spaceA, coretypes.SpaceTypeFamily, testUserID)
			seedExtraSpace(t, db, spaceB, coretypes.SpaceTypeClub, "someoneElse")
			id := seedAsset(t, ctx, spaceA)
			getSource := dto4assetus.GetAssetRequest{SpaceRequest: spaceRequest(spaceA), AssetID: id}
			histSource := dto4assetus.GetHistoryRequest{SpaceRequest: spaceRequest(spaceA), AssetID: id}
			before, err := GetAsset(userCtx(ctx, testUserID), getSource)
			if err != nil {
				t.Fatalf("GetAsset before: %v", err)
			}
			histBefore, err := GetHistory(userCtx(ctx, testUserID), histSource)
			if err != nil {
				t.Fatalf("GetHistory before: %v", err)
			}

			_, err = TransferAsset(userCtx(ctx, testUserID), dto4assetus.TransferAssetRequest{
				SpaceRequest: spaceRequest(spaceA),
				AssetID:      id,
				ToSpaceID:    dest,
			})
			if !errors.Is(err, dal4spaceus.ErrNotSpaceMember) {
				t.Fatalf("err = %v, want ErrNotSpaceMember", err)
			}
			// The same HTTP status as a refusal by the source Space.
			_, sourceErr := TransferAsset(userCtx(ctx, "stranger"), dto4assetus.TransferAssetRequest{
				SpaceRequest: spaceRequest(spaceA),
				AssetID:      id,
				ToSpaceID:    dest,
			})
			if got, want := httpStatus(userCtx(ctx, testUserID), err), httpStatus(userCtx(ctx, testUserID), sourceErr); got != want || got != http.StatusUnauthorized {
				t.Errorf("status = %d, source refusal status = %d, want 401", got, want)
			}

			after, err := GetAsset(userCtx(ctx, testUserID), getSource)
			if err != nil {
				t.Fatalf("GetAsset after: %v", err)
			}
			if !reflect.DeepEqual(before, after) {
				t.Errorf("source asset changed: before=%+v after=%+v", before, after)
			}
			histAfter, err := GetHistory(userCtx(ctx, testUserID), histSource)
			if err != nil {
				t.Fatalf("GetHistory after: %v", err)
			}
			if !reflect.DeepEqual(histBefore, histAfter) {
				t.Errorf("source history changed: before=%+v after=%+v", histBefore, histAfter)
			}
			srcModule := dbo4spaceus.NewSpaceModuleEntry(spaceA, const4assetus.ExtensionID, new(dbo4assetus.AssetusSpaceDbo))
			if err = db.Get(ctx, srcModule.Record); err != nil {
				t.Fatalf("read source module entry: %v", err)
			}
			if _, ok := srcModule.Data.Assets[id]; !ok {
				t.Error("source brief removed")
			}
			destModule := dbo4spaceus.NewSpaceModuleEntry(dest, const4assetus.ExtensionID, new(dbo4assetus.AssetusSpaceDbo))
			if err = db.Get(ctx, destModule.Record); err == nil {
				t.Errorf("destination module entry was written: %+v", destModule.Data)
			}
		})
	}
}
