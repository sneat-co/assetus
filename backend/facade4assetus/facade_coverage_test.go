package facade4assetus

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/crediterra/money"
	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/dal4assetus"
	"github.com/sneat-co/assetus/backend/dbo4assetus"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/assetus/backend/extras4assetus"
	"github.com/sneat-co/sneat-core-modules/core/extra"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-core-modules/spaceus/receipts4spaceus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/sneat-co/sneat-go-core/entityreferences"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
)

type customFailingTx struct {
	dal.ReadwriteTransaction
	insertCount       int
	failInsertAt      int
	deleteCount       int
	failDeleteAt      int
	setCount          int
	failSetAt         int
	failGet           bool
	failGetModule     bool
	revokeSpaceMember bool
	failQuery         bool
	failGetReceipt    bool
	failGetOldAsset   bool
	assetGets         int
}

func (t *customFailingTx) ExecuteQueryToRecordsReader(ctx context.Context, query dal.Query) (dal.RecordsReader, error) {
	if t.failQuery {
		return nil, errors.New("forced query failure")
	}
	return t.ReadwriteTransaction.ExecuteQueryToRecordsReader(ctx, query)
}

func (t *customFailingTx) Insert(ctx context.Context, record record.Record, opts ...dal.InsertOption) error {
	t.insertCount++
	if t.failInsertAt > 0 && t.insertCount == t.failInsertAt {
		return errors.New("forced insert failure")
	}
	return t.ReadwriteTransaction.Insert(ctx, record, opts...)
}

func (t *customFailingTx) Delete(ctx context.Context, key *record.Key) error {
	t.deleteCount++
	if t.failDeleteAt > 0 && t.deleteCount == t.failDeleteAt {
		return errors.New("forced delete failure")
	}
	return t.ReadwriteTransaction.Delete(ctx, key)
}

func (t *customFailingTx) Set(ctx context.Context, record record.Record) error {
	t.setCount++
	if t.failSetAt > 0 && t.setCount == t.failSetAt {
		return errors.New("forced set failure")
	}
	return t.ReadwriteTransaction.Set(ctx, record)
}

func (t *customFailingTx) Get(ctx context.Context, record record.Record) error {
	if t.failGet || (t.failGetModule && strings.HasSuffix(record.Key().String(), "/ext/assetus")) {
		return errors.New("forced get failure")
	}
	if t.failGetReceipt && record.Key().Collection() == receipts4spaceus.Collection {
		return errors.New("forced get receipt failure")
	}
	// The first asset that is read is the one under the new ID.
	if t.failGetOldAsset && record.Key().Collection() == dbo4assetus.AssetsCollection {
		if t.assetGets++; t.assetGets == 2 {
			return errors.New("forced get asset failure")
		}
	}
	return t.ReadwriteTransaction.Get(ctx, record)
}

func (t *customFailingTx) GetMulti(ctx context.Context, records []record.Record) error {
	if err := t.ReadwriteTransaction.GetMulti(ctx, records); err != nil {
		return err
	}
	if t.revokeSpaceMember {
		// Simulate membership revocation between the pre-transaction space read
		// and the transactional snapshot so dal4assetus.RunAssetWorker
		// rejects the caller with facade.ErrUnauthorized.
		for _, rec := range records {
			if space, ok := rec.Data().(*dbo4spaceus.SpaceDbo); ok {
				space.UserIDs = []string{"other-user"}
			}
		}
	}
	return nil
}

type customFailingDB struct {
	dal.DB
	txHook     func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction
	failQuery  bool
	failTx     bool
	failGet    bool
	failTxAt   int
	txRunCount int
}

func (d *customFailingDB) Get(ctx context.Context, record record.Record) error {
	if d.failGet {
		return errors.New("forced db get failure")
	}
	return d.DB.Get(ctx, record)
}

func (d *customFailingDB) RunReadwriteTransaction(ctx context.Context, txFunc func(ctx context.Context, tx dal.ReadwriteTransaction) error, options ...dal.TransactionOption) error {
	d.txRunCount++
	if d.failTx || (d.failTxAt > 0 && d.txRunCount == d.failTxAt) {
		return errors.New("forced db transaction failure")
	}
	return d.DB.RunReadwriteTransaction(ctx, func(c context.Context, tx dal.ReadwriteTransaction) error {
		if d.txHook != nil {
			return txFunc(c, d.txHook(tx))
		}
		return txFunc(c, tx)
	}, options...)
}

func (d *customFailingDB) ExecuteQueryToRecordsReader(ctx context.Context, query dal.Query) (dal.RecordsReader, error) {
	if d.failQuery {
		return nil, errors.New("forced query failure")
	}
	return d.DB.ExecuteQueryToRecordsReader(ctx, query)
}

func TestAddVehicleRecord_Coverage(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	uCtx := userCtx(ctx, testUserID)

	// Validation error (empty assetID)
	if _, err := AddVehicleRecord(uCtx, dto4assetus.AddVehicleRecordRequest{SpaceRequest: spaceRequest(spaceID)}); err == nil {
		t.Fatal("expected error on empty assetID")
	}

	carID := seedVehicleAsset(t, ctx, spaceID)

	// AppendVehicleRecord failure: negative mileage triggers VehicleMileage validation error on tx.Insert
	req := dto4assetus.AddVehicleRecordRequest{
		SpaceRequest: spaceRequest(spaceID),
		AssetID:      carID,
		Mileage:      -10,
		MileageUnit:  "km",
	}
	if _, err := AddVehicleRecord(uCtx, req); err == nil {
		t.Fatal("expected error on negative mileage")
	}
}

