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

// ListAssetsPage reads at most limit+1 assets in canonical document-ID order.
// The extra record is used only to disclose whether another page exists.
func ListAssetsPage(ctx context.Context, queryExecutor dal.QueryExecutor, spaceID coretypes.SpaceID, limit int, after string) (assets []AssetListEntry, hasMore bool, err error) {
	q := dal.From(assetsCollectionRef(spaceID)).NewQuery().
		OrderBy(dal.Ascending(dal.DocumentID())).Limit(limit + 1)
	if after != "" {
		cursor, cursorErr := dal.NewDocumentIDCursor(after)
		if cursorErr != nil {
			return nil, false, cursorErr
		}
		q = q.StartAfter(cursor)
	}
	query := q.SelectIntoRecord(func() record.Record {
		return record.NewRecordWithIncompleteKey(dbo4assetus.AssetsCollection, reflect.String, new(dbo4assetus.AssetDbo))
	})
	records, err := dal.ExecuteQueryAndReadAllToRecords(ctx, query, queryExecutor, dal.WithLimit(limit+1))
	if err != nil {
		return nil, false, fmt.Errorf("failed to list asset page: %w", err)
	}
	hasMore = len(records) > limit
	if hasMore {
		records = records[:limit]
	}
	assets = make([]AssetListEntry, 0, len(records))
	for _, rec := range records {
		id, ok := rec.Key().ID.(string)
		if !ok || id == "" {
			return nil, false, fmt.Errorf("asset page returned an invalid document ID")
		}
		assets = append(assets, AssetListEntry{ID: id, Dbo: rec.Data().(*dbo4assetus.AssetDbo)})
	}
	return assets, hasMore, nil
}
