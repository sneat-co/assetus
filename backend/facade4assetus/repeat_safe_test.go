package facade4assetus

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/crediterra/money"
	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/contract4assetus"
	"github.com/sneat-co/assetus/backend/dal4assetus"
	"github.com/sneat-co/assetus/backend/dbo4assetus"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/assetus/backend/extras4assetus"
	"github.com/sneat-co/assetus/backend/media4assetus"
	"github.com/sneat-co/sneat-core-modules/core/extra"
	"github.com/sneat-co/sneat-core-modules/spaceus/receipts4spaceus"
	"github.com/sneat-co/sneat-ext-contracts/media/models4media"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
)

const testRequestID = "123e4567-e89b-12d3-a456-426614174000"

func getAssetOrFail(t *testing.T, ctx context.Context, spaceID coretypes.SpaceID, assetID string) dto4assetus.GetAssetResponse {
	t.Helper()
	response, err := GetAsset(userCtx(ctx, testUserID), dto4assetus.GetAssetRequest{SpaceRequest: spaceRequest(spaceID), AssetID: assetID})
	if err != nil {
		t.Fatalf("GetAsset: %v", err)
	}
	return response
}

func createRequest(spaceID coretypes.SpaceID) dto4assetus.CreateAssetRequest {
	return dto4assetus.CreateAssetRequest{
		SpaceRequest:  spaceRequest(spaceID),
		WithRequestID: receipts4spaceus.WithRequestID{RequestID: testRequestID},
		Name:          " Family car ",
		Category:      const4assetus.CategoryVehicles,
		Type:          const4assetus.TypeVehicleCar,
	}
}

func patchRequest(spaceID coretypes.SpaceID, assetID, revision string) dto4assetus.PatchAssetRequest {
	return dto4assetus.PatchAssetRequest{
		SpaceRequest:  spaceRequest(spaceID),
		WithRequestID: receipts4spaceus.WithRequestID{RequestID: testRequestID},
		AssetID:       assetID,
		Revision:      revision,
		Name:          new("Our car"),
	}
}

// Every way to change an asset gives it a new revision.
func TestRevision_ChangesWithEveryWrite(t *testing.T) {
	const spaceID, otherSpaceID coretypes.SpaceID = "space1", "space2"
	ctx, db := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	seedExtraSpace(t, db, otherSpaceID, coretypes.SpaceTypeClub, testUserID)
	user := userCtx(ctx, testUserID)
	id := seedVehicleAsset(t, ctx, spaceID)
	setImage := func(ref *models4media.Ref) error {
		return db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
			target := contract4assetus.AssetImageTarget(string(spaceID), id, "slot1")
			return media4assetus.AssetTargetAdapter{}.Set(ctx, tx, target, contract4assetus.MediaRoleAttachment, ref)
		})
	}
	seen := map[string]string{getAssetOrFail(t, ctx, spaceID, id).Revision: "create"}
	for _, write := range []struct {
		name  string
		space coretypes.SpaceID
		do    func() error
	}{
		{"update", spaceID, func() error {
			_, err := UpdateAsset(user, dto4assetus.UpdateAssetRequest{
				SpaceRequest: spaceRequest(spaceID), AssetID: id, Name: "Car", Category: const4assetus.CategoryVehicles,
				Condition: const4assetus.ConditionGood, Visibility: const4assetus.VisibilityPrivate,
			})
			return err
		}},
		{"patch", spaceID, func() error {
			_, err := PatchAsset(user, patchRequest(spaceID, id, getAssetOrFail(t, ctx, spaceID, id).Revision))
			return err
		}},
		{"bookable", spaceID, func() error {
			return SetBookable(user, SetBookableRequest{SpaceID: spaceID, AssetID: id, Bookable: true})
		}},
		{"confirmation mode", spaceID, func() error {
			return SetConfirmationMode(user, SetConfirmationModeRequest{SpaceID: spaceID, AssetID: id, Mode: dbo4assetus.ConfirmationModeManual})
		}},
		{"default terms", spaceID, func() error {
			return SetAssetDefaultTerms(user, SetAssetDefaultTermsRequest{SpaceID: spaceID, AssetID: id, Terms: &dbo4assetus.PaymentTerms{
				PerAsset: money.Amount{Currency: "EUR", Value: 100}, Prepay: dbo4assetus.PrepayOptional, Deadline: new(time.Now()),
			}})
		}},
		{"image", spaceID, func() error { return setImage(&models4media.Ref{MediaID: "m1"}) }},
		{"other image", spaceID, func() error { return setImage(&models4media.Ref{MediaID: "m2"}) }},
		{"archive", spaceID, func() error {
			return RemoveAsset(user, dto4assetus.RemoveAssetRequest{SpaceRequest: spaceRequest(spaceID), AssetID: id})
		}},
		{"transfer", otherSpaceID, func() error {
			_, err := TransferAsset(user, dto4assetus.TransferAssetRequest{SpaceRequest: spaceRequest(spaceID), AssetID: id, ToSpaceID: otherSpaceID})
			return err
		}},
	} {
		if err := write.do(); err != nil {
			t.Fatalf("%s: %v", write.name, err)
		}
		revision := getAssetOrFail(t, ctx, write.space, id).Revision
		if other, ok := seen[revision]; ok || revision == "" {
			t.Errorf("after %q the revision is the same as after %q", write.name, other)
		}
		seen[revision] = write.name
	}
}

