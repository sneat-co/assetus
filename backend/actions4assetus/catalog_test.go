package actions4assetus

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/sneat-co/assetus/backend/contract4assetus"
	"github.com/sneat-co/sneat-go-core/convo/convoruntime"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

type fakeService struct {
	assets             []contract4assetus.Asset
	contacts           []contract4assetus.Contact
	archived           []string
	createRequests     []contract4assetus.CreateAssetRequest
	updateRequests     []contract4assetus.UpdateAssetRequest
	assignRequests     []contract4assetus.AssignContactRequest
	unassignRequests   []contract4assetus.UnassignContactRequest
	validateErr        error
	createErr          error
	listErr            error
	contactErr         error
	removeErr          error
	getErr             error
	previewUpdateErr   error
	updateErr          error
	previewAssignErr   error
	assignErr          error
	previewUnassignErr error
	unassignErr        error
}

func (s *fakeService) ValidateCreateAsset(request contract4assetus.CreateAssetRequest) error {
	if s.validateErr != nil {
		return s.validateErr
	}
	if request.Name == "" {
		return errors.New("name is required")
	}
	return nil
}

func (s *fakeService) CreateAsset(_ context.Context, request contract4assetus.CreateAssetRequest) (contract4assetus.Asset, error) {
	if s.createErr != nil {
		return contract4assetus.Asset{}, s.createErr
	}
	s.createRequests = append(s.createRequests, request)
	asset := contract4assetus.Asset{ID: "asset" + string(rune('1'+len(s.assets))), Name: request.Name, Category: request.Category}
	s.assets = append(s.assets, asset)
	return asset, nil
}

func (s *fakeService) ListAssets(context.Context, string) ([]contract4assetus.Asset, error) {
	if s.listErr != nil {
		return nil, s.listErr
	}
	return s.assets, nil
}

func (s *fakeService) ArchiveAsset(_ context.Context, _ string, assetID string) error {
	if s.removeErr != nil {
		return s.removeErr
	}
	s.archived = append(s.archived, assetID)
	return nil
}

func testContext() convoruntime.ContextWithUser {
	return convoruntime.NewContextWithUserID(context.Background(), "user1")
}

func TestCatalogUsesInjectedService(t *testing.T) {
	service := &fakeService{}
	catalog := Catalog(service)
	ctx := testContext()
	spaceID := coretypes.SpaceID("space1")

	added, err := catalog.Actions[0].Execute(ctx, spaceID, map[string]any{"name": "MacBook Pro"})
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	if !strings.Contains(added.Summary, "MacBook Pro") || added.Data.(map[string]any)["assetID"] == "" {
		t.Fatalf("unexpected add result: %#v", added)
	}

	listed, err := catalog.Actions[1].Execute(ctx, spaceID, nil)
	if err != nil || !strings.Contains(listed.Summary, "MacBook Pro (other)") {
		t.Fatalf("list result = %#v, %v", listed, err)
	}

	resolved, prompt, err := catalog.Actions[2].Resolve(ctx, spaceID, map[string]any{"name": "macbook"})
	if err != nil || resolved["assetID"] == "" || !strings.Contains(prompt, "MacBook Pro") {
		t.Fatalf("resolve = %#v, %q, %v", resolved, prompt, err)
	}
	removed, err := catalog.Actions[2].Execute(ctx, spaceID, resolved)
	if err != nil || !strings.Contains(removed.Summary, "Removed asset") || len(service.archived) != 1 {
		t.Fatalf("remove = %#v, %v; archives=%v", removed, err, service.archived)
	}
}

