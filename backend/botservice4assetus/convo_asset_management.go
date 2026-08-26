package botservice4assetus

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/contract4assetus"
	"github.com/sneat-co/assetus/backend/dbo4assetus"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/assetus/backend/extras4assetus"
	"github.com/sneat-co/assetus/backend/facade4assetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/sneat-co/sneat-ext-contracts/contactus/contract4contactus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-go-core/geo"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/strongo/validation"
)

const (
	// Keep the legacy key so assignments written by the guided bot remain
	// readable. New application code owns the format; hosts only wire services.
	assetContactRoleFieldPrefix = "_sneatbot_contact_role_"
	customFieldLanguageID       = "und"
)

// GetAsset returns the rich presentation-safe view of one asset.
func (Service) GetAsset(ctx context.Context, spaceID, assetID string) (contract4assetus.Asset, error) {
	userCtx, err := contextWithUser(ctx)
	if err != nil {
		return contract4assetus.Asset{}, err
	}
	response, err := facade4assetus.GetAsset(userCtx, dto4assetus.GetAssetRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: coretypes.SpaceID(spaceID)},
		AssetID:      strings.TrimSpace(assetID),
	})
	if err != nil {
		return contract4assetus.Asset{}, err
	}
	return toContractAsset(response.ID, response.Asset)
}

// PreviewUpdateAsset validates an update and returns its projected result
// without persisting anything.
func (s Service) PreviewUpdateAsset(ctx context.Context, request contract4assetus.UpdateAssetRequest) (contract4assetus.Asset, error) {
	_, _, projected, err := s.prepareUpdate(ctx, request)
	return projected, err
}

// UpdateAsset applies a validated partial update through the Assetus facade.
func (s Service) UpdateAsset(ctx context.Context, request contract4assetus.UpdateAssetRequest) (contract4assetus.Asset, error) {
	userCtx, dto, _, err := s.prepareUpdate(ctx, request)
	if err != nil {
		return contract4assetus.Asset{}, err
	}
	response, err := facade4assetus.UpdateAsset(userCtx, dto)
	if err != nil {
		return contract4assetus.Asset{}, err
	}
	return toContractAsset(response.ID, response.Asset)
}

func (Service) prepareUpdate(
	ctx context.Context,
	request contract4assetus.UpdateAssetRequest,
) (facade.ContextWithUser, dto4assetus.UpdateAssetRequest, contract4assetus.Asset, error) {
	userCtx, err := contextWithUser(ctx)
	if err != nil {
		return nil, dto4assetus.UpdateAssetRequest{}, contract4assetus.Asset{}, err
	}
	if !hasAssetPatch(request.Patch) {
		return nil, dto4assetus.UpdateAssetRequest{}, contract4assetus.Asset{},
			validation.NewErrRequestIsMissingRequiredField("patch")
	}
	response, err := facade4assetus.GetAsset(userCtx, dto4assetus.GetAssetRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: coretypes.SpaceID(request.SpaceID)},
		AssetID:      strings.TrimSpace(request.AssetID),
	})
	if err != nil {
		return nil, dto4assetus.UpdateAssetRequest{}, contract4assetus.Asset{}, err
	}
	updated := cloneAsset(response.Asset)
	if updated.Condition == "" {
		updated.Condition = const4assetus.ConditionGood
	}
	if err = applyAssetPatch(updated, request.Patch); err != nil {
		return nil, dto4assetus.UpdateAssetRequest{}, contract4assetus.Asset{}, err
	}
	dto := updateAssetDTO(request.SpaceID, request.AssetID, updated)
	if err = validateUpdateAssetDTO(dto, updated); err != nil {
		return nil, dto4assetus.UpdateAssetRequest{}, contract4assetus.Asset{}, err
	}
	projected, err := toContractAsset(request.AssetID, updated)
	if err != nil {
		return nil, dto4assetus.UpdateAssetRequest{}, contract4assetus.Asset{}, err
	}
	return userCtx, dto, projected, nil
}

func validateUpdateAssetDTO(dto dto4assetus.UpdateAssetRequest, asset *dbo4assetus.AssetDbo) error {
	if err := dto.Validate(); err != nil {
		return err
	}
	return asset.AssetBase.Validate()
}

