package actions4assetus

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/sneat-co/assetus/backend/contract4assetus"
	"github.com/sneat-co/sneat-go-core/convo/convoruntime"
	"github.com/sneat-co/sneat-go-core/convospec"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

func (s *fakeService) GetAsset(_ context.Context, _, assetID string) (contract4assetus.Asset, error) {
	if s.getErr != nil {
		return contract4assetus.Asset{}, s.getErr
	}
	for _, asset := range s.assets {
		if asset.ID == assetID {
			return cloneContractAsset(asset), nil
		}
	}
	return contract4assetus.Asset{}, errors.New("asset not found")
}

func (s *fakeService) PreviewUpdateAsset(_ context.Context, request contract4assetus.UpdateAssetRequest) (contract4assetus.Asset, error) {
	if s.previewUpdateErr != nil {
		return contract4assetus.Asset{}, s.previewUpdateErr
	}
	asset, err := s.GetAsset(context.Background(), request.SpaceID, request.AssetID)
	if err != nil {
		return contract4assetus.Asset{}, err
	}
	return applyContractPatch(asset, request.Patch), nil
}

func (s *fakeService) UpdateAsset(_ context.Context, request contract4assetus.UpdateAssetRequest) (contract4assetus.Asset, error) {
	if s.updateErr != nil {
		return contract4assetus.Asset{}, s.updateErr
	}
	asset, err := s.PreviewUpdateAsset(context.Background(), request)
	if err != nil {
		return contract4assetus.Asset{}, err
	}
	s.updateRequests = append(s.updateRequests, request)
	for i := range s.assets {
		if s.assets[i].ID == request.AssetID {
			s.assets[i] = cloneContractAsset(asset)
			break
		}
	}
	return asset, nil
}

func (s *fakeService) ListAssignableContacts(context.Context, string) ([]contract4assetus.Contact, error) {
	if s.contactErr != nil {
		return nil, s.contactErr
	}
	return append([]contract4assetus.Contact(nil), s.contacts...), nil
}

func (s *fakeService) PreviewAssignContact(_ context.Context, request contract4assetus.AssignContactRequest) (contract4assetus.Asset, error) {
	if s.previewAssignErr != nil {
		return contract4assetus.Asset{}, s.previewAssignErr
	}
	asset, err := s.GetAsset(context.Background(), request.SpaceID, request.AssetID)
	if err != nil {
		return contract4assetus.Asset{}, err
	}
	if err = contract4assetus.ValidateContactRole(asset.Category, asset.Type, request.Role); err != nil {
		return contract4assetus.Asset{}, err
	}
	for _, assignment := range asset.Assignments {
		if assignment.ContactID == request.ContactID && assignment.Role == request.Role {
			return asset, nil
		}
	}
	displayName := request.ContactID
	for _, contact := range s.contacts {
		if contact.ID == request.ContactID {
			displayName = contact.Name
			break
		}
	}
	asset.Assignments = append(asset.Assignments, contract4assetus.ContactAssignment{
		ContactID: request.ContactID, DisplayName: displayName, Role: request.Role,
	})
	return asset, nil
}

func (s *fakeService) AssignContact(_ context.Context, request contract4assetus.AssignContactRequest) (contract4assetus.Asset, error) {
	if s.assignErr != nil {
		return contract4assetus.Asset{}, s.assignErr
	}
	asset, err := s.PreviewAssignContact(context.Background(), request)
	if err != nil {
		return contract4assetus.Asset{}, err
	}
	s.assignRequests = append(s.assignRequests, request)
	s.replaceAsset(asset)
	return asset, nil
}

func (s *fakeService) PreviewUnassignContact(_ context.Context, request contract4assetus.UnassignContactRequest) (contract4assetus.Asset, error) {
	if s.previewUnassignErr != nil {
		return contract4assetus.Asset{}, s.previewUnassignErr
	}
	asset, err := s.GetAsset(context.Background(), request.SpaceID, request.AssetID)
	if err != nil {
		return contract4assetus.Asset{}, err
	}
	kept := make([]contract4assetus.ContactAssignment, 0, len(asset.Assignments))
	for _, assignment := range asset.Assignments {
		if assignment.ContactID != request.ContactID || assignment.Role != request.Role {
			kept = append(kept, assignment)
		}
	}
	asset.Assignments = kept
	return asset, nil
}

