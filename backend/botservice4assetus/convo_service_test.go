package botservice4assetus

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/contract4assetus"
	"github.com/sneat-co/assetus/backend/dbo4assetus"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/assetus/backend/extras4assetus"
	"github.com/sneat-co/assetus/backend/facade4assetus"
	"github.com/sneat-co/sneat-core-modules/core/extra"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/sneat-co/sneat-ext-contracts/contactus/contract4contactus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
)

type fakeContactService struct {
	contacts []contract4contactus.Contact
}

func (s fakeContactService) CreateContact(context.Context, contract4contactus.CreateContactRequest) (contract4contactus.Contact, error) {
	return contract4contactus.Contact{}, nil
}

func (s fakeContactService) ListContacts(context.Context, string) ([]contract4contactus.Contact, error) {
	return append([]contract4contactus.Contact(nil), s.contacts...), nil
}

func (s fakeContactService) DeleteContact(context.Context, string, string) error {
	return nil
}

func TestServiceRequiresUserContext(t *testing.T) {
	service := New()
	ctx := context.Background()

	if _, err := service.CreateAsset(ctx, contract4assetus.CreateAssetRequest{}); err == nil || !strings.Contains(err.Error(), "user context") {
		t.Fatalf("CreateAsset() error = %v, want user-context error", err)
	}
	if _, err := service.ListAssets(ctx, "space1"); err == nil || !strings.Contains(err.Error(), "user context") {
		t.Fatalf("ListAssets() error = %v, want user-context error", err)
	}
	if err := service.ArchiveAsset(ctx, "space1", "asset1"); err == nil || !strings.Contains(err.Error(), "user context") {
		t.Fatalf("ArchiveAsset() error = %v, want user-context error", err)
	}
	name := "Updated"
	if _, err := service.GetAsset(ctx, "space1", "asset1"); err == nil || !strings.Contains(err.Error(), "user context") {
		t.Fatalf("GetAsset() error = %v, want user-context error", err)
	}
	update := contract4assetus.UpdateAssetRequest{
		SpaceID: "space1", AssetID: "asset1",
		Patch: contract4assetus.AssetPatch{Name: &name},
	}
	if _, err := service.PreviewUpdateAsset(ctx, update); err == nil || !strings.Contains(err.Error(), "user context") {
		t.Fatalf("PreviewUpdateAsset() error = %v, want user-context error", err)
	}
	if _, err := service.UpdateAsset(ctx, update); err == nil || !strings.Contains(err.Error(), "user context") {
		t.Fatalf("UpdateAsset() error = %v, want user-context error", err)
	}
	assign := contract4assetus.AssignContactRequest{
		SpaceID: "space1", AssetID: "asset1",
		ContactID: "contact1", Role: "user",
	}
	if _, err := service.PreviewAssignContact(ctx, assign); err == nil || !strings.Contains(err.Error(), "user context") {
		t.Fatalf("PreviewAssignContact() error = %v, want user-context error", err)
	}
	if _, err := service.AssignContact(ctx, assign); err == nil || !strings.Contains(err.Error(), "user context") {
		t.Fatalf("AssignContact() error = %v, want user-context error", err)
	}
	unassign := contract4assetus.UnassignContactRequest{
		SpaceID: "space1", AssetID: "asset1", ContactID: "contact1", Role: "user",
	}
	if _, err := service.PreviewUnassignContact(ctx, unassign); err == nil || !strings.Contains(err.Error(), "user context") {
		t.Fatalf("PreviewUnassignContact() error = %v, want user-context error", err)
	}
	if _, err := service.UnassignContact(ctx, unassign); err == nil || !strings.Contains(err.Error(), "user context") {
		t.Fatalf("UnassignContact() error = %v, want user-context error", err)
	}
}

