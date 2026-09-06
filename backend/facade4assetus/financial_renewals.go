package facade4assetus

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/assetus/backend/dal4assetus"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/sneat-go-core/facade"
)

// ListFinancialRenewals returns renewal occurrences from one bounded asset
// page. Dates are owner-derived facts; an amount is present only for a source
// such as a digital asset whose renewal cost Assetus records explicitly.
func ListFinancialRenewals(ctx facade.ContextWithUser, request dto4assetus.FinancialRenewalsRequest) (response dto4assetus.FinancialRenewalsResponse, err error) {
	response.Renewals = make([]dto4assetus.RenewalItem, 0)
	response.OverdueRenewals = make([]dto4assetus.RenewalItem, 0)
	if err = request.Validate(); err != nil {
		return response, err
	}
	after, err := decodeFinancialRenewalCursor(request)
	if err != nil {
		return response, err
	}
	var assets []dal4assetus.AssetListEntry
	var hasMore bool
	err = dal4assetus.RunAssetWorker(ctx, request.SpaceID, "",
		func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *dal4assetus.AssetWorkerParams) error {
			var queryErr error
			assets, hasMore, queryErr = dal4assetus.ListAssetsPage(ctx, tx, request.SpaceID, request.PageSize, after)
			return queryErr
		})
	if err != nil {
		return response, err
	}
	from, _ := time.Parse(time.DateOnly, request.FromDate)
	to, _ := time.Parse(time.DateOnly, request.ToDate)
	for _, asset := range assets {
		for _, renewal := range collectRenewals(asset.ID, asset.Dbo) {
			response.Renewals = append(response.Renewals, renewalOccurrencesInWindow(renewal, from, to)...)
			if due, parseErr := time.Parse(time.DateOnly, renewal.DueOn); parseErr == nil && due.Before(from) {
				overdue := renewal
				overdue.Amount = nil
				overdue.TemporalBasis = "recorded_overdue"
				response.OverdueRenewals = append(response.OverdueRenewals, overdue)
			}
		}
	}
	sort.SliceStable(response.Renewals, func(i, j int) bool {
		a, b := response.Renewals[i], response.Renewals[j]
		if a.DueOn != b.DueOn {
			return a.DueOn < b.DueOn
		}
		if a.AssetID != b.AssetID {
			return a.AssetID < b.AssetID
		}
		return a.Kind < b.Kind
	})
	sort.SliceStable(response.OverdueRenewals, func(i, j int) bool {
		return response.OverdueRenewals[i].DueOn < response.OverdueRenewals[j].DueOn
	})
	response.HasMore = hasMore
	response.SnapshotConsistent = !hasMore && request.Cursor == ""
	if !response.SnapshotConsistent {
		response.IncompleteReason = "asset_collection_mutable_between_pages"
	}
	if hasMore && len(assets) > 0 {
		response.NextCursor, err = encodeFinancialRenewalCursor(request, assets[len(assets)-1].ID)
		if err != nil {
			return dto4assetus.FinancialRenewalsResponse{Renewals: make([]dto4assetus.RenewalItem, 0), OverdueRenewals: make([]dto4assetus.RenewalItem, 0)}, err
		}
	}
	return response, nil
}

type financialRenewalCursor struct {
	Version  int    `json:"v"`
	AssetID  string `json:"assetID"`
	QuerySum string `json:"querySum"`
}

func financialRenewalQuerySum(request dto4assetus.FinancialRenewalsRequest) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%s\x00%s\x00%d", request.SpaceID, request.FromDate, request.ToDate, request.PageSize)))
	return hex.EncodeToString(sum[:])
}

func encodeFinancialRenewalCursor(request dto4assetus.FinancialRenewalsRequest, assetID string) (string, error) {
	payload, err := json.Marshal(financialRenewalCursor{Version: 1, AssetID: assetID, QuerySum: financialRenewalQuerySum(request)})
	if err != nil {
		return "", fmt.Errorf("encode financial renewal cursor: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(payload), nil
}

func decodeFinancialRenewalCursor(request dto4assetus.FinancialRenewalsRequest) (string, error) {
	if request.Cursor == "" {
		return "", nil
	}
	payload, err := base64.RawURLEncoding.DecodeString(request.Cursor)
	if err != nil {
		return "", fmt.Errorf("invalid financial renewal cursor")
	}
	var cursor financialRenewalCursor
	if err := json.Unmarshal(payload, &cursor); err != nil || cursor.Version != 1 || cursor.AssetID == "" || cursor.QuerySum != financialRenewalQuerySum(request) {
		return "", fmt.Errorf("invalid financial renewal cursor")
	}
	if _, err := dal.NewDocumentIDCursor(cursor.AssetID); err != nil {
		return "", fmt.Errorf("invalid financial renewal cursor")
	}
	return cursor.AssetID, nil
}

func renewalOccurrencesInWindow(renewal dto4assetus.RenewalItem, from, to time.Time) []dto4assetus.RenewalItem {
	due, err := time.Parse(time.DateOnly, renewal.DueOn)
	if err != nil {
		return nil
	}
	if renewal.Period != dto4assetus.RenewalPeriodYearly {
		if due.Before(from) || due.After(to) {
			return nil
		}
		return []dto4assetus.RenewalItem{renewal}
	}
	result := make([]dto4assetus.RenewalItem, 0, 2)
	for year := from.Year(); year <= to.Year(); year++ {
		day := due.Day()
		last := time.Date(year, due.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
		if day > last {
			day = last
		}
		occurrence := time.Date(year, due.Month(), day, 0, 0, 0, 0, time.UTC)
		if occurrence.Before(due) || occurrence.Before(from) || occurrence.After(to) {
			continue
		}
		projected := renewal
		projected.DueOn = occurrence.Format(time.DateOnly)
		projected.TemporalBasis = "scheduled"
		result = append(result, projected)
	}
	return result
}