func TestCreateAsset_Coverage(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	rawCtx, rawDB := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	uCtx := userCtx(rawCtx, testUserID)

	// Validation error (empty name)
	if _, err := CreateAsset(uCtx, dto4assetus.CreateAssetRequest{SpaceRequest: spaceRequest(spaceID), Name: ""}); err == nil {
		t.Fatal("expected error on empty name")
	}

	validReq := dto4assetus.CreateAssetRequest{
		SpaceRequest: spaceRequest(spaceID),
		Name:         "Valid Asset",
		Category:     const4assetus.CategoryOther,
		Condition:    const4assetus.ConditionGood,
	}

	// membership revoked before the transaction
	dbWithGetErr := &customFailingDB{
		DB: rawDB,
		txHook: func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
			return &customFailingTx{ReadwriteTransaction: tx, revokeSpaceMember: true}
		},
	}
	ctxGetErr := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), dbWithGetErr), testUserID)
	if _, err := CreateAsset(ctxGetErr, validReq); err == nil {
		t.Fatal("expected error for a revoked membership")
	}

	// 1st tx.Insert fails (inserting asset record)
	dbInsert1 := &customFailingDB{
		DB: rawDB,
		txHook: func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
			return &customFailingTx{ReadwriteTransaction: tx, failInsertAt: 1}
		},
	}
	ctxInsert1 := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), dbInsert1), testUserID)
	if _, err := CreateAsset(ctxInsert1, validReq); err == nil {
		t.Fatal("expected error on 1st tx.Insert failure")
	}

	// 2nd tx.Insert fails (AppendHistoryEvent)
	dbInsert2 := &customFailingDB{
		DB: rawDB,
		txHook: func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
			return &customFailingTx{ReadwriteTransaction: tx, failInsertAt: 2}
		},
	}
	ctxInsert2 := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), dbInsert2), testUserID)
	if _, err := CreateAsset(ctxInsert2, validReq); err == nil {
		t.Fatal("expected error on 2nd tx.Insert failure")
	}

	// 3rd tx.Insert fails (SpaceModuleEntry insert on brand new space)
	dbInsert3 := &customFailingDB{
		DB: rawDB,
		txHook: func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
			return &customFailingTx{ReadwriteTransaction: tx, failInsertAt: 3}
		},
	}
	ctxInsert3 := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), dbInsert3), testUserID)
	if _, err := CreateAsset(ctxInsert3, validReq); err == nil {
		t.Fatal("expected error on 3rd tx.Insert failure")
	}
}

func TestDocumentQueries_Coverage(t *testing.T) {
	// documentExtra branches
	if doc, ok := documentExtra(nil); ok || doc != nil {
		t.Fatalf("documentExtra(nil) = %v, %v", doc, ok)
	}
	vehAsset := &dbo4assetus.AssetDbo{AssetBase: dbo4assetus.AssetBase{Category: const4assetus.CategoryVehicles}}
	if doc, ok := documentExtra(vehAsset); ok || doc != nil {
		t.Fatalf("documentExtra(vehicle) = %v, %v", doc, ok)
	}
	corruptDoc := &dbo4assetus.AssetDbo{
		AssetBase: dbo4assetus.AssetBase{
			Category: const4assetus.CategoryDocument,
			WithExtraField: extra.WithExtraField{
				ExtraType: extras4assetus.AssetExtraTypeDocument,
				Extra:     map[string]any{"expiresOn": 12345},
			},
		},
	}
	if doc, ok := documentExtra(corruptDoc); ok || doc != nil {
		t.Fatalf("documentExtra(corrupt) = %v, %v", doc, ok)
	}

	const spaceID coretypes.SpaceID = "space1"
	ctx, rawDB := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	uCtx := userCtx(ctx, testUserID)

	// ListExpiringDocuments validation failure
	if _, err := ListExpiringDocuments(uCtx, dto4assetus.ExpiringDocumentsRequest{}); err == nil {
		t.Fatal("expected error on invalid ListExpiringDocumentsRequest")
	}

	// ListExpiringDocuments with WithinDays <= 0
	if resp, err := ListExpiringDocuments(uCtx, dto4assetus.ExpiringDocumentsRequest{SpaceRequest: spaceRequest(spaceID), WithinDays: 0}); err != nil {
		t.Fatalf("ListExpiringDocuments with WithinDays 0 failed: %v", err)
	} else if len(resp.Documents) != 0 {
		t.Fatalf("expected 0 docs, got %d", len(resp.Documents))
	}

	// ListExpiringDocuments when ListAssets fails
	failingDB := &customFailingDB{DB: rawDB, failQuery: true}
	failingCtx := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), failingDB), testUserID)
	if _, err := ListExpiringDocuments(failingCtx, dto4assetus.ExpiringDocumentsRequest{SpaceRequest: spaceRequest(spaceID)}); err == nil {
		t.Fatal("expected error when ListAssets fails")
	}

	// FindInsuranceForAsset validation failure
	if _, err := FindInsuranceForAsset(uCtx, dto4assetus.InsuranceForAssetRequest{}); err == nil {
		t.Fatal("expected error on invalid InsuranceForAssetRequest")
	}

	// FindInsuranceForAsset when ListAssets fails
	if _, err := FindInsuranceForAsset(failingCtx, dto4assetus.InsuranceForAssetRequest{SpaceRequest: spaceRequest(spaceID), AssetID: "car1"}); err == nil {
		t.Fatal("expected error when ListAssets fails")
	}

	// FindInsuranceForAsset with multiple policies to cover sort.SliceStable
	seedDocument(t, ctx, spaceID, "Policy 1", const4assetus.TypeDocumentInsurance, map[string]any{
		"number": "POL-1", "insuredAssetID": "car1", "expiresOn": "2026-01-01",
	})
	seedDocument(t, ctx, spaceID, "Policy 2", const4assetus.TypeDocumentInsurance, map[string]any{
		"number": "POL-2", "insuredAssetID": "car1", "expiresOn": "2028-01-01",
	})
	insResp, err := FindInsuranceForAsset(uCtx, dto4assetus.InsuranceForAssetRequest{SpaceRequest: spaceRequest(spaceID), AssetID: "car1"})
	if err != nil {
		t.Fatalf("FindInsuranceForAsset: %v", err)
	}
	if len(insResp.Policies) != 2 {
		t.Fatalf("expected 2 policies, got %d", len(insResp.Policies))
	}
}