func hasAssetPatch(patch contract4assetus.AssetPatch) bool {
	return patch.Name != nil || patch.Description != nil || patch.Condition != nil ||
		patch.Notes != nil || patch.Type != nil || patch.CountryID != nil ||
		patch.YearOfBuild != nil || patch.Identifier != nil || patch.IssuedBy != nil ||
		patch.IssuedOn != nil || patch.EffectiveFrom != nil || patch.ExpiresOn != nil ||
		patch.Make != nil || patch.Model != nil || patch.VIN != nil ||
		patch.SerialNumber != nil || patch.IMEI != nil || patch.InstalledOn != nil ||
		patch.WarrantyExpiresOn != nil || patch.NextServiceDue != nil ||
		patch.TaxExpires != nil || patch.InspectionDue != nil || patch.BicycleKind != nil
}

func applyAssetPatch(asset *dbo4assetus.AssetDbo, patch contract4assetus.AssetPatch) error {
	if patch.Name != nil {
		asset.Name = strings.TrimSpace(*patch.Name)
	}
	if patch.Description != nil {
		asset.Description = strings.TrimSpace(*patch.Description)
	}
	if patch.Condition != nil {
		asset.Condition = const4assetus.Condition(strings.TrimSpace(*patch.Condition))
	}
	if patch.Notes != nil {
		asset.Notes = strings.TrimSpace(*patch.Notes)
	}
	if patch.Type != nil {
		asset.Type = const4assetus.Type(strings.TrimSpace(*patch.Type))
	}
	if patch.CountryID != nil {
		asset.CountryID = geo.CountryAlpha2(strings.ToUpper(strings.TrimSpace(*patch.CountryID)))
	}
	if patch.YearOfBuild != nil {
		year := *patch.YearOfBuild
		if year == 0 {
			asset.YearOfBuild = nil
		} else {
			if year < 0 || year > time.Now().Year()+1 {
				return validation.NewErrBadRecordFieldValue("yearOfBuild", "must be a valid year no later than next year")
			}
			asset.YearOfBuild = &year
		}
	}
	if err := validateTypedPatch(asset.Category, patch); err != nil {
		return err
	}
	return applyTypedPatch(asset, patch)
}

func validateTypedPatch(category const4assetus.Category, patch contract4assetus.AssetPatch) error {
	unsupported := false
	switch category {
	case const4assetus.CategoryDocument:
		unsupported = anyPointerPresent(
			patch.Make, patch.Model, patch.VIN, patch.SerialNumber, patch.IMEI,
			patch.InstalledOn, patch.WarrantyExpiresOn, patch.NextServiceDue,
			patch.TaxExpires, patch.InspectionDue, patch.BicycleKind,
		)
	case const4assetus.CategoryVehicles:
		unsupported = anyPointerPresent(
			patch.IssuedBy, patch.IssuedOn, patch.EffectiveFrom, patch.ExpiresOn,
			patch.SerialNumber, patch.IMEI, patch.InstalledOn, patch.BicycleKind,
		)
	case const4assetus.CategoryElectronics:
		unsupported = anyPointerPresent(
			patch.Identifier, patch.IssuedBy, patch.IssuedOn, patch.EffectiveFrom,
			patch.ExpiresOn, patch.VIN, patch.InstalledOn, patch.NextServiceDue,
			patch.TaxExpires, patch.InspectionDue, patch.BicycleKind,
		)
	case const4assetus.CategoryAppliances:
		unsupported = anyPointerPresent(
			patch.Identifier, patch.IssuedBy, patch.IssuedOn, patch.EffectiveFrom,
			patch.ExpiresOn, patch.VIN, patch.IMEI, patch.TaxExpires,
			patch.InspectionDue, patch.BicycleKind,
		)
	case const4assetus.CategorySportsEquipment:
		unsupported = anyPointerPresent(
			patch.IssuedBy, patch.IssuedOn, patch.EffectiveFrom, patch.ExpiresOn,
			patch.VIN, patch.SerialNumber, patch.IMEI, patch.InstalledOn,
			patch.WarrantyExpiresOn, patch.NextServiceDue, patch.TaxExpires,
			patch.InspectionDue,
		)
	default:
		unsupported = anyPointerPresent(
			patch.Identifier, patch.IssuedBy, patch.IssuedOn, patch.EffectiveFrom,
			patch.ExpiresOn, patch.Make, patch.Model, patch.VIN, patch.SerialNumber,
			patch.IMEI, patch.InstalledOn, patch.WarrantyExpiresOn,
			patch.NextServiceDue, patch.TaxExpires, patch.InspectionDue,
			patch.BicycleKind,
		)
	}
	if unsupported {
		return validation.NewErrBadRecordFieldValue(
			"patch", "contains fields not supported by category "+string(category),
		)
	}
	return nil
}

