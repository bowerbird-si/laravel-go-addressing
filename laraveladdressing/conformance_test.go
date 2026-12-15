package laraveladdressing_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-addressing/internal/conformance"
	"github.com/bowerbird-si/laravel-go-addressing/laraveladdressing"
	"go.laravel.com/laraveltest"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type laravelFixture struct {
	conformance.Case
	Code, Locale, Name, Input string
	CountryCode               string `json:"country_code"`
	Data                      map[string]any
	Rules                     map[string]string
	Sample                    map[string]string
	Status                    int
	Label                     string
	ResponseCountryCode       string            `json:"response_country_code"`
	OptionsSample             map[string]string `json:"options_sample"`
	OptionsCount              *int              `json:"options_count"`
}

func TestLaravelMatchesPHPFixtures(t *testing.T) {
	const fixtures = "../testdata/conformance"
	client := application(t, laraveladdressing.New(), map[string]string{"APP_LOCALE": "en", "APP_DEBUG": "false"})
	ctx := client.Context()
	service := laraveladdressing.From(ctx)
	count := conformance.Replay(t, fixtures+"/laravel.json", func(t *testing.T, c laravelFixture) {
		var got any
		switch c.Op {
		case "config_defaults":
			cfg := laraveladdressing.DefaultConfig()
			got = map[string]any{"routes": map[string]any{"enabled": cfg.RoutesEnabled, "prefix": cfg.RoutePrefix}}
		case "translations":
			got = laraveladdressing.ValidationMessages(c.Locale)
		case "country":
			if country, ok := service.Country(c.Code, c.Locale); ok {
				got = map[string]any{
					"country_code": country.CountryCode(), "name": country.Name(),
					"administrative_area_label": conformance.Nullable(country.AdministrativeAreaLabel()),
					"locality_label":            conformance.Nullable(country.LocalityLabel()),
					"administrative_area_count": len(country.AdministrativeAreas()),
				}
			}
		case "country_or_fail":
			_, err := service.CountryOrFail(c.Code, c.Locale)
			got = adapterException(t, err, laraveladdressing.ErrCountryNotFound, "CountryNotFoundException")
		case "country_by_name":
			if country, ok := service.CountryByName(c.Name, c.Locale); ok {
				got = country.CountryCode()
			}
		case "find_country":
			if country, ok := service.FindCountry(c.Input, c.Locale); ok {
				got = country.CountryCode()
			}
		case "country_is":
			us, err := service.CountryOrFail("US")
			conformance.NoError(t, err)
			usAgain, err := service.CountryOrFail("US")
			conformance.NoError(t, err)
			be, err := service.CountryOrFail("BE")
			conformance.NoError(t, err)
			got = map[string]bool{"us_is_us": us.Is(usAgain), "us_is_be": us.Is(be), "us_is_null": us.Is(nil)}
		case "administrative_area", "administrative_area_or_fail", "administrative_area_by_name", "find_administrative_area", "to_select_array":
			country, err := service.CountryOrFail(c.CountryCode, c.Locale)
			conformance.NoError(t, err)
			if c.Op == "to_select_array" {
				areas := country.AdministrativeAreas()
				subdivisions := make([]*laraveladdressing.Subdivision, 0, len(areas))
				for _, area := range areas {
					subdivisions = append(subdivisions, area.Subdivision())
				}
				checkOptions(t, laraveladdressing.SubdivisionsToSelectMap(subdivisions), c.Sample)
				return
			}
			got = fixtureArea(t, c, country)
		case "validate":
			got = fixtureValidation(t, ctx, c)
		case "route_countries", "route_admin_areas", "route_admin_areas_not_found":
			checkFixtureRoute(t, client, c)
			return
		default:
			t.Fatalf("unsupported Laravel operation %q", c.Op)
		}
		conformance.Equal(t, got, c.Expected)
	})
	conformance.CheckCount(t, fixtures, "laravel", count)
}

func fixtureArea(t *testing.T, c laravelFixture, country *laraveladdressing.Country) any {
	t.Helper()
	switch c.Op {
	case "administrative_area":
		if area, ok := country.AdministrativeArea(c.Code); ok {
			return map[string]string{"code": area.Code(), "name": area.Name(), "locale": area.Locale()}
		}
	case "administrative_area_or_fail":
		_, err := country.AdministrativeAreaOrFail(c.Code)
		return adapterException(t, err, laraveladdressing.ErrAdministrativeAreaNotFound, "AdministrativeAreaNotFoundException")
	case "administrative_area_by_name":
		if area, ok := country.AdministrativeAreaByName(c.Name); ok {
			return area.Code()
		}
	case "find_administrative_area":
		if area, ok := country.FindAdministrativeArea(c.Input); ok {
			return area.Code()
		}
	}
	return nil
}

func adapterException(t *testing.T, err, sentinel error, class string) map[string]any {
	t.Helper()
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected %v, got %v", sentinel, err)
	}
	return map[string]any{
		"ok": false, "exception": "Galahad\\LaravelAddressing\\Exceptions\\" + class,
		"message": err.Error(),
	}
}

func checkOptions(t *testing.T, options, sample map[string]string) {
	t.Helper()
	for code, want := range sample {
		got, present := options[code]
		if !present || got != want {
			t.Errorf("option %q = %q (present: %t), want %q", code, got, present, want)
		}
	}
}