func TestEntityReferenceValidator_Coverage(t *testing.T) {
	v := EntityReferenceValidator{}
	reader := sneatcoretesting.NewMemoryDB()

	// Invalid request
	if err := v.ValidateExisting(context.Background(), reader, entityreferences.ValidationRequest{}); err == nil {
		t.Fatal("expected error on empty SpaceID")
	}

	// Empty IDs
	if err := v.ValidateExisting(context.Background(), reader, entityreferences.ValidationRequest{SpaceID: "s1", IDs: []string{}}); err != nil {
		t.Fatalf("expected nil for empty IDs, got %v", err)
	}

	// GetMulti error
	failingReader := &getMultiFailReader{ReadSession: reader}
	if err := v.ValidateExisting(context.Background(), failingReader, entityreferences.ValidationRequest{SpaceID: "s1", IDs: []string{"id1"}}); err == nil {
		t.Fatal("expected error on reader.GetMulti failure")
	}
}

type getMultiFailReader struct {
	dal.ReadSession
}

func (r *getMultiFailReader) GetMulti(ctx context.Context, records []record.Record) error {
	return errors.New("forced getmulti failure")
}

func TestFinancialRenewals_Coverage(t *testing.T) {
	// renewalOccurrencesInWindow invalid date
	if items := renewalOccurrencesInWindow(dto4assetus.RenewalItem{DueOn: "invalid-date"}, time.Now(), time.Now().AddDate(1, 0, 0)); items != nil {
		t.Fatalf("expected nil for invalid date, got %#v", items)
	}

	// renewalOccurrencesInWindow non-yearly period inside window
	now := time.Now().UTC().Truncate(24 * time.Hour)
	dueStr := now.AddDate(0, 1, 0).Format(time.DateOnly)
	item := dto4assetus.RenewalItem{
		DueOn:  dueStr,
		Period: dto4assetus.RenewalPeriodOnce,
	}
	if items := renewalOccurrencesInWindow(item, now, now.AddDate(0, 2, 0)); len(items) != 1 {
		t.Fatalf("expected 1 item for once period, got %d", len(items))
	}

	// Test sort comparator in ListFinancialRenewals
	const spaceID coretypes.SpaceID = "space1"
	ctx, _ := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	uCtx := userCtx(ctx, testUserID)

	// Seed multiple items on same/different dates and kinds
	fromStr := "2027-01-01"
	toStr := "2027-12-31"
	// Asset 1 with 2 renewals on same date
	a1 := dto4assetus.CreateAssetRequest{
		SpaceRequest: spaceRequest(spaceID),
		Name:         "Car A",
		Category:     const4assetus.CategoryVehicles,
		Condition:    const4assetus.ConditionGood,
		WithExtraField: extra.WithExtraField{
			ExtraType: extras4assetus.AssetExtraTypeVehicle,
			Extra: map[string]any{
				"make":       "Toyota",
				"model":      "Corolla",
				"nctExpires": "2027-05-01",
				"taxExpires": "2027-05-01",
			},
		},
	}
	if _, err := CreateAsset(uCtx, a1); err != nil {
		t.Fatal(err)
	}

	// Asset 2 with renewal on same date
	a2 := dto4assetus.CreateAssetRequest{
		SpaceRequest: spaceRequest(spaceID),
		Name:         "Car B",
		Category:     const4assetus.CategoryVehicles,
		Condition:    const4assetus.ConditionGood,
		WithExtraField: extra.WithExtraField{
			ExtraType: extras4assetus.AssetExtraTypeVehicle,
			Extra: map[string]any{
				"make":       "Honda",
				"model":      "Civic",
				"taxExpires": "2027-05-01",
			},
		},
	}
	if _, err := CreateAsset(uCtx, a2); err != nil {
		t.Fatal(err)
	}

	// Asset 3 with renewal on earlier date
	a3 := dto4assetus.CreateAssetRequest{
		SpaceRequest: spaceRequest(spaceID),
		Name:         "Car C",
		Category:     const4assetus.CategoryVehicles,
		Condition:    const4assetus.ConditionGood,
		WithExtraField: extra.WithExtraField{
			ExtraType: extras4assetus.AssetExtraTypeVehicle,
			Extra: map[string]any{
				"make":       "Ford",
				"model":      "Focus",
				"taxExpires": "2027-04-01",
			},
		},
	}
	if _, err := CreateAsset(uCtx, a3); err != nil {
		t.Fatal(err)
	}

	resp, err := ListFinancialRenewals(uCtx, dto4assetus.FinancialRenewalsRequest{
		SpaceRequest: spaceRequest(spaceID),
		FromDate:     fromStr,
		ToDate:       toStr,
		PageSize:     10,
	})
	if err != nil {
		t.Fatalf("ListFinancialRenewals: %v", err)
	}
	if len(resp.Renewals) < 4 {
		t.Fatalf("expected at least 4 renewals, got %d", len(resp.Renewals))
	}
}

