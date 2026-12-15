package laraveladdressing_test

import (
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/bowerbird-si/laravel-go-addressing"
	"github.com/bowerbird-si/laravel-go-addressing/laraveladdressing"
)

func TestCountryAndSelectOptions(t *testing.T) {
	svc := laraveladdressing.NewService()
	be, err := svc.CountryOrFail("be", "fr")
	if err != nil {
		t.Fatal(err)
	}
	if be.CountryCode() != "BE" || be.Name() != "Belgique" || be.ThreeLetterCode() != "BEL" ||
		be.NumericCode() != "056" || be.CurrencyCode() != "EUR" || !slices.Contains(be.Timezones(), "Europe/Brussels") ||
		be.Locale() != "fr" || be.Base().CountryCode() != "BE" {
		t.Errorf("Belgian country metadata = %+v", be.Base())
	}
	if en, ok := svc.Country("be"); !ok || en.Name() != "Belgium" || !en.Is(be) || en.Is(nil) {
		t.Errorf("English and French countries should have different names and the same identity")
	}
	if _, err := svc.CountryOrFail("xx"); !errors.Is(err, laraveladdressing.ErrCountryNotFound) {
		t.Errorf("unknown country error = %v", err)
	}

	for _, locale := range []string{"en", "fr"} {
		countries := svc.Countries(locale)
		want, err := addressing.DefaultCountryRepository().GetOrderedList(locale)
		if err != nil {
			t.Fatal(err)
		}
		options := laraveladdressing.ToSelectOptions(countries)
		if len(options) != len(want) {
			t.Fatalf("country count = %d, want %d", len(options), len(want))
		}
		m := laraveladdressing.ToSelectMap(countries)
		for i, entry := range want {
			if options[i].Code != entry.Code || options[i].Name != entry.Name || m[entry.Code] != entry.Name {
				t.Fatalf("country %d = %v, want %v", i, options[i], entry)
			}
		}
		countries[0] = nil
		if svc.Countries(locale)[0] == nil {
			t.Fatal("editing returned slice corrupted service")
		}
	}
}

func TestSubdivisionEntities(t *testing.T) {
	svc := laraveladdressing.NewService()
	us, err := svc.CountryOrFail("us", "fr")
	if err != nil {
		t.Fatal(err)
	}
	if us.AdministrativeAreaLabel() != "state" || us.LocalityLabel() != "city" {
		t.Errorf("US labels = %q, %q", us.AdministrativeAreaLabel(), us.LocalityLabel())
	}
	co, err := us.AdministrativeAreaOrFail("co")
	if err != nil {
		t.Fatal(err)
	}
	if co.ID() != "CO" || co.Code() != "CO" || co.Name() != "Colorado" || co.Locale() != "fr" ||
		co.Parent() != nil || co.Country() != us || co.Base().ID() != "CO" || co.HasChildren() ||
		co.PostalCodePattern() != us.AddressFormat().PostalCodePattern() {
		t.Errorf("unexpected Colorado entity %+v", co.Base())
	}
	found, ok := us.AdministrativeAreaByName("colorado")
	if !ok || !co.Is(found) || co.Is(nil) {
		t.Errorf("Colorado lookup = %v, %v", found, ok)
	}
	found, ok = us.FindAdministrativeArea("Colorado")
	if !ok || !co.Is(found) {
		t.Errorf("Find Colorado = %v, %v", found, ok)
	}
	if _, err := us.AdministrativeAreaOrFail("XX"); !errors.Is(err, laraveladdressing.ErrAdministrativeAreaNotFound) {
		t.Errorf("unknown area error = %v", err)
	}

	cn, _ := svc.Country("CN")
	beijing, err := cn.AdministrativeAreaOrFail("bj")
	if err != nil || !beijing.HasChildren() || beijing.LocalName() != "北京市" || beijing.LocalCode() == "" {
		t.Fatalf("unexpected Beijing entity %v, %v", beijing, err)
	}
	if area, ok := cn.AdministrativeArea("BEIJING SHI"); !ok || !area.Is(beijing) {
		t.Errorf("case-insensitive non-ISO subdivision code = %v, %v", area, ok)
	}
	districts := beijing.Children()
	if len(districts) < 2 || !districts[0].Parent().Is(beijing.Subdivision()) ||
		districts[0].Is(districts[1]) || !districts[0].Is(beijing.Children()[0]) {
		t.Fatalf("unexpected children from Beijing: %v", districts)
	}
	options := laraveladdressing.SubdivisionsToSelectOptions(districts)
	optionMap := laraveladdressing.SubdivisionsToSelectMap(districts)
	if len(options) != len(districts) || options[0].Code != districts[0].Code() ||
		options[0].Name != districts[0].Name() || optionMap[options[0].Code] != districts[0].Name() {
		t.Errorf("unexpected district options %v", options)
	}
}

func TestServiceConcurrentLookups(t *testing.T) {
	svc := laraveladdressing.NewService()
	us, _ := svc.Country("us")
	var workers sync.WaitGroup
	for i := range 12 {
		locale := []string{"en", "fr", "nl"}[i%3]
		workers.Go(func() {
			list := svc.Countries(locale)
			be, ok := svc.Country("be", locale)
			if !ok || be.Locale() != locale || len(list) == 0 {
				t.Errorf("country lookup failed for locale %s", locale)
			}
			co, ok := us.AdministrativeArea("co")
			if !ok || co.PostalCodePattern() == "" {
				t.Error("Colorado lookup failed")
			}
		})
	}
	workers.Wait()
}