func TestServiceValidatesRichMetadataWithoutPersistence(t *testing.T) {
	service := New()
	valid := []contract4assetus.CreateAssetRequest{
		{
			SpaceID: "space1", Name: "Alex's passport", Category: "document",
			Metadata: contract4assetus.AssetMetadata{
				Type: "passport", Identifier: "P1234567", CountryID: "ie",
				IssuedBy: "Department of Foreign Affairs", IssuedOn: "2024-01-15", ExpiresOn: "2034-01-14",
			},
		},
		{
			SpaceID: "space1", Name: "Family car", Category: "vehicles",
			Metadata: contract4assetus.AssetMetadata{
				Type: "car", Make: "Tesla", Model: "Model 3", Identifier: "241-D-12345",
				VIN: "5YJ3E1EA7KF000001", YearOfBuild: 2024, InspectionDue: "2028-01-01",
			},
		},
		{
			SpaceID: "space1", Name: "MacBook Pro", Category: "electronics",
			Metadata: contract4assetus.AssetMetadata{
				Type: "laptop", Make: "Apple", Model: "MacBook Pro", SerialNumber: "C02TEST",
				WarrantyExpiresOn: "2027-07-28",
			},
		},
		{
			SpaceID: "space1", Name: "Road bike", Category: "sports_equipment",
			Metadata: contract4assetus.AssetMetadata{
				Type: "bicycle", Make: "Trek", Model: "Domane", Identifier: "FRAME123", BicycleKind: "road",
			},
		},
	}
	for _, request := range valid {
		if err := service.ValidateCreateAsset(request); err != nil {
			t.Errorf("ValidateCreateAsset(%q): %v", request.Name, err)
		}
	}

	invalid := []contract4assetus.CreateAssetRequest{
		{
			SpaceID: "space1", Name: "Incomplete car", Category: "vehicles",
			Metadata: contract4assetus.AssetMetadata{Make: "Tesla"},
		},
		{
			SpaceID: "space1", Name: "Bad passport", Category: "document",
			Metadata: contract4assetus.AssetMetadata{Type: "passport", Identifier: "P123", ExpiresOn: "next week"},
		},
		{
			SpaceID: "space1", Name: "Misclassified laptop", Category: "tools",
			Metadata: contract4assetus.AssetMetadata{SerialNumber: "C02TEST"},
		},
		{
			SpaceID: "space1", Name: "Future relic", Category: "other",
			Metadata: contract4assetus.AssetMetadata{YearOfBuild: time.Now().Year() + 2},
		},
	}
	for _, request := range invalid {
		if err := service.ValidateCreateAsset(request); err == nil {
			t.Errorf("ValidateCreateAsset(%q) unexpectedly succeeded", request.Name)
		}
	}
}

func TestServiceValidationCoversCategorySpecificMetadataBranches(t *testing.T) {
	service := New()

	for _, category := range []string{"document", "vehicles", "electronics", "appliances", "sports_equipment", "other"} {
		request := contract4assetus.CreateAssetRequest{
			SpaceID: "space1", Name: "Top-level metadata only", Category: category,
			Metadata: contract4assetus.AssetMetadata{Description: "Description", Notes: "Notes"},
		}
		if err := service.ValidateCreateAsset(request); err != nil {
			t.Errorf("ValidateCreateAsset(%q) top-level metadata: %v", category, err)
		}
		dto, err := newCreateAssetDTO(request)
		if err != nil {
			t.Fatalf("newCreateAssetDTO(%q): %v", category, err)
		}
		if dto.ExtraType != "" {
			t.Errorf("newCreateAssetDTO(%q) extraType = %q, want empty", category, dto.ExtraType)
		}
	}

	incompatible := []contract4assetus.CreateAssetRequest{
		{SpaceID: "space1", Name: "Document", Category: "document", Metadata: contract4assetus.AssetMetadata{Make: "Unexpected"}},
		{SpaceID: "space1", Name: "Vehicle", Category: "vehicles", Metadata: contract4assetus.AssetMetadata{IssuedBy: "Unexpected"}},
		{SpaceID: "space1", Name: "Electronics", Category: "electronics", Metadata: contract4assetus.AssetMetadata{Identifier: "Unexpected"}},
		{SpaceID: "space1", Name: "Appliance", Category: "appliances", Metadata: contract4assetus.AssetMetadata{VIN: "Unexpected"}},
		{SpaceID: "space1", Name: "Sports gear", Category: "sports_equipment", Metadata: contract4assetus.AssetMetadata{WarrantyExpiresOn: "2028-01-01"}},
	}
	for _, request := range incompatible {
		if err := service.ValidateCreateAsset(request); err == nil || !strings.Contains(err.Error(), "not supported") {
			t.Errorf("ValidateCreateAsset(%q) error = %v, want unsupported metadata", request.Category, err)
		}
	}

	for _, request := range []contract4assetus.CreateAssetRequest{
		{},
		{
			SpaceID: "space1", Name: "Ancient artifact", Category: "other",
			Metadata: contract4assetus.AssetMetadata{YearOfBuild: -1},
		},
	} {
		if err := service.ValidateCreateAsset(request); err == nil {
			t.Errorf("ValidateCreateAsset(%#v) unexpectedly succeeded", request)
		}
	}
}

