// Package contract4assetus defines the persistence-free Assetus interface used
// by bot and other interactive clients.
package contract4assetus

import "context"

// Asset is the compact, presentation-safe view of an asset needed by a bot.
// It intentionally contains no DAL, DBO, or facade types.
type Asset struct {
	ID       string
	Name     string
	Category string
}

// AssetMetadata contains optional fields a conversational client can extract
// from natural language. Category-specific values are mapped to Assetus typed
// extras by the service implementation; callers do not depend on DBO or extra
// packages.
type AssetMetadata struct {
	Type        string
	Description string
	Condition   string
	Notes       string
	CountryID   string
	YearOfBuild int

	// Identifier is interpreted by category: document number, vehicle
	// registration number, or sports-equipment frame/serial number.
	Identifier string

	// Document metadata.
	IssuedBy      string
	IssuedOn      string
	EffectiveFrom string
	ExpiresOn     string

	// Vehicle, electronics, appliance and sports-equipment metadata.
	Make              string
	Model             string
	VIN               string
	SerialNumber      string
	IMEI              string
	InstalledOn       string
	WarrantyExpiresOn string
	NextServiceDue    string
	TaxExpires        string
	InspectionDue     string
	BicycleKind       string
}

// CreateAssetRequest contains the fields a conversational client may create.
type CreateAssetRequest struct {
	SpaceID  string
	Name     string
	Category string
	Metadata AssetMetadata
}

// ConvoService is the Assetus application port for conversational clients.
// Implementations own authorization and persistence; callers never do.
type ConvoService interface {
	ValidateCreateAsset(request CreateAssetRequest) error
	CreateAsset(ctx context.Context, request CreateAssetRequest) (Asset, error)
	ListAssets(ctx context.Context, spaceID string) ([]Asset, error)
	ArchiveAsset(ctx context.Context, spaceID, assetID string) error
}