// A reading and a history event are records of their own. They do not touch the
// asset, so somebody who edits it meanwhile gets no conflict.
func TestRevision_StaysTheSameForChildRecords(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	user := userCtx(ctx, testUserID)
	id := seedVehicleAsset(t, ctx, spaceID)
	before := getAssetOrFail(t, ctx, spaceID, id).Revision
	if _, err := AddVehicleRecord(user, dto4assetus.AddVehicleRecordRequest{SpaceRequest: spaceRequest(spaceID), AssetID: id, Mileage: 1000, MileageUnit: "km"}); err != nil {
		t.Fatal(err)
	}
	if err := RecordHistoryEvent(user, dto4assetus.RecordHistoryEventRequest{SpaceRequest: spaceRequest(spaceID), AssetID: id, Type: const4assetus.HistoryEventRepaired}); err != nil {
		t.Fatal(err)
	}
	if after := getAssetOrFail(t, ctx, spaceID, id).Revision; after != before {
		t.Errorf("revision = %q, want %q", after, before)
	}
	if _, err := PatchAsset(user, patchRequest(spaceID, id, before)); err != nil {
		t.Errorf("PatchAsset with the revision from before: %v", err)
	}
}

// A member who is removed after the first check, but before the transaction
// reads the Space, is refused by every operation.
func TestMembershipIsCheckedInTheTransaction(t *testing.T) {
	const spaceID, otherSpaceID coretypes.SpaceID = "space1", "space2"
	ctx, db := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	seedExtraSpace(t, db, otherSpaceID, coretypes.SpaceTypeClub, testUserID)
	id := seedVehicleAsset(t, ctx, spaceID)
	before := getAssetOrFail(t, ctx, spaceID, id).Revision
	space := spaceRequest(spaceID)
	var writes int
	revoked := userCtx(facade.WithSneatDB(ctx, &customFailingDB{DB: db, txHook: func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
		return countingTx{ReadwriteTransaction: &customFailingTx{ReadwriteTransaction: tx, revokeSpaceMember: true}, writes: &writes}
	}}), testUserID)
	for name, call := range map[string]func() error{
		"create": func() error {
			request := createRequest(spaceID)
			request.RequestID = ""
			_, err := CreateAsset(revoked, request)
			return err
		},
		"create with a request ID": func() error { _, err := CreateAsset(revoked, createRequest(spaceID)); return err },
		"patch": func() error {
			request := patchRequest(spaceID, id, before)
			request.RequestID = ""
			_, err := PatchAsset(revoked, request)
			return err
		},
		"patch with a request ID": func() error { _, err := PatchAsset(revoked, patchRequest(spaceID, id, before)); return err },
		"update": func() error {
			_, err := UpdateAsset(revoked, dto4assetus.UpdateAssetRequest{
				SpaceRequest: space, AssetID: id, Name: "Car", Category: const4assetus.CategoryVehicles,
				Condition: const4assetus.ConditionGood, Visibility: const4assetus.VisibilityPrivate,
			})
			return err
		},
		"vehicle record": func() error {
			_, err := AddVehicleRecord(revoked, dto4assetus.AddVehicleRecordRequest{SpaceRequest: space, AssetID: id, Mileage: 1000, MileageUnit: "km"})
			return err
		},
		"history event": func() error {
			return RecordHistoryEvent(revoked, dto4assetus.RecordHistoryEventRequest{SpaceRequest: space, AssetID: id, Type: const4assetus.HistoryEventRepaired})
		},
		"bookable": func() error {
			return SetBookable(revoked, SetBookableRequest{SpaceID: spaceID, AssetID: id, Bookable: true})
		},
		"confirmation mode": func() error {
			return SetConfirmationMode(revoked, SetConfirmationModeRequest{SpaceID: spaceID, AssetID: id, Mode: dbo4assetus.ConfirmationModeManual})
		},
		"default terms": func() error {
			return SetAssetDefaultTerms(revoked, SetAssetDefaultTermsRequest{SpaceID: spaceID, AssetID: id})
		},
		"archive": func() error {
			return RemoveAsset(revoked, dto4assetus.RemoveAssetRequest{SpaceRequest: space, AssetID: id})
		},
		"delete": func() error {
			return RemoveAsset(revoked, dto4assetus.RemoveAssetRequest{SpaceRequest: space, AssetID: id, HardDelete: true})
		},
		"transfer": func() error {
			_, err := TransferAsset(revoked, dto4assetus.TransferAssetRequest{SpaceRequest: space, AssetID: id, ToSpaceID: otherSpaceID})
			return err
		},
		"get": func() error {
			_, err := GetAsset(revoked, dto4assetus.GetAssetRequest{SpaceRequest: space, AssetID: id})
			return err
		},
		"history": func() error {
			_, err := GetHistory(revoked, dto4assetus.GetHistoryRequest{SpaceRequest: space, AssetID: id})
			return err
		},
		"list": func() error {
			_, err := ListAssets(revoked, dto4assetus.ListAssetsRequest{SpaceRequest: space})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			writes = 0
			if err := call(); !errors.Is(err, facade.ErrUnauthorized) {
				t.Errorf("err = %v, want ErrUnauthorized", err)
			}
			if writes != 0 {
				t.Errorf("%d writes", writes)
			}
		})
	}
}

