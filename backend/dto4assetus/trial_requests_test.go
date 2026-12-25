package dto4assetus

import (
	"strings"
	"testing"

	"github.com/sneat-co/assetus/backend/const4assetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/strongo/validation"
)

func TestPatchAssetRequest_Validate(t *testing.T) {
	valid := func() PatchAssetRequest {
		return PatchAssetRequest{
			SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: "space1"},
			AssetID:      "asset1", Revision: "r1", Notes: new(""),
		}
	}
	for name, change := range map[string]func(r *PatchAssetRequest){
		"clear every optional field": func(r *PatchAssetRequest) {
			r.Description, r.Location, r.Type, r.Condition = new(""), new(""), new(const4assetus.Type("")), new(const4assetus.Condition(""))
			r.DateOfPurchase, r.DateInsuredTill, r.DateCertifiedTill = new(""), new(""), new("")
		},
		"set fields": func(r *PatchAssetRequest) {
			r.RequestID = "123e4567-e89b-12d3-a456-426614174000"
			r.Name, r.Category, r.Condition, r.DateOfPurchase = new("Car"), new(const4assetus.CategoryVehicles), new(const4assetus.ConditionGood), new("2027-01-31")
		},
	} {
		request := valid()
		change(&request)
		if err := request.Validate(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, change := range map[string]func(r *PatchAssetRequest){
		"no space":          func(r *PatchAssetRequest) { r.SpaceID = "" },
		"bad request ID":    func(r *PatchAssetRequest) { r.RequestID = "SecretID" },
		"no asset":          func(r *PatchAssetRequest) { r.AssetID = "" },
		"no revision":       func(r *PatchAssetRequest) { r.Revision = "" },
		"nothing to change": func(r *PatchAssetRequest) { r.Notes = nil },
		"empty name":        func(r *PatchAssetRequest) { r.Name = new(" ") },
		"bad category":      func(r *PatchAssetRequest) { r.Category = new(const4assetus.Category("SecretCategory")) },
		"bad condition":     func(r *PatchAssetRequest) { r.Condition = new(const4assetus.Condition("SecretCondition")) },
		"bad date":          func(r *PatchAssetRequest) { r.DateCertifiedTill = new("SecretDay1") },
	} {
		request := valid()
		change(&request)
		err := request.Validate()
		if err == nil || strings.Contains(err.Error(), "Secret") {
			t.Errorf("%s: err = %v, want one without the sent text", name, err)
		}
	}
}

func TestCreateAssetRequest_Validate_RequestID(t *testing.T) {
	request := CreateAssetRequest{SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: "space1"}, Name: "Car", Category: const4assetus.CategoryVehicles}
	request.RequestID = "1"
	if err := request.Validate(); !validation.IsBadRequestError(err) {
		t.Errorf("err = %v, want a bad request", err)
	}
	request.Category = "SecretCategory"
	for requestID, echoed := range map[string]bool{"": true, "123e4567-e89b-12d3-a456-426614174000": false} {
		request.RequestID = requestID
		if err := request.Validate(); err == nil || strings.Contains(err.Error(), "Secret") != echoed {
			t.Errorf("request ID %q: err = %v", requestID, err)
		}
	}
}

func TestListAssetsRequest_Validate_Limit(t *testing.T) {
	request := ListAssetsRequest{SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: "space1"}}
	for limit, valid := range map[int]bool{-1: false, 0: true, 1: true, MaxAssetsPageSize: true, MaxAssetsPageSize + 1: false} {
		if request.Limit = limit; (request.Validate() == nil) != valid {
			t.Errorf("limit %d: err = %v", limit, request.Validate())
		}
	}
}
