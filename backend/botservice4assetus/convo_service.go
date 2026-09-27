// Package botservice4assetus adapts the Assetus application facades to the
// persistence-free conversational client contract.
package botservice4assetus

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/contract4assetus"
	"github.com/sneat-co/assetus/backend/dbo4assetus"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/assetus/backend/extras4assetus"
	"github.com/sneat-co/assetus/backend/facade4assetus"
	"github.com/sneat-co/sneat-core-modules/core/extra"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/sneat-co/sneat-ext-contracts/contactus/contract4contactus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-go-core/geo"
	"github.com/strongo/validation"
)

// Service implements the Assetus conversational client contract using the
// existing membership-gated application facades.
type Service struct {
	contacts contract4contactus.ConvoService
}

// New returns the default Assetus conversational service implementation.
func New(contactServices ...contract4contactus.ConvoService) contract4assetus.ConvoService {
	var contacts contract4contactus.ConvoService
	if len(contactServices) > 0 {
		contacts = contactServices[0]
	}
	return Service{contacts: contacts}
}

func contextWithUser(ctx context.Context) (facade.ContextWithUser, error) {
	userCtx, ok := ctx.(facade.ContextWithUser)
	if !ok {
		return nil, fmt.Errorf("assetus conversational service requires a user context")
	}
	return userCtx, nil
}

// ValidateCreateAsset validates and maps a conversational request without
// performing authorization checks or persistence.
func (Service) ValidateCreateAsset(request contract4assetus.CreateAssetRequest) error {
	dto, err := newCreateAssetDTO(request)
	if err != nil {
		return err
	}
	return validateCreateAssetDTO(dto)
}

func validateCreateAssetDTO(dto dto4assetus.CreateAssetRequest) error {
	if err := dto.Validate(); err != nil {
		return err
	}
	asset := dbo4assetus.AssetBase{
		Name:           dto.Name,
		Description:    dto.Description,
		Category:       dto.Category,
		Condition:      dto.Condition,
		Status:         const4assetus.StatusActive,
		Visibility:     const4assetus.VisibilityPrivate,
		Notes:          dto.Notes,
		CountryID:      dto.CountryID,
		Type:           dto.Type,
		YearOfBuild:    dto.YearOfBuild,
		WithExtraField: dto.WithExtraField,
	}
	return asset.Validate()
}

// CreateAsset creates an Assetus asset through the application facade.
func (Service) CreateAsset(ctx context.Context, request contract4assetus.CreateAssetRequest) (contract4assetus.Asset, error) {
	userCtx, err := contextWithUser(ctx)
	if err != nil {
		return contract4assetus.Asset{}, err
	}
	dto, err := newCreateAssetDTO(request)
	if err != nil {
		return contract4assetus.Asset{}, err
	}
	if err = validateCreateAssetDTO(dto); err != nil {
		return contract4assetus.Asset{}, err
	}
	response, err := facade4assetus.CreateAsset(userCtx, dto)
	if err != nil {
		return contract4assetus.Asset{}, err
	}
	return toContractAsset(response.ID, response.Asset)
}

func newCreateAssetDTO(request contract4assetus.CreateAssetRequest) (dto4assetus.CreateAssetRequest, error) {
	metadata := request.Metadata
	dto := dto4assetus.CreateAssetRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: coretypes.SpaceID(request.SpaceID)},
		Name:         strings.TrimSpace(request.Name),
		Description:  strings.TrimSpace(metadata.Description),
		Category:     const4assetus.Category(strings.TrimSpace(request.Category)),
		Condition:    const4assetus.Condition(strings.TrimSpace(metadata.Condition)),
		Notes:        strings.TrimSpace(metadata.Notes),
		Type:         const4assetus.Type(strings.TrimSpace(metadata.Type)),
		CountryID:    geo.CountryAlpha2(strings.ToUpper(strings.TrimSpace(metadata.CountryID))),
	}
	if metadata.YearOfBuild != 0 {
		if metadata.YearOfBuild < 0 || metadata.YearOfBuild > time.Now().Year()+1 {
			return dto, validation.NewErrBadRecordFieldValue("yearOfBuild", "must be a valid year no later than next year")
		}
		year := metadata.YearOfBuild
		dto.YearOfBuild = &year
	}
	if err := setTypedExtra(&dto.WithExtraField, dto.Category, metadata); err != nil {
		return dto, err
	}
	return dto, nil
}