// countingTx counts the writes that Assetus uses.
type countingTx struct {
	dal.ReadwriteTransaction
	writes *int
}

func (tx countingTx) Insert(ctx context.Context, rec record.Record, opts ...dal.InsertOption) error {
	*tx.writes++
	return tx.ReadwriteTransaction.Insert(ctx, rec, opts...)
}

func (tx countingTx) Set(ctx context.Context, rec record.Record) error {
	*tx.writes++
	return tx.ReadwriteTransaction.Set(ctx, rec)
}

func (tx countingTx) Update(ctx context.Context, key *record.Key, updates []update.Update, preconditions ...dal.Precondition) error {
	*tx.writes++
	return tx.ReadwriteTransaction.Update(ctx, key, updates, preconditions...)
}

func (tx countingTx) Delete(ctx context.Context, key *record.Key) error {
	*tx.writes++
	return tx.ReadwriteTransaction.Delete(ctx, key)
}

// The revision in the answer to a change equals the one that is read later.
func TestRevision_OfAnAnswerEqualsTheStoredOne(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	request := createRequest(spaceID)
	request.AcquisitionDate = new(time.Date(2027, 1, 10, 9, 30, 0, 123456789, time.FixedZone("", 3600)))
	request.EstimatedValue = &dbo4assetus.MonetaryAmount{Currency: "EUR", Value: 1234.56}
	request.Tags = []string{}
	request.Geo = &dbo4assetus.GeoPoint{}
	request.WithExtraField = extra.WithExtraField{
		ExtraType: extras4assetus.AssetExtraTypeVehicle,
		Extra:     map[string]any{"make": "Toyota", "model": "Corolla", "nctExpires": "2027-01-01"},
	}
	created, err := CreateAsset(userCtx(ctx, testUserID), request)
	if err != nil {
		t.Fatalf("CreateAsset: %v", err)
	}
	stored := getAssetOrFail(t, ctx, spaceID, created.ID)
	if created.Revision == "" || created.Revision != stored.Revision {
		t.Errorf("revision of the created asset = %q, stored = %q", created.Revision, stored.Revision)
	}
	patched, err := PatchAsset(userCtx(ctx, testUserID), patchRequest(spaceID, created.ID, created.Revision))
	if err != nil {
		t.Fatalf("PatchAsset: %v", err)
	}
	if stored = getAssetOrFail(t, ctx, spaceID, created.ID); patched.Revision != stored.Revision {
		t.Errorf("revision of the patched asset = %q, stored = %q", patched.Revision, stored.Revision)
	}
}

