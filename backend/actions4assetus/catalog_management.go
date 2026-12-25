package actions4assetus

import (
	"fmt"
	"sort"
	"strings"

	"github.com/sneat-co/assetus/backend/contract4assetus"
	"github.com/sneat-co/sneat-go-core/convo/convomodel"
	"github.com/sneat-co/sneat-go-core/convo/convoruntime"
	"github.com/sneat-co/sneat-go-core/convospec"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

var getDef = convospec.ActionDef{
	ID:          "assets.get",
	Extension:   CatalogID,
	Summary:     "Show an asset",
	Description: "Shows the metadata and contact-role assignments for one asset in the current space.",
	Args: []convospec.ArgDef{
		{Name: "name", Type: convospec.ArgTypeString, Description: "Asset name to resolve"},
		{Name: "assetID", Type: convospec.ArgTypeString, Description: "Exact asset ID, when already resolved"},
	},
	Examples: []convospec.Example{
		{UserText: "show asset Family car", Args: map[string]any{"name": "Family car"}},
		{UserText: "what are the details for my passport?", Args: map[string]any{"name": "My passport"}},
	},
	Result: "asset metadata and assigned contacts",
}

var updateDef = convospec.ActionDef{
	ID:        "assets.update",
	Extension: CatalogID,
	Summary:   "Update an asset",
	Description: "Applies only explicitly requested changes to an existing asset. " +
		"Omitted fields stay unchanged; an explicitly empty optional string clears that field.",
	Confirm: true,
	Args: append([]convospec.ArgDef{
		{Name: "name", Type: convospec.ArgTypeString, Description: "Current asset name to resolve"},
		{Name: "assetID", Type: convospec.ArgTypeString, Description: "Exact asset ID, when already resolved"},
		{Name: "newName", Type: convospec.ArgTypeString, Description: "New asset name, only when renaming"},
	}, editableAssetArgs()...),
	Examples: []convospec.Example{
		{UserText: "rename asset Family car to Blue car", Args: map[string]any{"name": "Family car", "newName": "Blue car"}},
		{UserText: "set the Family car condition to excellent", Args: map[string]any{"name": "Family car", "condition": "excellent"}},
		{UserText: "clear the notes on Alex passport", Args: map[string]any{"name": "Alex passport", "notes": ""}},
		{UserText: "the NCT for Family car is due 2027-06-12", Args: map[string]any{"name": "Family car", "inspectionDue": "2027-06-12"}},
	},
	Result: "updated asset metadata",
}

var assignContactDef = convospec.ActionDef{
	ID:          "assets.assign_contact",
	Extension:   CatalogID,
	Summary:     "Assign a contact to an asset",
	Description: "Assigns an existing space contact or family member to an asset in an Assetus role valid for that asset.",
	Confirm:     true,
	Args: []convospec.ArgDef{
		{Name: "name", Type: convospec.ArgTypeString, Description: "Asset name to resolve"},
		{Name: "assetID", Type: convospec.ArgTypeString, Description: "Exact asset ID, when already resolved"},
		{Name: "contactName", Type: convospec.ArgTypeString, Description: "Existing contact or family member name to resolve"},
		{Name: "contactID", Type: convospec.ArgTypeString, Description: "Exact contact ID, when already resolved"},
		{Name: "contactDisplayName", Type: convospec.ArgTypeString, Description: "Resolved display name"},
		{Name: "role", Type: convospec.ArgTypeString, Description: "Assetus role ID, such as holder, driver, primary_driver, user or custodian"},
	},
	Examples: []convospec.Example{
		{UserText: "assign Alex as driver to asset Family car", Args: map[string]any{"name": "Family car", "contactName": "Alex", "role": "driver"}},
		{UserText: "Alex is the holder of Irish passport", Args: map[string]any{"name": "Irish passport", "contactName": "Alex", "role": "holder"}},
	},
	Result: "asset with the new contact-role assignment",
}

var unassignContactDef = convospec.ActionDef{
	ID:          "assets.unassign_contact",
	Extension:   CatalogID,
	Summary:     "Unassign a contact from an asset",
	Description: "Removes one existing contact-role assignment from an asset.",
	Confirm:     true,
	Args: []convospec.ArgDef{
		{Name: "name", Type: convospec.ArgTypeString, Description: "Asset name to resolve"},
		{Name: "assetID", Type: convospec.ArgTypeString, Description: "Exact asset ID, when already resolved"},
		{Name: "contactName", Type: convospec.ArgTypeString, Description: "Assigned contact or family member name to resolve"},
		{Name: "contactID", Type: convospec.ArgTypeString, Description: "Exact assigned contact ID, when already resolved"},
		{Name: "contactDisplayName", Type: convospec.ArgTypeString, Description: "Resolved display name"},
		{Name: "role", Type: convospec.ArgTypeString, Description: "Assigned role to remove; required when the contact has multiple roles"},
	},
	Examples: []convospec.Example{
		{UserText: "unassign Alex as driver from asset Family car", Args: map[string]any{"name": "Family car", "contactName": "Alex", "role": "driver"}},
	},
	Result: "asset without the removed contact-role assignment",
}

func editableAssetArgs() []convospec.ArgDef {
	return []convospec.ArgDef{
		{Name: "description", Type: convospec.ArgTypeString, Description: "Replacement description; empty clears it"},
		{Name: "condition", Type: convospec.ArgTypeString, Enum: conditions, Description: "Replacement physical condition"},
		{Name: "notes", Type: convospec.ArgTypeString, Description: "Replacement notes; empty clears them"},
		{Name: "type", Type: convospec.ArgTypeString, Description: "Replacement Assetus subtype ID"},
		{Name: "countryID", Type: convospec.ArgTypeString, Description: "Replacement ISO alpha-2 country code; empty clears it"},
		{Name: "yearOfBuild", Type: convospec.ArgTypeInt, Description: "Replacement build or manufacture year; zero clears it"},
		{Name: "identifier", Type: convospec.ArgTypeString, Description: "Replacement document number, registration, or equipment identifier; empty clears it"},
		{Name: "issuedBy", Type: convospec.ArgTypeString, Description: "Replacement issuing authority; empty clears it"},
		{Name: "issuedOn", Type: convospec.ArgTypeString, Description: "Replacement issue date (YYYY-MM-DD); empty clears it"},
		{Name: "effectiveFrom", Type: convospec.ArgTypeString, Description: "Replacement effective date (YYYY-MM-DD); empty clears it"},
		{Name: "expiresOn", Type: convospec.ArgTypeString, Description: "Replacement document expiry date (YYYY-MM-DD); empty clears it"},
		{Name: "make", Type: convospec.ArgTypeString, Description: "Replacement manufacturer; empty clears it"},
		{Name: "model", Type: convospec.ArgTypeString, Description: "Replacement model; empty clears it"},
		{Name: "vin", Type: convospec.ArgTypeString, Description: "Replacement VIN; empty clears it"},
		{Name: "serialNumber", Type: convospec.ArgTypeString, Description: "Replacement serial number; empty clears it"},
		{Name: "imei", Type: convospec.ArgTypeString, Description: "Replacement IMEI; empty clears it"},
		{Name: "installedOn", Type: convospec.ArgTypeString, Description: "Replacement installation date (YYYY-MM-DD); empty clears it"},
		{Name: "warrantyExpiresOn", Type: convospec.ArgTypeString, Description: "Replacement warranty expiry (YYYY-MM-DD); empty clears it"},
		{Name: "nextServiceDue", Type: convospec.ArgTypeString, Description: "Replacement next-service date (YYYY-MM-DD); empty clears it"},
		{Name: "taxExpires", Type: convospec.ArgTypeString, Description: "Replacement tax expiry (YYYY-MM-DD); empty clears it"},
		{Name: "inspectionDue", Type: convospec.ArgTypeString, Description: "Replacement inspection/NCT due date (YYYY-MM-DD); empty clears it"},
		{Name: "bicycleKind", Type: convospec.ArgTypeString, Enum: []string{"road", "mountain", "e_bike", "kids", "hybrid", "gravel", "other"}, Description: "Replacement bicycle kind"},
	}
}

func resolveGet(
	service contract4assetus.ConvoService,
	ctx convoruntime.ContextWithUser,
	spaceID coretypes.SpaceID,
	args map[string]any,
) (map[string]any, string, error) {
	asset, err := resolveAsset(service, ctx, spaceID, args)
	if err != nil {
		return nil, "", err
	}
	return withResolvedAsset(args, asset), "Show asset " + asset.Name, nil
}

func executeGet(
	service contract4assetus.ConvoService,
	ctx convoruntime.ContextWithUser,
	spaceID coretypes.SpaceID,
	args map[string]any,
) (result convomodel.ActionResult, err error) {
	assetID := strings.TrimSpace(stringArg(args, "assetID"))
	if assetID == "" {
		return result, convoruntime.ClarificationError{Question: "Which asset should I show?"}
	}
	asset, err := service.GetAsset(ctx, string(spaceID), assetID)
	if err != nil {
		return result, err
	}
	result.Summary = renderAssetDetails(asset)
	result.Data = asset
	return result, nil
}

func resolveUpdate(
	service contract4assetus.ConvoService,
	ctx convoruntime.ContextWithUser,
	spaceID coretypes.SpaceID,
	args map[string]any,
) (map[string]any, string, error) {
	asset, err := resolveAsset(service, ctx, spaceID, args)
	if err != nil {
		return nil, "", err
	}
	resolved := withResolvedAsset(args, asset)
	request, changed := updateRequest(spaceID, resolved)
	if !changed {
		return nil, "", convoruntime.ClarificationError{Question: "What should I change on this asset?"}
	}
	preview, err := service.PreviewUpdateAsset(ctx, request)
	if err != nil {
		return nil, "", err
	}
	return resolved, "Apply these changes?\n\n" + renderAssetDetails(preview), nil
}

func executeUpdate(
	service contract4assetus.ConvoService,
	ctx convoruntime.ContextWithUser,
	spaceID coretypes.SpaceID,
	args map[string]any,
) (result convomodel.ActionResult, err error) {
	request, changed := updateRequest(spaceID, args)
	if request.AssetID == "" {
		return result, convoruntime.ClarificationError{Question: "Which asset should I update?"}
	}
	if !changed {
		return result, convoruntime.ClarificationError{Question: "What should I change on this asset?"}
	}
	asset, err := service.UpdateAsset(ctx, request)
	if err != nil {
		return result, err
	}
	result.Summary = "Updated asset.\n\n" + renderAssetDetails(asset)
	result.Data = asset
	return result, nil
}

func updateRequest(spaceID coretypes.SpaceID, args map[string]any) (contract4assetus.UpdateAssetRequest, bool) {
	request := contract4assetus.UpdateAssetRequest{
		SpaceID: string(spaceID),
		AssetID: strings.TrimSpace(stringArg(args, "assetID")),
	}
	changed := false
	setString := func(argName string, target **string) {
		raw, ok := args[argName]
		if !ok {
			return
		}
		value, ok := raw.(string)
		if !ok {
			return
		}
		value = strings.TrimSpace(value)
		*target = &value
		changed = true
	}
	setString("newName", &request.Patch.Name)
	setString("description", &request.Patch.Description)
	setString("condition", &request.Patch.Condition)
	setString("notes", &request.Patch.Notes)
	setString("type", &request.Patch.Type)
	setString("countryID", &request.Patch.CountryID)
	setString("identifier", &request.Patch.Identifier)
	setString("issuedBy", &request.Patch.IssuedBy)
	setString("issuedOn", &request.Patch.IssuedOn)
	setString("effectiveFrom", &request.Patch.EffectiveFrom)
	setString("expiresOn", &request.Patch.ExpiresOn)
	setString("make", &request.Patch.Make)
	setString("model", &request.Patch.Model)
	setString("vin", &request.Patch.VIN)
	setString("serialNumber", &request.Patch.SerialNumber)
	setString("imei", &request.Patch.IMEI)
	setString("installedOn", &request.Patch.InstalledOn)
	setString("warrantyExpiresOn", &request.Patch.WarrantyExpiresOn)
	setString("nextServiceDue", &request.Patch.NextServiceDue)
	setString("taxExpires", &request.Patch.TaxExpires)
	setString("inspectionDue", &request.Patch.InspectionDue)
	setString("bicycleKind", &request.Patch.BicycleKind)
	if _, ok := args["yearOfBuild"]; ok {
		value := intArg(args, "yearOfBuild")
		request.Patch.YearOfBuild = &value
		changed = true
	}
	if request.Patch.CountryID != nil {
		value := strings.ToUpper(*request.Patch.CountryID)
		request.Patch.CountryID = &value
	}
	return request, changed
}

func resolveAssignContact(
	service contract4assetus.ConvoService,
	ctx convoruntime.ContextWithUser,
	spaceID coretypes.SpaceID,
	args map[string]any,
) (map[string]any, string, error) {
	asset, err := resolveAsset(service, ctx, spaceID, args)
	if err != nil {
		return nil, "", err
	}
	contact, err := resolveContact(service, ctx, spaceID, args)
	if err != nil {
		return nil, "", err
	}
	role := normalizeRole(stringArg(args, "role"))
	if role == "" {
		return nil, "", convoruntime.ClarificationError{
			Question: validRolesQuestion(asset, "What role should the contact have?"),
		}
	}
	if err = contract4assetus.ValidateContactRole(asset.Category, asset.Type, role); err != nil {
		return nil, "", convoruntime.ClarificationError{
			Question: validRolesQuestion(asset, fmt.Sprintf("%q is not a valid role.", role)),
		}
	}
	resolved := withResolvedAsset(args, asset)
	resolved["contactID"] = contact.ID
	resolved["contactName"] = contact.Name
	resolved["contactDisplayName"] = contact.Name
	resolved["role"] = role
	request := contract4assetus.AssignContactRequest{
		SpaceID:   string(spaceID),
		AssetID:   asset.ID,
		ContactID: contact.ID,
		Role:      role,
	}
	if _, err = service.PreviewAssignContact(ctx, request); err != nil {
		return nil, "", err
	}
	return resolved, fmt.Sprintf(
		"Assign %q as %s to asset %q?",
		contact.Name,
		roleLabel(role),
		asset.Name,
	), nil
}

func executeAssignContact(
	service contract4assetus.ConvoService,
	ctx convoruntime.ContextWithUser,
	spaceID coretypes.SpaceID,
	args map[string]any,
) (result convomodel.ActionResult, err error) {
	request := contract4assetus.AssignContactRequest{
		SpaceID:   string(spaceID),
		AssetID:   strings.TrimSpace(stringArg(args, "assetID")),
		ContactID: strings.TrimSpace(stringArg(args, "contactID")),
		Role:      normalizeRole(stringArg(args, "role")),
	}
	if request.AssetID == "" || request.ContactID == "" || request.Role == "" {
		return result, convoruntime.ClarificationError{Question: "Which asset, contact, and role should I assign?"}
	}
	asset, err := service.AssignContact(ctx, request)
	if err != nil {
		return result, err
	}
	displayName := firstNonEmpty(stringArg(args, "contactDisplayName"), stringArg(args, "contactName"), request.ContactID)
	result.Summary = fmt.Sprintf(
		"Assigned %q as %s to asset %q.",
		displayName,
		roleLabel(request.Role),
		asset.Name,
	)
	result.Data = asset
	return result, nil
}

func resolveUnassignContact(
	service contract4assetus.ConvoService,
	ctx convoruntime.ContextWithUser,
	spaceID coretypes.SpaceID,
	args map[string]any,
) (map[string]any, string, error) {
	asset, err := resolveAsset(service, ctx, spaceID, args)
	if err != nil {
		return nil, "", err
	}
	assignment, err := resolveAssignment(asset, args)
	if err != nil {
		return nil, "", err
	}
	resolved := withResolvedAsset(args, asset)
	resolved["contactID"] = assignment.ContactID
	resolved["contactName"] = assignment.DisplayName
	resolved["contactDisplayName"] = assignment.DisplayName
	resolved["role"] = assignment.Role
	request := contract4assetus.UnassignContactRequest{
		SpaceID:   string(spaceID),
		AssetID:   asset.ID,
		ContactID: assignment.ContactID,
		Role:      assignment.Role,
	}
	if _, err = service.PreviewUnassignContact(ctx, request); err != nil {
		return nil, "", err
	}
	return resolved, fmt.Sprintf(
		"Remove %q as %s from asset %q?",
		assignment.DisplayName,
		roleLabel(assignment.Role),
		asset.Name,
	), nil
}

func executeUnassignContact(
	service contract4assetus.ConvoService,
	ctx convoruntime.ContextWithUser,
	spaceID coretypes.SpaceID,
	args map[string]any,
) (result convomodel.ActionResult, err error) {
	request := contract4assetus.UnassignContactRequest{
		SpaceID:   string(spaceID),
		AssetID:   strings.TrimSpace(stringArg(args, "assetID")),
		ContactID: strings.TrimSpace(stringArg(args, "contactID")),
		Role:      normalizeRole(stringArg(args, "role")),
	}
	if request.AssetID == "" || request.ContactID == "" || request.Role == "" {
		return result, convoruntime.ClarificationError{Question: "Which asset, contact, and role should I unassign?"}
	}
	asset, err := service.UnassignContact(ctx, request)
	if err != nil {
		return result, err
	}
	displayName := firstNonEmpty(stringArg(args, "contactDisplayName"), stringArg(args, "contactName"), request.ContactID)
	result.Summary = fmt.Sprintf(
		"Removed %q as %s from asset %q.",
		displayName,
		roleLabel(request.Role),
		asset.Name,
	)
	result.Data = asset
	return result, nil
}

func resolveAsset(
	service contract4assetus.ConvoService,
	ctx convoruntime.ContextWithUser,
	spaceID coretypes.SpaceID,
	args map[string]any,
) (contract4assetus.Asset, error) {
	if assetID := strings.TrimSpace(stringArg(args, "assetID")); assetID != "" {
		return service.GetAsset(ctx, string(spaceID), assetID)
	}
	name := strings.TrimSpace(stringArg(args, "name"))
	if name == "" {
		return contract4assetus.Asset{}, convoruntime.ClarificationError{Question: "Which asset do you mean?"}
	}
	assets, err := service.ListAssets(ctx, string(spaceID))
	if err != nil {
		return contract4assetus.Asset{}, err
	}
	matches := namedAssetMatches(assets, name)
	switch len(matches) {
	case 0:
		return contract4assetus.Asset{}, convoruntime.ClarificationError{
			Question: fmt.Sprintf("I could not find an asset matching %q.", name),
		}
	case 1:
		return matches[0], nil
	default:
		names := make([]string, 0, len(matches))
		for _, asset := range matches {
			names = append(names, asset.Name)
		}
		sort.Strings(names)
		return contract4assetus.Asset{}, convoruntime.ClarificationError{
			Question: fmt.Sprintf("Multiple assets match %q: %s. Which one?", name, strings.Join(names, ", ")),
		}
	}
}

func namedAssetMatches(assets []contract4assetus.Asset, name string) []contract4assetus.Asset {
	needle := strings.ToLower(strings.TrimSpace(name))
	var exact, partial []contract4assetus.Asset
	for _, asset := range assets {
		candidate := strings.ToLower(strings.TrimSpace(asset.Name))
		if candidate == needle {
			exact = append(exact, asset)
		} else if strings.Contains(candidate, needle) {
			partial = append(partial, asset)
		}
	}
	if len(exact) > 0 {
		return exact
	}
	return partial
}

func resolveContact(
	service contract4assetus.ConvoService,
	ctx convoruntime.ContextWithUser,
	spaceID coretypes.SpaceID,
	args map[string]any,
) (contract4assetus.Contact, error) {
	contactID := strings.TrimSpace(stringArg(args, "contactID"))
	name := strings.TrimSpace(firstNonEmpty(stringArg(args, "contactName"), stringArg(args, "contactDisplayName")))
	if contactID == "" && name == "" {
		return contract4assetus.Contact{}, convoruntime.ClarificationError{Question: "Which contact or family member should I assign?"}
	}
	contacts, err := service.ListAssignableContacts(ctx, string(spaceID))
	if err != nil {
		return contract4assetus.Contact{}, err
	}
	var exact, partial []contract4assetus.Contact
	needle := strings.ToLower(name)
	for _, contact := range contacts {
		if contactID != "" && contact.ID == contactID {
			exact = append(exact, contact)
			continue
		}
		candidate := strings.ToLower(strings.TrimSpace(contact.Name))
		if contactID == "" && candidate == needle {
			exact = append(exact, contact)
		} else if contactID == "" && strings.Contains(candidate, needle) {
			partial = append(partial, contact)
		}
	}
	matches := partial
	if len(exact) > 0 {
		matches = exact
	}
	switch len(matches) {
	case 0:
		label := firstNonEmpty(name, contactID)
		return contract4assetus.Contact{}, convoruntime.ClarificationError{
			Question: fmt.Sprintf("I could not find an assignable contact matching %q.", label),
		}
	case 1:
		return matches[0], nil
	default:
		names := make([]string, 0, len(matches))
		for _, contact := range matches {
			names = append(names, contact.Name)
		}
		sort.Strings(names)
		return contract4assetus.Contact{}, convoruntime.ClarificationError{
			Question: fmt.Sprintf("Multiple contacts match %q: %s. Which one?", name, strings.Join(names, ", ")),
		}
	}
}

func resolveAssignment(
	asset contract4assetus.Asset,
	args map[string]any,
) (contract4assetus.ContactAssignment, error) {
	contactID := strings.TrimSpace(stringArg(args, "contactID"))
	name := strings.TrimSpace(firstNonEmpty(stringArg(args, "contactName"), stringArg(args, "contactDisplayName")))
	role := normalizeRole(stringArg(args, "role"))
	if contactID == "" && name == "" {
		return contract4assetus.ContactAssignment{}, convoruntime.ClarificationError{
			Question: "Which assigned contact or family member should I remove?",
		}
	}
	needle := strings.ToLower(name)
	var exact, partial []contract4assetus.ContactAssignment
	for _, assignment := range asset.Assignments {
		if role != "" && assignment.Role != role {
			continue
		}
		if contactID != "" && assignment.ContactID == contactID {
			exact = append(exact, assignment)
			continue
		}
		candidate := strings.ToLower(strings.TrimSpace(assignment.DisplayName))
		if contactID == "" && candidate == needle {
			exact = append(exact, assignment)
		} else if contactID == "" && strings.Contains(candidate, needle) {
			partial = append(partial, assignment)
		}
	}
	matches := partial
	if len(exact) > 0 {
		matches = exact
	}
	if len(matches) == 1 {
		return matches[0], nil
	}
	label := firstNonEmpty(name, contactID)
	if len(matches) == 0 {
		return contract4assetus.ContactAssignment{}, convoruntime.ClarificationError{
			Question: fmt.Sprintf("%q does not have that assignment on asset %q.", label, asset.Name),
		}
	}
	roles := make([]string, 0, len(matches))
	for _, assignment := range matches {
		roles = append(roles, assignment.Role)
	}
	sort.Strings(roles)
	return contract4assetus.ContactAssignment{}, convoruntime.ClarificationError{
		Question: fmt.Sprintf("%q has multiple roles on asset %q: %s. Which role should I remove?", label, asset.Name, strings.Join(roles, ", ")),
	}
}

func withResolvedAsset(args map[string]any, asset contract4assetus.Asset) map[string]any {
	resolved := make(map[string]any, len(args)+2)
	for key, value := range args {
		resolved[key] = value
	}
	resolved["assetID"] = asset.ID
	resolved["name"] = asset.Name
	return resolved
}

func validRolesQuestion(asset contract4assetus.Asset, prefix string) string {
	roles := contract4assetus.ContactRoles(asset.Category, asset.Type)
	labels := make([]string, 0, len(roles))
	for _, role := range roles {
		labels = append(labels, role.ID)
	}
	return fmt.Sprintf("%s Valid roles for %q are: %s.", prefix, asset.Name, strings.Join(labels, ", "))
}

func normalizeRole(role string) string {
	return strings.ReplaceAll(strings.ToLower(strings.TrimSpace(role)), " ", "_")
}

func roleLabel(role string) string {
	return strings.ReplaceAll(role, "_", " ")
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func renderAssetDetails(asset contract4assetus.Asset) string {
	lines := []string{fmt.Sprintf("📦 %s", asset.Name)}
	appendLine := func(label string, value any) {
		switch typed := value.(type) {
		case string:
			if typed != "" {
				lines = append(lines, fmt.Sprintf("%s: %s", label, typed))
			}
		case int:
			if typed != 0 {
				lines = append(lines, fmt.Sprintf("%s: %d", label, typed))
			}
		}
	}
	appendLine("Category", asset.Category)
	appendLine("Type", asset.Type)
	appendLine("Description", asset.Description)
	appendLine("Condition", asset.Condition)
	appendLine("Notes", asset.Notes)
	metadata := asset.Metadata
	appendLine("Country", metadata.CountryID)
	appendLine("Year", metadata.YearOfBuild)
	appendLine("Identifier", metadata.Identifier)
	appendLine("Issued by", metadata.IssuedBy)
	appendLine("Issued on", metadata.IssuedOn)
	appendLine("Effective from", metadata.EffectiveFrom)
	appendLine("Expires", metadata.ExpiresOn)
	appendLine("Make", metadata.Make)
	appendLine("Model", metadata.Model)
	appendLine("VIN", metadata.VIN)
	appendLine("Serial number", metadata.SerialNumber)
	appendLine("IMEI", metadata.IMEI)
	appendLine("Installed on", metadata.InstalledOn)
	appendLine("Warranty expires", metadata.WarrantyExpiresOn)
	appendLine("Next service", metadata.NextServiceDue)
	appendLine("Tax expires", metadata.TaxExpires)
	appendLine("Inspection due", metadata.InspectionDue)
	appendLine("Bicycle kind", metadata.BicycleKind)
	if len(asset.Assignments) > 0 {
		assignments := make([]string, 0, len(asset.Assignments))
		for _, assignment := range asset.Assignments {
			assignments = append(assignments, fmt.Sprintf("%s (%s)", assignment.DisplayName, roleLabel(assignment.Role)))
		}
		sort.Strings(assignments)
		lines = append(lines, "People: "+strings.Join(assignments, ", "))
	}
	return strings.Join(lines, "\n")
}