func TestGetAsset_Coverage(t *testing.T) {
	ctx := context.Background()
	uCtx := userCtx(ctx, testUserID)
	if _, err := GetAsset(uCtx, dto4assetus.GetAssetRequest{}); err == nil {
		t.Fatal("expected error on invalid GetAssetRequest")
	}
}

func TestListAssets_Coverage(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, rawDB := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	uCtx := userCtx(ctx, testUserID)

	// Validation failure
	if _, err := ListAssets(uCtx, dto4assetus.ListAssetsRequest{}); err == nil {
		t.Fatal("expected error on invalid ListAssetsRequest")
	}

	// GetSneatDB failure (failing db provider on second call)
	var getDBCallCount int
	ctxFailingDBProvider := facade.NewContextWithUserID(facade.WithSneatDBProvider(ctx, func(c context.Context) (dal.DB, error) {
		getDBCallCount++
		if getDBCallCount > 1 {
			return nil, errors.New("forced db provider failure")
		}
		return rawDB, nil
	}), testUserID)
	if _, err := ListAssets(ctxFailingDBProvider, dto4assetus.ListAssetsRequest{SpaceRequest: spaceRequest(spaceID)}); err == nil {
		t.Fatal("expected error on context with failing db provider")
	}

	// dal4assetus.ListAssets failure
	failingDB := &customFailingDB{DB: rawDB, failQuery: true}
	failingCtx := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), failingDB), testUserID)
	if _, err := ListAssets(failingCtx, dto4assetus.ListAssetsRequest{SpaceRequest: spaceRequest(spaceID)}); err == nil {
		t.Fatal("expected error on dal4assetus.ListAssets failure")
	}
}

func TestRecordHistory_Coverage(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, rawDB := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	uCtx := userCtx(ctx, testUserID)

	// RecordHistoryEvent: asset not found
	if err := RecordHistoryEvent(uCtx, dto4assetus.RecordHistoryEventRequest{
		SpaceRequest: spaceRequest(spaceID), AssetID: "nonexistent", Type: const4assetus.HistoryEventRepaired,
	}); err == nil {
		t.Fatal("expected error on nonexistent asset")
	}

	// GetHistory: invalid request
	if _, err := GetHistory(uCtx, dto4assetus.GetHistoryRequest{}); err == nil {
		t.Fatal("expected error on invalid GetHistoryRequest")
	}

	// GetHistory: asset not found
	if _, err := GetHistory(uCtx, dto4assetus.GetHistoryRequest{SpaceRequest: spaceRequest(spaceID), AssetID: "nonexistent"}); err == nil {
		t.Fatal("expected error on nonexistent asset")
	}

	// GetHistory: RunAssetWorker error (failing db tx)
	failingTxDB := &customFailingDB{DB: rawDB, failTx: true}
	failingCtx := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), failingTxDB), testUserID)
	if _, err := GetHistory(failingCtx, dto4assetus.GetHistoryRequest{SpaceRequest: spaceRequest(spaceID), AssetID: "car1"}); err == nil {
		t.Fatal("expected error on failing db tx")
	}

	// GetHistory: GetSneatDB failure
	carID := seedVehicleAsset(t, ctx, spaceID)
	var getHistoryDBCallCount int
	ctxFailingDBProvider := facade.NewContextWithUserID(facade.WithSneatDBProvider(ctx, func(c context.Context) (dal.DB, error) {
		getHistoryDBCallCount++
		if getHistoryDBCallCount > 1 {
			return nil, errors.New("forced db provider failure")
		}
		return rawDB, nil
	}), testUserID)
	if _, err := GetHistory(ctxFailingDBProvider, dto4assetus.GetHistoryRequest{SpaceRequest: spaceRequest(spaceID), AssetID: carID}); err == nil {
		t.Fatal("expected error on failing db provider")
	}

	// GetHistory: ListAssetHistory query failure
	failingQueryDB := &customFailingDB{DB: rawDB, failQuery: true}
	failingQueryCtx := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), failingQueryDB), testUserID)
	if _, err := GetHistory(failingQueryCtx, dto4assetus.GetHistoryRequest{SpaceRequest: spaceRequest(spaceID), AssetID: carID}); err == nil {
		t.Fatal("expected error on ListAssetHistory query failure")
	}
}

