# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project follows `STANDARDS.md`
versioning rules: while the version is `0.x`, a minor release may break, a patch release does not.

## [Unreleased]

## [0.4.0] - 2026-12-30

### Changed

- **Breaking:** Addressing now follows Laravel's current language and configured fallback.

### Migration from 0.3

Before, `APP_LOCALE=en` kept country names in English even when a request switched to French.
After upgrading, that request gets French names. Set `ADDRESSING_LOCALE=en` to keep English
and `ADDRESSING_FALLBACK_LOCALE=en` to pin the fallback. Explicit lookup languages still win.

## [0.3.0] - 2026-12-28

Requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Migration from 0.2

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-addressing v0.2.0
    go.laravel.com v0.4.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.7.0 github.com/bowerbird-si/laravel-go-addressing@v0.3.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-addressing v0.3.0
    go.laravel.com v0.7.0
)
```

No package API changes are needed.

## [0.2.0] - 2026-12-17

Requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Migration from 0.1

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-addressing v0.1.0
    go.laravel.com v0.3.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.4.0 github.com/bowerbird-si/laravel-go-addressing@v0.2.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-addressing v0.2.0
    go.laravel.com v0.4.0
)
```

No package API changes are needed.

## [0.1.0] - 2026-12-15

Requires Go 1.27 and `go.laravel.com` v0.3.0 (for the `laraveladdressing` subpackage; the root `addressing` package uses only the Go standard library).

### Added

- Framework-free `addressing` core porting `commerceguys/addressing` v2.4.0: CLDR locale resolution, 256 countries across 148 locales with IANA timezones, 206 country address formats with `ZZ` fallback and `FieldOverrides`, 12,153 hierarchical subdivisions across 549 groups, 1,294 legacy subdivision updates (`SubdivisionUpdater`), HTML/plain-text `DefaultFormatter`, UPU `PostalLabelFormatter`, RE2 and numeric-range `PostalCodeHelper`, `Zone` matching, and core `ValidateCountry` / `ValidateAddress`.
- Reproducible pure-Go data generator (`internal/gen`) emitting deterministic, lazy-decoded gzip-compressed JSON bundles (`data/`, ~351 KB total) with SHA-256 provenance verification and `MIT AND CC-BY-4.0 AND Unicode-3.0` notices.
- Laravel for Go v0.3.0 adapter (`laraveladdressing`) porting `galahad/laravel-addressing` 4.0.0: `Package` provider, `Config` and environment settings, `Service` and context helpers, decorated `Country` / `AdministrativeArea` / `Subdivision` entities, select list helpers, seven field validation rules plus `AddressRule`, English and Brazilian Portuguese validation messages, and ordered JSON HTTP endpoints (`countries` and `administrative-areas`).
- Conformance suite replaying 256 shared PHP 8.5 fixtures across 44 abilities (37 covered, 7 documented divergences, parity level `full`), plus user documentation under `docs/`.
