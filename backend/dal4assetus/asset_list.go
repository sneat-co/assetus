package dal4assetus

import (
	"context"
	"fmt"
	"reflect"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/assetus/backend/dbo4assetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

// AssetListEntry is a loaded asset with its ID (the listing shape, mirroring
// HistoryEventEntry).
type AssetListEntry = struct {
	ID  string
	Dbo *dbo4assetus.AssetDbo
}

// assetsCollectionRef is the dalgo collection ref for a space's assets:
// /spaces/{spaceID}/ext/assetus/assets.
func assetsCollectionRef(spaceID coretypes.SpaceID) dal.CollectionRef {
	spaceModuleKey := dbo4spaceus.NewSpaceModuleKey(spaceID, const4assetus.ExtensionID)
	return dal.NewCollectionRef(dbo4assetus.AssetsCollection, "", spaceModuleKey)
}

// ListAssets reads all asset records for a space. Callers filter by
// category/type/extra in Go (e.g. ReQuoter selecting the vehicle, its linked
// insurance policy via extra.insuredAssetID, and the driving licence). Mirrors
// ListAssetHistory's collection-read pattern.
func ListAssets(ctx context.Context, db dal.DB, spaceID coretypes.SpaceID) ([]AssetListEntry, error) {
	q := dal.From(assetsCollectionRef(spaceID)).NewQuery().
		SelectIntoRecord(func() record.Record {
			return record.NewRecordWithIncompleteKey(dbo4assetus.AssetsCollection, reflect.String, new(dbo4assetus.AssetDbo))
		})
	records, err := dal.ExecuteQueryAndReadAllToRecords(ctx, q, db)
	if err != nil {
		return nil, fmt.Errorf("failed to list assets: %w", err)
	}
	assets := make([]AssetListEntry, 0, len(records))
	for _, rec := range records {
		id, _ := rec.Key().ID.(string)
		assets = append(assets, AssetListEntry{ID: id, Dbo: rec.Data().(*dbo4assetus.AssetDbo)})
	}
	return assets, nil
}
