// Package actions4assetus contributes the assetus (assets management)
// conversational action catalog. Handlers call the injected application port.
package actions4assetus

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/sneat-co/assetus/backend/contract4assetus"
	"github.com/sneat-co/sneat-go-core/convo/convomodel"
	"github.com/sneat-co/sneat-go-core/convo/convoruntime"
	"github.com/sneat-co/sneat-go-core/convospec"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

// CatalogID identifies this catalog.
const CatalogID = "assetus"

var categories = []string{
	"books", "games", "toys", "sports_equipment", "tools", "electronics",
	"appliances", "clothing", "vehicles", "camping_equipment", "other",
	"utility", "dwelling", "document", "debt", "valuables", "digital_asset",
}

var conditions = []string{"new", "excellent", "good", "fair", "needs_repair", "broken"}

// Catalog returns the assetus conversational capabilities. A service must be
// supplied by the host; an omitted service fails closed instead of allowing a
// bot package to reach persistence implicitly.
func Catalog(services ...contract4assetus.ConvoService) convoruntime.Catalog {
	service := contract4assetus.ConvoService(unconfiguredService{})
	if len(services) > 0 && services[0] != nil {
		service = services[0]
	}
	catalog := convoruntime.Catalog{
		ID:    CatalogID,
		Title: "Assets (things the space owns: vehicles, electronics, documents, ...)",
		PromptHints: []string{
			`Convert free text beginning with "add asset" into assets.add. Extract every explicitly stated metadata field; never invent a serial number, identifier, date, make, model, country or condition.`,
			`Cars, vans, boats and motorbikes use category "vehicles"; passports, licences, certificates, policies and warranties use "document".`,
			`Phones, computers, cameras, TVs and consoles use "electronics"; bikes and other sporting kit use "sports_equipment".`,
			`Use Assetus subtype IDs such as car, passport, laptop, phone, camera or bicycle. Dates must be ISO YYYY-MM-DD and countryID must be ISO alpha-2.`,
			`For documents put the document number in identifier; for vehicles put the registration in identifier; for sports gear put the frame/equipment number in identifier.`,
			`Adding an asset is preview-first: all extracted metadata is shown for confirmation before creation.`,
			`Use assets.get to show one asset's metadata and contact assignments. Use assets.update for an explicitly requested partial edit; fields omitted by the user must remain unchanged and an empty string clears an optional field.`,
			`Use assets.assign_contact or assets.unassign_contact for a named contact and role. Never invent a contact, asset, or role; the action resolves names and validates the role against the asset category and subtype.`,
			`Removing an asset archives it and will be confirmed with the user.`,
		},
		Actions: []convoruntime.BoundAction{
			{
				Def: addDef,
				Resolve: func(_ convoruntime.ContextWithUser, spaceID coretypes.SpaceID, args map[string]any) (map[string]any, string, error) {
					return resolveAdd(service, spaceID, args)
				},
				Execute: func(ctx convoruntime.ContextWithUser, spaceID coretypes.SpaceID, args map[string]any) (convomodel.ActionResult, error) {
					return executeAdd(service, ctx, spaceID, args)
				},
			},
			{Def: listDef, Execute: func(ctx convoruntime.ContextWithUser, spaceID coretypes.SpaceID, args map[string]any) (convomodel.ActionResult, error) {
				return executeList(service, ctx, spaceID, args)
			}},
			{Def: removeDef,
				Resolve: func(ctx convoruntime.ContextWithUser, spaceID coretypes.SpaceID, args map[string]any) (map[string]any, string, error) {
					return resolveRemove(service, ctx, spaceID, args)
				},
				Execute: func(ctx convoruntime.ContextWithUser, spaceID coretypes.SpaceID, args map[string]any) (convomodel.ActionResult, error) {
					return executeRemove(service, ctx, spaceID, args)
				},
			},
			{Def: getDef,
				Resolve: func(ctx convoruntime.ContextWithUser, spaceID coretypes.SpaceID, args map[string]any) (map[string]any, string, error) {
					return resolveGet(service, ctx, spaceID, args)
				},
				Execute: func(ctx convoruntime.ContextWithUser, spaceID coretypes.SpaceID, args map[string]any) (convomodel.ActionResult, error) {
					return executeGet(service, ctx, spaceID, args)
				},
			},
			{Def: updateDef,
				Resolve: func(ctx convoruntime.ContextWithUser, spaceID coretypes.SpaceID, args map[string]any) (map[string]any, string, error) {
					return resolveUpdate(service, ctx, spaceID, args)
				},
				Execute: func(ctx convoruntime.ContextWithUser, spaceID coretypes.SpaceID, args map[string]any) (convomodel.ActionResult, error) {
					return executeUpdate(service, ctx, spaceID, args)
				},
			},
			{Def: assignContactDef,
				Resolve: func(ctx convoruntime.ContextWithUser, spaceID coretypes.SpaceID, args map[string]any) (map[string]any, string, error) {
					return resolveAssignContact(service, ctx, spaceID, args)
				},
				Execute: func(ctx convoruntime.ContextWithUser, spaceID coretypes.SpaceID, args map[string]any) (convomodel.ActionResult, error) {
					return executeAssignContact(service, ctx, spaceID, args)
				},
			},
			{Def: unassignContactDef,
				Resolve: func(ctx convoruntime.ContextWithUser, spaceID coretypes.SpaceID, args map[string]any) (map[string]any, string, error) {
					return resolveUnassignContact(service, ctx, spaceID, args)
				},
				Execute: func(ctx convoruntime.ContextWithUser, spaceID coretypes.SpaceID, args map[string]any) (convomodel.ActionResult, error) {
					return executeUnassignContact(service, ctx, spaceID, args)
				},
			},
		},
	}
	return catalog.MustWithRules(Rules, RuleFuncs)
}

