package actions4assetus

// Behaviour left uncovered once the shared mock grammar's tests stopped
// exercising this package by side effect: the fail-closed default (every
// action, not just assets.add) and the two catalog branches
// TestCatalogUsesInjectedService/TestCatalogClarifiesAndPropagatesServiceErrors
// never reached — an empty asset list, and a remove already carrying a
// resolved assetID.

import (
	"errors"
	"testing"

	"github.com/sneat-co/sneat-go-core/coretypes"
)

// An extension host that forgets to inject a service must fail closed on
// EVERY action, not just the one existing test happened to cover.
func TestCatalogFailsClosedForEveryAction(t *testing.T) {
	catalog := Catalog()
	ctx := testContext()
	spaceID := coretypes.SpaceID("space1")

	if _, err := catalog.Actions[0].Execute(ctx, spaceID, map[string]any{"name": "Camera"}); !errors.Is(err, errServiceNotConfigured) {
		t.Errorf("add without a configured service = %v, want errServiceNotConfigured", err)
	}
	if _, err := catalog.Actions[1].Execute(ctx, spaceID, nil); !errors.Is(err, errServiceNotConfigured) {
		t.Errorf("list without a configured service = %v, want errServiceNotConfigured", err)
	}
	if _, _, err := catalog.Actions[2].Resolve(ctx, spaceID, map[string]any{"name": "bike"}); !errors.Is(err, errServiceNotConfigured) {
		t.Errorf("remove-resolve without a configured service = %v, want errServiceNotConfigured", err)
	}
	if _, err := catalog.Actions[2].Execute(ctx, spaceID, map[string]any{"assetID": "1"}); !errors.Is(err, errServiceNotConfigured) {
		t.Errorf("remove-execute without a configured service = %v, want errServiceNotConfigured", err)
	}
}

// An empty space must read as "no assets yet", not a blank list.
func TestListAssetsReportsEmptyState(t *testing.T) {
	service := &fakeService{}
	catalog := Catalog(service)
	listed, err := catalog.Actions[1].Execute(testContext(), "space1", nil)
	if err != nil || listed.Summary != "You have no assets in this space yet." {
		t.Fatalf("empty list = %#v, %v", listed, err)
	}
}

// When the caller already knows the assetID (e.g. a replayed confirmation),
// resolveRemove must skip the name lookup rather than requiring one.
func TestResolveRemoveSkipsLookupWhenAssetIDKnown(t *testing.T) {
	service := &fakeService{}
	catalog := Catalog(service)
	resolved, prompt, err := catalog.Actions[2].Resolve(testContext(), "space1", map[string]any{"assetID": "known-1"})
	if err != nil {
		t.Fatalf("resolve with known assetID: %v", err)
	}
	if resolved["assetID"] != "known-1" || prompt != "Remove this asset?" {
		t.Errorf("resolve with known assetID = %#v, %q", resolved, prompt)
	}
}
