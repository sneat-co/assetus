// Package contract4assetus defines the persistence-free Assetus interface used
// by bot and other interactive clients.
package contract4assetus

import "context"

// Asset is the compact, presentation-safe view of an asset needed by a bot.
// It intentionally contains no DAL, DBO, or facade types.
type Asset struct {
	ID          string
	Name        string
	Description string
	Category    string
	Type        string
	Condition   string
	Notes       string
	Metadata    AssetMetadata
	Assignments []ContactAssignment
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

// AssetPatch contains only fields explicitly changed by a conversational
// client. Pointer fields distinguish "leave unchanged" from "clear this value".
type AssetPatch struct {
	Name        *string
	Description *string
	Condition   *string
	Notes       *string
	Type        *string
	CountryID   *string
	YearOfBuild *int

	Identifier        *string
	IssuedBy          *string
	IssuedOn          *string
	EffectiveFrom     *string
	ExpiresOn         *string
	Make              *string
	Model             *string
	VIN               *string
	SerialNumber      *string
	IMEI              *string
	InstalledOn       *string
	WarrantyExpiresOn *string
	NextServiceDue    *string
	TaxExpires        *string
	InspectionDue     *string
	BicycleKind       *string
}

// UpdateAssetRequest identifies an asset and carries an explicit partial edit.
type UpdateAssetRequest struct {
	SpaceID string
	AssetID string
	Patch   AssetPatch
}

// Contact is a presentation-safe contact available for asset assignment.
type Contact struct {
	ID   string
	Name string
}

// ContactAssignment records why a contact is associated with an asset.
type ContactAssignment struct {
	ContactID   string
	DisplayName string
	Role        string
}

// AssignContactRequest assigns one space contact to an asset in a role.
type AssignContactRequest struct {
	SpaceID   string
	AssetID   string
	ContactID string
	Role      string
}

// UnassignContactRequest removes one role assignment from an asset.
type UnassignContactRequest struct {
	SpaceID   string
	AssetID   string
	ContactID string
	Role      string
}

// ConvoService is the Assetus application port for conversational clients.
// Implementations own authorization and persistence; callers never do.
type ConvoService interface {
	ValidateCreateAsset(request CreateAssetRequest) error
	CreateAsset(ctx context.Context, request CreateAssetRequest) (Asset, error)
	ListAssets(ctx context.Context, spaceID string) ([]Asset, error)
	GetAsset(ctx context.Context, spaceID, assetID string) (Asset, error)
	PreviewUpdateAsset(ctx context.Context, request UpdateAssetRequest) (Asset, error)
	UpdateAsset(ctx context.Context, request UpdateAssetRequest) (Asset, error)
	ListAssignableContacts(ctx context.Context, spaceID string) ([]Contact, error)
	PreviewAssignContact(ctx context.Context, request AssignContactRequest) (Asset, error)
	AssignContact(ctx context.Context, request AssignContactRequest) (Asset, error)
	PreviewUnassignContact(ctx context.Context, request UnassignContactRequest) (Asset, error)
	UnassignContact(ctx context.Context, request UnassignContactRequest) (Asset, error)
	ArchiveAsset(ctx context.Context, spaceID, assetID string) error
}
