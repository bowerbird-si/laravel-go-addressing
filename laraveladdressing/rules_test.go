package laraveladdressing_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/bowerbird-si/laravel-go-addressing"
	"github.com/bowerbird-si/laravel-go-addressing/laraveladdressing"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type addressInput struct {
	Country    any `json:"country"`
	Area       any `json:"administrative_area"`
	State      any `json:"state"`
	Province   any `json:"province"`
	Nation     any `json:"nation"`
	Department any `json:"department"`
	Value      any `json:"value"`
}

func ruleMessages(t *testing.T, ctx context.Context, input addressInput, check validation.Rule) []string {
	t.Helper()
	v := validation.Validator{Rules: validation.For(&input, rule.Field(&input.Value, check))}
	errs, err := v.Validate(ctx, validation.Input{Target: &input})
	if err != nil {
		t.Fatal(err)
	}
	return errs.Messages("value")
}

func assertRule(t *testing.T, ctx context.Context, input addressInput, check validation.Rule, want string) {
	t.Helper()
	messages := ruleMessages(t, ctx, input, check)
	if want == "" && len(messages) == 0 {
		return
	}
	if want != "" && len(messages) == 1 && messages[0] == want {
		return
	}
	t.Errorf("validation for %+v = %q, want %q", input, messages, want)
}

func TestCountryRules(t *testing.T) {
	for _, tc := range []struct {
		name    string
		check   laraveladdressing.CountryValidationRule
		valid   []string
		invalid string
		message string
	}{
		{"country", laraveladdressing.CountryRule(), []string{"BE", "be", "Belgium", "belgium"}, "ZZ", "The value field is not a valid country."},
		{"country_code", laraveladdressing.CountryCodeRule(), []string{"BE", "be"}, "Belgium", "The value field is not a valid country code."},
		{"country_name", laraveladdressing.CountryNameRule(), []string{"Belgium", "belgium"}, "BE", "The value field is not a valid country name."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, input := range tc.valid {
				assertRule(t, t.Context(), addressInput{Value: input}, tc.check, "")
			}
			for _, input := range []any{tc.invalid, "", nil, []any{"BE"}, []string{"BE"}, map[string]any{"country": "BE"}, true, 56} {
				assertRule(t, t.Context(), addressInput{Value: input}, tc.check, tc.message)
			}
			assertRule(t, t.Context(), addressInput{Value: tc.invalid}, tc.check.Message("Custom :attribute error."), "Custom value error.")
		})
	}
}

func TestRulesResolveServiceFromContext(t *testing.T) {
	fr := application(t, laraveladdressing.New(), map[string]string{"ADDRESSING_LOCALE": "fr"}).Context()
	assertRule(t, fr, addressInput{Value: "belgique"}, laraveladdressing.CountryNameRule(), "")
	assertRule(t, fr, addressInput{Country: "Belgique", Value: "1000"}, laraveladdressing.PostalCodeRule(), "")

	en := laraveladdressing.NewService()
	assertRule(t, fr, addressInput{Value: "Belgium"}, laraveladdressing.CountryNameRule().WithService(en), "")
	assertRule(t, t.Context(), addressInput{Value: "Belgique"}, laraveladdressing.CountryNameRule().
		WithService(laraveladdressing.NewService(laraveladdressing.WithLocale("fr"))), "")

	unregistered := laraveltest.New(t, laravel.Options{}).Context()
	assertRule(t, unregistered, addressInput{Value: "Belgium"}, laraveladdressing.CountryRule(), "")
}

