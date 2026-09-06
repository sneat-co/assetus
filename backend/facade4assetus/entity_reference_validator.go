package facade4assetus

import (
	"context"
	"fmt"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/assetus/backend/dal4assetus"
	"github.com/sneat-co/assetus/backend/dbo4assetus"
	"github.com/sneat-co/sneat-go-core/entityreferences"
)

type EntityReferenceValidator struct{}

func (EntityReferenceValidator) ValidateExisting(ctx context.Context, reader dal.ReadSession, request entityreferences.ValidationRequest) error {
	if err := request.Validate(); err != nil {
		return err
	}
	records := make([]record.Record, len(request.IDs))
	for i, id := range request.IDs {
		records[i] = record.NewRecordWithData(dal4assetus.NewAssetKey(request.SpaceID, id), new(dbo4assetus.AssetDbo))
	}
	if len(records) == 0 {
		return nil
	}
	if err := reader.GetMulti(ctx, records); err != nil {
		return fmt.Errorf("load Assetus entity references: %w", err)
	}
	missing := make([]string, 0)
	for i, item := range records {
		if !item.Exists() {
			missing = append(missing, request.IDs[i])
		}
	}
	if len(missing) > 0 {
		return entityreferences.MissingError{IDs: missing}
	}
	return nil
}

var _ entityreferences.Validator = EntityReferenceValidator{}
