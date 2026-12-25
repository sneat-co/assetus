package dbo4assetus

import (
	"math"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/crediterra/money"
)

// fill sets v to some value that is not its zero value.
func fill(v reflect.Value) {
	switch v.Kind() {
	case reflect.String:
		v.SetString("x")
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int, reflect.Int64:
		v.SetInt(7)
	case reflect.Float64:
		v.SetFloat(7)
	case reflect.Interface:
		v.Set(reflect.ValueOf("x"))
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		fill(v.Elem())
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
		fill(v.Index(0))
	case reflect.Map:
		key, value := reflect.New(v.Type().Key()).Elem(), reflect.New(v.Type().Elem()).Elem()
		fill(key)
		fill(value)
		v.Set(reflect.MakeMap(v.Type()))
		v.SetMapIndex(key, value)
	case reflect.Struct:
		if v.Type() == reflect.TypeFor[time.Time]() {
			v.Set(reflect.ValueOf(time.Unix(7, 0)))
			return
		}
		for i := range v.NumField() {
			if v.Type().Field(i).IsExported() {
				fill(v.Field(i))
			}
		}
	default:
		panic("the test cannot fill a " + v.Kind().String())
	}
}

// storedFields calls f for every field of the stored record.
func storedFields(v reflect.Value, f func(name string, field reflect.Value)) {
	for i := range v.NumField() {
		field := v.Type().Field(i)
		switch {
		case field.Anonymous:
			storedFields(v.Field(i), f)
		case field.IsExported():
			f(field.Name, v.Field(i))
		}
	}
}

func TestRevision_ChangesWithEveryStoredField(t *testing.T) {
	before := new(AssetDbo).Revision()
	if before == "" {
		t.Fatal("no revision")
	}
	seen := map[string]string{before: "nothing"}
	asset := new(AssetDbo)
	storedFields(reflect.ValueOf(asset).Elem(), func(name string, field reflect.Value) {
		fill(field)
		after := asset.Revision()
		if other, ok := seen[after]; ok || after == "" {
			t.Errorf("revision %q after a change of %s is the same as after a change of %s", after, name, other)
		}
		seen[after] = name
	})
	if len(seen) < 40 {
		t.Errorf("only %d fields were checked", len(seen))
	}
}

// Every time in the record needs the precision of its stored copy. A new time
// field must be added to Revision and to this list.
func TestRevision_KnowsEveryTime(t *testing.T) {
	var times []string
	var find func(path string, typ reflect.Type)
	find = func(path string, typ reflect.Type) {
		switch typ.Kind() {
		case reflect.Pointer, reflect.Slice, reflect.Map:
			find(path, typ.Elem())
		case reflect.Struct:
			if typ == reflect.TypeFor[time.Time]() {
				times = append(times, path)
				return
			}
			for field := range typ.Fields() {
				if field.Anonymous {
					find(path, field.Type)
				} else if field.IsExported() {
					find(path+"."+field.Name, field.Type)
				}
			}
		}
	}
	find("", reflect.TypeFor[AssetDbo]())
	want := []string{".AcquisitionDate", ".DefaultPaymentTerms.Deadline", ".CreatedAt", ".UpdatedAt", ".DeletedAt"}
	if !slices.Equal(times, want) {
		t.Errorf("times in the record = %v, want %v", times, want)
	}
}

func TestRevision_IsTheSameForTheStoredTime(t *testing.T) {
	inMemory := time.Date(2027, 1, 10, 9, 30, 0, 123456789, time.FixedZone("", 3600))
	stored := inMemory.UTC().Truncate(time.Microsecond)
	newAsset := func(at time.Time) *AssetDbo {
		asset := new(AssetDbo)
		asset.CreatedAt, asset.UpdatedAt, asset.DeletedAt = at, at, at
		asset.AcquisitionDate = &at
		asset.DefaultPaymentTerms = &PaymentTerms{Deadline: &at, PerAsset: money.Amount{Currency: "EUR", Value: 100}}
		return asset
	}
	a := newAsset(inMemory)
	if a.Revision() != newAsset(stored).Revision() {
		t.Error("the revision differs from the one of the stored copy")
	}
	if !a.UpdatedAt.Equal(inMemory) || !a.AcquisitionDate.Equal(inMemory) || !a.DefaultPaymentTerms.Deadline.Equal(inMemory) {
		t.Error("Revision changed the asset")
	}
	if a.Revision() == newAsset(stored.Add(time.Microsecond)).Revision() {
		t.Error("the revision is the same one microsecond later")
	}
}

func TestRevision_IsEmptyIfTheAssetCannotBeSent(t *testing.T) {
	asset := new(AssetDbo)
	asset.PurchasePrice = &MonetaryAmount{Value: math.NaN()}
	if got := asset.Revision(); got != "" {
		t.Errorf("Revision() = %q", got)
	}
}