func TestRemoveAsset_Coverage(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, rawDB := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	uCtx := userCtx(ctx, testUserID)

	// Validation error
	if err := RemoveAsset(uCtx, dto4assetus.RemoveAssetRequest{}); err == nil {
		t.Fatal("expected error on empty request")
	}

	// softArchiveAsset: asset not found
	if err := RemoveAsset(uCtx, dto4assetus.RemoveAssetRequest{SpaceRequest: spaceRequest(spaceID), AssetID: "nonexistent"}); err == nil {
		t.Fatal("expected error on nonexistent asset")
	}

	carID := seedVehicleAsset(t, ctx, spaceID)

	// softArchiveAsset: membership revoked
	dbGetErr := &customFailingDB{
		DB: rawDB,
		txHook: func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
			return &customFailingTx{ReadwriteTransaction: tx, revokeSpaceMember: true}
		},
	}
	ctxGetErr := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), dbGetErr), testUserID)
	if err := RemoveAsset(ctxGetErr, dto4assetus.RemoveAssetRequest{SpaceRequest: spaceRequest(spaceID), AssetID: carID}); err == nil {
		t.Fatal("expected error on a revoked membership")
	}

	// softArchiveAsset: tx.Set failure
	dbSetErr := &customFailingDB{
		DB: rawDB,
		txHook: func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
			return &customFailingTx{ReadwriteTransaction: tx, failSetAt: 1}
		},
	}
	ctxSetErr := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), dbSetErr), testUserID)
	if err := RemoveAsset(ctxSetErr, dto4assetus.RemoveAssetRequest{SpaceRequest: spaceRequest(spaceID), AssetID: carID}); err == nil {
		t.Fatal("expected error on tx.Set failure")
	}

	// hardDeleteAsset errors:
	// 1. GetSneatDB failure
	ctxFailingDB := facade.NewContextWithUserID(facade.WithSneatDBProvider(ctx, func(c context.Context) (dal.DB, error) {
		return nil, errors.New("forced db failure")
	}), testUserID)
	if err := RemoveAsset(ctxFailingDB, dto4assetus.RemoveAssetRequest{SpaceRequest: spaceRequest(spaceID), AssetID: carID, HardDelete: true}); err == nil {
		t.Fatal("expected error on context with failing db provider")
	}

	// 2. ListAssetHistory failure
	failingQueryDB := &customFailingDB{DB: rawDB, failQuery: true}
	failingQueryCtx := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), failingQueryDB), testUserID)
	if err := RemoveAsset(failingQueryCtx, dto4assetus.RemoveAssetRequest{SpaceRequest: spaceRequest(spaceID), AssetID: carID, HardDelete: true}); err == nil {
		t.Fatal("expected error on ListAssetHistory failure")
	}

	// 3. Asset not found
	if err := RemoveAsset(uCtx, dto4assetus.RemoveAssetRequest{SpaceRequest: spaceRequest(spaceID), AssetID: "nonexistent", HardDelete: true}); err == nil {
		t.Fatal("expected error on nonexistent asset")
	}

	// 4. revoked membership in hardDeleteAsset
	if err := RemoveAsset(ctxGetErr, dto4assetus.RemoveAssetRequest{SpaceRequest: spaceRequest(spaceID), AssetID: carID, HardDelete: true}); err == nil {
		t.Fatal("expected error on revoked membership in hardDelete")
	}

	// 5. tx.Delete history event failure (1st delete)
	dbDel1 := &customFailingDB{
		DB: rawDB,
		txHook: func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
			return &customFailingTx{ReadwriteTransaction: tx, failDeleteAt: 1}
		},
	}
	ctxDel1 := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), dbDel1), testUserID)
	if err := RemoveAsset(ctxDel1, dto4assetus.RemoveAssetRequest{SpaceRequest: spaceRequest(spaceID), AssetID: carID, HardDelete: true}); err == nil {
		t.Fatal("expected error on 1st tx.Delete failure in hardDelete")
	}

	// 6. tx.Delete asset record failure (2nd delete)
	dbDel2 := &customFailingDB{
		DB: rawDB,
		txHook: func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
			return &customFailingTx{ReadwriteTransaction: tx, failDeleteAt: 2}
		},
	}
	ctxDel2 := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), dbDel2), testUserID)
	if err := RemoveAsset(ctxDel2, dto4assetus.RemoveAssetRequest{SpaceRequest: spaceRequest(spaceID), AssetID: carID, HardDelete: true}); err == nil {
		t.Fatal("expected error on 2nd tx.Delete failure in hardDelete")
	}

	// softArchiveAsset when module entry exists but Data.Assets == nil
	carForArchive := seedVehicleAsset(t, ctx, spaceID)
	modKey := dbo4spaceus.NewSpaceModuleKey(spaceID, const4assetus.ExtensionID)
	modData := &dbo4assetus.AssetusSpaceDbo{}
	modRec := record.NewRecordWithData(modKey, modData)
	if err := rawDB.Get(ctx, modRec); err != nil {
		t.Fatal(err)
	}
	modData.Assets = nil
	if err := rawDB.RunReadwriteTransaction(ctx, func(c context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Set(c, modRec)
	}); err != nil {
		t.Fatal(err)
	}
	if err := RemoveAsset(uCtx, dto4assetus.RemoveAssetRequest{SpaceRequest: spaceRequest(spaceID), AssetID: carForArchive}); err != nil {
		t.Fatalf("unexpected error archiving asset: %v", err)
	}
}