func TestAddIsPreviewFirstAndPreservesRichMetadata(t *testing.T) {
	service := &fakeService{}
	action := Catalog(service).Actions[0]
	if !action.Def.Confirm {
		t.Fatal("assets.add must require confirmation")
	}
	if action.Resolve == nil {
		t.Fatal("assets.add must resolve a preview before execution")
	}

	args := map[string]any{
		"name": "  Our Tesla Model 3  ", "category": "vehicles", "type": "car",
		"description": "Family EV", "condition": "excellent", "countryID": "ie",
		"yearOfBuild": 2021, "make": "Tesla", "model": "Model 3",
		"identifier": "211-D-1234", "vin": "5YJTEST",
		"nextServiceDue": "2027-02-01", "inspectionDue": "2028-01-15",
	}
	resolved, preview, err := action.Resolve(testContext(), "space1", args)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if len(service.createRequests) != 0 {
		t.Fatal("Resolve created an asset before confirmation")
	}
	for _, want := range []string{
		`Add asset "Our Tesla Model 3"`, "category: vehicles", "type: car", "condition: excellent",
		"country: IE", "year: 2021", "make: Tesla", "model: Model 3", "identifier: 211-D-1234",
		"VIN: 5YJTEST", "next service: 2027-02-01", "inspection due: 2028-01-15",
	} {
		if !strings.Contains(preview, want) {
			t.Errorf("preview %q does not contain %q", preview, want)
		}
	}

	// Telegram stores pending actions as JSON, which turns integers into
	// float64 values when the map is restored. The approved action must still
	// preserve the extracted year.
	stored, err := json.Marshal(resolved)
	if err != nil {
		t.Fatal(err)
	}
	var restored map[string]any
	if err = json.Unmarshal(stored, &restored); err != nil {
		t.Fatal(err)
	}
	if _, err = action.Execute(testContext(), "space1", restored); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if len(service.createRequests) != 1 {
		t.Fatalf("create requests = %d, want 1", len(service.createRequests))
	}
	request := service.createRequests[0]
	if request.Name != "Our Tesla Model 3" || request.Category != "vehicles" ||
		request.Metadata.Type != "car" || request.Metadata.Description != "Family EV" ||
		request.Metadata.Condition != "excellent" || request.Metadata.CountryID != "IE" ||
		request.Metadata.YearOfBuild != 2021 || request.Metadata.Make != "Tesla" ||
		request.Metadata.Model != "Model 3" || request.Metadata.Identifier != "211-D-1234" ||
		request.Metadata.VIN != "5YJTEST" || request.Metadata.NextServiceDue != "2027-02-01" ||
		request.Metadata.InspectionDue != "2028-01-15" {
		t.Fatalf("create request lost metadata: %#v", request)
	}
}

func TestAddDefinitionExposesRichMetadataToConversionEngine(t *testing.T) {
	action := Catalog(&fakeService{}).Actions[0]
	got := make(map[string]bool, len(action.Def.Args))
	for _, arg := range action.Def.Args {
		got[arg.Name] = true
	}
	for _, name := range []string{
		"name", "category", "type", "description", "condition", "notes", "countryID", "yearOfBuild",
		"identifier", "issuedBy", "issuedOn", "effectiveFrom", "expiresOn", "make", "model", "vin",
		"serialNumber", "imei", "installedOn", "warrantyExpiresOn", "nextServiceDue", "taxExpires",
		"inspectionDue", "bicycleKind",
	} {
		if !got[name] {
			t.Errorf("assets.add is missing %q argument", name)
		}
	}
}

func TestAddValidationBecomesClarification(t *testing.T) {
	service := &fakeService{validateErr: errors.New(`record is missing required field "model"`)}
	_, _, err := Catalog(service).Actions[0].Resolve(testContext(), "space1", map[string]any{
		"name": "Family car", "category": "vehicles", "make": "Tesla",
	})
	var clarification convoruntime.ClarificationError
	if !errors.As(err, &clarification) {
		t.Fatalf("err = %v (%T), want ClarificationError", err, err)
	}
	if !strings.Contains(strings.ToLower(clarification.Question), "model") {
		t.Fatalf("question = %q, want model clarification", clarification.Question)
	}
}