func anyPointerPresent(values ...*string) bool {
	for _, value := range values {
		if value != nil {
			return true
		}
	}
	return false
}

func applyTypedPatch(asset *dbo4assetus.AssetDbo, patch contract4assetus.AssetPatch) error {
	switch asset.Category {
	case const4assetus.CategoryDocument:
		if !anyPointerPresent(
			patch.Identifier, patch.IssuedBy, patch.IssuedOn, patch.EffectiveFrom,
			patch.ExpiresOn, patch.Type, patch.CountryID,
		) {
			return nil
		}
		value, err := documentExtra(asset)
		if err != nil {
			return err
		}
		if patch.Type != nil {
			value.DocType = asset.Type
		}
		if patch.Identifier != nil {
			value.Number = strings.TrimSpace(*patch.Identifier)
			value.RegNumber = ""
		}
		if patch.CountryID != nil {
			value.CountryID = asset.CountryID
		}
		setTrimmed(&value.IssuedBy, patch.IssuedBy)
		setTrimmed(&value.IssuedOn, patch.IssuedOn)
		setTrimmed(&value.EffectiveFrom, patch.EffectiveFrom)
		setTrimmed(&value.ExpiresOn, patch.ExpiresOn)
		return asset.SetExtra(extras4assetus.AssetExtraTypeDocument, value)
	case const4assetus.CategoryVehicles:
		if !anyPointerPresent(
			patch.Identifier, patch.Make, patch.Model, patch.VIN,
			patch.WarrantyExpiresOn, patch.NextServiceDue, patch.TaxExpires,
			patch.InspectionDue,
		) {
			return nil
		}
		value, err := vehicleExtra(asset)
		if err != nil {
			return err
		}
		setTrimmed(&value.RegNumber, patch.Identifier)
		setTrimmed(&value.Make, patch.Make)
		setTrimmed(&value.Model, patch.Model)
		setTrimmed(&value.Vin, patch.VIN)
		setTrimmed(&value.WarrantyExpiresOn, patch.WarrantyExpiresOn)
		setTrimmed(&value.NextServiceDue, patch.NextServiceDue)
		setTrimmed(&value.TaxExpires, patch.TaxExpires)
		setTrimmed(&value.NctExpires, patch.InspectionDue)
		return asset.SetExtra(extras4assetus.AssetExtraTypeVehicle, value)
	case const4assetus.CategoryElectronics:
		if !anyPointerPresent(
			patch.Make, patch.Model, patch.SerialNumber, patch.IMEI,
			patch.WarrantyExpiresOn,
		) {
			return nil
		}
		value, err := electronicsExtra(asset)
		if err != nil {
			return err
		}
		setTrimmed(&value.Make, patch.Make)
		setTrimmed(&value.Model, patch.Model)
		setTrimmed(&value.SerialNumber, patch.SerialNumber)
		setTrimmed(&value.Imei, patch.IMEI)
		setTrimmed(&value.WarrantyExpiresOn, patch.WarrantyExpiresOn)
		return asset.SetExtra(extras4assetus.AssetExtraTypeElectronics, value)
	case const4assetus.CategoryAppliances:
		if !anyPointerPresent(
			patch.Make, patch.Model, patch.SerialNumber, patch.InstalledOn,
			patch.WarrantyExpiresOn, patch.NextServiceDue,
		) {
			return nil
		}
		value, err := applianceExtra(asset)
		if err != nil {
			return err
		}
		setTrimmed(&value.Make, patch.Make)
		setTrimmed(&value.Model, patch.Model)
		setTrimmed(&value.SerialNumber, patch.SerialNumber)
		setTrimmed(&value.InstalledOn, patch.InstalledOn)
		setTrimmed(&value.WarrantyExpiresOn, patch.WarrantyExpiresOn)
		setTrimmed(&value.NextServiceDue, patch.NextServiceDue)
		return asset.SetExtra(extras4assetus.AssetExtraTypeAppliance, value)
	case const4assetus.CategorySportsEquipment:
		if !anyPointerPresent(patch.Make, patch.Model, patch.Identifier, patch.BicycleKind) {
			return nil
		}
		value, err := sportsExtra(asset)
		if err != nil {
			return err
		}
		setTrimmed(&value.Make, patch.Make)
		setTrimmed(&value.Model, patch.Model)
		setTrimmed(&value.FrameNumber, patch.Identifier)
		if patch.BicycleKind != nil {
			value.BicycleKind = extras4assetus.BicycleKind(strings.TrimSpace(*patch.BicycleKind))
		}
		return asset.SetExtra(extras4assetus.AssetExtraTypeSportsEquipment, value)
	default:
		return nil
	}
}

