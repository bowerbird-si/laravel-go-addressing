package laraveladdressing_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-addressing"
	"github.com/bowerbird-si/laravel-go-addressing/laraveladdressing"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/lang"
	"go.laravel.com/laraveltest"
)

func application(t *testing.T, pkg laravel.Package, env map[string]string) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{Packages: []laravel.Package{pkg}}, laraveltest.Env(env))
}

func TestPackageConfigAndFacade(t *testing.T) {
	pkg := laraveladdressing.New(nil)
	first := application(t, pkg, map[string]string{
		"APP_LOCALE":                "fr",
		"APP_FALLBACK_LOCALE":       "nl",
		"ADDRESSING_ROUTES_ENABLED": "false",
		"ADDRESSING_ROUTE_PREFIX":   "/api/address/",
	}).Context()
	second := application(t, pkg, map[string]string{
		"APP_LOCALE":                 "fr",
		"APP_FALLBACK_LOCALE":        "nl",
		"ADDRESSING_LOCALE":          "en",
		"ADDRESSING_FALLBACK_LOCALE": "fr",
	}).Context()

	dutch := lang.WithLocale(first, "nl")
	if be, ok := laraveladdressing.FindCountry(dutch, "België"); !ok || be.Name() != "België" {
		t.Fatalf("request language = %v", be)
	}
	if be, ok := laraveladdressing.CountryOf(dutch, "be", "en"); !ok || be.Name() != "Belgium" {
		t.Fatalf("call override = %v", be)
	}
	if be, ok := laraveladdressing.CountryOf(lang.WithLocale(second, "nl"), "be"); !ok || be.Name() != "Belgium" {
		t.Fatalf("configured language = %v", be)
	}
	got := laraveladdressing.ConfigFrom(first)
	want := laraveladdressing.Config{RoutesEnabled: false, RoutePrefix: "api/address", Locale: "fr", FallbackLocale: "nl"}
	if got != want {
		t.Errorf("config = %+v, want %+v", got, want)
	}
	got = laraveladdressing.ConfigFrom(second)
	want = laraveladdressing.Config{RoutesEnabled: true, RoutePrefix: "galahad/addressing", Locale: "en", FallbackLocale: "fr"}
	if got != want || laraveladdressing.From(first) == laraveladdressing.From(second) {
		t.Fatalf("second config = %+v, want its own service with %+v", got, want)
	}

	be, err := laraveladdressing.CountryOrFail(first, "be")
	if err != nil || be.Name() != "Belgique" {
		t.Fatalf("French country = %v, %v", be, err)
	}
	if en, ok := laraveladdressing.CountryOf(second, "be"); !ok || en.Name() != "Belgium" {
		t.Fatalf("English country = %v, %v", en, ok)
	}
	if fr, ok := laraveladdressing.CountryOf(second, "be", "zz"); !ok || fr.Name() != "Belgique" {
		t.Fatalf("fallback to French = %v, %v", fr, ok)
	}
	if name, ok := laraveladdressing.CountryByName(first, "BELGIQUE"); !ok || !be.Is(name) {
		t.Errorf("lookup by name = %v, %v", name, ok)
	}
	if name, ok := laraveladdressing.FindCountry(first, "Belgique"); !ok || !be.Is(name) {
		t.Errorf("find by name = %v, %v", name, ok)
	}
	if countries := laraveladdressing.Countries(first); len(countries) < 200 {
		t.Errorf("country list length = %d", len(countries))
	}
}

func TestInvalidConfig(t *testing.T) {
	for _, prefix := range []string{"foo/{wildcard}", "/a//b", "foo/../bar", "a?b", "a b", "foo/%2e", "foo#bar"} {
		cfg := laraveladdressing.DefaultConfig()
		cfg.RoutePrefix = prefix
		if err := cfg.Validate(); !errors.Is(err, laraveladdressing.ErrInvalidConfig) {
			t.Errorf("Validate with prefix %q = %v", prefix, err)
		}
	}
	var nilPackage *laraveladdressing.Package
	if err := nilPackage.Register(nil); !errors.Is(err, laraveladdressing.ErrInvalidConfig) {
		t.Errorf("Register on nil package = %v", err)
	}
	for _, tc := range []struct {
		env map[string]string
		pkg *laraveladdressing.Package
	}{
		{nil, laraveladdressing.New(func(c *laraveladdressing.Config) { c.Locale = "" })},
		{map[string]string{"ADDRESSING_ROUTES_ENABLED": "invalid"}, laraveladdressing.New()},
	} {
		app, err := laravel.New(laravel.Options{
			Env:      config.NewEnv(tc.env),
			Packages: []laravel.Package{tc.pkg},
		})
		if app != nil {
			t.Cleanup(func() { _ = app.Close() })
		}
		if !errors.Is(err, laraveladdressing.ErrInvalidConfig) {
			t.Errorf("New with invalid package = %v", err)
		}
	}
}