func TestNewCreateAssetDTOMapsTypedExtras(t *testing.T) {
	tests := []struct {
		name     string
		category string
		metadata contract4assetus.AssetMetadata
		assert   func(*testing.T, any)
	}{
		{
			name: "vehicle", category: "vehicles",
			metadata: contract4assetus.AssetMetadata{
				Make: "Tesla", Model: "Model 3", Identifier: "241-D-12345", VIN: "5YJTEST",
				WarrantyExpiresOn: "2028-01-01", NextServiceDue: "2027-02-01",
				TaxExpires: "2027-03-01", InspectionDue: "2028-04-01",
			},
			assert: func(t *testing.T, value any) {
				extra, ok := value.(*extras4assetus.AssetVehicleExtra)
				if !ok {
					t.Fatalf("extra = %T, want *AssetVehicleExtra", value)
				}
				if extra.Make != "Tesla" || extra.Model != "Model 3" || extra.RegNumber != "241-D-12345" ||
					extra.Vin != "5YJTEST" || extra.WarrantyExpiresOn != "2028-01-01" ||
					extra.NextServiceDue != "2027-02-01" || extra.TaxExpires != "2027-03-01" ||
					extra.NctExpires != "2028-04-01" {
					t.Fatalf("vehicle extra = %#v", extra)
				}
			},
		},
		{
			name: "electronics", category: "electronics",
			metadata: contract4assetus.AssetMetadata{
				Make: "Apple", Model: "iPhone 17", SerialNumber: "SERIAL", IMEI: "IMEI",
				WarrantyExpiresOn: "2028-01-01",
			},
			assert: func(t *testing.T, value any) {
				extra, ok := value.(*extras4assetus.AssetElectronicsExtra)
				if !ok {
					t.Fatalf("extra = %T, want *AssetElectronicsExtra", value)
				}
				if extra.Make != "Apple" || extra.Model != "iPhone 17" || extra.SerialNumber != "SERIAL" ||
					extra.Imei != "IMEI" || extra.WarrantyExpiresOn != "2028-01-01" {
					t.Fatalf("electronics extra = %#v", extra)
				}
			},
		},
		{
			name: "appliance", category: "appliances",
			metadata: contract4assetus.AssetMetadata{
				Make: "Bosch", Model: "Series 8", SerialNumber: "SERIAL", InstalledOn: "2026-01-01",
				WarrantyExpiresOn: "2031-01-01", NextServiceDue: "2027-01-01",
			},
			assert: func(t *testing.T, value any) {
				extra, ok := value.(*extras4assetus.AssetApplianceExtra)
				if !ok {
					t.Fatalf("extra = %T, want *AssetApplianceExtra", value)
				}
				if extra.Make != "Bosch" || extra.Model != "Series 8" || extra.SerialNumber != "SERIAL" ||
					extra.InstalledOn != "2026-01-01" || extra.WarrantyExpiresOn != "2031-01-01" ||
					extra.NextServiceDue != "2027-01-01" {
					t.Fatalf("appliance extra = %#v", extra)
				}
			},
		},
		{
			name: "sports", category: "sports_equipment",
			metadata: contract4assetus.AssetMetadata{
				Make: "Trek", Model: "Domane", Identifier: "FRAME", BicycleKind: "road",
			},
			assert: func(t *testing.T, value any) {
				extra, ok := value.(*extras4assetus.AssetSportsEquipmentExtra)
				if !ok {
					t.Fatalf("extra = %T, want *AssetSportsEquipmentExtra", value)
				}
				if extra.Make != "Trek" || extra.Model != "Domane" || extra.FrameNumber != "FRAME" ||
					extra.BicycleKind != extras4assetus.BicycleKindRoad {
					t.Fatalf("sports extra = %#v", extra)
				}
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dto, err := newCreateAssetDTO(contract4assetus.CreateAssetRequest{
				SpaceID: "space1", Name: test.name, Category: test.category, Metadata: test.metadata,
			})
			if err != nil {
				t.Fatalf("newCreateAssetDTO: %v", err)
			}
			value, err := dto.GetExtraData()
			if err != nil {
				t.Fatalf("GetExtraData: %v", err)
			}
			test.assert(t, value)
		})
	}
}

func TestServiceCreatesListsAndArchives(t *testing.T) {
	const (
		userID  = "user1"
		spaceID = coretypes.SpaceID("space1")
	)
	db := sneatcoretesting.NewMemoryDB()
	space := dbo4spaceus.NewSpaceEntry(spaceID)
	now := time.Now()
	space.Data.Type = coretypes.SpaceTypeFamily
	space.Data.Title = "Test family"
	space.Data.Status = dbmodels.StatusActive
	space.Data.CreatedAt = now
	space.Data.CreatedBy = "seed"
	space.Data.IncreaseVersion(now, "seed")
	space.Data.UserIDs = []string{userID}
	if err := db.RunReadwriteTransaction(context.Background(), func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Insert(ctx, space.Record)
	}); err != nil {
		t.Fatal(err)
	}
	ctx := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), db), userID)
	service := New()

	created, err := service.CreateAsset(ctx, contract4assetus.CreateAssetRequest{
		SpaceID: string(spaceID), Name: "MacBook Pro", Category: "electronics",
	})
	if err != nil {
		t.Fatalf("CreateAsset: %v", err)
	}
	if created.ID == "" || created.Name != "MacBook Pro" || created.Category != "electronics" {
		t.Fatalf("created = %#v", created)
	}
	assets, err := service.ListAssets(ctx, string(spaceID))
	if err != nil || len(assets) != 1 || !reflect.DeepEqual(assets[0], created) {
		t.Fatalf("ListAssets = %#v, %v", assets, err)
	}
	if err := service.ArchiveAsset(ctx, string(spaceID), created.ID); err != nil {
		t.Fatalf("ArchiveAsset: %v", err)
	}
	assets, err = service.ListAssets(ctx, string(spaceID))
	if err != nil || len(assets) != 0 {
		t.Fatalf("ListAssets after archive = %#v, %v", assets, err)
	}
}