func setTrimmed(target *string, value *string) {
	if value != nil {
		*target = strings.TrimSpace(*value)
	}
}

func documentExtra(asset *dbo4assetus.AssetDbo) (*extras4assetus.AssetDocumentExtra, error) {
	if asset.ExtraType == "" {
		return &extras4assetus.AssetDocumentExtra{}, nil
	}
	value, err := asset.GetExtraData()
	if err != nil {
		return nil, err
	}
	typed, ok := value.(*extras4assetus.AssetDocumentExtra)
	if !ok {
		return nil, fmt.Errorf("asset extra is %T, want document", value)
	}
	return typed, nil
}

func vehicleExtra(asset *dbo4assetus.AssetDbo) (*extras4assetus.AssetVehicleExtra, error) {
	if asset.ExtraType == "" {
		return &extras4assetus.AssetVehicleExtra{}, nil
	}
	value, err := asset.GetExtraData()
	if err != nil {
		return nil, err
	}
	typed, ok := value.(*extras4assetus.AssetVehicleExtra)
	if !ok {
		return nil, fmt.Errorf("asset extra is %T, want vehicle", value)
	}
	return typed, nil
}

func electronicsExtra(asset *dbo4assetus.AssetDbo) (*extras4assetus.AssetElectronicsExtra, error) {
	if asset.ExtraType == "" {
		return &extras4assetus.AssetElectronicsExtra{}, nil
	}
	value, err := asset.GetExtraData()
	if err != nil {
		return nil, err
	}
	typed, ok := value.(*extras4assetus.AssetElectronicsExtra)
	if !ok {
		return nil, fmt.Errorf("asset extra is %T, want electronics", value)
	}
	return typed, nil
}

func applianceExtra(asset *dbo4assetus.AssetDbo) (*extras4assetus.AssetApplianceExtra, error) {
	if asset.ExtraType == "" {
		return &extras4assetus.AssetApplianceExtra{}, nil
	}
	value, err := asset.GetExtraData()
	if err != nil {
		return nil, err
	}
	typed, ok := value.(*extras4assetus.AssetApplianceExtra)
	if !ok {
		return nil, fmt.Errorf("asset extra is %T, want appliance", value)
	}
	return typed, nil
}

func sportsExtra(asset *dbo4assetus.AssetDbo) (*extras4assetus.AssetSportsEquipmentExtra, error) {
	if asset.ExtraType == "" {
		return &extras4assetus.AssetSportsEquipmentExtra{}, nil
	}
	value, err := asset.GetExtraData()
	if err != nil {
		return nil, err
	}
	typed, ok := value.(*extras4assetus.AssetSportsEquipmentExtra)
	if !ok {
		return nil, fmt.Errorf("asset extra is %T, want sports equipment", value)
	}
	return typed, nil
}