var errServiceNotConfigured = errors.New("assetus conversational service is not configured")

type unconfiguredService struct{}

func (unconfiguredService) ValidateCreateAsset(contract4assetus.CreateAssetRequest) error {
	return errServiceNotConfigured
}

func (unconfiguredService) CreateAsset(context.Context, contract4assetus.CreateAssetRequest) (contract4assetus.Asset, error) {
	return contract4assetus.Asset{}, errServiceNotConfigured
}

func (unconfiguredService) ListAssets(context.Context, string) ([]contract4assetus.Asset, error) {
	return nil, errServiceNotConfigured
}

func (unconfiguredService) GetAsset(context.Context, string, string) (contract4assetus.Asset, error) {
	return contract4assetus.Asset{}, errServiceNotConfigured
}

func (unconfiguredService) PreviewUpdateAsset(context.Context, contract4assetus.UpdateAssetRequest) (contract4assetus.Asset, error) {
	return contract4assetus.Asset{}, errServiceNotConfigured
}

func (unconfiguredService) UpdateAsset(context.Context, contract4assetus.UpdateAssetRequest) (contract4assetus.Asset, error) {
	return contract4assetus.Asset{}, errServiceNotConfigured
}

func (unconfiguredService) ListAssignableContacts(context.Context, string) ([]contract4assetus.Contact, error) {
	return nil, errServiceNotConfigured
}

func (unconfiguredService) PreviewAssignContact(context.Context, contract4assetus.AssignContactRequest) (contract4assetus.Asset, error) {
	return contract4assetus.Asset{}, errServiceNotConfigured
}

func (unconfiguredService) AssignContact(context.Context, contract4assetus.AssignContactRequest) (contract4assetus.Asset, error) {
	return contract4assetus.Asset{}, errServiceNotConfigured
}

func (unconfiguredService) PreviewUnassignContact(context.Context, contract4assetus.UnassignContactRequest) (contract4assetus.Asset, error) {
	return contract4assetus.Asset{}, errServiceNotConfigured
}

func (unconfiguredService) UnassignContact(context.Context, contract4assetus.UnassignContactRequest) (contract4assetus.Asset, error) {
	return contract4assetus.Asset{}, errServiceNotConfigured
}

func (unconfiguredService) ArchiveAsset(context.Context, string, string) error {
	return errServiceNotConfigured
}