func TestRenewals_Coverage(t *testing.T) {
	// typedExtra branches
	if v, ok := typedExtra[*extras4assetus.AssetVehicleExtra](nil, extras4assetus.AssetExtraTypeVehicle); ok || v != nil {
		t.Fatal("expected nil, false for nil asset")
	}
	veh := &dbo4assetus.AssetDbo{AssetBase: dbo4assetus.AssetBase{WithExtraField: extra.WithExtraField{ExtraType: extras4assetus.AssetExtraTypeDocument}}}
	if v, ok := typedExtra[*extras4assetus.AssetVehicleExtra](veh, extras4assetus.AssetExtraTypeVehicle); ok || v != nil {
		t.Fatal("expected nil, false for mismatched extraType")
	}
	corruptVeh := &dbo4assetus.AssetDbo{
		AssetBase: dbo4assetus.AssetBase{
			WithExtraField: extra.WithExtraField{
				ExtraType: extras4assetus.AssetExtraTypeVehicle,
				Extra:     map[string]any{"make": 12345},
			},
		},
	}
	if v, ok := typedExtra[*extras4assetus.AssetVehicleExtra](corruptVeh, extras4assetus.AssetExtraTypeVehicle); ok || v != nil {
		t.Fatal("expected nil, false for corrupt extra")
	}

	// ListRenewals validation failure
	uCtx := userCtx(context.Background(), testUserID)
	if _, err := ListRenewals(uCtx, dto4assetus.RenewalsRequest{}); err == nil {
		t.Fatal("expected error on invalid RenewalsRequest")
	}

	// collectRenewals nil asset
	if items := collectRenewals("a1", nil); items != nil {
		t.Fatalf("expected nil for nil asset, got %#v", items)
	}

	// collectRenewals utility extra with ContractEndsOn
	utilAsset := &dbo4assetus.AssetDbo{
		AssetBase: dbo4assetus.AssetBase{
			Name: "Electricity",
			WithExtraField: extra.WithExtraField{
				ExtraType: extras4assetus.AssetExtraTypeUtility,
				Extra: map[string]any{
					"provider":       "Electric Ireland",
					"contractEndsOn": "2027-01-01",
				},
			},
		},
	}
	items := collectRenewals("util1", utilAsset)
	if len(items) != 1 || items[0].Kind != "contract" {
		t.Fatalf("expected 1 contract renewal, got %#v", items)
	}
}

func TestReQuoteBundle_Coverage(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, rawDB := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	uCtx := userCtx(ctx, testUserID)

	// Validation error
	if _, err := GetReQuoteBundle(uCtx, dto4assetus.ReQuoteBundleRequest{}); err == nil {
		t.Fatal("expected error on invalid ReQuoteBundleRequest")
	}

	// ListAssets error
	failingDB := &customFailingDB{DB: rawDB, failQuery: true}
	failingCtx := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), failingDB), testUserID)
	if _, err := GetReQuoteBundle(failingCtx, dto4assetus.ReQuoteBundleRequest{SpaceRequest: spaceRequest(spaceID), VehicleID: "car1"}); err == nil {
		t.Fatal("expected error on ListAssets failure")
	}
}

func TestSetAssetDefaultTerms_Coverage(t *testing.T) {
	uCtx := userCtx(context.Background(), testUserID)
	// Invalid Terms (negative amount)
	req := SetAssetDefaultTermsRequest{
		SpaceID: "s1",
		AssetID: "a1",
		Terms: &dbo4assetus.PaymentTerms{
			PerAsset: money.Amount{Currency: "EUR", Value: -100},
		},
	}
	if err := SetAssetDefaultTerms(uCtx, req); err == nil {
		t.Fatal("expected error on negative payment terms")
	}
}

