// Copyright 2026 Sneat.app

package contract4assetus

import (
	"fmt"
	"strings"

	"github.com/sneat-co/sneat-ext-contracts/media/models4media"
)

const (
	// MediaTargetTypeAsset is registered with the shared media service by the
	// Sneat platform host. It identifies a space-scoped Assetus asset.
	MediaTargetTypeAsset = "asset"
	// MediaRoleAttachment is the shared role for one gallery image. A target's
	// ParentID supplies the stable gallery-slot identity, so this role remains
	// inside the published shared-media role contract.
	MediaRoleAttachment = "attachment"
)

// AssetImageTarget returns the shared target for one stable Assetus gallery
// slot. parentID deliberately carries the slot rather than a parent entity:
// LinkID includes ParentID, allowing multiple image attachments per asset.
func AssetImageTarget(spaceID, assetID, slot string) models4media.Target {
	return models4media.Target{
		Scope:    models4media.TargetScopeSpace,
		SpaceID:  spaceID,
		Type:     MediaTargetTypeAsset,
		ID:       assetID,
		ParentID: slot,
	}
}

// ValidateAssetImageTarget rejects target shapes that could otherwise point a
// shared media operation at an Assetus record outside its image gallery.
func ValidateAssetImageTarget(target models4media.Target, role string) error {
	if err := target.Validate(); err != nil {
		return err
	}
	if target.Scope != models4media.TargetScopeSpace || target.Type != MediaTargetTypeAsset {
		return fmt.Errorf("expected a space-scoped %q media target", MediaTargetTypeAsset)
	}
	if strings.TrimSpace(target.ParentID) == "" {
		return fmt.Errorf("asset image target parentID (gallery slot) is required")
	}
	if role != MediaRoleAttachment {
		return fmt.Errorf("asset images require media role %q", MediaRoleAttachment)
	}
	return nil
}