func updateAssetDTO(spaceID, assetID string, asset *dbo4assetus.AssetDbo) dto4assetus.UpdateAssetRequest {
	return dto4assetus.UpdateAssetRequest{
		SpaceRequest:           dto4spaceus.SpaceRequest{SpaceID: coretypes.SpaceID(spaceID)},
		AssetID:                strings.TrimSpace(assetID),
		Name:                   asset.Name,
		Description:            asset.Description,
		Category:               asset.Category,
		Condition:              asset.Condition,
		Visibility:             asset.Visibility,
		AcquisitionDate:        asset.AcquisitionDate,
		Location:               asset.Location,
		Notes:                  asset.Notes,
		Tags:                   asset.Tags,
		PurchasePrice:          asset.PurchasePrice,
		EstimatedValue:         asset.EstimatedValue,
		Type:                   asset.Type,
		Possession:             asset.Possession,
		CountryID:              asset.CountryID,
		ParentCategoryID:       asset.ParentCategoryID,
		YearOfBuild:            asset.YearOfBuild,
		IsRequest:              asset.IsRequest,
		Geo:                    asset.Geo,
		AssetDates:             asset.AssetDates,
		WithCustomFields:       asset.WithCustomFields,
		Totals:                 asset.Totals,
		CanHaveIncome:          asset.CanHaveIncome,
		CanHaveExpense:         asset.CanHaveExpense,
		FinancialDirection:     asset.FinancialDirection,
		Liabilities:            asset.Liabilities,
		NotUsedServiceTypes:    asset.NotUsedServiceTypes,
		WithAssetRelationships: asset.WithAssetRelationships,
		WithExtraField:         asset.WithExtraField,
	}
}

func cloneAsset(asset *dbo4assetus.AssetDbo) *dbo4assetus.AssetDbo {
	if asset == nil {
		return nil
	}
	cloned := *asset
	cloned.Tags = append([]string(nil), asset.Tags...)
	cloned.MemberIDs = append([]string(nil), asset.MemberIDs...)
	cloned.MembersInfo = append([]dbo4assetus.TitledRecord(nil), asset.MembersInfo...)
	cloned.WithCustomFields = cloneCustomFields(asset.WithCustomFields)
	return &cloned
}

func cloneCustomFields(fields dbmodels.WithCustomFields) dbmodels.WithCustomFields {
	cloned := dbmodels.WithCustomFields{
		FieldsInt:    cloneMap(fields.FieldsInt),
		FieldsDate:   cloneMap(fields.FieldsDate),
		FieldsAmount: cloneMap(fields.FieldsAmount),
	}
	if fields.FieldsStr != nil {
		cloned.FieldsStr = make(map[string]dbmodels.ByLang, len(fields.FieldsStr))
		for key, byLang := range fields.FieldsStr {
			cloned.FieldsStr[key] = cloneMap(byLang)
		}
	}
	return cloned
}

func cloneMap[K comparable, V any](source map[K]V) map[K]V {
	if source == nil {
		return nil
	}
	cloned := make(map[K]V, len(source))
	for key, value := range source {
		cloned[key] = value
	}
	return cloned
}

// ListAssignableContacts returns contacts authorized by the injected Contactus
// application service.
func (s Service) ListAssignableContacts(ctx context.Context, spaceID string) ([]contract4assetus.Contact, error) {
	if s.contacts == nil {
		return nil, fmt.Errorf("assetus contact service is not configured")
	}
	contacts, err := s.contacts.ListContacts(ctx, spaceID)
	if err != nil {
		return nil, err
	}
	result := make([]contract4assetus.Contact, 0, len(contacts))
	for _, contact := range contacts {
		result = append(result, contract4assetus.Contact{
			ID: contact.ID, Name: contact.Name,
		})
	}
	sort.Slice(result, func(i, j int) bool {
		return strings.ToLower(result[i].Name) < strings.ToLower(result[j].Name)
	})
	return result, nil
}

// PreviewAssignContact validates an assignment without persistence.
func (s Service) PreviewAssignContact(ctx context.Context, request contract4assetus.AssignContactRequest) (contract4assetus.Asset, error) {
	_, _, projected, err := s.prepareAssignContact(ctx, request)
	return projected, err
}