var addDef = convospec.ActionDef{
	ID:        "assets.add",
	Extension: CatalogID,
	Summary:   "Add an asset",
	Description: "Extracts structured metadata from the user's message and shows a review " +
		"preview before creating the asset.",
	Confirm: true,
	Args: []convospec.ArgDef{
		{Name: "name", Type: convospec.ArgTypeString, Required: true, Description: "Asset name, e.g. \"Tesla Model 3\""},
		{Name: "category", Type: convospec.ArgTypeString, Enum: categories, Description: `Asset category; default "other"`},
		{Name: "type", Type: convospec.ArgTypeString, Description: "Assetus subtype ID, e.g. car, passport, laptop, phone, camera or bicycle"},
		{Name: "description", Type: convospec.ArgTypeString, Description: "Useful description explicitly supplied by the user"},
		{Name: "condition", Type: convospec.ArgTypeString, Enum: conditions, Description: "Physical condition, only when stated"},
		{Name: "notes", Type: convospec.ArgTypeString, Description: "Additional notes explicitly supplied by the user"},
		{Name: "countryID", Type: convospec.ArgTypeString, Description: "ISO 3166-1 alpha-2 country code"},
		{Name: "yearOfBuild", Type: convospec.ArgTypeInt, Description: "Manufacture, build or model year"},
		{Name: "identifier", Type: convospec.ArgTypeString, Description: "Document number, vehicle registration, or sports-equipment frame number"},
		{Name: "issuedBy", Type: convospec.ArgTypeString, Description: "Document issuing authority"},
		{Name: "issuedOn", Type: convospec.ArgTypeString, Description: "Document issue date, ISO YYYY-MM-DD"},
		{Name: "effectiveFrom", Type: convospec.ArgTypeString, Description: "Document effective date, ISO YYYY-MM-DD"},
		{Name: "expiresOn", Type: convospec.ArgTypeString, Description: "Document expiry date, ISO YYYY-MM-DD"},
		{Name: "make", Type: convospec.ArgTypeString, Description: "Manufacturer or brand"},
		{Name: "model", Type: convospec.ArgTypeString, Description: "Manufacturer model"},
		{Name: "vin", Type: convospec.ArgTypeString, Description: "Vehicle identification number"},
		{Name: "serialNumber", Type: convospec.ArgTypeString, Description: "Electronics or appliance serial number"},
		{Name: "imei", Type: convospec.ArgTypeString, Description: "Phone IMEI"},
		{Name: "installedOn", Type: convospec.ArgTypeString, Description: "Appliance installation date, ISO YYYY-MM-DD"},
		{Name: "warrantyExpiresOn", Type: convospec.ArgTypeString, Description: "Warranty expiry date, ISO YYYY-MM-DD"},
		{Name: "nextServiceDue", Type: convospec.ArgTypeString, Description: "Next service date, ISO YYYY-MM-DD"},
		{Name: "taxExpires", Type: convospec.ArgTypeString, Description: "Vehicle tax expiry date, ISO YYYY-MM-DD"},
		{Name: "inspectionDue", Type: convospec.ArgTypeString, Description: "Vehicle inspection/NCT due date, ISO YYYY-MM-DD"},
		{Name: "bicycleKind", Type: convospec.ArgTypeString, Enum: []string{"road", "mountain", "e_bike", "kids", "hybrid", "gravel", "other"}, Description: "Bicycle kind"},
	},
	Examples: []convospec.Example{
		{UserText: "add asset MacBook Pro", Args: map[string]any{"name": "MacBook Pro", "category": "electronics"}},
		{UserText: "add asset our 2021 Tesla Model 3, reg 211-D-1234, VIN 5YJTEST", Args: map[string]any{
			"name": "Our Tesla Model 3", "category": "vehicles", "type": "car", "make": "Tesla", "model": "Model 3",
			"yearOfBuild": 2021, "identifier": "211-D-1234", "vin": "5YJTEST",
		}},
		{UserText: "add asset Alex's Irish passport P1234567, issued 2024-01-15, expires 2034-01-14", Args: map[string]any{
			"name": "Alex's Irish Passport", "category": "document", "type": "passport", "countryID": "IE",
			"identifier": "P1234567", "issuedOn": "2024-01-15", "expiresOn": "2034-01-14",
		}},
		{UserText: "add asset Canon EOS R6 camera serial C123 in excellent condition", Args: map[string]any{
			"name": "Canon EOS R6", "category": "electronics", "type": "camera", "make": "Canon", "model": "EOS R6",
			"serialNumber": "C123", "condition": "excellent",
		}},
	},
	Result: "created asset ID and name",
}

var listDef = convospec.ActionDef{
	ID:        "assets.list",
	Extension: CatalogID,
	Summary:   "List assets of the space",
	Examples: []convospec.Example{
		{UserText: "list my assets", Args: map[string]any{}},
	},
	Result: "asset names with categories",
}

var removeDef = convospec.ActionDef{
	ID:        "assets.remove",
	Extension: CatalogID,
	Summary:   "Remove (archive) an asset",
	Confirm:   true,
	Args: []convospec.ArgDef{
		{Name: "name", Type: convospec.ArgTypeString, Description: "Asset name to remove (will be resolved to an ID)"},
		{Name: "assetID", Type: convospec.ArgTypeString, Description: "Exact asset ID, if known"},
	},
	Examples: []convospec.Example{
		{UserText: "remove asset Old Bike", Args: map[string]any{"name": "Old Bike"}},
	},
	Result: "confirmation of removal",
}