// retryingDB runs every transaction twice, as Firestore does after a conflict:
// the first attempt is rolled back. between runs after it.
type retryingDB struct {
	dal.DB
	attempts int
	between  func()
}

func (d *retryingDB) RunReadwriteTransaction(ctx context.Context, f dal.RWTxWorker, options ...dal.TransactionOption) error {
	errConflict := errors.New("conflict")
	if err := d.DB.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		d.attempts++
		if err := f(ctx, tx); err != nil {
			return err
		}
		return errConflict
	}, options...); !errors.Is(err, errConflict) {
		return err
	}
	if d.between != nil {
		d.between()
	}
	return d.DB.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		d.attempts++
		return f(ctx, tx)
	}, options...)
}

func TestCreateAsset_SecondAttempt(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	for _, otherWins := range []bool{false, true} {
		ctx, db := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
		var other dto4assetus.CreateAssetResponse
		retrying := &retryingDB{DB: db}
		if otherWins {
			retrying.between = func() {
				var err error
				if other, err = CreateAsset(userCtx(ctx, testUserID), createRequest(spaceID)); err != nil {
					t.Fatalf("the other request: %v", err)
				}
			}
		}
		response, err := CreateAsset(userCtx(facade.WithSneatDB(ctx, retrying), testUserID), createRequest(spaceID))
		if err != nil {
			t.Fatalf("CreateAsset: %v", err)
		}
		if retrying.attempts != 2 {
			t.Fatalf("attempts = %d", retrying.attempts)
		}
		if (response.AlreadyApplied != nil) != otherWins || otherWins && response.ID != other.ID {
			t.Errorf("otherWins=%v: response = %+v, other = %+v", otherWins, response, other)
		}
		list, err := ListAssets(userCtx(ctx, testUserID), dto4assetus.ListAssetsRequest{SpaceRequest: spaceRequest(spaceID)})
		if err != nil || len(list.Assets) != 1 || list.Assets[0].ID != response.ID {
			t.Errorf("otherWins=%v: assets = %+v, err = %v, want only %q", otherWins, list.Assets, err, response.ID)
		}
		// The saved receipt matches the same request later.
		again, err := CreateAsset(userCtx(ctx, testUserID), createRequest(spaceID))
		if err != nil || again.ID != response.ID || again.AlreadyApplied == nil {
			t.Errorf("otherWins=%v: repeated request = %+v, %v", otherWins, again, err)
		}
	}
}

func TestPatchAsset_SecondAttempt(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	for name, between := range map[string]func(user facade.ContextWithUser, request dto4assetus.PatchAssetRequest) error{
		"nothing happened": nil,
		"the same request won": func(user facade.ContextWithUser, request dto4assetus.PatchAssetRequest) error {
			_, err := PatchAsset(user, request)
			return err
		},
		"the same request won and the asset is gone": func(user facade.ContextWithUser, request dto4assetus.PatchAssetRequest) error {
			if _, err := PatchAsset(user, request); err != nil {
				return err
			}
			return RemoveAsset(user, dto4assetus.RemoveAssetRequest{SpaceRequest: request.SpaceRequest, AssetID: request.AssetID, HardDelete: true})
		},
		"another change won": func(user facade.ContextWithUser, request dto4assetus.PatchAssetRequest) error {
			return SetBookable(user, SetBookableRequest{SpaceID: request.SpaceID, AssetID: request.AssetID, Bookable: true})
		},
	} {
		t.Run(name, func(t *testing.T) {
			ctx, db := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
			user := userCtx(ctx, testUserID)
			id := seedVehicleAsset(t, ctx, spaceID)
			request := patchRequest(spaceID, id, getAssetOrFail(t, ctx, spaceID, id).Revision)
			retrying := &retryingDB{DB: db}
			if between != nil {
				retrying.between = func() {
					if err := between(user, request); err != nil {
						t.Fatal(err)
					}
				}
			}
			response, err := PatchAsset(userCtx(facade.WithSneatDB(ctx, retrying), testUserID), request)
			if retrying.attempts != 2 {
				t.Fatalf("attempts = %d", retrying.attempts)
			}
			switch name {
			case "nothing happened":
				if err != nil || response.AlreadyApplied != nil || response.Asset.Name != "Our car" {
					t.Errorf("response = %+v, err = %v", response, err)
				}
			case "the same request won":
				if err != nil || response.AlreadyApplied == nil || response.Asset.Name != "Our car" {
					t.Errorf("response = %+v, err = %v", response, err)
				}
			case "the same request won and the asset is gone":
				if err != nil || response.AlreadyApplied == nil || response.Asset != nil || response.Revision != "" {
					t.Errorf("response = %+v, err = %v", response, err)
				}
			case "another change won":
				if !errors.Is(err, facade.ErrConflict) || response != (dto4assetus.PatchAssetResponse{}) {
					t.Errorf("response = %+v, err = %v", response, err)
				}
				if asset := getAssetOrFail(t, ctx, spaceID, id).Asset; asset.Name == "Our car" || !asset.Bookable {
					t.Errorf("the refused change was written: %+v", asset)
				}
			}
		})
	}
}

