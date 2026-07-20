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

// CreateAssetRequest contains the fields a conversational client may create.
type CreateAssetRequest struct {
	SpaceID  string
	Name     string
	Category string
}

// ConvoService is the Assetus application port for conversational clients.
// Implementations own authorization and persistence; callers never do.
type ConvoService interface {
	CreateAsset(ctx context.Context, request CreateAssetRequest) (Asset, error)
	ListAssets(ctx context.Context, spaceID string) ([]Asset, error)
	ArchiveAsset(ctx context.Context, spaceID, assetID string) error
}