func resolveAdd(service contract4assetus.ConvoService, spaceID coretypes.SpaceID, args map[string]any) (map[string]any, string, error) {
	args = normalizeAddArgs(args)
	request := createAssetRequest(spaceID, args)
	if request.Name == "" {
		return nil, "", convoruntime.ClarificationError{Question: "What should I call this asset?"}
	}
	if err := service.ValidateCreateAsset(request); err != nil {
		if errors.Is(err, errServiceNotConfigured) {
			return nil, "", err
		}
		return nil, "", convoruntime.ClarificationError{Question: assetValidationQuestion(err)}
	}
	return args, addPreview(request), nil
}

func executeAdd(service contract4assetus.ConvoService, ctx convoruntime.ContextWithUser, spaceID coretypes.SpaceID, args map[string]any) (result convomodel.ActionResult, err error) {
	args = normalizeAddArgs(args)
	request := createAssetRequest(spaceID, args)
	response, err := service.CreateAsset(ctx, request)
	if err != nil {
		return result, err
	}
	result.Summary = fmt.Sprintf("Added asset %q (%s).", request.Name, request.Category)
	result.Data = map[string]any{"assetID": response.ID}
	return result, nil
}

func normalizeAddArgs(args map[string]any) map[string]any {
	if args == nil {
		args = make(map[string]any)
	}
	stringFields := []string{
		"name", "category", "type", "description", "condition", "notes", "countryID", "identifier",
		"issuedBy", "issuedOn", "effectiveFrom", "expiresOn", "make", "model", "vin", "serialNumber",
		"imei", "installedOn", "warrantyExpiresOn", "nextServiceDue", "taxExpires", "inspectionDue",
		"bicycleKind",
	}
	for _, field := range stringFields {
		if value, ok := args[field].(string); ok {
			args[field] = strings.TrimSpace(value)
		}
	}
	if stringArg(args, "category") == "" {
		args["category"] = "other"
	}
	if countryID := stringArg(args, "countryID"); countryID != "" {
		args["countryID"] = strings.ToUpper(countryID)
	}
	return args
}

func createAssetRequest(spaceID coretypes.SpaceID, args map[string]any) contract4assetus.CreateAssetRequest {
	return contract4assetus.CreateAssetRequest{
		SpaceID:  string(spaceID),
		Name:     stringArg(args, "name"),
		Category: stringArg(args, "category"),
		Metadata: contract4assetus.AssetMetadata{
			Type:              stringArg(args, "type"),
			Description:       stringArg(args, "description"),
			Condition:         stringArg(args, "condition"),
			Notes:             stringArg(args, "notes"),
			CountryID:         stringArg(args, "countryID"),
			YearOfBuild:       intArg(args, "yearOfBuild"),
			Identifier:        stringArg(args, "identifier"),
			IssuedBy:          stringArg(args, "issuedBy"),
			IssuedOn:          stringArg(args, "issuedOn"),
			EffectiveFrom:     stringArg(args, "effectiveFrom"),
			ExpiresOn:         stringArg(args, "expiresOn"),
			Make:              stringArg(args, "make"),
			Model:             stringArg(args, "model"),
			VIN:               stringArg(args, "vin"),
			SerialNumber:      stringArg(args, "serialNumber"),
			IMEI:              stringArg(args, "imei"),
			InstalledOn:       stringArg(args, "installedOn"),
			WarrantyExpiresOn: stringArg(args, "warrantyExpiresOn"),
			NextServiceDue:    stringArg(args, "nextServiceDue"),
			TaxExpires:        stringArg(args, "taxExpires"),
			InspectionDue:     stringArg(args, "inspectionDue"),
			BicycleKind:       stringArg(args, "bicycleKind"),
		},
	}
}

func stringArg(args map[string]any, name string) string {
	value, _ := args[name].(string)
	return value
}

func intArg(args map[string]any, name string) int {
	switch value := args[name].(type) {
	case int:
		return value
	case int64:
		return int(value)
	case float64:
		return int(value)
	default:
		return 0
	}
}

