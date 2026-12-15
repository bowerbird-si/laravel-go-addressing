# Cookbook

Complete recipes for Belgian and international address formatting, shipping zones, dynamic forms, Laravel for Go validation, and JSON picker endpoints.

Every recipe below is backed by tests in [`cookbook_test.go`](../cookbook_test.go) and [`laraveladdressing/cookbook_test.go`](../laraveladdressing/cookbook_test.go).

## Recipe 1: Format a Belgian shipping label for domestic and cross-border mail

**Goal:** Produce a Belgian display address in Dutch and a UPU international postal label shipped from France in French.

**Setup:** Import only the root `addressing` package.

```go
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
// Example Logistics NV
// Jane Van Placeholder
// Voorbeeldstraat 42
// Bus 3
// 1000 Brussel
// België

label, err := addressing.NewPostalLabelFormatter().Format(
	addr,
	addressing.WithOriginCountry("FR"),
	addressing.WithLocale("fr"),
)
// Example Logistics NV
// Jane Van Placeholder
// Voorbeeldstraat 42
// Bus 3
// 1000 BRUSSEL
// BELGIQUE - BELGIUM
```

**How it works and pitfalls:** `DefaultFormatter` defaults to HTML (`<p translate="no">` with escaped spans); pass `WithHTML(false)` for plain text. `PostalLabelFormatter` requires `WithOriginCountry` on every call (or on the formatter constructor) and returns `addressing.ErrMissingOriginCountry` when omitted.

## Recipe 2: Build a Benelux and VAT shipping zone checker

**Goal:** Match addresses against a multi-country shipping zone that includes all of Belgium and specific Austrian postal codes while excluding an island range.

**Setup:** Import the root `addressing` package.

```go
zone, err := addressing.NewZone(addressing.ZoneDefinition{
	ID:    "eu_custom",
	Label: "Belgium plus selected Austrian postal codes",
	Territories: []addressing.ZoneTerritoryDefinition{
		{CountryCode: "BE", ExcludedPostalCodes: "1000"},
		{CountryCode: "AT", IncludedPostalCodes: "6691, 6991:6993"},
	},
})
if err != nil {
	return err
}

antwerp := addressing.NewAddress().WithCountryCode("BE").WithPostalCode("2000")
brussels := addressing.NewAddress().WithCountryCode("BE").WithPostalCode("1000")
mittelberg := addressing.NewAddress().WithCountryCode("AT").WithPostalCode("6992")

zone.Match(antwerp)    // true
zone.Match(brussels)   // false (excluded)
zone.Match(mittelberg) // true (inside 6991:6993)
```

**How it works and pitfalls:** Numeric ranges such as `"6991:6993"` are checked with numeric comparison instead of allocating slice entries, so wide ranges remain constant-memory. Regex rules must start with `/` (for example `"/^1[0-9]{3}$/i"`) and use Go RE2 syntax.

## Recipe 3: Render dynamic form rows with field overrides

**Goal:** Determine which address fields to show on each row and which fields are required for a Belgian checkout form that hides organization and makes given name optional.

**Setup:** Import the root `addressing` package.

```go
beFormat := addressing.DefaultAddressFormatRepository().Get("BE")
overrides, err := addressing.NewFieldOverrides(map[addressing.AddressField]addressing.FieldOverride{
	addressing.FieldOrganization: addressing.OverrideHidden,
	addressing.FieldGivenName:    addressing.OverrideOptional,
})
if err != nil {
	return err
}

rows := addressing.GroupedFields(beFormat.Format(), &overrides)
required := addressing.RequiredFieldsWithOverrides(beFormat, overrides)
// rows[0] == [givenName, familyName], rows[4] == [postalCode, locality]
// required == [addressLine1, locality, postalCode, familyName]
```

**How it works and pitfalls:** `AddressFormatRepository.Get` always appends `givenName` and `familyName` to required fields. Pass the same `FieldOverrides` into `ValidateAddress(addr, addressing.WithFieldOverrides(overrides))` so server-side validation enforces the exact same hidden and optional fields.

## Recipe 4: Validate a checkout form in Laravel for Go

**Goal:** Validate country, administrative area, and postal code together on an HTTP form request, supporting countries both with administrative areas (US) and without them (Belgium).

**Setup:** Import `go.laravel.com/validation`, `go.laravel.com/validation/rule`, and `github.com/bowerbird-si/laravel-go-addressing/laraveladdressing`, and register `laraveladdressing.New()` in `laravel.Options.Packages`.

```go
type CheckoutAddress struct {
	Country    string `json:"country"`
	State      string `json:"state"`
	PostalCode string `json:"postal_code"`
}

func (f *CheckoutAddress) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Country, rule.Required, laraveladdressing.CountryRule()),
		rule.Field(&f.State, laraveladdressing.AdministrativeAreaRule("country")),
		rule.Field(&f.PostalCode, rule.Required, laraveladdressing.PostalCodeRule("country", "state")),
	)
}
```

**How it works and pitfalls:** For `BE`, `AdministrativeAreaRule` passes because Belgium has no predefined subdivisions in the dataset, while `PostalCodeRule` enforces `\d{4}` (accepting `"1000"` and rejecting `"999"` or `"ABCD"`). For `US` with `state: "PA"`, `AdministrativeAreaRule` checks the 62 US codes/names and `PostalCodeRule` validates the US ZIP pattern.

## Recipe 5: Serve localized country and state pickers under a custom prefix

**Goal:** Mount the JSON endpoints under `/api/addressing` with Dutch default country names and query French names on demand with `?locale=fr`.

**Setup:** Register `laraveladdressing.New(...)` in your Laravel for Go app.

```go
app, err := laravel.New(laravel.Options{
	Packages: []laravel.Package{
		laraveladdressing.New(func(cfg *laraveladdressing.Config) {
			cfg.RoutePrefix = "api/addressing"
			cfg.Locale = "nl"
		}),
	},
})
```

Requests to `GET /api/addressing/countries` return Dutch names (`"BE": "België"`), `GET /api/addressing/countries?locale=fr` returns French names (`"BE": "Belgique"`), and `GET /api/addressing/countries/us/administrative-areas` returns the US states in catalog order with `"label": "States"`.