func TestServicePersistsDocumentMetadata(t *testing.T) {
	const (
		userID  = "user1"
		spaceID = coretypes.SpaceID("space1")
	)
	db := sneatcoretesting.NewMemoryDB()
	space := dbo4spaceus.NewSpaceEntry(spaceID)
	now := time.Now()
	space.Data.Type = coretypes.SpaceTypeFamily
	space.Data.Title = "Test family"
	space.Data.Status = dbmodels.StatusActive
	space.Data.CreatedAt = now
	space.Data.CreatedBy = "seed"
	space.Data.IncreaseVersion(now, "seed")
	space.Data.UserIDs = []string{userID}
	if err := db.RunReadwriteTransaction(context.Background(), func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Insert(ctx, space.Record)
	}); err != nil {
		t.Fatal(err)
	}
	ctx := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), db), userID)
	service := New()

	created, err := service.CreateAsset(ctx, contract4assetus.CreateAssetRequest{
		SpaceID: string(spaceID), Name: "Alex's passport", Category: "document",
		Metadata: contract4assetus.AssetMetadata{
			Type: "passport", Description: "Irish passport", Condition: "good", Notes: "Keep in safe",
			CountryID: "ie", Identifier: "P1234567", IssuedBy: "DFA",
			IssuedOn: "2024-01-15", ExpiresOn: "2034-01-14",
		},
	})
	if err != nil {
		t.Fatalf("CreateAsset: %v", err)
	}
	got, err := facade4assetus.GetAsset(ctx, dto4assetus.GetAssetRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: spaceID},
		AssetID:      created.ID,
	})
	if err != nil {
		t.Fatalf("GetAsset: %v", err)
	}
	if got.Asset.Description != "Irish passport" ||
		got.Asset.Condition != const4assetus.ConditionGood ||
		got.Asset.Notes != "Keep in safe" ||
		got.Asset.CountryID != "IE" ||
		got.Asset.Type != const4assetus.TypeDocumentPassport {
		t.Fatalf("persisted top-level metadata = %#v", got.Asset.AssetBase)
	}
	extraData, err := got.Asset.GetExtraData()
	if err != nil {
		t.Fatalf("GetExtraData: %v", err)
	}
	document, ok := extraData.(*extras4assetus.AssetDocumentExtra)
	if !ok {
		t.Fatalf("extra = %T, want *AssetDocumentExtra", extraData)
	}
	if document.Number != "P1234567" || document.IssuedBy != "DFA" ||
		document.IssuedOn != "2024-01-15" || document.ExpiresOn != "2034-01-14" {
		t.Fatalf("persisted document metadata = %#v", document)
	}
}

func TestServicePreviewsAndPersistsRichUpdates(t *testing.T) {
	ctx, spaceID := newAssetusTestContext(t)
	service := New()
	created, err := service.CreateAsset(ctx, contract4assetus.CreateAssetRequest{
		SpaceID: string(spaceID), Name: "Passport", Category: "document",
		Metadata: contract4assetus.AssetMetadata{
			Type: "passport", Identifier: "P1234567", CountryID: "IE",
			IssuedOn: "2024-01-15", ExpiresOn: "2034-01-14",
		},
	})
	if err != nil {
		t.Fatalf("CreateAsset: %v", err)
	}
	newName := "Alex's passport"
	newExpiry := "2035-01-14"
	request := contract4assetus.UpdateAssetRequest{
		SpaceID: string(spaceID), AssetID: created.ID,
		Patch: contract4assetus.AssetPatch{Name: &newName, ExpiresOn: &newExpiry},
	}
	preview, err := service.PreviewUpdateAsset(ctx, request)
	if err != nil {
		t.Fatalf("PreviewUpdateAsset: %v", err)
	}
	if preview.Name != newName || preview.Metadata.ExpiresOn != newExpiry {
		t.Fatalf("preview = %#v", preview)
	}
	before, err := service.GetAsset(ctx, string(spaceID), created.ID)
	if err != nil {
		t.Fatalf("GetAsset before update: %v", err)
	}
	if before.Name != "Passport" || before.Metadata.ExpiresOn != "2034-01-14" {
		t.Fatalf("preview persisted changes: %#v", before)
	}
	updated, err := service.UpdateAsset(ctx, request)
	if err != nil {
		t.Fatalf("UpdateAsset: %v", err)
	}
	if updated.Name != newName || updated.Metadata.ExpiresOn != newExpiry ||
		updated.Metadata.Identifier != "P1234567" {
		t.Fatalf("updated = %#v", updated)
	}
}

