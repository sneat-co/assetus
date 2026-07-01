package extras4assetus

import "testing"

func TestApplianceExtra(t *testing.T) {
	a := &AssetApplianceExtra{
		Make: "Worcester", Model: "Greenstar", SerialNumber: "WB-1",
		InstalledOn: "2022-03-01", WarrantyExpiresOn: "2030-03-01",
		NextServiceDue: "2027-03-01", EnergyRating: "A",
	}
	if err := a.Validate(); err != nil {
		t.Fatalf("valid appliance rejected: %v", err)
	}
	if bad := (&AssetApplianceExtra{NextServiceDue: "nope"}).Validate(); bad == nil {
		t.Error("invalid nextServiceDue date should be rejected")
	}
	idx := a.IndexedFields()
	if !contains(idx, "warrantyExpiresOn") || !contains(idx, "nextServiceDue") {
		t.Errorf("appliance IndexedFields missing renewal dates: %v", idx)
	}
	brief := a.GetBrief().(*AssetApplianceExtra)
	if brief.WarrantyExpiresOn != "2030-03-01" || brief.NextServiceDue != "2027-03-01" {
		t.Errorf("appliance brief dropped renewal dates: %+v", brief)
	}
}

func TestElectronicsExtra(t *testing.T) {
	e := &AssetElectronicsExtra{
		Make: "Apple", Model: "MacBook Pro", SerialNumber: "C02X",
		Imei: "35-209900-176148-1", WarrantyExpiresOn: "2028-01-01",
	}
	if err := e.Validate(); err != nil {
		t.Fatalf("valid electronics rejected: %v", err)
	}
	if bad := (&AssetElectronicsExtra{WarrantyExpiresOn: "bad"}).Validate(); bad == nil {
		t.Error("invalid warrantyExpiresOn should be rejected")
	}
	idx := e.IndexedFields()
	if !contains(idx, "serialNumber") || !contains(idx, "imei") || !contains(idx, "warrantyExpiresOn") {
		t.Errorf("electronics IndexedFields missing keys: %v", idx)
	}
}

func TestUtilityExtra(t *testing.T) {
	u := &AssetUtilityExtra{
		Provider: "Electric Ireland", AccountNumber: "ACC-1", Tariff: "Standard",
		RenewalDate: "2026-12-01", ContractEndsOn: "2026-12-01",
	}
	if err := u.Validate(); err != nil {
		t.Fatalf("valid utility rejected: %v", err)
	}
	if bad := (&AssetUtilityExtra{RenewalDate: "nope"}).Validate(); bad == nil {
		t.Error("invalid renewalDate should be rejected")
	}
	if !contains(u.IndexedFields(), "renewalDate") {
		t.Errorf("utility IndexedFields must include renewalDate: %v", u.IndexedFields())
	}
	brief := u.GetBrief().(*AssetUtilityExtra)
	if brief.Provider != "Electric Ireland" || brief.RenewalDate != "2026-12-01" {
		t.Errorf("utility brief dropped provider/renewalDate: %+v", brief)
	}
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}