func (s *fakeService) UnassignContact(_ context.Context, request contract4assetus.UnassignContactRequest) (contract4assetus.Asset, error) {
	if s.unassignErr != nil {
		return contract4assetus.Asset{}, s.unassignErr
	}
	asset, err := s.PreviewUnassignContact(context.Background(), request)
	if err != nil {
		return contract4assetus.Asset{}, err
	}
	s.unassignRequests = append(s.unassignRequests, request)
	s.replaceAsset(asset)
	return asset, nil
}

func (s *fakeService) replaceAsset(asset contract4assetus.Asset) {
	for i := range s.assets {
		if s.assets[i].ID == asset.ID {
			s.assets[i] = cloneContractAsset(asset)
			return
		}
	}
}

func cloneContractAsset(asset contract4assetus.Asset) contract4assetus.Asset {
	asset.Assignments = append([]contract4assetus.ContactAssignment(nil), asset.Assignments...)
	return asset
}

func applyContractPatch(asset contract4assetus.Asset, patch contract4assetus.AssetPatch) contract4assetus.Asset {
	if patch.Name != nil {
		asset.Name = *patch.Name
	}
	if patch.Description != nil {
		asset.Description = *patch.Description
	}
	if patch.Condition != nil {
		asset.Condition = *patch.Condition
	}
	if patch.Notes != nil {
		asset.Notes = *patch.Notes
	}
	if patch.Type != nil {
		asset.Type = *patch.Type
		asset.Metadata.Type = *patch.Type
	}
	if patch.CountryID != nil {
		asset.Metadata.CountryID = *patch.CountryID
	}
	if patch.YearOfBuild != nil {
		asset.Metadata.YearOfBuild = *patch.YearOfBuild
	}
	stringPatches := []struct {
		value  *string
		target *string
	}{
		{patch.Identifier, &asset.Metadata.Identifier},
		{patch.IssuedBy, &asset.Metadata.IssuedBy},
		{patch.IssuedOn, &asset.Metadata.IssuedOn},
		{patch.EffectiveFrom, &asset.Metadata.EffectiveFrom},
		{patch.ExpiresOn, &asset.Metadata.ExpiresOn},
		{patch.Make, &asset.Metadata.Make},
		{patch.Model, &asset.Metadata.Model},
		{patch.VIN, &asset.Metadata.VIN},
		{patch.SerialNumber, &asset.Metadata.SerialNumber},
		{patch.IMEI, &asset.Metadata.IMEI},
		{patch.InstalledOn, &asset.Metadata.InstalledOn},
		{patch.WarrantyExpiresOn, &asset.Metadata.WarrantyExpiresOn},
		{patch.NextServiceDue, &asset.Metadata.NextServiceDue},
		{patch.TaxExpires, &asset.Metadata.TaxExpires},
		{patch.InspectionDue, &asset.Metadata.InspectionDue},
		{patch.BicycleKind, &asset.Metadata.BicycleKind},
	}
	for _, item := range stringPatches {
		if item.value != nil {
			*item.target = *item.value
		}
	}
	return asset
}

func managementFixture() *fakeService {
	return &fakeService{
		assets: []contract4assetus.Asset{{
			ID: "car-1", Name: "Family car", Description: "Family EV",
			Category: "vehicles", Type: "car", Condition: "good", Notes: "Charge weekly",
			Metadata: contract4assetus.AssetMetadata{
				Type: "car", CountryID: "IE", YearOfBuild: 2021, Identifier: "211-D-1234",
				Make: "Tesla", Model: "Model 3", VIN: "5YJTEST", InspectionDue: "2027-01-01",
			},
			Assignments: []contract4assetus.ContactAssignment{
				{ContactID: "alex", DisplayName: "Alex", Role: "driver"},
				{ContactID: "alex", DisplayName: "Alex", Role: "keeper"},
			},
		}},
		contacts: []contract4assetus.Contact{
			{ID: "alex", Name: "Alex"},
			{ID: "alexa", Name: "Alexa"},
			{ID: "sam", Name: "Sam"},
		},
	}
}

func actionByID(t *testing.T, catalog convoruntime.Catalog, actionID string) convoruntime.BoundAction {
	t.Helper()
	for _, action := range catalog.Actions {
		if action.Def.ID == actionID {
			return action
		}
	}
	t.Fatalf("action %q not found", actionID)
	return convoruntime.BoundAction{}
}