func TestApplyAssetPatchPreservesUnmanagedTypedMetadata(t *testing.T) {
	asset := &dbo4assetus.AssetDbo{AssetBase: dbo4assetus.AssetBase{
		Name: "Policy", Category: const4assetus.CategoryDocument,
		Type: const4assetus.TypeDocumentInsurance,
	}}
	if err := asset.SetExtra(extras4assetus.AssetExtraTypeDocument, &extras4assetus.AssetDocumentExtra{
		DocType:       const4assetus.TypeDocumentInsurance,
		Number:        "POLICY-1",
		BatchNumber:   "BATCH-1",
		CoversAssetID: "vehicle-1",
		ExpiresOn:     "2027-01-01",
	}); err != nil {
		t.Fatal(err)
	}
	expiry := "2028-01-01"
	if err := applyAssetPatch(asset, contract4assetus.AssetPatch{ExpiresOn: &expiry}); err != nil {
		t.Fatalf("applyAssetPatch: %v", err)
	}
	value, err := asset.GetExtraData()
	if err != nil {
		t.Fatal(err)
	}
	document := value.(*extras4assetus.AssetDocumentExtra)
	if document.ExpiresOn != expiry || document.BatchNumber != "BATCH-1" ||
		document.CoversAssetID != "vehicle-1" {
		t.Fatalf("document extra lost unmanaged fields: %#v", document)
	}
}

