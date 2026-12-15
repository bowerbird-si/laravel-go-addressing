package addressing_test

import (
	"slices"
	"testing"

	"github.com/bowerbird-si/laravel-go-addressing"
)

func TestCookbookBelgianFormatting(t *testing.T) {
	addr := addressing.NewAddress().
		WithCountryCode("BE").
		WithOrganization("Example Logistics NV").
		WithGivenName("Jane").
		WithFamilyName("Van Placeholder").
		WithAddressLine1("Voorbeeldstraat 42").
		WithAddressLine2("Bus 3").
		WithPostalCode("1000").
		WithLocality("Brussel")

	display, err := addressing.NewDefaultFormatter().Format(
		addr,
		addressing.WithLocale("nl"),
		addressing.WithHTML(false),
	)
	if err != nil {
		t.Fatalf("Format display: %v", err)
	}
	wantDisplay := "Example Logistics NV\nJane Van Placeholder\nVoorbeeldstraat 42\nBus 3\n1000 Brussel\nBelgië"
	if display != wantDisplay {
		t.Fatalf("display = %q, want %q", display, wantDisplay)
	}

	label, err := addressing.NewPostalLabelFormatter().Format(
		addr,
		addressing.WithOriginCountry("FR"),
		addressing.WithLocale("fr"),
	)
	if err != nil {
		t.Fatalf("Format label: %v", err)
	}
	wantLabel := "Example Logistics NV\nJane Van Placeholder\nVoorbeeldstraat 42\nBus 3\n1000 BRUSSEL\nBELGIQUE - BELGIUM"
	if label != wantLabel {
		t.Fatalf("label = %q, want %q", label, wantLabel)
	}
}

func TestCookbookShippingZone(t *testing.T) {
	zone, err := addressing.NewZone(addressing.ZoneDefinition{
		ID:    "eu_custom",
		Label: "Belgium plus selected Austrian postal codes",
		Territories: []addressing.ZoneTerritoryDefinition{
			{CountryCode: "BE", ExcludedPostalCodes: "1000"},
			{CountryCode: "AT", IncludedPostalCodes: "6691, 6991:6993"},
		},
	})
	if err != nil {
		t.Fatalf("NewZone: %v", err)
	}

	antwerp := addressing.NewAddress().WithCountryCode("BE").WithPostalCode("2000")
	brussels := addressing.NewAddress().WithCountryCode("BE").WithPostalCode("1000")
	mittelberg := addressing.NewAddress().WithCountryCode("AT").WithPostalCode("6992")

	if !zone.Match(antwerp) {
		t.Fatal("expected Antwerp to match")
	}
	if zone.Match(brussels) {
		t.Fatal("expected Brussels 1000 to be excluded")
	}
	if !zone.Match(mittelberg) {
		t.Fatal("expected AT 6992 to match")
	}
}

func TestCookbookFieldOverrides(t *testing.T) {
	beFormat := addressing.DefaultAddressFormatRepository().Get("BE")
	overrides, err := addressing.NewFieldOverrides(map[addressing.AddressField]addressing.FieldOverride{
		addressing.FieldOrganization: addressing.OverrideHidden,
		addressing.FieldGivenName:    addressing.OverrideOptional,
	})
	if err != nil {
		t.Fatalf("NewFieldOverrides: %v", err)
	}

	rows := addressing.GroupedFields(beFormat.Format(), &overrides)
	if len(rows) != 5 {
		t.Fatalf("len(rows) = %d, want 5", len(rows))
	}
	if !slices.Equal(rows[0], []addressing.AddressField{addressing.FieldGivenName, addressing.FieldFamilyName}) {
		t.Fatalf("rows[0] = %v, want [givenName familyName]", rows[0])
	}
	if !slices.Equal(rows[4], []addressing.AddressField{addressing.FieldPostalCode, addressing.FieldLocality}) {
		t.Fatalf("rows[4] = %v, want [postalCode locality]", rows[4])
	}

	required := addressing.RequiredFieldsWithOverrides(beFormat, overrides)
	wantRequired := []addressing.AddressField{
		addressing.FieldAddressLine1,
		addressing.FieldLocality,
		addressing.FieldPostalCode,
		addressing.FieldFamilyName,
	}
	if !slices.Equal(required, wantRequired) {
		t.Fatalf("required = %v, want %v", required, wantRequired)
	}
}