func setTypedExtra(holder *extra.WithExtraField, category const4assetus.Category, metadata contract4assetus.AssetMetadata) error {
	switch category {
	case const4assetus.CategoryDocument:
		if err := rejectUnsupportedTypedMetadata(category, metadata, false); err != nil {
			return err
		}
		if !hasDocumentMetadata(metadata) {
			return nil
		}
		return holder.SetExtra(extras4assetus.AssetExtraTypeDocument, &extras4assetus.AssetDocumentExtra{
			DocType:       const4assetus.Type(strings.TrimSpace(metadata.Type)),
			Number:        strings.TrimSpace(metadata.Identifier),
			CountryID:     geo.CountryAlpha2(strings.ToUpper(strings.TrimSpace(metadata.CountryID))),
			IssuedBy:      strings.TrimSpace(metadata.IssuedBy),
			IssuedOn:      strings.TrimSpace(metadata.IssuedOn),
			EffectiveFrom: strings.TrimSpace(metadata.EffectiveFrom),
			ExpiresOn:     strings.TrimSpace(metadata.ExpiresOn),
		})
	case const4assetus.CategoryVehicles:
		if err := rejectUnsupportedTypedMetadata(category, metadata, false); err != nil {
			return err
		}
		if !hasVehicleMetadata(metadata) {
			return nil
		}
		return holder.SetExtra(extras4assetus.AssetExtraTypeVehicle, &extras4assetus.AssetVehicleExtra{
			WithMakeModelRegNumberFields: extras4assetus.WithMakeModelRegNumberFields{
				WithMakeModelFields: extras4assetus.WithMakeModelFields{
					Make:  strings.TrimSpace(metadata.Make),
					Model: strings.TrimSpace(metadata.Model),
				},
				WithOptionalRegNumberField: extras4assetus.WithOptionalRegNumberField{
					RegNumber: strings.TrimSpace(metadata.Identifier),
				},
			},
			Vin:               strings.TrimSpace(metadata.VIN),
			NctExpires:        strings.TrimSpace(metadata.InspectionDue),
			TaxExpires:        strings.TrimSpace(metadata.TaxExpires),
			NextServiceDue:    strings.TrimSpace(metadata.NextServiceDue),
			WarrantyExpiresOn: strings.TrimSpace(metadata.WarrantyExpiresOn),
		})
	case const4assetus.CategoryElectronics:
		if err := rejectUnsupportedTypedMetadata(category, metadata, false); err != nil {
			return err
		}
		if !hasElectronicsMetadata(metadata) {
			return nil
		}
		return holder.SetExtra(extras4assetus.AssetExtraTypeElectronics, &extras4assetus.AssetElectronicsExtra{
			Make:              strings.TrimSpace(metadata.Make),
			Model:             strings.TrimSpace(metadata.Model),
			SerialNumber:      strings.TrimSpace(metadata.SerialNumber),
			Imei:              strings.TrimSpace(metadata.IMEI),
			WarrantyExpiresOn: strings.TrimSpace(metadata.WarrantyExpiresOn),
		})
	case const4assetus.CategoryAppliances:
		if err := rejectUnsupportedTypedMetadata(category, metadata, false); err != nil {
			return err
		}
		if !hasApplianceMetadata(metadata) {
			return nil
		}
		return holder.SetExtra(extras4assetus.AssetExtraTypeAppliance, &extras4assetus.AssetApplianceExtra{
			Make:              strings.TrimSpace(metadata.Make),
			Model:             strings.TrimSpace(metadata.Model),
			SerialNumber:      strings.TrimSpace(metadata.SerialNumber),
			InstalledOn:       strings.TrimSpace(metadata.InstalledOn),
			WarrantyExpiresOn: strings.TrimSpace(metadata.WarrantyExpiresOn),
			NextServiceDue:    strings.TrimSpace(metadata.NextServiceDue),
		})
	case const4assetus.CategorySportsEquipment:
		if err := rejectUnsupportedTypedMetadata(category, metadata, false); err != nil {
			return err
		}
		if !hasSportsMetadata(metadata) {
			return nil
		}
		return holder.SetExtra(extras4assetus.AssetExtraTypeSportsEquipment, &extras4assetus.AssetSportsEquipmentExtra{
			Make:        strings.TrimSpace(metadata.Make),
			Model:       strings.TrimSpace(metadata.Model),
			FrameNumber: strings.TrimSpace(metadata.Identifier),
			BicycleKind: extras4assetus.BicycleKind(strings.TrimSpace(metadata.BicycleKind)),
		})
	default:
		return rejectUnsupportedTypedMetadata(category, metadata, true)
	}
}

func hasDocumentMetadata(metadata contract4assetus.AssetMetadata) bool {
	return anyPresent(metadata.Identifier, metadata.IssuedBy, metadata.IssuedOn, metadata.EffectiveFrom, metadata.ExpiresOn)
}

func hasVehicleMetadata(metadata contract4assetus.AssetMetadata) bool {
	return anyPresent(metadata.Identifier, metadata.Make, metadata.Model, metadata.VIN, metadata.WarrantyExpiresOn, metadata.NextServiceDue, metadata.TaxExpires, metadata.InspectionDue)
}

func hasElectronicsMetadata(metadata contract4assetus.AssetMetadata) bool {
	return anyPresent(metadata.Make, metadata.Model, metadata.SerialNumber, metadata.IMEI, metadata.WarrantyExpiresOn)
}

