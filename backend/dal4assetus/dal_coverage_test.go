package dal4assetus

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/dbo4assetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/strongo/strongoapp/with"
)

// newTestDBWithSpace builds an in-memory dalgo DB seeded with a single Space
// record (members = userIDs), binds the DB to a request context, and returns
// that context with the DB. It mirrors the facade test setup so membership-
// gated worker tests use the same request-scoped dependency injection.
func newTestDBWithSpace(t *testing.T, spaceID coretypes.SpaceID, spaceType coretypes.SpaceType, userIDs ...string) (context.Context, dal.DB) {
	t.Helper()
	db := sneatcoretesting.NewMemoryDB()
	now := time.Now()
	space := dbo4spaceus.NewSpaceEntry(spaceID)
	space.Data.Type = spaceType
	space.Data.Title = "Test " + string(spaceType) + " space"
	space.Data.Status = dbmodels.StatusActive
	space.Data.CreatedAt = now
	space.Data.CreatedBy = "seed"
	space.Data.IncreaseVersion(now, "seed")
	space.Data.UserIDs = userIDs
	if err := space.Data.Validate(); err != nil {
		t.Fatalf("seed space invalid: %v", err)
	}
	ctx := context.Background()
	if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Insert(ctx, space.Record)
	}); err != nil {
		t.Fatalf("failed to seed space: %v", err)
	}
	return facade.WithSneatDB(context.Background(), db), db
}

func validHistoryEvent(occurredAt time.Time) *dbo4assetus.AssetHistoryEventDbo {
	return &dbo4assetus.AssetHistoryEventDbo{
		AssetHistoryEventBase: dbo4assetus.AssetHistoryEventBase{
			Type:       const4assetus.HistoryEventRepaired,
			OccurredAt: occurredAt,
			ActorRef:   "user1",
		},
	}
}

func validVehicleRecord() *dbo4assetus.VehicleRecordDbo {
	return &dbo4assetus.VehicleRecordDbo{
		CreatedFields: with.CreatedFields{
			CreatedAtField: with.CreatedAtField{CreatedAt: time.Now()},
			CreatedByField: with.CreatedByField{CreatedBy: "user1"},
		},
		Mileage: &dbo4assetus.VehicleMileage{Value: 1000, Unit: "km"},
	}
}

func TestNewHistoryEventKey_Path(t *testing.T) {
	key := NewHistoryEventKey("space1", "asset1", "evt1")
	if key.ID != "evt1" {
		t.Errorf("key.ID = %v, want evt1", key.ID)
	}
	if key.Collection() != dbo4assetus.HistoryCollection {
		t.Errorf("key.Collection() = %v, want %v", key.Collection(), dbo4assetus.HistoryCollection)
	}
	if got := key.String(); got != "spaces/space1/ext/assetus/assets/asset1/history/evt1" {
		t.Errorf("key path = %q, want spaces/space1/ext/assetus/assets/asset1/history/evt1", got)
	}
}

func TestNewVehicleRecordKey_Path(t *testing.T) {
	key := NewVehicleRecordKey("space1", "asset1", "rec1")
	if key.ID != "rec1" {
		t.Errorf("key.ID = %v, want rec1", key.ID)
	}
	if key.Collection() != dbo4assetus.VehicleRecordsCollection {
		t.Errorf("key.Collection() = %v, want %v", key.Collection(), dbo4assetus.VehicleRecordsCollection)
	}
	if got := key.String(); got != "spaces/space1/ext/assetus/assets/asset1/vehicleRecords/rec1" {
		t.Errorf("key path = %q, want spaces/space1/ext/assetus/assets/asset1/vehicleRecords/rec1", got)
	}
}

func TestAppendHistoryEvent_RoundTrip(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	db := sneatcoretesting.NewMemoryDB()
	ctx := context.Background()
	occurredAt := time.Now()

	err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return AppendHistoryEvent(ctx, tx, spaceID, "asset1", "evt1", validHistoryEvent(occurredAt))
	})
	if err != nil {
		t.Fatalf("AppendHistoryEvent failed: %v", err)
	}

	got := new(dbo4assetus.AssetHistoryEventDbo)
	rec := record.NewRecordWithData(NewHistoryEventKey(spaceID, "asset1", "evt1"), got)
	if err = db.Get(ctx, rec); err != nil {
		t.Fatalf("failed to read persisted history event: %v", err)
	}
	if got.Type != const4assetus.HistoryEventRepaired {
		t.Errorf("persisted type = %v, want Repaired", got.Type)
	}
	if got.ActorRef != "user1" {
		t.Errorf("persisted actorRef = %q, want user1", got.ActorRef)
	}
}