func TestCountriesRoutes(t *testing.T) {
	client := application(t, &laraveladdressing.Package{}, nil)
	const base = "/galahad/addressing/countries"
	for _, locale := range []string{"en", "fr"} {
		res := client.Get(base+"?locale="+locale).AssertOK().AssertHeader("Content-Type", "application/json")
		label, code, options := decodeSelection(t, res.Body)
		want := laraveladdressing.ToSelectOptions(laraveladdressing.Countries(client.Context(), locale))
		if label != "Countries" || code != "" || !slices.Equal(options, want) {
			t.Fatalf("unexpected %s country list response", locale)
		}
		name := map[string]string{"en": "Belgium", "fr": "Belgique"}[locale]
		if !slices.Contains(options, laraveladdressing.SelectOption{Code: "BE", Name: name}) {
			t.Errorf("BE missing or mislocalized in %s list", locale)
		}
		if len(res.Header.Values("Set-Cookie")) != 0 || res.Request.HasSession() {
			t.Error("country route started a session")
		}
	}
	for _, tc := range []struct {
		code, label string
	}{
		{"us", "States"},
		{"ca", "Provinces"},
		{"be", "States"},
		{"ie", "Counties"},
	} {
		t.Run(tc.code, func(t *testing.T) {
			res := client.Get(base+"/"+tc.code+"/administrative-areas?locale=fr").
				AssertOK().AssertHeader("Content-Type", "application/json")
			label, code, options := decodeSelection(t, res.Body)
			if label != tc.label || code != tc.code {
				t.Errorf("label and code = %q, %q, want %q, %q", label, code, tc.label, tc.code)
			}
			subdivisions, err := addressing.DefaultSubdivisionRepository().GetAll([]string{strings.ToUpper(tc.code)})
			if err != nil || len(options) != len(subdivisions) {
				t.Fatalf("options length = %d, want %d (%v)", len(options), len(subdivisions), err)
			}
			for i, sub := range subdivisions {
				if want := (laraveladdressing.SelectOption{Code: sub.ID(), Name: sub.Name()}); options[i] != want {
					t.Fatalf("option %d = %v, want %v", i, options[i], want)
				}
			}
		})
	}
	client.Get(base + "/xx/administrative-areas").AssertStatus(http.StatusNotFound)
}

func TestRoutesCustomPrefixAndDisabled(t *testing.T) {
	for _, tc := range []struct {
		name, prefix, path string
		enabled            bool
	}{
		{"environment", "///api/geo///", "/api/geo/countries", true},
		{"root", "///", "/countries", true},
		{"disabled", "galahad/addressing", "/galahad/addressing/countries", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := map[string]string{"ADDRESSING_ROUTE_PREFIX": tc.prefix}
			if !tc.enabled {
				env["ADDRESSING_ROUTES_ENABLED"] = "off"
			}
			client := application(t, laraveladdressing.New(), env)
			if tc.enabled {
				res := client.Get(tc.path).AssertOK()
				if res.Request.Route().Name != "galahad.addressing.countries" {
					t.Errorf("country route name = %q", res.Request.Route().Name)
				}
				res = client.Get(tc.path + "/us/administrative-areas").AssertOK()
				if res.Request.Route().Name != "galahad.addressing.administrative-areas" {
					t.Errorf("area route name = %q", res.Request.Route().Name)
				}
			} else {
				client.Get(tc.path).AssertStatus(http.StatusNotFound)
				client.Get(tc.path + "/us/administrative-areas").AssertStatus(http.StatusNotFound)
				if _, ok := laraveladdressing.CountryOf(client.Context(), "BE"); !ok {
					t.Error("disabling routes removed the service")
				}
			}
		})
	}

	client := application(t, laraveladdressing.New(func(c *laraveladdressing.Config) {
		c.RoutePrefix = ""
		c.RoutesEnabled = true
	}), map[string]string{"ADDRESSING_ROUTE_PREFIX": "override", "ADDRESSING_ROUTES_ENABLED": "false"})
	client.Get("/countries").AssertOK()
}

// Decode object keys in wire order, with an empty list for no options.
func decodeSelection(t *testing.T, body string) (string, string, []laraveladdressing.SelectOption) {
	t.Helper()
	var response struct {
		Label       string          `json:"label"`
		CountryCode string          `json:"country_code"`
		Options     json.RawMessage `json:"options"`
	}
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		t.Fatal(err)
	}
	if string(response.Options) == "[]" {
		return response.Label, response.CountryCode, nil
	}
	dec := json.NewDecoder(strings.NewReader(string(response.Options)))
	if token, err := dec.Token(); err != nil || token != json.Delim('{') {
		t.Fatalf("options must be a JSON object, got %s", response.Options)
	}
	var options []laraveladdressing.SelectOption
	for dec.More() {
		code, err := dec.Token()
		if err != nil {
			t.Fatal(err)
		}
		var name string
		if err := dec.Decode(&name); err != nil {
			t.Fatal(err)
		}
		options = append(options, laraveladdressing.SelectOption{Code: code.(string), Name: name})
	}
	if _, err := dec.Token(); err != nil {
		t.Fatal(err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		t.Fatalf("unexpected options content: %v", err)
	}
	return response.Label, response.CountryCode, options
}