func hasApplianceMetadata(metadata contract4assetus.AssetMetadata) bool {
	return anyPresent(metadata.Make, metadata.Model, metadata.SerialNumber, metadata.InstalledOn, metadata.WarrantyExpiresOn, metadata.NextServiceDue)
}

func hasSportsMetadata(metadata contract4assetus.AssetMetadata) bool {
	return anyPresent(metadata.Make, metadata.Model, metadata.Identifier, metadata.BicycleKind)
}

func anyPresent(values ...string) bool {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return true
		}
	}
	return false
}

func rejectUnsupportedTypedMetadata(category const4assetus.Category, metadata contract4assetus.AssetMetadata, rejectAll bool) error {
	if rejectAll && anyPresent(
		metadata.Identifier, metadata.IssuedBy, metadata.IssuedOn, metadata.EffectiveFrom, metadata.ExpiresOn,
		metadata.Make, metadata.Model, metadata.VIN, metadata.SerialNumber, metadata.IMEI, metadata.InstalledOn,
		metadata.WarrantyExpiresOn, metadata.NextServiceDue, metadata.TaxExpires, metadata.InspectionDue,
		metadata.BicycleKind,
	) {
		return validation.NewErrBadRecordFieldValue("metadata", "contains fields not supported by category "+string(category))
	}

	var unsupported bool
	switch category {
	case const4assetus.CategoryDocument:
		unsupported = anyPresent(
			metadata.Make, metadata.Model, metadata.VIN, metadata.SerialNumber, metadata.IMEI, metadata.InstalledOn,
			metadata.WarrantyExpiresOn, metadata.NextServiceDue, metadata.TaxExpires, metadata.InspectionDue,
			metadata.BicycleKind,
		)
	case const4assetus.CategoryVehicles:
		unsupported = anyPresent(
			metadata.IssuedBy, metadata.IssuedOn, metadata.EffectiveFrom, metadata.ExpiresOn,
			metadata.SerialNumber, metadata.IMEI, metadata.InstalledOn, metadata.BicycleKind,
		)
	case const4assetus.CategoryElectronics:
		unsupported = anyPresent(
			metadata.Identifier, metadata.IssuedBy, metadata.IssuedOn, metadata.EffectiveFrom, metadata.ExpiresOn,
			metadata.VIN, metadata.InstalledOn, metadata.NextServiceDue, metadata.TaxExpires,
			metadata.InspectionDue, metadata.BicycleKind,
		)
	case const4assetus.CategoryAppliances:
		unsupported = anyPresent(
			metadata.Identifier, metadata.IssuedBy, metadata.IssuedOn, metadata.EffectiveFrom, metadata.ExpiresOn,
			metadata.VIN, metadata.IMEI, metadata.TaxExpires, metadata.InspectionDue, metadata.BicycleKind,
		)
	case const4assetus.CategorySportsEquipment:
		unsupported = anyPresent(
			metadata.IssuedBy, metadata.IssuedOn, metadata.EffectiveFrom, metadata.ExpiresOn,
			metadata.VIN, metadata.SerialNumber, metadata.IMEI, metadata.InstalledOn,
			metadata.WarrantyExpiresOn, metadata.NextServiceDue, metadata.TaxExpires, metadata.InspectionDue,
		)
	}
	if unsupported {
		return validation.NewErrBadRecordFieldValue("metadata", "contains fields not supported by category "+string(category))
	}
	return nil
}

// ListAssets returns compact presentation-safe Assetus asset views.
func (Service) ListAssets(ctx context.Context, spaceID string) ([]contract4assetus.Asset, error) {
	userCtx, err := contextWithUser(ctx)
	if err != nil {
		return nil, err
	}
	response, err := facade4assetus.ListAssets(userCtx, dto4assetus.ListAssetsRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: coretypes.SpaceID(spaceID)},
	})
	if err != nil {
		return nil, err
	}
	assets := make([]contract4assetus.Asset, 0, len(response.Assets))
	for _, item := range response.Assets {
		if item.Asset == nil || item.Asset.Status == const4assetus.StatusArchived {
			continue
		}
		asset, mapErr := toContractAsset(item.ID, item.Asset)
		if mapErr != nil {
			return nil, fmt.Errorf("map asset %q: %w", item.ID, mapErr)
		}
		assets = append(assets, asset)
	}
	return assets, nil
}

// ArchiveAsset soft-archives an asset through the application facade.
func (Service) ArchiveAsset(ctx context.Context, spaceID, assetID string) error {
	userCtx, err := contextWithUser(ctx)
	if err != nil {
		return err
	}
	return facade4assetus.RemoveAsset(userCtx, dto4assetus.RemoveAssetRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: coretypes.SpaceID(spaceID)},
		AssetID:      assetID,
	})
}