func TestRepeatSafeChanges_Failures(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, db := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	id := seedVehicleAsset(t, ctx, spaceID)
	revision := getAssetOrFail(t, ctx, spaceID, id).Revision
	failing := func(hook func(tx *customFailingTx)) facade.ContextWithUser {
		return userCtx(facade.WithSneatDB(ctx, &customFailingDB{DB: db, txHook: func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
			failingTx := &customFailingTx{ReadwriteTransaction: tx}
			hook(failingTx)
			return failingTx
		}}), testUserID)
	}
	create := func(ctx facade.ContextWithUser) error {
		_, err := CreateAsset(ctx, createRequest(spaceID))
		return err
	}
	patch := func(ctx facade.ContextWithUser) error {
		_, err := PatchAsset(ctx, patchRequest(spaceID, id, revision))
		return err
	}
	for name, err := range map[string]error{
		"create: receipt not saved": create(failing(func(tx *customFailingTx) { tx.failInsertAt = 3 })),
		"patch: receipt not saved":  patch(failing(func(tx *customFailingTx) { tx.failInsertAt = 1 })),
		"create: receipt not read":  create(failing(func(tx *customFailingTx) { tx.failGetReceipt = true })),
		"patch: receipt not read":   patch(failing(func(tx *customFailingTx) { tx.failGetReceipt = true })),
	} {
		if err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	// None of the failures left anything behind.
	list, err := ListAssets(userCtx(ctx, testUserID), dto4assetus.ListAssetsRequest{SpaceRequest: spaceRequest(spaceID)})
	if err != nil || len(list.Assets) != 1 || list.Assets[0].Asset.Revision() != revision {
		t.Errorf("assets = %+v, err = %v", list.Assets, err)
	}

	// The asset of the first request cannot be read.
	if err = create(userCtx(ctx, testUserID)); err != nil {
		t.Fatal(err)
	}
	if err = create(failing(func(tx *customFailingTx) { tx.failGetOldAsset = true })); err == nil {
		t.Error("no error if the asset that was created before cannot be read")
	}

	// A request that cannot be encoded is refused, not mistaken for another.
	request := createRequest(spaceID)
	request.RequestID = "00000000-e89b-12d3-a456-426614174000"
	request.PurchasePrice = &dbo4assetus.MonetaryAmount{Value: math.NaN()}
	if _, err = CreateAsset(userCtx(ctx, testUserID), request); err == nil {
		t.Error("no error for a request that cannot be encoded")
	}
}

// Stored data that this version would not write: a module entry without briefs,
// and terms without a price.
func TestPatchAsset_OldStoredData(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, db := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	id := seedVehicleAsset(t, ctx, spaceID)
	if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		module := new(dbo4assetus.AssetusSpaceDbo)
		module.CreatedAt, module.CreatedBy = time.Now(), testUserID
		if err := tx.Set(ctx, record.NewRecordWithData(dal4assetus.NewAssetKey(spaceID, id).Parent(), module)); err != nil {
			return err
		}
		// Old data that today's rules refuse. A map is stored without validation.
		return tx.Insert(ctx, record.NewRecordWithData(dal4assetus.NewAssetKey(spaceID, "terms1"), map[string]any{
			"name": "Boat", "category": "vehicles", "status": "active", "visibility": "private",
			"defaultPaymentTerms": map[string]any{"prepay": "optional"},
			"spaceIDs":            []string{string(spaceID)},
			"createdAt":           time.Now(), "createdBy": testUserID, "updatedAt": time.Now(), "updatedBy": testUserID,
		}))
	}); err != nil {
		t.Fatal(err)
	}
	request := patchRequest(spaceID, id, getAssetOrFail(t, ctx, spaceID, id).Revision)
	if _, err := PatchAsset(userCtx(ctx, testUserID), request); err != nil {
		t.Fatal(err)
	}
	module := new(dbo4assetus.AssetusSpaceDbo)
	if err := db.Get(ctx, record.NewRecordWithData(dal4assetus.NewAssetKey(spaceID, id).Parent(), module)); err != nil {
		t.Fatal(err)
	}
	if brief := module.Assets[id]; brief == nil || brief.Name != "Our car" {
		t.Errorf("brief = %+v", brief)
	}

	request = patchRequest(spaceID, "terms1", getAssetOrFail(t, ctx, spaceID, "terms1").Revision)
	request.RequestID = ""
	if _, err := PatchAsset(userCtx(ctx, testUserID), request); httpStatus(ctx, err) != 400 {
		t.Errorf("err = %v, want a bad request", err)
	}
}