func addPreview(request contract4assetus.CreateAssetRequest) string {
	metadata := request.Metadata
	details := []string{fmt.Sprintf("category: %s", request.Category)}
	appendDetail := func(label, value string) {
		if value != "" {
			details = append(details, label+": "+value)
		}
	}
	appendDetail("type", metadata.Type)
	appendDetail("description", metadata.Description)
	appendDetail("condition", metadata.Condition)
	appendDetail("notes", metadata.Notes)
	appendDetail("country", metadata.CountryID)
	if metadata.YearOfBuild != 0 {
		details = append(details, fmt.Sprintf("year: %d", metadata.YearOfBuild))
	}
	appendDetail("identifier", metadata.Identifier)
	appendDetail("issued by", metadata.IssuedBy)
	appendDetail("issued on", metadata.IssuedOn)
	appendDetail("effective from", metadata.EffectiveFrom)
	appendDetail("expires", metadata.ExpiresOn)
	appendDetail("make", metadata.Make)
	appendDetail("model", metadata.Model)
	appendDetail("VIN", metadata.VIN)
	appendDetail("serial number", metadata.SerialNumber)
	appendDetail("IMEI", metadata.IMEI)
	appendDetail("installed on", metadata.InstalledOn)
	appendDetail("warranty expires", metadata.WarrantyExpiresOn)
	appendDetail("next service", metadata.NextServiceDue)
	appendDetail("tax expires", metadata.TaxExpires)
	appendDetail("inspection due", metadata.InspectionDue)
	appendDetail("bicycle kind", metadata.BicycleKind)
	return fmt.Sprintf("Add asset %q with %s?", request.Name, strings.Join(details, "; "))
}

func assetValidationQuestion(err error) string {
	message := err.Error()
	switch {
	case strings.Contains(message, `required field "make"`), strings.Contains(message, "missing required field: make"):
		return "What is the vehicle's make? Vehicle metadata needs both make and model."
	case strings.Contains(message, `required field "model"`), strings.Contains(message, "missing required field: model"):
		return "What is the vehicle's model? Vehicle metadata needs both make and model."
	case strings.Contains(message, "yearOfBuild"):
		return "What is the correct build or manufacture year?"
	default:
		return "I couldn't validate that asset: " + message + ". Please correct the metadata and try again."
	}
}

func executeList(service contract4assetus.ConvoService, ctx convoruntime.ContextWithUser, spaceID coretypes.SpaceID, _ map[string]any) (result convomodel.ActionResult, err error) {
	response, err := service.ListAssets(ctx, string(spaceID))
	if err != nil {
		return result, err
	}
	if len(response) == 0 {
		result.Summary = "You have no assets in this space yet."
		return result, nil
	}
	lines := make([]string, 0, len(response))
	for _, item := range response {
		lines = append(lines, fmt.Sprintf("• %s (%s)", item.Name, item.Category))
	}
	sort.Strings(lines)
	result.Summary = "Your assets:\n" + strings.Join(lines, "\n")
	result.Data = response
	return result, nil
}

func resolveRemove(service contract4assetus.ConvoService, ctx convoruntime.ContextWithUser, spaceID coretypes.SpaceID, args map[string]any) (map[string]any, string, error) {
	if assetID, _ := args["assetID"].(string); assetID != "" {
		return args, "Remove this asset?", nil
	}
	name, _ := args["name"].(string)
	if name == "" {
		return nil, "", convoruntime.ClarificationError{Question: "Which asset should I remove?"}
	}
	response, err := service.ListAssets(ctx, string(spaceID))
	if err != nil {
		return nil, "", err
	}
	var matchedIDs, matchedNames []string
	needle := strings.ToLower(name)
	for _, item := range response {
		if strings.Contains(strings.ToLower(item.Name), needle) {
			matchedIDs = append(matchedIDs, item.ID)
			matchedNames = append(matchedNames, item.Name)
		}
	}
	switch len(matchedIDs) {
	case 0:
		return nil, "", convoruntime.ClarificationError{Question: fmt.Sprintf("I could not find an asset matching %q.", name)}
	case 1:
		resolved := map[string]any{"assetID": matchedIDs[0], "name": matchedNames[0]}
		return resolved, fmt.Sprintf("Remove asset %q?", matchedNames[0]), nil
	default:
		sort.Strings(matchedNames)
		return nil, "", convoruntime.ClarificationError{
			Question: fmt.Sprintf("Multiple assets match %q: %s. Which one?", name, strings.Join(matchedNames, ", ")),
		}
	}
}

func executeRemove(service contract4assetus.ConvoService, ctx convoruntime.ContextWithUser, spaceID coretypes.SpaceID, args map[string]any) (result convomodel.ActionResult, err error) {
	assetID, _ := args["assetID"].(string)
	if assetID == "" {
		return result, convoruntime.ClarificationError{Question: "Which asset should I remove?"}
	}
	if err = service.ArchiveAsset(ctx, string(spaceID), assetID); err != nil {
		return result, err
	}
	name, _ := args["name"].(string)
	if name == "" {
		name = assetID
	}
	result.Summary = fmt.Sprintf("Removed asset %q.", name)
	return result, nil
}