func TestTransferAsset_Coverage(t *testing.T) {
	const (
		space1 coretypes.SpaceID = "space1"
		space2 coretypes.SpaceID = "space2"
	)
	ctx, rawDB := newTestDBWithSpace(t, space1, coretypes.SpaceTypeFamily, testUserID)
	now := time.Now()
	space2Entry := dbo4spaceus.NewSpaceEntry(space2)
	space2Entry.Data.Type = coretypes.SpaceTypeCompany
	space2Entry.Data.Title = "Company Space"
	space2Entry.Data.Status = "active"
	space2Entry.Data.CreatedAt = now
	space2Entry.Data.CreatedBy = "seed"
	space2Entry.Data.IncreaseVersion(now, "seed")
	space2Entry.Data.UserIDs = []string{testUserID}
	if err := rawDB.RunReadwriteTransaction(context.Background(), func(c context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Insert(c, space2Entry.Record)
	}); err != nil {
		t.Fatal(err)
	}

	uCtx := userCtx(ctx, testUserID)

	// Validation error
	if _, err := TransferAsset(uCtx, dto4assetus.TransferAssetRequest{}); err == nil {
		t.Fatal("expected error on invalid TransferAssetRequest")
	}

	// GetSneatDB failure
	ctxFailingDB := facade.NewContextWithUserID(facade.WithSneatDBProvider(ctx, func(c context.Context) (dal.DB, error) {
		return nil, errors.New("forced db failure")
	}), testUserID)
	if _, err := TransferAsset(ctxFailingDB, dto4assetus.TransferAssetRequest{SpaceRequest: spaceRequest(space1), ToSpaceID: space2, AssetID: "car1"}); err == nil {
		t.Fatal("expected error on context with failing db provider")
	}

	// Destination space does not exist
	if _, err := TransferAsset(uCtx, dto4assetus.TransferAssetRequest{SpaceRequest: spaceRequest(space1), ToSpaceID: "nonexistent", AssetID: "car1"}); err == nil {
		t.Fatal("expected error on nonexistent destination space")
	}

	// Source asset not found
	if _, err := TransferAsset(uCtx, dto4assetus.TransferAssetRequest{SpaceRequest: spaceRequest(space1), ToSpaceID: space2, AssetID: "nonexistent"}); err == nil {
		t.Fatal("expected error on nonexistent source asset")
	}

	// Relocated asset validation failure (missing Name)
	invalidAssetKey := dal4assetus.NewAssetKey(space1, "invalid-asset")
	invalidAssetDbo := &dbo4assetus.AssetDbo{
		AssetBase: dbo4assetus.AssetBase{
			Category:  const4assetus.CategoryVehicles,
			Condition: const4assetus.ConditionGood,
			Name:      "",
		},
		WithSpaceIDs: dbmodels.WithSpaceIDs{
			SpaceIDs: []coretypes.SpaceID{space1},
		},
	}
	invalidRec := record.NewRecordWithData(invalidAssetKey, invalidAssetDbo)
	if err := rawDB.RunReadwriteTransaction(ctx, func(c context.Context, tx dal.ReadwriteTransaction) error {
		return dal.WithoutValidation(tx).Set(c, invalidRec)
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := TransferAsset(uCtx, dto4assetus.TransferAssetRequest{SpaceRequest: spaceRequest(space1), ToSpaceID: space2, AssetID: "invalid-asset"}); err == nil {
		t.Fatal("expected error on relocated asset validation failure")
	}

	// Seed asset to transfer
	carID := seedVehicleAsset(t, ctx, space1)

	// ListAssetHistory error inside the transaction
	failingQueryDB := &customFailingDB{
		DB: rawDB,
		txHook: func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
			return &customFailingTx{ReadwriteTransaction: tx, failQuery: true}
		},
	}
	failingQueryCtx := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), failingQueryDB), testUserID)
	if _, err := TransferAsset(failingQueryCtx, dto4assetus.TransferAssetRequest{SpaceRequest: spaceRequest(space1), ToSpaceID: space2, AssetID: carID}); err == nil || !strings.Contains(err.Error(), "failed to read source history") {
		t.Fatalf("expected ListAssetHistory failure, got %v", err)
	}

	// revoked membership in TransferAsset
	dbGetErr := &customFailingDB{
		DB: rawDB,
		txHook: func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
			return &customFailingTx{ReadwriteTransaction: tx, revokeSpaceMember: true}
		},
	}
	ctxGetErr := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), dbGetErr), testUserID)
	if _, err := TransferAsset(ctxGetErr, dto4assetus.TransferAssetRequest{SpaceRequest: spaceRequest(space1), ToSpaceID: space2, AssetID: carID}); err == nil {
		t.Fatal("expected error on a revoked membership")
	}

	// Destination module entry read error in upsertDestBrief
	carForModErr := seedVehicleAsset(t, ctx, space1)
	dbGetTxErr := &customFailingDB{
		DB: rawDB,
		txHook: func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
			return &customFailingTx{ReadwriteTransaction: tx, failGetModule: true}
		},
	}
	ctxGetTxErr := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), dbGetTxErr), testUserID)
	if _, err := TransferAsset(ctxGetTxErr, dto4assetus.TransferAssetRequest{SpaceRequest: spaceRequest(space1), ToSpaceID: space2, AssetID: carForModErr}); err == nil {
		t.Fatal("expected error on tx.Get in upsertDestBrief")
	}

	// AppendHistoryEvent failure on Transferred event (insert 2 when 0 prior history)
	// 1. tx.Delete source history event failure (1st delete)
	carForDelHist := seedVehicleAsset(t, ctx, space1)
	dbDelHist := &customFailingDB{
		DB: rawDB,
		txHook: func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
			return &customFailingTx{ReadwriteTransaction: tx, failDeleteAt: 1}
		},
	}
	ctxDelHist := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), dbDelHist), testUserID)
	if _, err := TransferAsset(ctxDelHist, dto4assetus.TransferAssetRequest{SpaceRequest: spaceRequest(space1), ToSpaceID: space2, AssetID: carForDelHist}); err == nil {
		t.Fatal("expected error on tx.Delete history event failure")
	}

	// 2. tx.Delete source asset failure (2nd delete)
	carForDelAsset := seedVehicleAsset(t, ctx, space1)
	dbDelAsset := &customFailingDB{
		DB: rawDB,
		txHook: func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
			return &customFailingTx{ReadwriteTransaction: tx, failDeleteAt: 2}
		},
	}
	ctxDelAsset := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), dbDelAsset), testUserID)
	if _, err := TransferAsset(ctxDelAsset, dto4assetus.TransferAssetRequest{SpaceRequest: spaceRequest(space1), ToSpaceID: space2, AssetID: carForDelAsset}); err == nil {
		t.Fatal("expected error on tx.Delete source asset failure")
	}

	// 3. tx.Insert relocated asset failure (insert 2 when dest module entry is insert 1)
	carForInsReloc := seedVehicleAsset(t, ctx, space1)
	dbInsReloc := &customFailingDB{
		DB: rawDB,
		txHook: func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
			return &customFailingTx{ReadwriteTransaction: tx, failInsertAt: 2}
		},
	}
	ctxInsReloc := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), dbInsReloc), testUserID)
	if _, err := TransferAsset(ctxInsReloc, dto4assetus.TransferAssetRequest{SpaceRequest: spaceRequest(space1), ToSpaceID: space2, AssetID: carForInsReloc}); err == nil {
		t.Fatal("expected error on tx.Insert relocated asset failure")
	}

	// 4. AppendHistoryEvent failure on relocated event (insert 3)
	carForInsRelocHist := seedVehicleAsset(t, ctx, space1)
	dbInsRelocHist := &customFailingDB{
		DB: rawDB,
		txHook: func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
			return &customFailingTx{ReadwriteTransaction: tx, failInsertAt: 3}
		},
	}
	ctxInsRelocHist := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), dbInsRelocHist), testUserID)
	if _, err := TransferAsset(ctxInsRelocHist, dto4assetus.TransferAssetRequest{SpaceRequest: spaceRequest(space1), ToSpaceID: space2, AssetID: carForInsRelocHist}); err == nil {
		t.Fatal("expected error on AppendHistoryEvent failure on relocated event")
	}

	// 5. AppendHistoryEvent failure on Transferred event (insert 4)
	carForTransferredErr := seedVehicleAsset(t, ctx, space1)
	dbInsTransferred := &customFailingDB{
		DB: rawDB,
		txHook: func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
			return &customFailingTx{ReadwriteTransaction: tx, failInsertAt: 4}
		},
	}
	ctxInsTransferred := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), dbInsTransferred), testUserID)
	if _, err := TransferAsset(ctxInsTransferred, dto4assetus.TransferAssetRequest{SpaceRequest: spaceRequest(space1), ToSpaceID: space2, AssetID: carForTransferredErr}); err == nil {
		t.Fatal("expected error on AppendHistoryEvent failure for Transferred event")
	}

	// Transfer when destination module entry already exists (rec.Exists() branch in upsertDestBrief)
	destModKey := dbo4spaceus.NewSpaceModuleKey(space2, const4assetus.ExtensionID)
	destModData := &dbo4assetus.AssetusSpaceDbo{
		Assets: make(dbo4assetus.AssetBriefs),
	}
	destModData.CreatedAt = now
	destModData.CreatedBy = "seed"
	destModRec := record.NewRecordWithData(destModKey, destModData)
	if err := rawDB.RunReadwriteTransaction(context.Background(), func(c context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Insert(c, destModRec)
	}); err != nil {
		t.Fatal(err)
	}

	carForSuccess := seedVehicleAsset(t, ctx, space1)
	if resp, err := TransferAsset(uCtx, dto4assetus.TransferAssetRequest{SpaceRequest: spaceRequest(space1), ToSpaceID: space2, AssetID: carForSuccess}); err != nil {
		t.Fatalf("TransferAsset to existing destination module entry failed: %v", err)
	} else if resp.ID == "" {
		t.Fatal("expected non-empty response ID")
	}
}