func TestServiceAssignsAndUnassignsContactsWithAssetusRoles(t *testing.T) {
	ctx, spaceID := newAssetusTestContext(t)
	service := New(fakeContactService{contacts: []contract4contactus.Contact{
		{ID: "alice", Name: "Alice"},
	}})
	created, err := service.CreateAsset(ctx, contract4assetus.CreateAssetRequest{
		SpaceID: string(spaceID), Name: "Driving licence", Category: "document",
	})
	if err != nil {
		t.Fatalf("CreateAsset: %v", err)
	}
	assign := contract4assetus.AssignContactRequest{
		SpaceID: string(spaceID), AssetID: created.ID,
		ContactID: "alice", Role: "holder",
	}
	preview, err := service.PreviewAssignContact(ctx, assign)
	if err != nil {
		t.Fatalf("PreviewAssignContact: %v", err)
	}
	if len(preview.Assignments) != 1 || preview.Assignments[0].DisplayName != "Alice" {
		t.Fatalf("preview assignments = %#v", preview.Assignments)
	}
	before, err := service.GetAsset(ctx, string(spaceID), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(before.Assignments) != 0 {
		t.Fatalf("preview persisted assignment: %#v", before.Assignments)
	}
	assigned, err := service.AssignContact(ctx, assign)
	if err != nil {
		t.Fatalf("AssignContact: %v", err)
	}
	if len(assigned.Assignments) != 1 ||
		assigned.Assignments[0] != (contract4assetus.ContactAssignment{
			ContactID: "alice", DisplayName: "Alice", Role: "holder",
		}) {
		t.Fatalf("assigned = %#v", assigned.Assignments)
	}
	assigned, err = service.AssignContact(ctx, assign)
	if err != nil || len(assigned.Assignments) != 1 {
		t.Fatalf("duplicate assignment = %#v, %v", assigned.Assignments, err)
	}
	invalid := assign
	invalid.Role = "driver"
	if _, err = service.PreviewAssignContact(ctx, invalid); err == nil ||
		!strings.Contains(err.Error(), "not valid") {
		t.Fatalf("invalid role error = %v", err)
	}
	unassign := contract4assetus.UnassignContactRequest{
		SpaceID: string(spaceID), AssetID: created.ID, ContactID: "alice", Role: "holder",
	}
	preview, err = service.PreviewUnassignContact(ctx, unassign)
	if err != nil || len(preview.Assignments) != 0 {
		t.Fatalf("PreviewUnassignContact = %#v, %v", preview.Assignments, err)
	}
	stillAssigned, err := service.GetAsset(ctx, string(spaceID), created.ID)
	if err != nil || len(stillAssigned.Assignments) != 1 {
		t.Fatalf("preview removed assignment: %#v, %v", stillAssigned.Assignments, err)
	}
	unassigned, err := service.UnassignContact(ctx, unassign)
	if err != nil || len(unassigned.Assignments) != 0 {
		t.Fatalf("UnassignContact = %#v, %v", unassigned.Assignments, err)
	}
}

func TestServiceContactOperationsFailClosedWithoutContactus(t *testing.T) {
	ctx, spaceID := newAssetusTestContext(t)
	service := New()
	if _, err := service.ListAssignableContacts(ctx, string(spaceID)); err == nil ||
		!strings.Contains(err.Error(), "not configured") {
		t.Fatalf("ListAssignableContacts error = %v", err)
	}
}

func TestServiceMutationClarificationErrors(t *testing.T) {
	ctx, spaceID := newAssetusTestContext(t)
	service := New(fakeContactService{contacts: []contract4contactus.Contact{
		{ID: "alice", Name: "Alice"},
	}})
	created, err := service.CreateAsset(ctx, contract4assetus.CreateAssetRequest{
		SpaceID: string(spaceID), Name: "Laptop", Category: "electronics",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = service.PreviewUpdateAsset(ctx, contract4assetus.UpdateAssetRequest{
		SpaceID: string(spaceID), AssetID: created.ID,
	}); err == nil || !strings.Contains(err.Error(), "patch") {
		t.Fatalf("empty patch error = %v", err)
	}
	if _, err = service.PreviewAssignContact(ctx, contract4assetus.AssignContactRequest{
		SpaceID: string(spaceID), AssetID: created.ID,
		ContactID: "missing", Role: "user",
	}); err == nil || !strings.Contains(err.Error(), "not assignable") {
		t.Fatalf("missing contact error = %v", err)
	}
	if _, err = service.PreviewUnassignContact(ctx, contract4assetus.UnassignContactRequest{
		SpaceID: string(spaceID), AssetID: created.ID,
	}); err == nil || !strings.Contains(err.Error(), "contactID") {
		t.Fatalf("missing unassignment error = %v", err)
	}
	if _, err = service.PreviewUnassignContact(ctx, contract4assetus.UnassignContactRequest{
		SpaceID: string(spaceID), AssetID: created.ID, ContactID: "alice", Role: "user",
	}); err == nil || !strings.Contains(err.Error(), "not assigned") {
		t.Fatalf("unknown unassignment error = %v", err)
	}
}

func newAssetusTestContext(t *testing.T) (facade.ContextWithUser, coretypes.SpaceID) {
	t.Helper()
	const userID = "user1"
	spaceID := coretypes.SpaceID("space1")
	db := sneatcoretesting.NewMemoryDB()
	space := dbo4spaceus.NewSpaceEntry(spaceID)
	now := time.Now()
	space.Data.Type = coretypes.SpaceTypeFamily
	space.Data.Title = "Test family"
	space.Data.Status = dbmodels.StatusActive
	space.Data.CreatedAt = now
	space.Data.CreatedBy = "seed"
	space.Data.IncreaseVersion(now, "seed")
	space.Data.UserIDs = []string{userID}
	if err := db.RunReadwriteTransaction(context.Background(), func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Insert(ctx, space.Record)
	}); err != nil {
		t.Fatal(err)
	}
	return facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), db), userID), spaceID
}

type interceptingTx struct {
	dal.ReadwriteTransaction
}

func (t interceptingTx) Get(ctx context.Context, record record.Record) error {
	if err := t.ReadwriteTransaction.Get(ctx, record); err != nil {
		return err
	}
	if asset, ok := record.Data().(*dbo4assetus.AssetDbo); ok {
		if asset.Name == "Corrupt Candidate" {
			asset.ExtraType = extras4assetus.AssetExtraTypeDocument
			asset.Extra = map[string]any{"expiresOn": 12345}
		} else if asset.Name == "Empty Name Candidate" {
			asset.Name = ""
			asset.MemberIDs = []string{"bob"}
		} else if asset.Name == "Linked Candidate" {
			asset.MemberIDs = []string{"bob"}
			asset.MembersInfo = []dbo4assetus.TitledRecord{{ID: "bob", Title: "Bob"}}
		}
	}
	return nil
}

type interceptingReader struct {
	dal.RecordsReader
}

func (r interceptingReader) Next() (record.Record, error) {
	rec, err := r.RecordsReader.Next()
	if err != nil {
		return nil, err
	}
	if asset, ok := rec.Data().(*dbo4assetus.AssetDbo); ok {
		if asset.Name == "Corrupt Candidate" {
			asset.ExtraType = extras4assetus.AssetExtraTypeDocument
			asset.Extra = map[string]any{"expiresOn": 12345}
		}
	}
	return rec, nil
}

type interceptingDB struct {
	dal.DB
	failAt int
	count  int
}