func TestGetAssetResolvesExactNameAndRendersRichDetails(t *testing.T) {
	service := managementFixture()
	action := actionByID(t, Catalog(service), "assets.get")
	resolved, _, err := action.Resolve(testContext(), "space1", map[string]any{"name": "family car"})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	result, err := action.Execute(testContext(), "space1", resolved)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	for _, want := range []string{
		"Family car", "Family EV", "211-D-1234", "Tesla", "5YJTEST",
		"Alex (driver)", "Alex (keeper)",
	} {
		if !strings.Contains(result.Summary, want) {
			t.Errorf("summary %q does not contain %q", result.Summary, want)
		}
	}
}

func TestUpdateAssetIsPreviewFirstAndPartial(t *testing.T) {
	service := managementFixture()
	action := actionByID(t, Catalog(service), "assets.update")
	if !action.Def.Confirm {
		t.Fatal("assets.update must require confirmation")
	}
	resolved, preview, err := action.Resolve(testContext(), "space1", map[string]any{
		"name": "Family car", "newName": "Blue car", "notes": "", "condition": "excellent",
		"inspectionDue": "2028-03-04", "countryID": "ie",
	})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if len(service.updateRequests) != 0 || service.assets[0].Name != "Family car" {
		t.Fatal("preview mutated the asset")
	}
	for _, want := range []string{"Blue car", "Condition: excellent", "Inspection due: 2028-03-04", "Country: IE"} {
		if !strings.Contains(preview, want) {
			t.Errorf("preview %q does not contain %q", preview, want)
		}
	}
	if _, err = action.Execute(testContext(), "space1", resolved); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if len(service.updateRequests) != 1 {
		t.Fatalf("update requests = %d, want 1", len(service.updateRequests))
	}
	got := service.assets[0]
	if got.Name != "Blue car" || got.Notes != "" || got.Condition != "excellent" ||
		got.Metadata.InspectionDue != "2028-03-04" || got.Metadata.CountryID != "IE" {
		t.Fatalf("unexpected updated asset: %#v", got)
	}
	if got.Metadata.VIN != "5YJTEST" || got.Metadata.Identifier != "211-D-1234" {
		t.Fatalf("partial update lost unchanged metadata: %#v", got.Metadata)
	}
}

func TestUpdateAssetRequiresAnExplicitChange(t *testing.T) {
	action := actionByID(t, Catalog(managementFixture()), "assets.update")
	_, _, err := action.Resolve(testContext(), "space1", map[string]any{"name": "Family car"})
	var clarification convoruntime.ClarificationError
	if !errors.As(err, &clarification) {
		t.Fatalf("err = %v, want ClarificationError", err)
	}
}

func TestAssignContactIsPreviewFirstAndValidatesRole(t *testing.T) {
	service := managementFixture()
	action := actionByID(t, Catalog(service), "assets.assign_contact")
	resolved, prompt, err := action.Resolve(testContext(), coretypes.SpaceID("space1"), map[string]any{
		"name": "Family car", "contactName": "Sam", "role": "primary driver",
	})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if len(service.assignRequests) != 0 || len(service.assets[0].Assignments) != 2 {
		t.Fatal("assignment preview wrote data")
	}
	if !strings.Contains(prompt, `"Sam"`) || !strings.Contains(prompt, "primary driver") {
		t.Fatalf("unexpected prompt: %q", prompt)
	}
	if _, err = action.Execute(testContext(), "space1", resolved); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if len(service.assignRequests) != 1 || len(service.assets[0].Assignments) != 3 {
		t.Fatalf("assignment was not persisted: %#v", service.assets[0].Assignments)
	}

	_, _, err = action.Resolve(testContext(), "space1", map[string]any{
		"name": "Family car", "contactName": "Sam", "role": "holder",
	})
	var clarification convoruntime.ClarificationError
	if !errors.As(err, &clarification) || !strings.Contains(clarification.Question, "primary_driver") {
		t.Fatalf("invalid role error = %v", err)
	}
}

func TestContactResolutionPrefersExactName(t *testing.T) {
	service := managementFixture()
	action := actionByID(t, Catalog(service), "assets.assign_contact")
	resolved, _, err := action.Resolve(testContext(), "space1", map[string]any{
		"name": "Family car", "contactName": "Alex", "role": "driver",
	})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if resolved["contactID"] != "alex" {
		t.Fatalf("contactID = %#v, want alex", resolved["contactID"])
	}
}