func TestCatalogClarifiesAndPropagatesServiceErrors(t *testing.T) {
	service := &fakeService{assets: []contract4assetus.Asset{
		{ID: "1", Name: "Old Bike", Category: "sports_equipment"},
		{ID: "2", Name: "Bike Helmet", Category: "sports_equipment"},
	}}
	catalog := Catalog(service)
	ctx := testContext()
	spaceID := coretypes.SpaceID("space1")

	if _, _, err := catalog.Actions[2].Resolve(ctx, spaceID, map[string]any{}); err == nil {
		t.Fatal("missing asset name should clarify")
	}
	if _, _, err := catalog.Actions[2].Resolve(ctx, spaceID, map[string]any{"name": "scooter"}); err == nil {
		t.Fatal("unknown asset should clarify")
	}
	if _, _, err := catalog.Actions[2].Resolve(ctx, spaceID, map[string]any{"name": "bike"}); err == nil {
		t.Fatal("ambiguous asset should clarify")
	}
	if _, err := catalog.Actions[2].Execute(ctx, spaceID, map[string]any{}); err == nil {
		t.Fatal("missing asset ID should clarify")
	}

	service.createErr = errors.New("create unavailable")
	if _, err := catalog.Actions[0].Execute(ctx, spaceID, map[string]any{"name": "Camera"}); !errors.Is(err, service.createErr) {
		t.Fatalf("add error = %v", err)
	}
	service.listErr = errors.New("list unavailable")
	if _, err := catalog.Actions[1].Execute(ctx, spaceID, nil); !errors.Is(err, service.listErr) {
		t.Fatalf("list error = %v", err)
	}
	service.listErr = nil
	service.removeErr = errors.New("archive unavailable")
	if _, err := catalog.Actions[2].Execute(ctx, spaceID, map[string]any{"assetID": "1"}); !errors.Is(err, service.removeErr) {
		t.Fatalf("remove error = %v", err)
	}
}

func TestCatalogFailsClosedWithoutService(t *testing.T) {
	if _, _, err := Catalog().Actions[0].Resolve(testContext(), "space1", map[string]any{"name": "Camera"}); !errors.Is(err, errServiceNotConfigured) {
		t.Fatalf("resolve error = %v, want unconfigured-service error", err)
	}
	_, err := Catalog().Actions[0].Execute(testContext(), "space1", map[string]any{"name": "Camera"})
	if !errors.Is(err, errServiceNotConfigured) {
		t.Fatalf("error = %v, want unconfigured-service error", err)
	}
}

func TestCatalogAdditionalEdgeCases(t *testing.T) {
	service := &fakeService{}
	catalog := Catalog(service)
	ctx := testContext()
	spaceID := coretypes.SpaceID("space1")

	// resolveAdd when request.Name is empty
	_, _, err := catalog.Actions[0].Resolve(ctx, spaceID, map[string]any{"category": "vehicles"})
	var clarification convoruntime.ClarificationError
	if !errors.As(err, &clarification) || !strings.Contains(clarification.Question, "What should I call this asset?") {
		t.Fatalf("resolveAdd empty name error = %v, want ClarificationError", err)
	}

	// normalizeAddArgs(nil)
	nilArgs := normalizeAddArgs(nil)
	if nilArgs == nil || nilArgs["category"] != "other" {
		t.Fatalf("normalizeAddArgs(nil) = %#v", nilArgs)
	}

	// intArg with int64
	if got := intArg(map[string]any{"year": int64(2023)}, "year"); got != 2023 {
		t.Fatalf("intArg with int64 = %d, want 2023", got)
	}

	// assetValidationQuestion variants
	if q := assetValidationQuestion(errors.New(`record is missing required field "make"`)); !strings.Contains(q, "make") {
		t.Fatalf("unexpected make question: %q", q)
	}
	if q := assetValidationQuestion(errors.New("invalid yearOfBuild")); !strings.Contains(q, "build or manufacture year") {
		t.Fatalf("unexpected yearOfBuild question: %q", q)
	}
	if q := assetValidationQuestion(errors.New("custom error")); !strings.Contains(q, "I couldn't validate that asset") {
		t.Fatalf("unexpected default question: %q", q)
	}

	// executeRemove without "name" arg (defaults to assetID)
	service.assets = []contract4assetus.Asset{{ID: "asset-123", Name: "Item"}}
	removed, err := catalog.Actions[2].Execute(ctx, spaceID, map[string]any{"assetID": "asset-123"})
	if err != nil || !strings.Contains(removed.Summary, "Removed asset \"asset-123\"") {
		t.Fatalf("executeRemove without name = %#v, %v", removed, err)
	}
}
