# laravel-go-addressing

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-addressing/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-addressing/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-addressing) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-addressing/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20256%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT AND CC-BY-4.0 AND Unicode-3.0](https://img.shields.io/badge/licence-MIT%20AND%20CC--BY--4.0%20AND%20Unicode--3.0-blue?style=flat)](#status-and-licence) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`galahad/laravel-addressing`](https://github.com/glhd/laravel-addressing): postal address formats, subdivisions, zones, formatting, validation rules, and JSON routes. The standalone Go package ports [`commerceguys/addressing`](https://github.com/commerceguys/addressing). Community package, not affiliated with Laravel.

It aims to produce the same output as the PHP package on Laravel for Go, and is tested against fixtures
that PHP itself generates.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-addressing
```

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

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [galahad/laravel-addressing](https://github.com/glhd/laravel-addressing) 4.0.0 (commit `38292f29022b`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 44 | 37 | 7 | 0 | 256 | 2026-12-15 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-addressing/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- **Postal-code patterns (`laravel.rule.postal-code.pattern-type`):** `galahad/laravel-addressing` 4.0.0 targets `commerceguys/addressing` 1.x (`PatternType::START` and unanchored `FULL` regexes). Both our core and adapter use `commerceguys/addressing` v2.4.0 data, where `PatternType` was removed and all 217 country and subdivision postal-code patterns are anchored full-string matches (for example, Belgian `PostalCodeRule` accepts `"1000"` and rejects `"10000"` and `"A1000"`).
- **Subdivision equality (`laravel.subdivision-entity.equality`):** `laraveladdressing.Subdivision.Is` compares the subdivision code, country, and parent chain properly (fixing PHP's `! $this->getCode() === $subdivision->getCode()` precedence bug).
- **Per-call locale lookup (`laravel.locale-cache`):** `laraveladdressing.Service` caches the default country list and honors the requested locale on every lookup instead of sticking to the first cached locale.
- **App locale configuration (`laravel.config.app-locale`):** `laraveladdressing` reads `APP_LOCALE` and `APP_FALLBACK_LOCALE` (with `ADDRESSING_LOCALE` and `ADDRESSING_FALLBACK_LOCALE` overrides), matching `go.laravel.com`'s `App.Locale` and `App.FallbackLocale` defaults.
- **Typed slices instead of mutable collections (`laravel.collections.mutable-and-macros`):** Go returns typed slices (`[]*Country`, `[]*AdministrativeArea`, `[]*Subdivision`) with select helpers (`ToSelectOptions`, `AdministrativeAreasToSelectOptions`, `SubdivisionsToSelectOptions`) rather than mutable `Illuminate\Support\Collection` subclasses or runtime `Macroable`.
- **Embedded datasets (`core.repositories.custom-data-paths`):** Data bundles are embedded and decoded lazily from gzip-compressed JSON instead of loading from a filesystem `$definitionPath`; customize lookups via `CountryRepositoryInterface`, `AddressFormatRepositoryInterface`, and `SubdivisionRepositoryInterface`.
- **RE2 regular expressions (`postal-code.helper.pcre-limits`):** `MatchPostalCode` compiles `/pattern/flags` rules with Go's linear-time RE2 engine; PCRE-only lookarounds and backreferences return `addressing.ErrInvalidPattern`.

## Installation and configuration

Install the module:

```sh
go get github.com/bowerbird-si/laravel-go-addressing
```

Use the root `addressing` package in any Go program (standard library only), or register `laraveladdressing.New()` in `laravel.Options.Packages` on Laravel for Go v0.7.0. See the [getting started guide](docs/getting-started.md) and [Laravel integration guide](docs/laravel.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-addressing` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
60 tests · 256 PHP fixtures (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-addressing`](https://github.com/bowerbird-si/laravel-rust-addressing): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [`galahad/laravel-addressing`](https://github.com/glhd/laravel-addressing) 4.0.0 and [`commerceguys/addressing`](https://github.com/commerceguys/addressing) v2.4.0, with country metadata derived from [Unicode CLDR](https://github.com/unicode-org/cldr-json) v48 and address formats and subdivisions originally derived from Google's Address Data Service. All third-party notices and data licences are kept in [NOTICE](NOTICE) and [LICENSES/](LICENSES/).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: `MIT AND CC-BY-4.0 AND Unicode-3.0`. The [MIT licence](LICENSE) covers the code. See [NOTICE](NOTICE) and [LICENSES/](LICENSES/) for bundled data.
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