func TestUnassignContactClarifiesMultipleRolesThenPersistsOne(t *testing.T) {
	service := managementFixture()
	action := actionByID(t, Catalog(service), "assets.unassign_contact")
	_, _, err := action.Resolve(testContext(), "space1", map[string]any{
		"name": "Family car", "contactName": "Alex",
	})
	var clarification convoruntime.ClarificationError
	if !errors.As(err, &clarification) || !strings.Contains(clarification.Question, "driver, keeper") {
		t.Fatalf("ambiguous assignment error = %v", err)
	}

	resolved, prompt, err := action.Resolve(testContext(), "space1", map[string]any{
		"name": "Family car", "contactName": "Alex", "role": "driver",
	})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if len(service.unassignRequests) != 0 || len(service.assets[0].Assignments) != 2 {
		t.Fatal("unassignment preview wrote data")
	}
	if !strings.Contains(prompt, "driver") {
		t.Fatalf("unexpected prompt: %q", prompt)
	}
	if _, err = action.Execute(testContext(), "space1", resolved); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if len(service.unassignRequests) != 1 || len(service.assets[0].Assignments) != 1 ||
		service.assets[0].Assignments[0].Role != "keeper" {
		t.Fatalf("unexpected assignments: %#v", service.assets[0].Assignments)
	}
}

func TestManagementActionsFailClosedWithoutService(t *testing.T) {
	for _, actionID := range []string{"assets.get", "assets.update", "assets.assign_contact", "assets.unassign_contact"} {
		action := actionByID(t, Catalog(), actionID)
		_, _, err := action.Resolve(testContext(), "space1", map[string]any{
			"name": "Family car", "contactName": "Alex", "role": "driver", "condition": "good",
		})
		if !errors.Is(err, errServiceNotConfigured) {
			t.Errorf("%s resolve error = %v, want unconfigured-service error", actionID, err)
		}
	}
}

func TestUnconfiguredServiceRejectsEveryManagementPort(t *testing.T) {
	service := unconfiguredService{}
	ctx := context.Background()
	update := contract4assetus.UpdateAssetRequest{}
	assign := contract4assetus.AssignContactRequest{}
	unassign := contract4assetus.UnassignContactRequest{}
	checks := []func() error{
		func() error { _, err := service.GetAsset(ctx, "", ""); return err },
		func() error { _, err := service.PreviewUpdateAsset(ctx, update); return err },
		func() error { _, err := service.UpdateAsset(ctx, update); return err },
		func() error { _, err := service.ListAssignableContacts(ctx, ""); return err },
		func() error { _, err := service.PreviewAssignContact(ctx, assign); return err },
		func() error { _, err := service.AssignContact(ctx, assign); return err },
		func() error { _, err := service.PreviewUnassignContact(ctx, unassign); return err },
		func() error { _, err := service.UnassignContact(ctx, unassign); return err },
	}
	for i, check := range checks {
		if err := check(); !errors.Is(err, errServiceNotConfigured) {
			t.Errorf("check %d error = %v, want errServiceNotConfigured", i, err)
		}
	}
}

func TestAssetResolutionClarificationsAndDirectID(t *testing.T) {
	service := managementFixture()
	service.assets = append(service.assets,
		contract4assetus.Asset{ID: "car-2", Name: "Family car spare", Category: "vehicles", Type: "car"},
	)
	action := actionByID(t, Catalog(service), "assets.get")
	for _, args := range []map[string]any{
		{},
		{"name": "missing"},
		{"name": "car"},
	} {
		_, _, err := action.Resolve(testContext(), "space1", args)
		var clarification convoruntime.ClarificationError
		if !errors.As(err, &clarification) {
			t.Errorf("args %#v error = %v, want ClarificationError", args, err)
		}
	}
	resolved, _, err := action.Resolve(testContext(), "space1", map[string]any{"assetID": "car-1"})
	if err != nil || resolved["name"] != "Family car" {
		t.Fatalf("direct asset ID resolve = %#v, %v", resolved, err)
	}

	service.listErr = errors.New("list unavailable")
	if _, _, err = action.Resolve(testContext(), "space1", map[string]any{"name": "car"}); !errors.Is(err, service.listErr) {
		t.Fatalf("list error = %v", err)
	}
}