func TestAdministrativeAreaRules(t *testing.T) {
	svc := laraveladdressing.NewService()
	us, _ := svc.Country("US")
	for _, tc := range []struct {
		name             string
		check            laraveladdressing.AdministrativeAreaValidationRule
		customFieldCheck laraveladdressing.AdministrativeAreaValidationRule
		valid            []string
		invalid          string
		suffix           string
	}{
		{"area", laraveladdressing.AdministrativeAreaRule(), laraveladdressing.AdministrativeAreaRule("nation"), []string{"co", "COLORADO"}, "ZZ", ""},
		{"code", laraveladdressing.AdministrativeAreaCodeRule(), laraveladdressing.AdministrativeAreaCodeRule("nation"), []string{"CO", "co"}, "COLORADO", " code"},
		{"name", laraveladdressing.AdministrativeAreaNameRule(), laraveladdressing.AdministrativeAreaNameRule("nation"), []string{"Colorado", "colorado"}, "CO", " name"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, value := range tc.valid {
				assertRule(t, t.Context(), addressInput{Country: "us", Value: value}, tc.check, "")
			}
			for _, value := range []any{tc.invalid, "", 42, true, []string{"CO"}, map[string]any{"code": "CO"}} {
				assertRule(t, t.Context(), addressInput{Country: "United States", Value: value}, tc.check,
					"The value field is not a valid state"+tc.suffix+".")
			}
			for _, country := range []any{nil, "", "XX", []string{"US"}} {
				assertRule(t, t.Context(), addressInput{Country: country, Value: tc.valid[0]}, tc.check,
					"The value field is not a valid administrative area"+tc.suffix+".")
			}
			for _, country := range []string{"IE", "BE", "ZA"} {
				assertRule(t, t.Context(), addressInput{Country: country, Value: ""}, tc.check, "")
			}
			assertRule(t, t.Context(), addressInput{Country: "ZA", Value: "Example Region"}, tc.check, "")
			assertRule(t, t.Context(), addressInput{Country: "BE", Value: false}, tc.check, "The value field is not a valid administrative area"+tc.suffix+".")
			assertRule(t, t.Context(), addressInput{Nation: "US", Value: tc.valid[0]}, tc.customFieldCheck, "")
			assertRule(t, t.Context(), addressInput{Value: tc.valid[0]}, tc.check.ForCountry(us), "")
			assertRule(t, t.Context(), addressInput{Value: tc.invalid}, tc.check.ForCountry(us).Message("Bad :type for :attribute."), "Bad state for value.")
		})
	}
}

func TestPostalCodeRule(t *testing.T) {
	check := laraveladdressing.PostalCodeRule()
	for _, code := range []string{"1000", "2000", "9000"} {
		assertRule(t, t.Context(), addressInput{Country: "BE", Value: code}, check, "")
	}
	for _, code := range []any{"100", "10000", "B-1000", "A1000", "1000\n", "", []string{"1000"}, []any{"1000"}, 1000, false} {
		assertRule(t, t.Context(), addressInput{Country: "BE", Value: code}, check, "The value field does not seem to be a valid postal.")
	}
	for _, country := range []any{nil, "", "XX", 56} {
		assertRule(t, t.Context(), addressInput{Country: country, Value: "1000"}, check, "The value field does not seem to be a valid postal code.")
	}

	assertRule(t, t.Context(), addressInput{Country: "IE", Value: ""}, check, "")
	assertRule(t, t.Context(), addressInput{Country: "US", State: "CO", Value: "80202"}, check, "")
	assertRule(t, t.Context(), addressInput{Country: "US", Area: "Colorado", Value: "80202-1234"}, check, "")
	assertRule(t, t.Context(), addressInput{Country: "US", State: "CO", Value: "802"}, check, "The value field does not seem to be a valid zip.")
	assertRule(t, t.Context(), addressInput{Country: "CA", Province: "QC", Value: "h0h 0h0"}, check, "")

	for _, input := range []addressInput{
		{Country: "CO", Area: "DC", State: "ANT", Value: "110111"},
		{Country: "CO", Area: "", State: "DC", Province: "ANT", Value: "110111"},
		{Country: "CO", Province: "DC", Value: "110111"},
		{Country: "CN", Province: "MO", Value: "999078"},
	} {
		assertRule(t, t.Context(), input, check, "")
	}
	for _, input := range []addressInput{
		{Country: "CO", Area: "DC", State: "ANT", Value: "050001"},
		{Country: "CO", State: "DC", Value: "050001"},
		{Country: "CN", Province: "MO", Value: "123456"},
	} {
		assertRule(t, t.Context(), input, check, "The value field does not seem to be a valid postal.")
	}

	custom := laraveladdressing.PostalCodeRule("nation", "department").Message("Invalid :type in :attribute.")
	assertRule(t, t.Context(), addressInput{Nation: "CO", Department: "DC", Area: "ANT", Value: "110111"}, custom, "")
	assertRule(t, t.Context(), addressInput{Nation: "CO", Department: "DC", Area: "ANT", Value: "050001"}, custom, "Invalid postal in value.")
	co, _ := laraveladdressing.NewService().Country("CO")
	dc, _ := co.AdministrativeArea("DC")
	assertRule(t, t.Context(), addressInput{Area: "ANT", Value: "110111"}, check.ForCountry(co, dc.Subdivision()), "")
	assertRule(t, t.Context(), addressInput{Value: "050001"}, check.ForCountry(co, dc.Subdivision()), "The value field does not seem to be a valid postal.")
}