func TestUpdateAsset_Coverage(t *testing.T) {
	const spaceID coretypes.SpaceID = "space1"
	ctx, rawDB := newTestDBWithSpace(t, spaceID, coretypes.SpaceTypeFamily, testUserID)
	uCtx := userCtx(ctx, testUserID)

	// Validation error
	if _, err := UpdateAsset(uCtx, dto4assetus.UpdateAssetRequest{}); err == nil {
		t.Fatal("expected error on invalid UpdateAssetRequest")
	}

	// Asset not found
	validReq := dto4assetus.UpdateAssetRequest{
		SpaceRequest: spaceRequest(spaceID),
		AssetID:      "nonexistent",
		Name:         "Updated",
		Category:     const4assetus.CategoryOther,
		Condition:    const4assetus.ConditionGood,
		Visibility:   const4assetus.VisibilityFamily,
	}
	if _, err := UpdateAsset(uCtx, validReq); err == nil {
		t.Fatal("expected error on nonexistent asset")
	}

	carID := seedVehicleAsset(t, ctx, spaceID)
	validReq.AssetID = carID

	// membership revoked
	dbGetErr := &customFailingDB{
		DB: rawDB,
		txHook: func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
			return &customFailingTx{ReadwriteTransaction: tx, revokeSpaceMember: true}
		},
	}
	ctxGetErr := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), dbGetErr), testUserID)
	if _, err := UpdateAsset(ctxGetErr, validReq); err == nil {
		t.Fatal("expected error on revoked membership in UpdateAsset")
	}

	// Updated asset validation failure (invalid tag)
	invalidTagReq := validReq
	invalidTagReq.Tags = []string{""}
	if _, err := UpdateAsset(uCtx, invalidTagReq); err == nil {
		t.Fatal("expected error on invalid tag")
	}

	// tx.Set failure
	dbSetErr := &customFailingDB{
		DB: rawDB,
		txHook: func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
			return &customFailingTx{ReadwriteTransaction: tx, failSetAt: 1}
		},
	}
	ctxSetErr := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), dbSetErr), testUserID)
	if _, err := UpdateAsset(ctxSetErr, validReq); err == nil {
		t.Fatal("expected error on tx.Set failure in UpdateAsset")
	}

	// UpdateAsset when module entry exists but Data.Assets == nil
	modKey := dbo4spaceus.NewSpaceModuleKey(spaceID, const4assetus.ExtensionID)
	modData := &dbo4assetus.AssetusSpaceDbo{}
	modRec := record.NewRecordWithData(modKey, modData)
	if err := rawDB.Get(ctx, modRec); err != nil {
		t.Fatal(err)
	}
	modData.Assets = nil
	if err := rawDB.RunReadwriteTransaction(ctx, func(c context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Set(c, modRec)
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := UpdateAsset(uCtx, validReq); err != nil {
		t.Fatalf("unexpected error on UpdateAsset: %v", err)
	}
}