func (i *interceptingDB) ExecuteQueryToRecordsReader(ctx context.Context, query dal.Query) (dal.RecordsReader, error) {
	reader, err := i.DB.ExecuteQueryToRecordsReader(ctx, query)
	if err != nil {
		return nil, err
	}
	return interceptingReader{RecordsReader: reader}, nil
}

func (i *interceptingDB) RunReadwriteTransaction(ctx context.Context, txFunc func(ctx context.Context, tx dal.ReadwriteTransaction) error, options ...dal.TransactionOption) error {
	i.count++
	if i.failAt > 0 && i.count == i.failAt {
		return errors.New("forced transaction failure")
	}
	return i.DB.RunReadwriteTransaction(ctx, func(c context.Context, tx dal.ReadwriteTransaction) error {
		return txFunc(c, interceptingTx{ReadwriteTransaction: tx})
	}, options...)
}

func TestConvoServiceCoverageCompletion(t *testing.T) {
	rawCtx, spaceID := newAssetusTestContext(t)
	rawDB, err := facade.GetSneatDB(rawCtx)
	if err != nil {
		t.Fatal(err)
	}

	interDB := &interceptingDB{DB: rawDB}
	ctx := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), interDB), "user1")

	contactService := fakeContactService{contacts: []contract4contactus.Contact{
		{ID: "alice", Name: "Alice"},
		{ID: "bob", Name: "Bob"},
	}}
	service := New(contactService)

	// CreateAsset errors
	if _, err := service.CreateAsset(ctx, contract4assetus.CreateAssetRequest{
		SpaceID: string(spaceID), Name: "Asset", Category: "other",
		Metadata: contract4assetus.AssetMetadata{YearOfBuild: -10},
	}); err == nil {
		t.Fatal("expected error on negative YearOfBuild")
	}
	if _, err := service.CreateAsset(ctx, contract4assetus.CreateAssetRequest{
		SpaceID: string(spaceID), Name: "  ", Category: "other",
	}); err == nil {
		t.Fatal("expected error on empty name")
	}
	if _, err := service.CreateAsset(ctx, contract4assetus.CreateAssetRequest{
		SpaceID: "nonexistent", Name: "Valid", Category: "other",
	}); err == nil {
		t.Fatal("expected error on nonexistent space")
	}

	// setTypedExtra non-typed category
	var holder extra.WithExtraField
	if err := setTypedExtra(&holder, const4assetus.CategoryOther, contract4assetus.AssetMetadata{}); err != nil {
		t.Fatalf("setTypedExtra other: %v", err)
	}

	// ListAssets error on nonexistent space
	if _, err := service.ListAssets(ctx, "nonexistent"); err == nil {
		t.Fatal("expected ListAssets error on nonexistent space")
	}

	// GetAsset error on nonexistent asset
	if _, err := service.GetAsset(ctx, string(spaceID), "nonexistent"); err == nil {
		t.Fatal("expected GetAsset error on nonexistent asset")
	}

	// Create valid assets
	created, err := service.CreateAsset(ctx, contract4assetus.CreateAssetRequest{
		SpaceID: string(spaceID), Name: "Document 1", Category: "document",
	})
	if err != nil {
		t.Fatalf("CreateAsset: %v", err)
	}
	corruptCreated, err := service.CreateAsset(ctx, contract4assetus.CreateAssetRequest{
		SpaceID: string(spaceID), Name: "Corrupt Candidate", Category: "document",
	})
	if err != nil {
		t.Fatalf("CreateAsset corrupt: %v", err)
	}
	emptyNameCreated, err := service.CreateAsset(ctx, contract4assetus.CreateAssetRequest{
		SpaceID: string(spaceID), Name: "Empty Name Candidate", Category: "document",
	})
	if err != nil {
		t.Fatalf("CreateAsset empty name: %v", err)
	}
	linkedCreated, err := service.CreateAsset(ctx, contract4assetus.CreateAssetRequest{
		SpaceID: string(spaceID), Name: "Linked Candidate", Category: "document",
	})
	if err != nil {
		t.Fatalf("CreateAsset linked: %v", err)
	}

	// UpdateAsset error branches
	nameVal := "Valid"
	if _, err := service.UpdateAsset(ctx, contract4assetus.UpdateAssetRequest{
		SpaceID: string(spaceID), AssetID: "nonexistent",
		Patch: contract4assetus.AssetPatch{Name: &nameVal},
	}); err == nil {
		t.Fatal("expected UpdateAsset error on nonexistent asset")
	}
	badMake := "Toyota"
	if _, err := service.UpdateAsset(ctx, contract4assetus.UpdateAssetRequest{
		SpaceID: string(spaceID), AssetID: created.ID,
		Patch: contract4assetus.AssetPatch{Make: &badMake},
	}); err == nil {
		t.Fatal("expected UpdateAsset error on incompatible patch")
	}
	emptyName := "   "
	if _, err := service.UpdateAsset(ctx, contract4assetus.UpdateAssetRequest{
		SpaceID: string(spaceID), AssetID: created.ID,
		Patch: contract4assetus.AssetPatch{Name: &emptyName},
	}); err == nil {
		t.Fatal("expected UpdateAsset error on empty patched name")
	}

	// AssignContact and UnassignContact error on nonexistent asset
	if _, err := service.AssignContact(ctx, contract4assetus.AssignContactRequest{
		SpaceID: string(spaceID), AssetID: "nonexistent", ContactID: "alice", Role: "holder",
	}); err == nil {
		t.Fatal("expected AssignContact error on nonexistent asset")
	}
	if _, err := service.UnassignContact(ctx, contract4assetus.UnassignContactRequest{
		SpaceID: string(spaceID), AssetID: "nonexistent", ContactID: "alice", Role: "holder",
	}); err == nil {
		t.Fatal("expected UnassignContact error on nonexistent asset")
	}

	// ListAssets should fail mapping corrupted asset
	if _, err := service.ListAssets(ctx, string(spaceID)); err == nil {
		t.Fatal("expected ListAssets error on corrupted asset")
	}

	// prepareUpdate toContractAsset error on corrupted asset
	descVal := "New Description"
	if _, err := service.UpdateAsset(ctx, contract4assetus.UpdateAssetRequest{
		SpaceID: string(spaceID), AssetID: corruptCreated.ID,
		Patch: contract4assetus.AssetPatch{Description: &descVal},
	}); err == nil {
		t.Fatal("expected UpdateAsset toContractAsset error on corrupted asset")
	}

	// Asset with empty name in DB to test validateUpdateAssetDTO failure in prepareAssignContact / prepareUnassignContact
	if _, err := service.AssignContact(ctx, contract4assetus.AssignContactRequest{
		SpaceID: string(spaceID), AssetID: emptyNameCreated.ID, ContactID: "alice", Role: "holder",
	}); err == nil {
		t.Fatal("expected AssignContact validateUpdateAssetDTO error")
	}

	if _, err := service.UnassignContact(ctx, contract4assetus.UnassignContactRequest{
		SpaceID: string(spaceID), AssetID: emptyNameCreated.ID, ContactID: "bob", Role: "linked",
	}); err == nil {
		t.Fatal("expected UnassignContact validateUpdateAssetDTO error")
	}

	// Test UnassignContact linked role success
	unassigned, err := service.UnassignContact(ctx, contract4assetus.UnassignContactRequest{
		SpaceID: string(spaceID), AssetID: linkedCreated.ID, ContactID: "bob", Role: "linked",
	})
	if err != nil {
		t.Fatalf("UnassignContact linked: %v", err)
	}
	if len(unassigned.Assignments) != 0 {
		t.Fatalf("expected 0 assignments, got %v", unassigned.Assignments)
	}

	// Test forced transaction failure in UpdateAsset, AssignContact, and UnassignContact
	failingDB1 := &interceptingDB{DB: rawDB, failAt: 2}
	failingCtx1 := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), failingDB1), "user1")
	if _, err := service.UpdateAsset(failingCtx1, contract4assetus.UpdateAssetRequest{
		SpaceID: string(spaceID), AssetID: created.ID, Patch: contract4assetus.AssetPatch{Name: &nameVal},
	}); err == nil {
		t.Fatal("expected UpdateAsset facade failure")
	}

	failingDB2 := &interceptingDB{DB: rawDB, failAt: 2}
	failingCtx2 := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), failingDB2), "user1")
	if _, err := service.AssignContact(failingCtx2, contract4assetus.AssignContactRequest{
		SpaceID: string(spaceID), AssetID: created.ID, ContactID: "alice", Role: "holder",
	}); err == nil {
		t.Fatal("expected AssignContact facade failure")
	}

	// In UnassignContact: prepareUnassignContact does 1 read tx (GetAsset), then UpdateAsset does 1 readwrite tx.
	// First assign alice to created
	if _, err := service.AssignContact(ctx, contract4assetus.AssignContactRequest{
		SpaceID: string(spaceID), AssetID: created.ID, ContactID: "alice", Role: "holder",
	}); err != nil {
		t.Fatal(err)
	}
	failingDB3 := &interceptingDB{DB: rawDB, failAt: 2}
	failingCtx3 := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), failingDB3), "user1")
	if _, err := service.UnassignContact(failingCtx3, contract4assetus.UnassignContactRequest{
		SpaceID: string(spaceID), AssetID: created.ID, ContactID: "alice", Role: "holder",
	}); err == nil {
		t.Fatal("expected UnassignContact facade failure")
	}
}