func checkFixtureRoute(t *testing.T, client *laraveltest.Client, c laravelFixture) {
	t.Helper()
	path := "/galahad/addressing/countries"
	if c.Op != "route_countries" {
		path += "/" + c.CountryCode + "/administrative-areas"
	}
	response := client.WithHeader("Accept", "application/json").Get(path)
	if c.Op == "route_admin_areas_not_found" {
		response.AssertStatus(http.StatusNotFound)
		var failure struct{ Message string }
		conformance.NoError(t, json.Unmarshal([]byte(response.Body), &failure))
		conformance.Equal(t, map[string]any{
			"ok": false, "exception": "Symfony\\Component\\HttpKernel\\Exception\\NotFoundHttpException",
			"message": failure.Message,
		}, c.Expected)
		return
	}
	response.AssertStatus(c.Status).AssertHeader("Content-Type", "application/json")
	label, countryCode, entries := decodeSelection(t, response.Body)
	conformance.Value(t, label, c.Label)
	conformance.Value(t, countryCode, c.ResponseCountryCode)
	options := make(map[string]string, len(entries))
	for _, entry := range entries {
		options[entry.Code] = entry.Name
	}
	checkOptions(t, options, c.OptionsSample)
	if c.OptionsCount != nil {
		conformance.Value(t, len(entries), *c.OptionsCount)
		if *c.OptionsCount == 0 {
			var body struct{ Options json.RawMessage }
			conformance.NoError(t, json.Unmarshal([]byte(response.Body), &body))
			if !bytes.Equal(body.Options, []byte("[]")) {
				t.Errorf("empty options = %s, want []", body.Options)
			}
		}
	}
}

func fixtureValidation(t *testing.T, ctx context.Context, c laravelFixture) bool {
	t.Helper()
	var form struct {
		Country    any `json:"country"`
		State      any `json:"state"`
		PostalCode any `json:"postal_code"`
		Code       any `json:"code"`
	}
	fields := map[string]*any{"country": &form.Country, "state": &form.State, "postal_code": &form.PostalCode, "code": &form.Code}
	for name, value := range c.Data {
		if ptr := fields[name]; ptr != nil {
			*ptr = value
		} else {
			t.Fatalf("unsupported validation input %q", name)
		}
	}
	var rules []validation.FieldRules
	for field, spec := range c.Rules {
		ptr := fields[field]
		if ptr == nil {
			t.Fatalf("unsupported validation field %q", field)
		}
		rules = append(rules, rule.Field(ptr, fixtureRule(t, spec)))
	}
	if len(rules) == 0 {
		t.Fatal("fixture defines no validation rules")
	}
	v := validation.Validator{Rules: validation.For(&form, rules...)}
	failures, err := v.Validate(ctx, validation.Input{Target: &form, Data: c.Data})
	conformance.NoError(t, err)
	return len(failures) == 0
}

func fixtureRule(t *testing.T, spec string) validation.Rule {
	t.Helper()
	name, params, hasParams := strings.Cut(spec, ":")
	var fields []string
	if hasParams {
		fields = strings.Split(params, ",")
	}
	switch name {
	case "country":
		return laraveladdressing.CountryRule()
	case "country_code":
		return laraveladdressing.CountryCodeRule()
	case "country_name":
		return laraveladdressing.CountryNameRule()
	case "administrative_area":
		return laraveladdressing.AdministrativeAreaRule(fields...)
	case "administrative_area_code":
		return laraveladdressing.AdministrativeAreaCodeRule(fields...)
	case "administrative_area_name":
		return laraveladdressing.AdministrativeAreaNameRule(fields...)
	case "postal_code":
		return laraveladdressing.PostalCodeRule(fields...)
	default:
		t.Fatalf("unsupported validation rule %q", name)
		return nil
	}
}

func TestValidationTranslationSelection(t *testing.T) {
	const ptBR = "PT_BR"
	client := application(t, laraveladdressing.New(), map[string]string{"ADDRESSING_LOCALE": ptBR})
	input := addressInput{Country: "US", Value: "invalid"}
	messages := laraveladdressing.ValidationMessages(ptBR)
	for key, message := range messages {
		t.Run(key, func(t *testing.T) {
			want := strings.ReplaceAll(message, ":attribute", "value")
			assertRule(t, client.Context(), input, fixtureRule(t, key), want)
		})
	}
	delete(messages, "country")
	conformance.Value(t, len(laraveladdressing.ValidationMessages(ptBR)), 7)
	conformance.Value(t, laraveladdressing.ValidationMessages("unknown"), laraveladdressing.ValidationMessages("en"))
	conformance.Value(t, laraveladdressing.ValidationMessage("en", "postal_code", ""), "The :attribute field does not seem to be a valid :type.")
	conformance.Value(t, laraveladdressing.ValidationMessage("en", "postal_code", "zip"), "The :attribute field does not seem to be a valid zip.")
	en := laraveladdressing.NewService()
	assertRule(t, client.Context(), input, laraveladdressing.CountryRule().WithService(en), "The value field is not a valid country.")
	assertRule(t, client.Context(), input, laraveladdressing.AdministrativeAreaRule().Message("Custom :type for :attribute."), "Custom state for value.")
}