func TestAppendHistoryEvent_RejectsInvalidDbo(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	db := sneatcoretesting.NewMemoryDB()
	ctx := context.Background()

	// Missing OccurredAt/ActorRef -> Validate must reject before insert.
	invalid := &dbo4assetus.AssetHistoryEventDbo{
		AssetHistoryEventBase: dbo4assetus.AssetHistoryEventBase{
			Type: const4assetus.HistoryEventRepaired,
		},
	}
	err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return AppendHistoryEvent(ctx, tx, spaceID, "asset1", "evt1", invalid)
	})
	if err == nil {
		t.Fatal("expected invalid history event to be rejected")
	}
}

func TestListAssetHistory_OrdersByOccurredAtAscending(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	db := sneatcoretesting.NewMemoryDB()
	ctx := context.Background()

	earlier := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	later := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	// Insert out of order: the later event first, the earlier event second.
	err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		if e := AppendHistoryEvent(ctx, tx, spaceID, "asset1", "evtLater", validHistoryEvent(later)); e != nil {
			return e
		}
		return AppendHistoryEvent(ctx, tx, spaceID, "asset1", "evtEarlier", validHistoryEvent(earlier))
	})
	if err != nil {
		t.Fatalf("seed history failed: %v", err)
	}

	events, err := ListAssetHistory(ctx, db, spaceID, "asset1")
	if err != nil {
		t.Fatalf("ListAssetHistory failed: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("len(events) = %d, want 2", len(events))
	}
	if !events[0].Dbo.OccurredAt.Equal(earlier) {
		t.Errorf("first event OccurredAt = %v, want earliest %v", events[0].Dbo.OccurredAt, earlier)
	}
	if !events[1].Dbo.OccurredAt.Equal(later) {
		t.Errorf("second event OccurredAt = %v, want latest %v", events[1].Dbo.OccurredAt, later)
	}
	if events[0].ID != "evtEarlier" {
		t.Errorf("first event ID = %q, want evtEarlier", events[0].ID)
	}
}

func TestAppendVehicleRecord_RoundTrip(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	db := sneatcoretesting.NewMemoryDB()
	ctx := context.Background()

	err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return AppendVehicleRecord(ctx, tx, spaceID, "asset1", "rec1", validVehicleRecord())
	})
	if err != nil {
		t.Fatalf("AppendVehicleRecord failed: %v", err)
	}

	got := new(dbo4assetus.VehicleRecordDbo)
	rec := record.NewRecordWithData(NewVehicleRecordKey(spaceID, "asset1", "rec1"), got)
	if err = db.Get(ctx, rec); err != nil {
		t.Fatalf("failed to read persisted vehicle record: %v", err)
	}
	if got.Mileage == nil {
		t.Fatal("expected mileage to be persisted")
	}
	if got.Mileage.Value != 1000 {
		t.Errorf("persisted mileage value = %d, want 1000", got.Mileage.Value)
	}
}

func TestAppendVehicleRecord_RejectsInvalidDbo(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	db := sneatcoretesting.NewMemoryDB()
	ctx := context.Background()

	// Missing CreatedFields -> Validate must reject before insert.
	invalid := &dbo4assetus.VehicleRecordDbo{
		Mileage: &dbo4assetus.VehicleMileage{Value: 1, Unit: "km"},
	}
	err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return AppendVehicleRecord(ctx, tx, spaceID, "asset1", "rec1", invalid)
	})
	if err == nil {
		t.Fatal("expected invalid vehicle record to be rejected")
	}
}

// seedAsset inserts a minimal valid asset directly into the DB and returns it.
func seedAsset(t *testing.T, db dal.DB, spaceID coretypes.SpaceID, assetID string) {
	t.Helper()
	entry := NewAssetEntry(spaceID, assetID)
	now := time.Now()
	entry.Data.AssetBase = dbo4assetus.AssetBase{
		Name:       "Book",
		Category:   const4assetus.CategoryBooks,
		Condition:  const4assetus.ConditionGood,
		Status:     const4assetus.StatusActive,
		Visibility: const4assetus.VisibilityFamily,
	}
	entry.Data.SpaceIDs = []coretypes.SpaceID{spaceID}
	entry.Data.CreatedAt = now
	entry.Data.CreatedBy = "user1"
	entry.Data.UpdatedAt = now
	entry.Data.UpdatedBy = "user1"
	if err := entry.Data.Validate(); err != nil {
		t.Fatalf("seed asset invalid: %v", err)
	}
	if err := db.RunReadwriteTransaction(context.Background(), func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Insert(ctx, entry.Record)
	}); err != nil {
		t.Fatalf("failed to seed asset: %v", err)
	}
}