// AssignContact persists an Assetus-owned contact-role assignment.
func (s Service) AssignContact(ctx context.Context, request contract4assetus.AssignContactRequest) (contract4assetus.Asset, error) {
	userCtx, dto, _, err := s.prepareAssignContact(ctx, request)
	if err != nil {
		return contract4assetus.Asset{}, err
	}
	response, err := facade4assetus.UpdateAsset(userCtx, dto)
	if err != nil {
		return contract4assetus.Asset{}, err
	}
	return toContractAsset(response.ID, response.Asset)
}

func (s Service) prepareAssignContact(
	ctx context.Context,
	request contract4assetus.AssignContactRequest,
) (facade.ContextWithUser, dto4assetus.UpdateAssetRequest, contract4assetus.Asset, error) {
	userCtx, asset, err := s.loadMutableAsset(ctx, request.SpaceID, request.AssetID)
	if err != nil {
		return nil, dto4assetus.UpdateAssetRequest{}, contract4assetus.Asset{}, err
	}
	contact, err := s.resolveContact(ctx, request.SpaceID, request.ContactID)
	if err != nil {
		return nil, dto4assetus.UpdateAssetRequest{}, contract4assetus.Asset{}, err
	}
	if err = contract4assetus.ValidateContactRole(
		string(asset.Category), string(asset.Type), request.Role,
	); err != nil {
		return nil, dto4assetus.UpdateAssetRequest{}, contract4assetus.Asset{}, err
	}
	addAssetMember(asset, contact.ID, contact.Name)
	addAssetRole(asset, contact.ID, strings.TrimSpace(request.Role))
	dto := updateAssetDTO(request.SpaceID, request.AssetID, asset)
	if err = validateUpdateAssetDTO(dto, asset); err != nil {
		return nil, dto4assetus.UpdateAssetRequest{}, contract4assetus.Asset{}, err
	}
	projected, err := toContractAsset(request.AssetID, asset)
	return userCtx, dto, projected, err
}

// PreviewUnassignContact validates a removal without persistence.
func (s Service) PreviewUnassignContact(ctx context.Context, request contract4assetus.UnassignContactRequest) (contract4assetus.Asset, error) {
	_, _, projected, err := s.prepareUnassignContact(ctx, request)
	return projected, err
}

// UnassignContact removes one contact-role assignment.
func (s Service) UnassignContact(ctx context.Context, request contract4assetus.UnassignContactRequest) (contract4assetus.Asset, error) {
	userCtx, dto, _, err := s.prepareUnassignContact(ctx, request)
	if err != nil {
		return contract4assetus.Asset{}, err
	}
	response, err := facade4assetus.UpdateAsset(userCtx, dto)
	if err != nil {
		return contract4assetus.Asset{}, err
	}
	return toContractAsset(response.ID, response.Asset)
}

func (s Service) prepareUnassignContact(
	ctx context.Context,
	request contract4assetus.UnassignContactRequest,
) (facade.ContextWithUser, dto4assetus.UpdateAssetRequest, contract4assetus.Asset, error) {
	userCtx, asset, err := s.loadMutableAsset(ctx, request.SpaceID, request.AssetID)
	if err != nil {
		return nil, dto4assetus.UpdateAssetRequest{}, contract4assetus.Asset{}, err
	}
	contactID := strings.TrimSpace(request.ContactID)
	role := strings.TrimSpace(request.Role)
	if contactID == "" || role == "" {
		return nil, dto4assetus.UpdateAssetRequest{}, contract4assetus.Asset{},
			validation.NewErrRequestIsMissingRequiredField("contactID or role")
	}
	storedRoles := assetRoleValues(asset.WithCustomFields, contactID)
	if role == "linked" && len(storedRoles) == 0 && contains(asset.MemberIDs, contactID) {
		removeAssetMember(asset, contactID)
	} else {
		if !contains(storedRoles, role) {
			return nil, dto4assetus.UpdateAssetRequest{}, contract4assetus.Asset{},
				fmt.Errorf("contact %q is not assigned as %q", contactID, role)
		}
		remaining := removeString(storedRoles, role)
		setAssetRoleValues(&asset.WithCustomFields, contactID, remaining)
		if len(remaining) == 0 {
			removeAssetMember(asset, contactID)
		}
	}
	dto := updateAssetDTO(request.SpaceID, request.AssetID, asset)
	if err = validateUpdateAssetDTO(dto, asset); err != nil {
		return nil, dto4assetus.UpdateAssetRequest{}, contract4assetus.Asset{}, err
	}
	projected, err := toContractAsset(request.AssetID, asset)
	return userCtx, dto, projected, err
}

