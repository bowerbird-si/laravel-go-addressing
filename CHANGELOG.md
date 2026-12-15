# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project follows `STANDARDS.md`
versioning rules: while the version is `0.x`, a minor release may break, a patch release does not.

## [Unreleased]

## [0.1.0] - 2026-12-15

Requires Go 1.27 and `go.laravel.com` v0.3.0 (for the `laraveladdressing` subpackage; the root `addressing` package uses only the Go standard library).

### Added

- Framework-free `addressing` core porting `commerceguys/addressing` v2.4.0: CLDR locale resolution, 256 countries across 148 locales with IANA timezones, 206 country address formats with `ZZ` fallback and `FieldOverrides`, 12,153 hierarchical subdivisions across 549 groups, 1,294 legacy subdivision updates (`SubdivisionUpdater`), HTML/plain-text `DefaultFormatter`, UPU `PostalLabelFormatter`, RE2 and numeric-range `PostalCodeHelper`, `Zone` matching, and core `ValidateCountry` / `ValidateAddress`.
- Reproducible pure-Go data generator (`internal/gen`) emitting deterministic, lazy-decoded gzip-compressed JSON bundles (`data/`, ~351 KB total) with SHA-256 provenance verification and `MIT AND CC-BY-4.0 AND Unicode-3.0` notices.
- Laravel for Go v0.3.0 adapter (`laraveladdressing`) porting `galahad/laravel-addressing` 4.0.0: `Package` provider, `Config` and environment settings, `Service` and context helpers, decorated `Country` / `AdministrativeArea` / `Subdivision` entities, select list helpers, seven field validation rules plus `AddressRule`, English and Brazilian Portuguese validation messages, and ordered JSON HTTP endpoints (`countries` and `administrative-areas`).
- Conformance suite replaying 256 shared PHP 8.5 fixtures across 44 abilities (37 covered, 7 documented divergences, parity level `full`), plus user documentation under `docs/`.
