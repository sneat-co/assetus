// Package botservice4assetus adapts the Assetus application facades to the
// persistence-free conversational client contract.
package botservice4assetus

import (
	"context"
	"fmt"

	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/contract4assetus"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/assetus/backend/facade4assetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
)

// Service implements the Assetus conversational client contract using the
// existing membership-gated application facades.
type Service struct{}

// New returns the default Assetus conversational service implementation.
func New() contract4assetus.ConvoService {
	return Service{}
}

func contextWithUser(ctx context.Context) (facade.ContextWithUser, error) {
	userCtx, ok := ctx.(facade.ContextWithUser)
	if !ok {
		return nil, fmt.Errorf("assetus conversational service requires a user context")
	}
	return userCtx, nil
}

// CreateAsset creates an Assetus asset through the application facade.
func (Service) CreateAsset(ctx context.Context, request contract4assetus.CreateAssetRequest) (contract4assetus.Asset, error) {
	userCtx, err := contextWithUser(ctx)
	if err != nil {
		return contract4assetus.Asset{}, err
	}
	response, err := facade4assetus.CreateAsset(userCtx, dto4assetus.CreateAssetRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: coretypes.SpaceID(request.SpaceID)},
		Name:         request.Name,
		Category:     const4assetus.Category(request.Category),
	})
	if err != nil {
		return contract4assetus.Asset{}, err
	}
	return contract4assetus.Asset{
		ID:       response.ID,
		Name:     response.Asset.Name,
		Category: string(response.Asset.Category),
	}, nil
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
		if item.Asset == nil {
			continue
		}
		assets = append(assets, contract4assetus.Asset{
			ID:       item.ID,
			Name:     item.Asset.Name,
			Category: string(item.Asset.Category),
		})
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