func TestRepeatSafeChanges_AssetIsGone(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	user := userCtx(ctx, testUserID)
	created, err := CreateAsset(user, createRequest(spaceID))
	if err != nil {
		t.Fatal(err)
	}
	if err = RemoveAsset(user, dto4assetus.RemoveAssetRequest{SpaceRequest: spaceRequest(spaceID), AssetID: created.ID, HardDelete: true}); err != nil {
		t.Fatal(err)
	}
	again, err := CreateAsset(user, createRequest(spaceID))
	if err != nil || again.ID != created.ID || again.Asset != nil || again.AlreadyApplied == nil {
		t.Errorf("repeated request = %+v, %v", again, err)
	}
	if _, err = PatchAsset(user, patchRequest(spaceID, created.ID, created.Revision)); !errors.Is(err, facade.ErrNotFound) || !record.IsNotFound(err) {
		t.Errorf("err = %v, want not found", err)
	}
}

func TestRepeatSafeChanges_BadRequests(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	user := userCtx(ctx, testUserID)
	wrongType := createRequest(spaceID)
	wrongType.Type = const4assetus.TypeDwellingHouse
	_, createErr := CreateAsset(user, wrongType)
	_, patchErr := PatchAsset(user, patchRequest(spaceID, "", ""))
	for name, err := range map[string]error{"create": createErr, "patch": patchErr} {
		if httpStatus(ctx, err) != 400 {
			t.Errorf("%s: err = %v, want a bad request", name, err)
		}
	}

	id := seedVehicleAsset(t, ctx, spaceID)
	request := patchRequest(spaceID, id, getAssetOrFail(t, ctx, spaceID, id).Revision)
	request.Condition = new(const4assetus.Condition(""))
	patched, err := PatchAsset(user, request)
	if err != nil || patched.Asset.Condition != "" {
		t.Errorf("a cleared condition: %+v, %v", patched.Asset, err)
	}
}

func TestListAssets_Page(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, db := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	seedVehicleAsset(t, ctx, spaceID)
	seedVehicleAsset(t, ctx, spaceID)
	user := userCtx(ctx, testUserID)
	request := dto4assetus.ListAssetsRequest{SpaceRequest: spaceRequest(spaceID), Limit: 1}
	first, err := ListAssets(user, request)
	if err != nil || len(first.Assets) != 1 || first.NextCursor == "" {
		t.Fatalf("first page = %+v, %v", first, err)
	}
	request.Limit, request.Cursor = 0, first.NextCursor
	last, err := ListAssets(user, request)
	if err != nil || len(last.Assets) != 1 || last.NextCursor != "" || last.Assets[0].ID == first.Assets[0].ID || last.Assets[0].Revision == "" {
		t.Fatalf("last page = %+v, %v", last, err)
	}
	if _, err = ListAssets(userCtx(facade.WithSneatDB(ctx, &customFailingDB{DB: db, failQuery: true}), testUserID), request); err == nil {
		t.Error("no error if the query fails")
	}
	for _, cursor := range []string{"%", "eA", encodeAssetsCursor("space2", "a"), encodeAssetsCursor(spaceID, "a%b")} {
		request.Cursor = cursor
		if _, err = ListAssets(user, request); httpStatus(ctx, err) != 400 {
			t.Errorf("cursor %q: err = %v, want a bad request", cursor, err)
		}
	}
}