func TestGetAssetByID_LoadsPersistedAsset(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	db := sneatcoretesting.NewMemoryDB()
	seedAsset(t, db, spaceID, "asset1")

	asset := NewAssetEntry(spaceID, "asset1")
	if err := GetAssetByID(context.Background(), db, asset); err != nil {
		t.Fatalf("GetAssetByID failed: %v", err)
	}
	if asset.Data.Name != "Book" {
		t.Errorf("loaded asset Name = %q, want Book", asset.Data.Name)
	}
}

func TestGetAssetForUpdate_LoadsPersistedAsset(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	db := sneatcoretesting.NewMemoryDB()
	seedAsset(t, db, spaceID, "asset1")

	asset := NewAssetEntry(spaceID, "asset1")
	err := db.RunReadwriteTransaction(context.Background(), func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return GetAssetForUpdate(ctx, tx, asset)
	})
	if err != nil {
		t.Fatalf("GetAssetForUpdate failed: %v", err)
	}
	if asset.Data.Category != const4assetus.CategoryBooks {
		t.Errorf("loaded asset Category = %q, want Books", asset.Data.Category)
	}
}

func TestRunAssetWorker_MemberCreatesAsset(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	baseCtx, db := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, "user1")
	userCtx := facade.NewContextWithUserID(baseCtx, "user1")

	const assetID = "asset1"
	err := RunAssetWorker(userCtx, spaceID, assetID, func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *AssetWorkerParams) error {
		if err := params.GetRecords(ctx, tx); err != nil {
			return fmt.Errorf("failed to load module records: %w", err)
		}
		now := params.Started
		asset := params.Asset.Data
		asset.AssetBase = dbo4assetus.AssetBase{
			Name:       "Worker Book",
			Category:   const4assetus.CategoryBooks,
			Condition:  const4assetus.ConditionGood,
			Status:     const4assetus.StatusActive,
			Visibility: const4assetus.VisibilityFamily,
		}
		asset.SpaceIDs = []coretypes.SpaceID{spaceID}
		asset.CreatedAt = now
		asset.CreatedBy = params.UserID()
		asset.UpdatedAt = now
		asset.UpdatedBy = params.UserID()
		if err := asset.Validate(); err != nil {
			return fmt.Errorf("formed asset invalid: %w", err)
		}
		return tx.Insert(ctx, params.Asset.Record)
	})
	if err != nil {
		t.Fatalf("RunAssetWorker (member) failed: %v", err)
	}

	loaded := NewAssetEntry(spaceID, assetID)
	if err = GetAssetByID(context.Background(), db, loaded); err != nil {
		t.Fatalf("created asset was not persisted: %v", err)
	}
	if loaded.Data.Name != "Worker Book" {
		t.Errorf("persisted asset Name = %q, want Worker Book", loaded.Data.Name)
	}
}

func TestRunAssetWorker_NonMemberRejected(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	baseCtx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, "user1")
	userCtx := facade.NewContextWithUserID(baseCtx, "intruder")

	called := false
	err := RunAssetWorker(userCtx, spaceID, "asset1", func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *AssetWorkerParams) error {
		called = true
		return nil
	})
	if err == nil {
		t.Fatal("expected non-member to be rejected")
	}
	if !errors.Is(err, facade.ErrUnauthorized) {
		t.Errorf("expected ErrUnauthorized, got: %v", err)
	}
	if called {
		t.Error("worker body must not run for a non-member")
	}
}

type failingInsertTx struct {
	dal.ReadwriteTransaction
	err error
}

func (f failingInsertTx) Insert(ctx context.Context, record record.Record, opts ...dal.InsertOption) error {
	return f.err
}

func TestAppendHistoryEvent_InsertError(t *testing.T) {
	tx := failingInsertTx{err: errors.New("insert failed")}
	err := AppendHistoryEvent(context.Background(), tx, "space1", "asset1", "evt1", validHistoryEvent(time.Now()))
	if err == nil {
		t.Fatal("expected insert error")
	}
}

func TestAppendVehicleRecord_InsertError(t *testing.T) {
	tx := failingInsertTx{err: errors.New("insert failed")}
	err := AppendVehicleRecord(context.Background(), tx, "space1", "asset1", "rec1", validVehicleRecord())
	if err == nil {
		t.Fatal("expected insert error")
	}
}

