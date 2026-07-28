package contract4assetus

import (
	"fmt"
	"strings"
)

// ContactRole is an Assetus-owned role that a contact can have for an asset.
type ContactRole struct {
	ID    string
	Label string
}

// ContactRoles returns the roles valid for an asset category and subtype.
func ContactRoles(category, assetType string) []ContactRole {
	switch strings.TrimSpace(category) {
	case "document":
		switch strings.TrimSpace(assetType) {
		case "marriage_cert":
			return []ContactRole{{ID: "spouse", Label: "Spouse"}}
		case "birth_cert":
			return []ContactRole{
				{ID: "child", Label: "Child"},
				{ID: "parent", Label: "Parent"},
			}
		case "insurance", "home_insurance", "life_insurance":
			return []ContactRole{
				{ID: "policy_holder", Label: "Policy holder"},
				{ID: "insured", Label: "Insured person"},
				{ID: "beneficiary", Label: "Beneficiary"},
			}
		default:
			return []ContactRole{
				{ID: "holder", Label: "Document holder"},
				{ID: "responsible", Label: "Responsible person"},
			}
		}
	case "vehicles":
		return []ContactRole{
			{ID: "primary_driver", Label: "Primary driver"},
			{ID: "driver", Label: "Driver"},
			{ID: "keeper", Label: "Keeper"},
		}
	default:
		return []ContactRole{
			{ID: "user", Label: "Uses it"},
			{ID: "custodian", Label: "Looks after it"},
			{ID: "beneficiary", Label: "It is for them"},
		}
	}
}

// ValidateContactRole rejects a role that is not valid for an asset.
func ValidateContactRole(category, assetType, role string) error {
	role = strings.TrimSpace(role)
	for _, option := range ContactRoles(category, assetType) {
		if option.ID == role {
			return nil
		}
	}
	return fmt.Errorf("role %q is not valid for %s/%s", role, category, assetType)
}