func TestAddressRule(t *testing.T) {
	addr := addressing.NewAddress().WithCountryCode("BE").WithLocality("Example City").
		WithAddressLine1("10 Example Street").WithPostalCode("1000").
		WithGivenName("Example").WithFamilyName("Recipient")
	type addressForm struct {
		Address addressing.Address `json:"address"`
	}
	input := addressForm{Address: addr}
	assertAddress := func(check validation.Rule, expectValid bool) {
		t.Helper()
		errs, err := validation.Validate(t.Context(), &input, rule.Field(&input.Address, check))
		if err != nil || (len(errs.Messages("address")) == 0) != expectValid {
			t.Fatalf("Address validation = %+v, %v, valid wanted %v", errs, err, expectValid)
		}
	}
	assertAddress(laraveladdressing.AddressRule(), true)
	input.Address = addr.WithPostalCode("abc")
	assertAddress(laraveladdressing.AddressRule(), false)
	assertAddress(laraveladdressing.AddressRule(addressing.WithValidatePostalCode(false)), true)
	assertRule(t, t.Context(), addressInput{Value: "address"}, laraveladdressing.AddressRule(), "The value field is not a valid address.")
}

type shippingForm struct {
	Country    string `json:"country"`
	State      string `json:"state"`
	PostalCode string `json:"postal_code"`
}

func (f *shippingForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Country, laraveladdressing.CountryRule()),
		rule.Field(&f.State, laraveladdressing.AdministrativeAreaRule()),
		rule.Field(&f.PostalCode, laraveladdressing.PostalCodeRule()),
	)
}

func TestRulesInHTTPRequest(t *testing.T) {
	// Default Laravel middleware (including ConvertEmptyStrings) stays enabled.
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{laraveladdressing.New()},
		Routes: laravel.Routes{
			Bare: func(router *routing.Router, _ *config.Config) {
				router.Post("/shipping", func(req *web.Request) *web.Response {
					if _, err := req.Validate[shippingForm](); err != nil {
						return web.Fail(err)
					}
					return web.NoContent()
				})
			},
		},
	}, laraveltest.Env(map[string]string{"ADDRESSING_LOCALE": "fr"}))

	client.PostJSON("/shipping", shippingForm{Country: "Belgique", PostalCode: "1000"}).
		AssertStatus(http.StatusNoContent)
	client.PostJSON("/shipping", shippingForm{Country: "BE", State: "", PostalCode: "1000"}).
		AssertStatus(http.StatusNoContent)
	client.PostJSON("/shipping", shippingForm{Country: "IE", State: "", PostalCode: ""}).
		AssertStatus(http.StatusNoContent)
	client.PostJSON("/shipping", shippingForm{Country: "Belgique", PostalCode: "10000"}).
		AssertStatus(http.StatusUnprocessableEntity).AssertInvalid("postal_code")
	client.PostJSON("/shipping", shippingForm{Country: "US", State: "", PostalCode: "80202"}).
		AssertStatus(http.StatusUnprocessableEntity).AssertInvalid("state")
	client.PostJSON("/shipping", shippingForm{Country: "US", State: "CO", PostalCode: "80202"}).
		AssertStatus(http.StatusNoContent)
	client.PostJSON("/shipping", map[string]any{"country": "BE", "state": "", "postal_code": 1000}).
		AssertStatus(http.StatusUnprocessableEntity).AssertInvalid("postal_code")
}

func TestConfigRejectsUnresolvableLocales(t *testing.T) {
	cfg := laraveladdressing.DefaultConfig()
	cfg.Locale = "zz"
	cfg.FallbackLocale = "qq"
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected unresolvable locales to fail Config.Validate")
	}
}

func TestAdministrativeAreasSelectHelpers(t *testing.T) {
	svc := laraveladdressing.NewService()
	us, ok := svc.Country("US")
	if !ok {
		t.Fatal("expected US country")
	}
	areas := us.AdministrativeAreas()
	opts := laraveladdressing.AdministrativeAreasToSelectOptions(areas)
	if len(opts) != len(areas) || len(opts) == 0 {
		t.Fatalf("len(opts) = %d, want %d", len(opts), len(areas))
	}
	m := laraveladdressing.AdministrativeAreasToSelectMap(areas)
	if m["PA"] != "Pennsylvania" {
		t.Fatalf("map[PA] = %q, want Pennsylvania", m["PA"])
	}
}