type errDBTest struct {
	dal.DB
	err error
}

func (m errDBTest) ExecuteQueryToRecordsReader(ctx context.Context, q dal.Query) (dal.RecordsReader, error) {
	return nil, m.err
}

func TestListAssetHistory_QueryError(t *testing.T) {
	memDB := sneatcoretesting.NewMemoryDB()
	edb := errDBTest{DB: memDB, err: errors.New("query failed")}
	_, err := ListAssetHistory(context.Background(), edb, "space1", "asset1")
	if err == nil {
		t.Fatal("expected query error")
	}
}

func TestRunAssetWorker_WorkerError(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	baseCtx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, "user1")
	userCtx := facade.NewContextWithUserID(baseCtx, "user1")

	expectedErr := errors.New("worker failed")
	err := RunAssetWorker(userCtx, spaceID, "asset1", func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *AssetWorkerParams) error {
		return expectedErr
	})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected %v, got %v", expectedErr, err)
	}
}

func TestRunAssetWorker_WithAssetUpdates(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	baseCtx, db := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, "user1")
	userCtx := facade.NewContextWithUserID(baseCtx, "user1")

	const assetID = "asset1"
	seedAsset(t, db, spaceID, assetID)

	err := RunAssetWorker(userCtx, spaceID, assetID, func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *AssetWorkerParams) error {
		params.AssetUpdates = []update.Update{
			update.ByFieldName("name", "Updated Book"),
		}
		return nil
	})
	if err != nil {
		t.Fatalf("RunAssetWorker with updates failed: %v", err)
	}

	loaded := NewAssetEntry(spaceID, assetID)
	if err = GetAssetByID(context.Background(), db, loaded); err != nil {
		t.Fatalf("failed to read updated asset: %v", err)
	}
	if loaded.Data.Name != "Updated Book" {
		t.Errorf("loaded Name = %q, want Updated Book", loaded.Data.Name)
	}
}

type assetFailingTx struct {
	dal.ReadwriteTransaction
	failOnAssetKey bool
	failOnUpdate   bool
}

func (a assetFailingTx) Get(ctx context.Context, rec record.Record) error {
	if a.failOnAssetKey && rec.Key().Collection() == dbo4assetus.AssetsCollection {
		return errors.New("db disk failure")
	}
	return a.ReadwriteTransaction.Get(ctx, rec)
}

func (a assetFailingTx) Update(ctx context.Context, key *record.Key, updates []update.Update, opts ...dal.Precondition) error {
	if a.failOnUpdate {
		return errors.New("update disk failure")
	}
	return a.ReadwriteTransaction.Update(ctx, key, updates, opts...)
}

type mockDBWithTx struct {
	dal.DB
	tx assetFailingTx
}

func (m mockDBWithTx) RunReadwriteTransaction(ctx context.Context, f dal.RWTxWorker, options ...dal.TransactionOption) error {
	return m.DB.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		m.tx.ReadwriteTransaction = tx
		return f(ctx, m.tx)
	}, options...)
}

func TestRunAssetWorker_GetAssetForUpdateError(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	_, realDB := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, "user1")
	mockDB := mockDBWithTx{
		DB: realDB,
		tx: assetFailingTx{failOnAssetKey: true},
	}
	baseCtx := facade.WithSneatDB(context.Background(), mockDB)
	userCtx := facade.NewContextWithUserID(baseCtx, "user1")

	err := RunAssetWorker(userCtx, spaceID, "asset1", func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *AssetWorkerParams) error {
		return nil
	})
	if err == nil {
		t.Fatal("expected GetAssetForUpdate error in RunAssetWorker")
	}
}

func TestRunAssetWorker_UpdateError(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	_, realDB := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, "user1")
	seedAsset(t, realDB, spaceID, "asset1")
	mockDB := mockDBWithTx{
		DB: realDB,
		tx: assetFailingTx{failOnUpdate: true},
	}
	baseCtx := facade.WithSneatDB(context.Background(), mockDB)
	userCtx := facade.NewContextWithUserID(baseCtx, "user1")

	err := RunAssetWorker(userCtx, spaceID, "asset1", func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *AssetWorkerParams) error {
		params.AssetUpdates = []update.Update{update.ByFieldName("name", "Updated Book")}
		return nil
	})
	if err == nil {
		t.Fatal("expected Update error in RunAssetWorker")
	}
}

