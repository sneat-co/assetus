package actions4assetus

// Pure tests of the deterministic interpretation grammar (rules.go): a
// phrasing must resolve to the right typed action call with no runtime, no
// database and no service — the same guarantee the mock LLM relies on. This
// package used to be exercised only indirectly, through
// sneat-go-core/convo/convollm/llmmock's shared grammar; now that Assetus owns its
// rules, they need their own direct coverage.
//
// convospec.Rule.Match requires the action's ArgDef to type capture groups
// against, so declarative-rule cases resolve it from the same addDef/listDef/
// removeDef vars catalog.go binds — never a second, hand-rolled copy that
// could drift from what Catalog() actually validates.

import (
	"testing"
	"time"

	"github.com/sneat-co/sneat-go-core/convospec"
)

// matchDeclarativeRule mirrors the mock engine's declarative pass: it tries
// each Rule against the already-normalized text and returns the first match.
func matchDeclarativeRule(t *testing.T, text string) (string, map[string]any) {
	t.Helper()
	defs := map[string]convospec.ActionDef{
		addDef.ID: addDef, listDef.ID: listDef, removeDef.ID: removeDef, getDef.ID: getDef,
	}
	normalized := convospec.NormalizeText(text)
	for _, rule := range Rules {
		def, ok := defs[rule.ActionID]
		if !ok {
			t.Fatalf("rule names undeclared action %s", rule.ActionID)
		}
		if args, matched := rule.Match(normalized, def); matched {
			return rule.ActionID, args
		}
	}
	return "", nil
}

func TestDeclarativeRulesMatchListAndRemove(t *testing.T) {
	for _, tt := range []struct {
		text       string
		wantAction string
		wantArgs   map[string]any
	}{
		{"list my assets", listDef.ID, map[string]any{}},
		{"list assets", listDef.ID, map[string]any{}},
		{"show my assets", listDef.ID, map[string]any{}},
		{"what are my assets?", listDef.ID, map[string]any{}},
		// The removed name stays exactly as captured — unlike assets.add, this
		// rule has no title() transform, so a $n substitution suffices and it
		// stays declarative.
		{"remove asset old bike", removeDef.ID, map[string]any{"name": "old bike"}},
		{"delete asset old bike", removeDef.ID, map[string]any{"name": "old bike"}},
		{"archive asset old bike", removeDef.ID, map[string]any{"name": "old bike"}},
		{"show asset family car", getDef.ID, map[string]any{"name": "family car"}},
		{"view asset irish passport", getDef.ID, map[string]any{"name": "irish passport"}},
	} {
		t.Run(tt.text, func(t *testing.T) {
			actionID, args := matchDeclarativeRule(t, tt.text)
			if actionID != tt.wantAction {
				t.Fatalf("%q -> %s, want %s", tt.text, actionID, tt.wantAction)
			}
			for k, want := range tt.wantArgs {
				if got := args[k]; got != want {
					t.Errorf("%q arg %s = %#v, want %#v", tt.text, k, got, want)
				}
			}
		})
	}
}

func TestManagementRuleFuncs(t *testing.T) {
	tests := []struct {
		text     string
		rule     convospec.RuleFunc
		actionID string
		wantArgs map[string]any
	}{
		{
			text: "rename asset family car to blue car", rule: ruleRenameAsset,
			actionID: "assets.update", wantArgs: map[string]any{"name": "Family Car", "newName": "Blue Car"},
		},
		{
			text: "set asset family car condition to needs repair", rule: ruleSetAssetCondition,
			actionID: "assets.update", wantArgs: map[string]any{"name": "Family Car", "condition": "needs_repair"},
		},
		{
			text: "assign alex as primary driver to asset family car", rule: ruleAssignContact,
			actionID: "assets.assign_contact",
			wantArgs: map[string]any{"contactName": "Alex", "role": "primary_driver", "name": "Family Car"},
		},
		{
			text: "unassign alex as driver from asset family car", rule: ruleUnassignContact,
			actionID: "assets.unassign_contact",
			wantArgs: map[string]any{"contactName": "Alex", "role": "driver", "name": "Family Car"},
		},
	}
	for _, test := range tests {
		t.Run(test.text, func(t *testing.T) {
			calls, matched := test.rule(convospec.NormalizeText(test.text), time.Time{})
			if !matched || len(calls) != 1 || calls[0].ActionID != test.actionID {
				t.Fatalf("matched=%v calls=%#v", matched, calls)
			}
			for key, want := range test.wantArgs {
				if got := calls[0].Args[key]; got != want {
					t.Errorf("%s = %#v, want %#v", key, got, want)
				}
			}
		})
	}
}

