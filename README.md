# laravel-go-addressing

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-addressing/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-addressing/actions/workflows/ci.yml) [![status: pre-release](https://img.shields.io/badge/status-pre--release-orange?style=flat)](#status-and-licence) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://github.com/bowerbird-si/laravel-go-addressing/blob/main/docs/index.md) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20255%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT AND CC-BY-4.0 AND Unicode-3.0](https://img.shields.io/badge/licence-MIT%20AND%20CC--BY--4.0%20AND%20Unicode--3.0-blue?style=flat)](#status-and-licence)
<!-- /kit:badges -->

Go port of [`galahad/laravel-addressing`](https://github.com/glhd/laravel-addressing): postal address formats, subdivisions, zones, formatting, validation rules, and JSON routes. The standalone Go package ports [`commerceguys/addressing`](https://github.com/commerceguys/addressing). Community package, not affiliated with Laravel.

It aims to produce the same output as the PHP package on Laravel for Go, and is tested against fixtures
that PHP itself generates.

**Status:** in development, not released yet.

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
| full | 36 | 36 | 0 | 0 | 255 | 2026-12-15 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-addressing/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- Each country lookup honors its requested locale, including lookups after the default list is loaded.
- Subdivision equality checks the subdivision's code and parent path as well as its country.
- The administrative areas route returns `"options": {}` for countries with no predefined areas. PHP returns `"options": []`. The Go route uses an object for every country.

## Installation and configuration

See the [guide](https://github.com/bowerbird-si/laravel-go-addressing/blob/main/docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-addressing` | `go.laravel.com` v0.3.0 | v0.3.0 | v0.3.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
50 tests · 255 PHP fixtures (counted by `kit readme`)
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

Based on [commerceguys/addressing](https://github.com/commerceguys/addressing). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: `MIT AND CC-BY-4.0 AND Unicode-3.0`. The [MIT licence](LICENSE) covers the code. See [NOTICE](NOTICE) and [LICENSES/](LICENSES/) for bundled data.
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
