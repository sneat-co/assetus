package dbo4assetus

import (
	"testing"

	"github.com/crediterra/money"
	"github.com/strongo/decimal"
)

func eur(v int64) money.Amount {
	return money.Amount{Currency: money.CurrencyEUR, Value: decimal.Decimal64p2(v)}
}

// TestPaymentTerms_Validate covers every branch of PaymentTerms.Validate.
func TestPaymentTerms_Validate(t *testing.T) {
	for name, tt := range map[string]struct {
		terms   PaymentTerms
		wantErr bool
	}{
		"valid both amounts": {
			terms: PaymentTerms{PerAsset: eur(2000), PerPerson: eur(1000), Prepay: PrepayOptional},
		},
		"valid perAsset only": {
			terms: PaymentTerms{PerAsset: eur(2000), Prepay: PrepayRequired},
		},
		"valid perPerson only": {
			terms: PaymentTerms{PerPerson: eur(1000), Prepay: PrepayOptional},
		},
		"negative perAsset": {
			terms:   PaymentTerms{PerAsset: eur(-100), PerPerson: eur(1000), Prepay: PrepayOptional},
			wantErr: true,
		},
		"negative perPerson": {
			terms:   PaymentTerms{PerAsset: eur(2000), PerPerson: eur(-100), Prepay: PrepayOptional},
			wantErr: true,
		},
		"both zero": {
			terms:   PaymentTerms{Prepay: PrepayOptional},
			wantErr: true,
		},
		"invalid perAsset currency": {
			terms: PaymentTerms{
				PerAsset: money.Amount{Currency: "ZZZ", Value: decimal.Decimal64p2(100)},
				Prepay:   PrepayOptional,
			},
			wantErr: true,
		},
		"invalid perPerson currency": {
			terms: PaymentTerms{
				PerPerson: money.Amount{Currency: "ZZZ", Value: decimal.Decimal64p2(100)},
				Prepay:    PrepayOptional,
			},
			wantErr: true,
		},
		"currency mismatch": {
			terms: PaymentTerms{
				PerAsset:  eur(2000),
				PerPerson: money.Amount{Currency: money.CurrencyUSD, Value: decimal.Decimal64p2(1000)},
				Prepay:    PrepayOptional,
			},
			wantErr: true,
		},
		"invalid prepay": {
			terms:   PaymentTerms{PerAsset: eur(2000), Prepay: "later"},
			wantErr: true,
		},
		"empty prepay": {
			terms:   PaymentTerms{PerAsset: eur(2000)},
			wantErr: true,
		},
	} {
		t.Run(name, func(t *testing.T) {
			err := tt.terms.Validate()
			if tt.wantErr && err == nil {
				t.Error("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

// TestAssetBase_Validate_DefaultPaymentTerms covers the AssetBase.Validate
// branch for the optional DefaultPaymentTerms field.
func TestAssetBase_Validate_DefaultPaymentTerms(t *testing.T) {
	a := validAssetBase()
	a.DefaultPaymentTerms = &PaymentTerms{PerAsset: eur(2000), Prepay: PrepayOptional}
	if err := a.Validate(); err != nil {
		t.Errorf("base with valid DefaultPaymentTerms: %v, want nil", err)
	}
	a.DefaultPaymentTerms = &PaymentTerms{Prepay: PrepayOptional} // both zero -> invalid
	if err := a.Validate(); err == nil {
		t.Error("base with invalid DefaultPaymentTerms: expected error, got nil")
	}
}
