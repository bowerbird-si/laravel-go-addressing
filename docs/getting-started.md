# Getting started

Install `laravel-go-addressing`, format your first postal address with the standard-library core, and register the `laraveladdressing` package in a Laravel for Go application.

## Prerequisites

- Go 1.27 or newer
- `go.laravel.com` v0.7.0 if you import `laraveladdressing` (the root `addressing` package needs only the Go standard library)

## Install

```shellscript
go get github.com/bowerbird-si/laravel-go-addressing
```

## Standalone Go core

Use the root `addressing` package directly without a framework. Data bundles are embedded in the binary and decompressed lazily per dataset on first access.

```go
package addressing_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-addressing"
)

func Example() {
	addr := addressing.NewAddress().
		WithCountryCode("BE").
		WithGivenName("Jane").
		WithFamilyName("Van Placeholder").
		WithAddressLine1("Rue de l'Exemple 10").
		WithPostalCode("1000").
		WithLocality("Exemple")

	label, err := addressing.NewPostalLabelFormatter().Format(addr,
		addressing.WithOriginCountry("NL"), addressing.WithLocale("nl"))
	if err != nil {
		panic(err)
	}
	fmt.Println(label)
	// Output:
	// Jane Van Placeholder
	// Rue de l'Exemple 10
	// 1000 EXEMPLE
	// BELGIË - BELGIUM
}
```

## Laravel for Go setup

Register `laraveladdressing.New()` in `laravel.Options.Packages`. By default it uses the request language and application fallback (with `ADDRESSING_LOCALE` / `ADDRESSING_FALLBACK_LOCALE` overrides) and mounts the two JSON endpoints under `/galahad/addressing`.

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

Once registered, resolve countries from any request or job context with `laraveladdressing.CountryOf(ctx, "BE")` or `laraveladdressing.From(ctx)`, and attach rules such as `laraveladdressing.CountryRule()` and `laraveladdressing.PostalCodeRule("country", "state")` to your form's `Rules()` method.

## Next

- Read [Formats, subdivisions, and formatting](formats-and-formatting.md) for repositories, formatters, zones, and core validation.
- Read [Laravel integration](laravel.md) for all seven validation rules, configuration keys, and JSON route contracts.
- Browse [Cookbook](cookbook.md) for complete task recipes.
