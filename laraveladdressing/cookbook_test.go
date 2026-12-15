package laraveladdressing_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/bowerbird-si/laravel-go-addressing/laraveladdressing"
)

type cookbookCheckoutAddress struct {
	Country    string `json:"country"`
	State      string `json:"state"`
	PostalCode string `json:"postal_code"`
}

func (f *cookbookCheckoutAddress) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Country, rule.Required, laraveladdressing.CountryRule()),
		rule.Field(&f.State, laraveladdressing.AdministrativeAreaRule("country")),
		rule.Field(&f.PostalCode, rule.Required, laraveladdressing.PostalCodeRule("country", "state")),
	)
}

func TestCookbookCheckoutValidation(t *testing.T) {
	ctx := context.Background()

	validate := func(form *cookbookCheckoutAddress) validation.Errors {
		t.Helper()
		v := validation.Validator{Rules: form.Rules()}
		errs, err := v.Validate(ctx, validation.Input{Target: form})
		if err != nil {
			t.Fatalf("unexpected validation error: %v", err)
		}
		return errs
	}

	if errs := validate(&cookbookCheckoutAddress{Country: "BE", State: "", PostalCode: "1000"}); len(errs) != 0 {
		t.Fatalf("expected valid BE address, got: %v", errs)
	}

	if errs := validate(&cookbookCheckoutAddress{Country: "BE", PostalCode: "999"}); len(errs) == 0 {
		t.Fatal("expected invalid BE 3-digit postal code to fail")
	}

	if errs := validate(&cookbookCheckoutAddress{Country: "US", State: "PA", PostalCode: "19103"}); len(errs) != 0 {
		t.Fatalf("expected valid US address, got: %v", errs)
	}
}

func TestCookbookLocalizedPickerRoutes(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{
			laraveladdressing.New(func(cfg *laraveladdressing.Config) {
				cfg.RoutePrefix = "api/addressing"
				cfg.Locale = "nl"
			}),
		},
	})

	resp := client.Get("/api/addressing/countries")
	if resp.Status != http.StatusOK {
		t.Fatalf("GET /api/addressing/countries status = %d, want 200", resp.Status)
	}
	var nlResp struct {
		Label   string            `json:"label"`
		Options map[string]string `json:"options"`
	}
	if err := json.Unmarshal([]byte(resp.Body), &nlResp); err != nil {
		t.Fatalf("decode nl countries: %v", err)
	}
	if nlResp.Options["BE"] != "België" {
		t.Fatalf("nl BE = %q, want België", nlResp.Options["BE"])
	}

	respFr := client.Get("/api/addressing/countries?locale=fr")
	var frResp struct {
		Options map[string]string `json:"options"`
	}
	if err := json.Unmarshal([]byte(respFr.Body), &frResp); err != nil {
		t.Fatalf("decode fr countries: %v", err)
	}
	if frResp.Options["BE"] != "Belgique" {
		t.Fatalf("fr BE = %q, want Belgique", frResp.Options["BE"])
	}
}
