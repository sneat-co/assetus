// Copyright 2026 Sneat.app

// Package media4assetus adapts Assetus' space-scoped asset aggregate to the
// shared media TargetAdapter contract. It owns forward references only; the
// shared media service owns MediaAsset and MediaLink lifecycle records.
package media4assetus

import (
	"context"
	"fmt"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/assetus/backend/contract4assetus"
	"github.com/sneat-co/assetus/backend/dal4assetus"
	"github.com/sneat-co/sneat-ext-contracts/media/models4media"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

// AssetTargetAdapter is registered as the "asset" adapter on the shared media
// Service. Current and Set are deliberately transaction-only: the media
// service combines the Assetus forward-ref update with MediaLink ref-count
// changes atomically.
type AssetTargetAdapter struct{}

// Current returns the image reference for target.ParentID's gallery slot.
func (AssetTargetAdapter) Current(ctx context.Context, tx dal.ReadwriteTransaction, target models4media.Target, role string) (*models4media.Ref, error) {
	if err := contract4assetus.ValidateAssetImageTarget(target, role); err != nil {
		return nil, err
	}
	asset := dal4assetus.NewAssetEntry(coretypes.SpaceID(target.SpaceID), target.ID)
	if err := tx.Get(ctx, asset.Record); err != nil {
		return nil, fmt.Errorf("get asset media target: %w", err)
	}
	ref, ok := asset.Data.ImageMedia[target.ParentID]
	if !ok {
		return nil, nil
	}
	return &ref, nil
}

// Set updates or clears target.ParentID's gallery forward reference. It is
// called by Link, Unlink and Restore, before the shared media service writes
// its own MediaLink and MediaAsset records in the same transaction.
func (AssetTargetAdapter) Set(ctx context.Context, tx dal.ReadwriteTransaction, target models4media.Target, role string, ref *models4media.Ref) error {
	if err := contract4assetus.ValidateAssetImageTarget(target, role); err != nil {
		return err
	}
	asset := dal4assetus.NewAssetEntry(coretypes.SpaceID(target.SpaceID), target.ID)
	if err := tx.Get(ctx, asset.Record); err != nil {
		return fmt.Errorf("get asset media target for update: %w", err)
	}
	if ref == nil {
		delete(asset.Data.ImageMedia, target.ParentID)
		if len(asset.Data.ImageMedia) == 0 {
			asset.Data.ImageMedia = nil
		}
	} else {
		if err := ref.Validate(); err != nil {
			return err
		}
		if asset.Data.ImageMedia == nil {
			asset.Data.ImageMedia = make(map[string]models4media.Ref)
		}
		asset.Data.ImageMedia[target.ParentID] = *ref
	}
	return tx.Set(ctx, asset.Record)
}