func TestContactResolutionClarificationsAndErrors(t *testing.T) {
	service := managementFixture()
	action := actionByID(t, Catalog(service), "assets.assign_contact")
	tests := []map[string]any{
		{"name": "Family car", "role": "driver"},
		{"name": "Family car", "contactName": "Sam"},
		{"name": "Family car", "contactName": "Nobody", "role": "driver"},
		{"name": "Family car", "contactName": "Al", "role": "driver"},
	}
	for _, args := range tests {
		_, _, err := action.Resolve(testContext(), "space1", args)
		var clarification convoruntime.ClarificationError
		if !errors.As(err, &clarification) {
			t.Errorf("args %#v error = %v, want ClarificationError", args, err)
		}
	}

	resolved, _, err := action.Resolve(testContext(), "space1", map[string]any{
		"name": "Family car", "contactID": "sam", "role": "driver",
	})
	if err != nil || resolved["contactDisplayName"] != "Sam" {
		t.Fatalf("direct contact ID resolve = %#v, %v", resolved, err)
	}

	service.contactErr = errors.New("contacts unavailable")
	if _, _, err = action.Resolve(testContext(), "space1", map[string]any{
		"name": "Family car", "contactName": "Sam", "role": "driver",
	}); !errors.Is(err, service.contactErr) {
		t.Fatalf("contact list error = %v", err)
	}
}

func TestManagementExecuteRequiresResolvedArguments(t *testing.T) {
	service := managementFixture()
	catalog := Catalog(service)
	for _, actionID := range []string{
		"assets.get", "assets.update", "assets.assign_contact", "assets.unassign_contact",
	} {
		action := actionByID(t, catalog, actionID)
		_, err := action.Execute(testContext(), "space1", map[string]any{})
		var clarification convoruntime.ClarificationError
		if !errors.As(err, &clarification) {
			t.Errorf("%s execute error = %v, want ClarificationError", actionID, err)
		}
	}
}

func TestAssignmentResolutionClarifications(t *testing.T) {
	service := managementFixture()
	action := actionByID(t, Catalog(service), "assets.unassign_contact")
	for _, args := range []map[string]any{
		{"name": "Family car"},
		{"name": "Family car", "contactName": "Nobody"},
		{"name": "Family car", "contactName": "Alex", "role": "primary_driver"},
	} {
		_, _, err := action.Resolve(testContext(), "space1", args)
		var clarification convoruntime.ClarificationError
		if !errors.As(err, &clarification) {
			t.Errorf("args %#v error = %v, want ClarificationError", args, err)
		}
	}
}

func TestManagementRuleFuncsIgnoreUnrelatedText(t *testing.T) {
	for _, rule := range []convospec.RuleFunc{
		ruleRenameAsset, ruleSetAssetCondition, ruleAssignContact, ruleUnassignContact,
	} {
		if calls, matched := rule("unrelated text", time.Time{}); matched || calls != nil {
			t.Errorf("rule matched unrelated text: %#v", calls)
		}
	}
}