func TestDeclarativeRulesDoNotClaimUnrelatedText(t *testing.T) {
	for _, text := range []string{"add asset macbook pro", "hello there", "what is my balance?"} {
		if actionID, _ := matchDeclarativeRule(t, text); actionID != "" {
			t.Errorf("%q unexpectedly matched a declarative rule (%s)", text, actionID)
		}
	}
}

// The headline case ruleAddAsset exists for: it title-cases the captured
// name, which a declarative Rule's $n substitution cannot express (it can
// only copy the capture verbatim).
func TestRuleAddAssetTitleCasesCapturedName(t *testing.T) {
	calls, matched := ruleAddAsset(convospec.NormalizeText("add asset macbook pro"), time.Time{})
	if !matched || len(calls) != 1 {
		t.Fatalf(`"add asset macbook pro" matched=%v calls=%#v`, matched, calls)
	}
	call := calls[0]
	if call.ActionID != "assets.add" {
		t.Fatalf("actionID = %s, want assets.add", call.ActionID)
	}
	if got := call.Args["name"]; got != "Macbook Pro" {
		t.Errorf("name = %#v, want %q", got, "Macbook Pro")
	}
	if got := call.Args["category"]; got != "electronics" {
		t.Errorf("category = %#v, want electronics", got)
	}
}

func TestRuleAddAssetAcceptsNewAssetPhrasing(t *testing.T) {
	calls, matched := ruleAddAsset(convospec.NormalizeText("add new asset garden shed"), time.Time{})
	if !matched || len(calls) != 1 || calls[0].Args["name"] != "Garden Shed" {
		t.Fatalf(`"add new asset garden shed" matched=%v calls=%#v`, matched, calls)
	}
}

// A phrasing that does not start with "add asset"/"add new asset" must not
// match — including the sibling list/remove vocabulary, which must resolve
// through the declarative rules instead, not be swallowed here.
func TestRuleAddAssetDoesNotMatchUnrelatedText(t *testing.T) {
	for _, text := range []string{"asset macbook pro", "list my assets", "remove asset old bike", ""} {
		if _, matched := ruleAddAsset(convospec.NormalizeText(text), time.Time{}); matched {
			t.Errorf("%q must not match ruleAddAsset", text)
		}
	}
}

func TestTitleCapitalizesEachWord(t *testing.T) {
	if got := title("macbook pro 16 inch"); got != "Macbook Pro 16 Inch" {
		t.Errorf("title() = %q, want %q", got, "Macbook Pro 16 Inch")
	}
	if got := title("bike"); got != "Bike" {
		t.Errorf("title() = %q, want %q", got, "Bike")
	}
}

func TestInferCategoryForTextAssetConversion(t *testing.T) {
	for _, test := range []struct {
		text, category string
	}{
		{"Alex's Irish passport", "document"},
		{"our Tesla car", "vehicles"},
		{"Canon EOS camera", "electronics"},
		{"road bicycle", "sports_equipment"},
		{"washing machine", "appliances"},
		{"cordless drill", "tools"},
		{"family tent", "camping_equipment"},
		{"something unusual", "other"},
	} {
		if got := inferCategory(test.text); got != test.category {
			t.Errorf("inferCategory(%q) = %q, want %q", test.text, got, test.category)
		}
	}
}

func TestTitleOfNonLatinWords(t *testing.T) {
	if got, want := title("élodie šimkus"), "Élodie Šimkus"; got != want {
		t.Errorf("title() = %q, want %q", got, want)
	}
}