func (s Service) loadMutableAsset(
	ctx context.Context,
	spaceID, assetID string,
) (facade.ContextWithUser, *dbo4assetus.AssetDbo, error) {
	userCtx, err := contextWithUser(ctx)
	if err != nil {
		return nil, nil, err
	}
	response, err := facade4assetus.GetAsset(userCtx, dto4assetus.GetAssetRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: coretypes.SpaceID(spaceID)},
		AssetID:      strings.TrimSpace(assetID),
	})
	if err != nil {
		return nil, nil, err
	}
	asset := cloneAsset(response.Asset)
	if asset.Condition == "" {
		asset.Condition = const4assetus.ConditionGood
	}
	return userCtx, asset, nil
}

func (s Service) resolveContact(ctx context.Context, spaceID, contactID string) (contract4contactus.Contact, error) {
	if s.contacts == nil {
		return contract4contactus.Contact{}, fmt.Errorf("assetus contact service is not configured")
	}
	contacts, err := s.contacts.ListContacts(ctx, spaceID)
	if err != nil {
		return contract4contactus.Contact{}, err
	}
	for _, contact := range contacts {
		if contact.ID == contactID {
			return contact, nil
		}
	}
	return contract4contactus.Contact{}, fmt.Errorf(
		"contact %q is not assignable in space %q", contactID, spaceID,
	)
}

func toContractAsset(id string, asset *dbo4assetus.AssetDbo) (contract4assetus.Asset, error) {
	if asset == nil {
		return contract4assetus.Asset{}, fmt.Errorf("asset %q has no data", id)
	}
	result := contract4assetus.Asset{
		ID:          id,
		Name:        asset.Name,
		Description: asset.Description,
		Category:    string(asset.Category),
		Type:        string(asset.Type),
		Condition:   string(asset.Condition),
		Notes:       asset.Notes,
		Metadata: contract4assetus.AssetMetadata{
			Type:        string(asset.Type),
			Description: asset.Description,
			Condition:   string(asset.Condition),
			Notes:       asset.Notes,
			CountryID:   string(asset.CountryID),
			YearOfBuild: valueOrZero(asset.YearOfBuild),
		},
		Assignments: assetAssignments(asset),
	}
	if asset.ExtraType == "" {
		return result, nil
	}
	value, err := asset.GetExtraData()
	if err != nil {
		return contract4assetus.Asset{}, err
	}
	switch typed := value.(type) {
	case *extras4assetus.AssetDocumentExtra:
		result.Metadata.Identifier = typed.Number
		if result.Metadata.Identifier == "" {
			result.Metadata.Identifier = typed.RegNumber
		}
		result.Metadata.CountryID = string(typed.CountryID)
		result.Metadata.IssuedBy = typed.IssuedBy
		result.Metadata.IssuedOn = typed.IssuedOn
		result.Metadata.EffectiveFrom = typed.EffectiveFrom
		result.Metadata.ExpiresOn = typed.ExpiresOn
	case *extras4assetus.AssetVehicleExtra:
		result.Metadata.Identifier = typed.RegNumber
		result.Metadata.Make = typed.Make
		result.Metadata.Model = typed.Model
		result.Metadata.VIN = typed.Vin
		result.Metadata.WarrantyExpiresOn = typed.WarrantyExpiresOn
		result.Metadata.NextServiceDue = typed.NextServiceDue
		result.Metadata.TaxExpires = typed.TaxExpires
		result.Metadata.InspectionDue = typed.NctExpires
	case *extras4assetus.AssetElectronicsExtra:
		result.Metadata.Make = typed.Make
		result.Metadata.Model = typed.Model
		result.Metadata.SerialNumber = typed.SerialNumber
		result.Metadata.IMEI = typed.Imei
		result.Metadata.WarrantyExpiresOn = typed.WarrantyExpiresOn
	case *extras4assetus.AssetApplianceExtra:
		result.Metadata.Make = typed.Make
		result.Metadata.Model = typed.Model
		result.Metadata.SerialNumber = typed.SerialNumber
		result.Metadata.InstalledOn = typed.InstalledOn
		result.Metadata.WarrantyExpiresOn = typed.WarrantyExpiresOn
		result.Metadata.NextServiceDue = typed.NextServiceDue
	case *extras4assetus.AssetSportsEquipmentExtra:
		result.Metadata.Make = typed.Make
		result.Metadata.Model = typed.Model
		result.Metadata.Identifier = typed.FrameNumber
		result.Metadata.BicycleKind = string(typed.BicycleKind)
	}
	return result, nil
}

