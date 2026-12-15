# Laravel integration

Register `laraveladdressing` in a Laravel for Go v0.3.0 application to look up countries and subdivisions from request contexts, validate address forms, and serve localized JSON endpoints.

## Package registration and configuration

Pass `laraveladdressing.New(...)` in `laravel.Options.Packages`. Environment variables are read first; any callback passed to `New` runs afterwards so code overrides environment values.

| Setting | Environment variable | Default | PHP equivalent |
| --- | --- | --- | --- |
| `RoutesEnabled` | `ADDRESSING_ROUTES_ENABLED` | `true` | `addressing.routes.enabled` |
| `RoutePrefix` | `ADDRESSING_ROUTE_PREFIX` | `"galahad/addressing"` | `addressing.routes.prefix` |
| `Locale` | `ADDRESSING_LOCALE`, else `APP_LOCALE` | `"en"` | `app.locale` |
| `FallbackLocale` | `ADDRESSING_FALLBACK_LOCALE`, else `APP_FALLBACK_LOCALE` | `"en"` | `app.fallback_locale` |

`Config.Validate()` rejects empty locales, unresolvable locale/fallback pairs (when neither resolves to a bundled CLDR locale), or non-literal route prefixes (containing `{`, `}`, `?`, `#`, `%`, `\`, whitespace, control characters, or `.` / `..` segments) with `laraveladdressing.ErrInvalidConfig`, preventing misconfigured apps from booting. An empty `RoutePrefix` mounts the routes at `/countries` and `/countries/{country_code}/administrative-areas`.

## Context helpers and service

Read the registered `*Service` or look up countries directly from any request, job, listener, or command context:

- `laraveladdressing.From(ctx)` returns `*Service` (panics if `Package` was not registered, matching `laravel.ServicesOf`).
- `laraveladdressing.ConfigFrom(ctx)` returns the validated `Config`.
- `laraveladdressing.CountryOf(ctx, code, locale...)` returns `(*Country, bool)` with case-insensitive ISO-2 lookup.
- `laraveladdressing.CountryOrFail(ctx, code, locale...)` returns `(*Country, error)` wrapping `laraveladdressing.ErrCountryNotFound`.
- `laraveladdressing.Countries(ctx, locale...)` returns `[]*Country` in CLDR collation order.
- `laraveladdressing.CountryByName(ctx, name, locale...)` and `laraveladdressing.FindCountry(ctx, input, locale...)` match case-insensitively by name or by code-then-name.

Each `*Country` exposes `AddressFormat()`, `AdministrativeAreaLabel()`, `LocalityLabel()`, `AdministrativeAreas()`, `AdministrativeArea(code)`, `AdministrativeAreaOrFail(code)` (wrapping `laraveladdressing.ErrAdministrativeAreaNotFound`), `AdministrativeAreaByName(name)`, `FindAdministrativeArea(input)`, and `Is(other)`. Convert slices into select lists with `ToSelectOptions`, `ToSelectMap`, `AdministrativeAreasToSelectOptions`, `AdministrativeAreasToSelectMap`, `SubdivisionsToSelectOptions`, and `SubdivisionsToSelectMap`.

## Validation rules

All seven rules from `galahad/laravel-addressing` implement `go.laravel.com/validation.Rule`, plus `AddressRule` for validating a full `addressing.Address` struct:

| Go rule | PHP rule | Default country / area field |
| --- | --- | --- |
| `CountryRule()` | `country` | — |
| `CountryCodeRule()` | `country_code` | — |
| `CountryNameRule()` | `country_name` | — |
| `AdministrativeAreaRule(countryField...)` | `administrative_area[:country]` | `"country"` |
| `AdministrativeAreaCodeRule(countryField...)` | `administrative_area_code[:country]` | `"country"` |
| `AdministrativeAreaNameRule(countryField...)` | `administrative_area_name[:country]` | `"country"` |
| `PostalCodeRule(fields...)` | `postal_code[:country,area]` | `"country"`, then `"administrative_area"`, `"state"`, `"province"` |
| `AddressRule(opts...)` | `AddressFormatConstraint` | — |

The seven field rules (`Country*`, `AdministrativeArea*`, and `PostalCodeRule`) accept `.Message(text)` to override the failure message and `.WithService(svc)` to bind an explicit service. `AdministrativeArea*` rules also accept `.ForCountry(country)`, and `PostalCodeRule` accepts `.ForCountry(country, subdivision...)` (pass `area.Subdivision()` when binding an `*AdministrativeArea`) when you already hold the resolved entities. `AddressRule` accepts core `addressing.ValidateOption` arguments (such as `addressing.WithFieldOverrides` and `addressing.WithInvalidMessage`) and `.Message(text)`.

When run outside a Laravel application context (such as in unit tests without `laravel.New`), rules fall back to a default English `NewService()` instead of panicking.

## Validation messages (`en` and `pt-br`)

Validation rules select messages based on the service's locale: English (`en`, the fallback for any other locale) and Brazilian Portuguese (`pt-br`). Call `ValidationMessages(locale)` to fetch the full map or `ValidationMessage(locale, key, fieldType)` to format a single message with `:type` substituted.

## JSON HTTP endpoints

When `RoutesEnabled` is `true`, `Package.Register` mounts two stateless JSON routes (no session middleware required):

- `GET /{prefix}/countries` (route name `galahad.addressing.countries`, optional `?locale=...`)

```json
{
  "label": "Countries",
  "options": {
    "AF": "Afghanistan",
    "BE": "Belgium",
    "US": "United States"
  }
}
```

- `GET /{prefix}/countries/{country_code}/administrative-areas` (route name `galahad.addressing.administrative-areas`, optional `?locale=...`)

```json
{
  "label": "States",
  "country_code": "us",
  "options": {
    "AL": "Alabama",
    "CA": "California"
  }
}
```

Unknown country codes return HTTP 404. Countries without predefined administrative areas (such as `BE`) return HTTP 200 with `"label": "States"` and `"options": []`, matching PHP. If you want to mount the endpoints on a custom router group or add middleware, use `CountriesHandler(svc)` and `AdministrativeAreasHandler(svc)`.