func TestManagementErrorHandlingAndEdgeCases(t *testing.T) {
	ctx := testContext()
	spaceID := coretypes.SpaceID("space1")

	// line 145: GetAsset error in executeGet
	{
		service := managementFixture()
		service.getErr = errors.New("get failed")
		action := actionByID(t, Catalog(service), "assets.get")
		_, err := action.Execute(ctx, spaceID, map[string]any{"assetID": "car-1"})
		if !errors.Is(err, service.getErr) {
			t.Fatalf("executeGet error = %v, want get failed", err)
		}
	}

	// line 169: PreviewUpdateAsset error in resolveUpdate
	{
		service := managementFixture()
		service.previewUpdateErr = errors.New("preview update failed")
		action := actionByID(t, Catalog(service), "assets.update")
		_, _, err := action.Resolve(ctx, spaceID, map[string]any{"name": "Family car", "newName": "Updated Car"})
		if !errors.Is(err, service.previewUpdateErr) {
			t.Fatalf("resolveUpdate error = %v, want preview update failed", err)
		}
	}

	// line 185: !changed in executeUpdate
	{
		service := managementFixture()
		action := actionByID(t, Catalog(service), "assets.update")
		_, err := action.Execute(ctx, spaceID, map[string]any{"assetID": "car-1"})
		var clarification convoruntime.ClarificationError
		if !errors.As(err, &clarification) {
			t.Fatalf("executeUpdate unchanged error = %v, want ClarificationError", err)
		}
	}

	// line 189: UpdateAsset error in executeUpdate
	{
		service := managementFixture()
		service.updateErr = errors.New("update failed")
		action := actionByID(t, Catalog(service), "assets.update")
		_, err := action.Execute(ctx, spaceID, map[string]any{"assetID": "car-1", "newName": "Updated Car"})
		if !errors.Is(err, service.updateErr) {
			t.Fatalf("executeUpdate error = %v, want update failed", err)
		}
	}

	// line 209: non-string value in setString in updateRequest
	// lines 238-241: args["yearOfBuild"] set in updateRequest
	{
		service := managementFixture()
		action := actionByID(t, Catalog(service), "assets.update")
		resolved, prompt, err := action.Resolve(ctx, spaceID, map[string]any{
			"name":        "Family car",
			"newName":     12345, // non-string value!
			"yearOfBuild": 2024,
		})
		if err != nil || !strings.Contains(prompt, "2024") {
			t.Fatalf("resolveUpdate yearOfBuild = %v, prompt = %q, resolved = %#v", err, prompt, resolved)
		}
	}

	// line 286: PreviewAssignContact error in resolveAssignContact
	{
		service := managementFixture()
		service.previewAssignErr = errors.New("preview assign failed")
		action := actionByID(t, Catalog(service), "assets.assign_contact")
		_, _, err := action.Resolve(ctx, spaceID, map[string]any{
			"name":        "Family car",
			"contactName": "Sam",
			"role":        "driver",
		})
		if !errors.Is(err, service.previewAssignErr) {
			t.Fatalf("resolveAssignContact error = %v, want preview assign failed", err)
		}
	}

	// line 313: AssignContact error in executeAssignContact
	{
		service := managementFixture()
		service.assignErr = errors.New("assign failed")
		action := actionByID(t, Catalog(service), "assets.assign_contact")
		_, err := action.Execute(ctx, spaceID, map[string]any{
			"assetID":   "car-1",
			"contactID": "sam",
			"role":      "driver",
		})
		if !errors.Is(err, service.assignErr) {
			t.Fatalf("executeAssignContact error = %v, want assign failed", err)
		}
	}

	// line 352: PreviewUnassignContact error in resolveUnassignContact
	{
		service := managementFixture()
		service.previewUnassignErr = errors.New("preview unassign failed")
		action := actionByID(t, Catalog(service), "assets.unassign_contact")
		_, _, err := action.Resolve(ctx, spaceID, map[string]any{
			"name":        "Family car",
			"contactName": "Alex",
			"role":        "driver",
		})
		if !errors.Is(err, service.previewUnassignErr) {
			t.Fatalf("resolveUnassignContact error = %v, want preview unassign failed", err)
		}
	}

	// line 379: UnassignContact error in executeUnassignContact
	{
		service := managementFixture()
		service.unassignErr = errors.New("unassign failed")
		action := actionByID(t, Catalog(service), "assets.unassign_contact")
		_, err := action.Execute(ctx, spaceID, map[string]any{
			"assetID":   "car-1",
			"contactID": "alex",
			"role":      "driver",
		})
		if !errors.Is(err, service.unassignErr) {
			t.Fatalf("executeUnassignContact error = %v, want unassign failed", err)
		}
	}

	// line 518: assignment.ContactID == contactID exact match in resolveAssignment
	{
		service := managementFixture()
		action := actionByID(t, Catalog(service), "assets.unassign_contact")
		resolved, prompt, err := action.Resolve(ctx, spaceID, map[string]any{
			"name":      "Family car",
			"contactID": "alex",
			"role":      "driver",
		})
		if err != nil || resolved["contactID"] != "alex" || !strings.Contains(prompt, "Alex") {
			t.Fatalf("resolveAssignment contactID exact match error = %v, prompt = %q", err, prompt)
		}
	}

	// line 525: strings.Contains(candidate, needle) partial match in resolveAssignment
	{
		service := managementFixture()
		action := actionByID(t, Catalog(service), "assets.unassign_contact")
		resolved, prompt, err := action.Resolve(ctx, spaceID, map[string]any{
			"name":        "Family car",
			"contactName": "Al",
			"role":        "driver",
		})
		if err != nil || resolved["contactID"] != "alex" || !strings.Contains(prompt, "Alex") {
			t.Fatalf("resolveAssignment partial match error = %v, prompt = %q", err, prompt)
		}
	}
}