func valueOrZero(value *int) int {
	if value == nil {
		return 0
	}
	return *value
}

func assetAssignments(asset *dbo4assetus.AssetDbo) []contract4assetus.ContactAssignment {
	names := make(map[string]string, len(asset.MembersInfo))
	for _, member := range asset.MembersInfo {
		names[member.ID] = member.Title
	}
	var result []contract4assetus.ContactAssignment
	for _, contactID := range asset.MemberIDs {
		roles := assetRoleValues(asset.WithCustomFields, contactID)
		if len(roles) == 0 {
			roles = []string{"linked"}
		}
		displayName := names[contactID]
		if displayName == "" {
			displayName = contactID
		}
		for _, role := range roles {
			result = append(result, contract4assetus.ContactAssignment{
				ContactID: contactID, DisplayName: displayName, Role: role,
			})
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].DisplayName == result[j].DisplayName {
			return result[i].Role < result[j].Role
		}
		return strings.ToLower(result[i].DisplayName) < strings.ToLower(result[j].DisplayName)
	})
	return result
}

func addAssetMember(asset *dbo4assetus.AssetDbo, contactID, displayName string) {
	if !contains(asset.MemberIDs, contactID) {
		asset.MemberIDs = append(asset.MemberIDs, contactID)
	}
	for i := range asset.MembersInfo {
		if asset.MembersInfo[i].ID == contactID {
			asset.MembersInfo[i].Title = displayName
			return
		}
	}
	asset.MembersInfo = append(asset.MembersInfo, dbo4assetus.TitledRecord{
		ID: contactID, Title: displayName,
	})
}

func removeAssetMember(asset *dbo4assetus.AssetDbo, contactID string) {
	asset.MemberIDs = removeString(asset.MemberIDs, contactID)
	kept := asset.MembersInfo[:0]
	for _, member := range asset.MembersInfo {
		if member.ID != contactID {
			kept = append(kept, member)
		}
	}
	asset.MembersInfo = kept
}

func addAssetRole(asset *dbo4assetus.AssetDbo, contactID, role string) {
	roles := assetRoleValues(asset.WithCustomFields, contactID)
	if !contains(roles, role) {
		roles = append(roles, role)
	}
	setAssetRoleValues(&asset.WithCustomFields, contactID, roles)
}

func assetRoleValues(fields dbmodels.WithCustomFields, contactID string) []string {
	if fields.FieldsStr == nil {
		return nil
	}
	value := fields.FieldsStr[assetContactRoleFieldPrefix+contactID][customFieldLanguageID]
	if value == "" {
		return nil
	}
	return strings.Split(value, ",")
}

func setAssetRoleValues(fields *dbmodels.WithCustomFields, contactID string, roles []string) {
	key := assetContactRoleFieldPrefix + contactID
	if len(roles) == 0 {
		if fields.FieldsStr != nil {
			delete(fields.FieldsStr, key)
		}
		return
	}
	sort.Strings(roles)
	if fields.FieldsStr == nil {
		fields.FieldsStr = make(map[string]dbmodels.ByLang)
	}
	fields.FieldsStr[key] = dbmodels.ByLang{customFieldLanguageID: strings.Join(roles, ",")}
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func removeString(values []string, target string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if value != target {
			result = append(result, value)
		}
	}
	return result
}
