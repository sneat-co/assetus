package actions4assetus

// Deterministic interpretation rules for the mock LLM
// (sneat-go-core/convo/convollm/llmmock), migrated from that package's
// package-private grammar so Assetus is the only place that knows its own
// conversational vocabulary. Attached to the catalog via
// Catalog().MustWithRules.

import (
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/sneat-co/sneat-go-core/convospec"
)

var (
	reAddAsset        = regexp.MustCompile(`^add (?:asset|new asset) (.+)$`)
	reListAssets      = regexp.MustCompile(`^(?:list|show|what are) (?:my )?assets\??$`)
	reDelAsset        = regexp.MustCompile(`^(?:remove|delete|archive) asset (.+)$`)
	reGetAsset        = regexp.MustCompile(`^(?:show|view) asset (.+)$`)
	reRenameAsset     = regexp.MustCompile(`^rename asset (.+?) to (.+)$`)
	reSetCondition    = regexp.MustCompile(`^set asset (.+?) condition to (new|excellent|good|fair|needs repair|broken)$`)
	reAssignContact   = regexp.MustCompile(`^assign (.+?) as (.+?) to asset (.+)$`)
	reUnassignContact = regexp.MustCompile(`^(?:unassign|remove) (.+?) as (.+?) from asset (.+)$`)
)

// Rules are the declarative rules whose captures need no transformation.
var Rules = []convospec.Rule{
	{Pattern: reListAssets, ActionID: "assets.list", Args: map[string]any{}},
	{Pattern: reDelAsset, ActionID: "assets.remove", Args: map[string]any{"name": "$1"}},
	{Pattern: reGetAsset, ActionID: "assets.get", Args: map[string]any{"name": "$1"}},
}

// RuleFuncs transform normalized captures into user-facing names or Assetus
// role IDs, which declarative $n substitution cannot express.
var RuleFuncs = []convospec.RuleFunc{
	ruleAddAsset,
	ruleRenameAsset,
	ruleSetAssetCondition,
	ruleAssignContact,
	ruleUnassignContact,
}

func ruleAddAsset(text string, _ time.Time) ([]convospec.ActionCall, bool) {
	m := reAddAsset.FindStringSubmatch(text)
	if m == nil {
		return nil, false
	}
	return []convospec.ActionCall{{
		ActionID: "assets.add",
		Args: map[string]any{
			"name":     title(strings.TrimSpace(m[1])),
			"category": inferCategory(m[1]),
		},
	}}, true
}

func ruleRenameAsset(text string, _ time.Time) ([]convospec.ActionCall, bool) {
	match := reRenameAsset.FindStringSubmatch(text)
	if match == nil {
		return nil, false
	}
	return []convospec.ActionCall{{
		ActionID: "assets.update",
		Args: map[string]any{
			"name":    title(strings.TrimSpace(match[1])),
			"newName": title(strings.TrimSpace(match[2])),
		},
	}}, true
}

func ruleSetAssetCondition(text string, _ time.Time) ([]convospec.ActionCall, bool) {
	match := reSetCondition.FindStringSubmatch(text)
	if match == nil {
		return nil, false
	}
	return []convospec.ActionCall{{
		ActionID: "assets.update",
		Args: map[string]any{
			"name":      title(strings.TrimSpace(match[1])),
			"condition": normalizeRole(match[2]),
		},
	}}, true
}

func ruleAssignContact(text string, _ time.Time) ([]convospec.ActionCall, bool) {
	match := reAssignContact.FindStringSubmatch(text)
	if match == nil {
		return nil, false
	}
	return []convospec.ActionCall{{
		ActionID: "assets.assign_contact",
		Args: map[string]any{
			"contactName": title(strings.TrimSpace(match[1])),
			"role":        normalizeRole(match[2]),
			"name":        title(strings.TrimSpace(match[3])),
		},
	}}, true
}

func ruleUnassignContact(text string, _ time.Time) ([]convospec.ActionCall, bool) {
	match := reUnassignContact.FindStringSubmatch(text)
	if match == nil {
		return nil, false
	}
	return []convospec.ActionCall{{
		ActionID: "assets.unassign_contact",
		Args: map[string]any{
			"contactName": title(strings.TrimSpace(match[1])),
			"role":        normalizeRole(match[2]),
			"name":        title(strings.TrimSpace(match[3])),
		},
	}}, true
}

func inferCategory(name string) string {
	normalized := " " + strings.ToLower(name) + " "
	categoryKeywords := []struct {
		category string
		keywords []string
	}{
		{"document", []string{" passport ", " licence ", " license ", " certificate ", " insurance ", " warranty ", " policy ", " id card "}},
		{"vehicles", []string{" vehicle ", " car ", " van ", " truck ", " motorcycle ", " motorbike ", " boat ", " aircraft ", " helicopter "}},
		{"electronics", []string{" laptop ", " macbook ", " computer ", " phone ", " tablet ", " camera ", " tv ", " console ", " headphones "}},
		{"sports_equipment", []string{" bicycle ", " bike ", " surfboard ", " surf board ", " wetsuit ", " kite ", " skis ", " snowboard "}},
		{"appliances", []string{" fridge ", " freezer ", " dishwasher ", " washing machine ", " dryer ", " oven ", " boiler ", " vacuum "}},
		{"tools", []string{" drill ", " saw ", " tool ", " mower "}},
		{"camping_equipment", []string{" tent ", " sleeping bag ", " camping "}},
		{"toys", []string{" toy "}},
		{"games", []string{" board game ", " card game "}},
	}
	for _, candidate := range categoryKeywords {
		for _, keyword := range candidate.keywords {
			if strings.Contains(normalized, keyword) {
				return candidate.category
			}
		}
	}
	return "other"
}

// title capitalises the first letter of each word (input is already
// lower-cased by the mock's normalization before rules run).
func title(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		first, size := utf8.DecodeRuneInString(w)
		words[i] = string(unicode.ToUpper(first)) + w[size:]
	}
	return strings.Join(words, " ")
}
