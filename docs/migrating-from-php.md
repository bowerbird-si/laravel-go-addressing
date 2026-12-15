# Migrating from PHP

Map classes, methods, Laravel rules, config keys, and HTTP routes from `commerceguys/addressing` v2.4.0 and `galahad/laravel-addressing` 4.0.0 to their Go equivalents.

## Core API mapping (`commerceguys/addressing` v2.4.0)

| PHP (`CommerceGuys\Addressing`) | Go (`addressing`) |
| --- | --- |
| `new Address()` and `withCountryCode(...)` | `addressing.NewAddress().WithCountryCode(...)` |
| `Locale::canonicalize($locale)` | `addressing.CanonicalizeLocale(locale)` |
| `Locale::replaceAlias($locale)` | `addressing.ReplaceLocaleAlias(locale)` |
| `Locale::getParent($locale)` | `addressing.LocaleParent(locale)` |
| `Locale::getCandidates($locale, $fallback)` | `addressing.LocaleCandidates(locale, fallback...)` |
| `Locale::match($a, $b)` / `matchCandidates($a, $b)` | `addressing.MatchLocale(a, b)` / `MatchLocaleCandidates(a, b)` |
| `Locale::resolve($available, $locale, $fallback)` | `addressing.ResolveLocale(available, locale, fallback...)` |
| `(new CountryRepository())->get($code, $locale)` | `addressing.DefaultCountryRepository().Get(code, locale...)` |
| `CountryRepository::getAll($locale)` / `getList($locale)` | `GetAll(locale...)` / `GetList(locale...)` / `GetOrderedList(locale...)` |
| `(new AddressFormatRepository())->get($code)` | `addressing.DefaultAddressFormatRepository().Get(code)` |
| `AddressFormatHelper::getGroupedFields($fmt, $ov)` | `addressing.GroupedFields(fmt, overrides)` |
| `AddressFormatHelper::getRequiredFields($fmt, $ov)` | `addressing.RequiredFieldsWithOverrides(fmt, overrides)` |
| `(new SubdivisionRepository())->get($id, $parents)` | `addressing.DefaultSubdivisionRepository().Get(id, parents)` |
| `SubdivisionRepository::getAll($parents)` / `getList($parents, $locale)` | `GetAll(parents)` / `GetList(parents, locale...)` / `GetOrderedList(...)` |
| `SubdivisionUpdater::updateValue($cc, $val)` | `addressing.UpdateSubdivisionValue(countryCode, value)` |
| `(new DefaultFormatter(...))->format($addr, $opts)` | `addressing.NewDefaultFormatter().Format(addr, opts...)` |
| `(new PostalLabelFormatter(...))->format($addr, $opts)` | `addressing.NewPostalLabelFormatter().Format(addr, opts...)` |
| `PostalCodeHelper::match($code, $inc, $exc)` | `addressing.MatchPostalCode(code, includeRule, excludeRule)` |
| `new Zone($def)` and `$zone->match($addr)` | `addressing.NewZone(def)` and `zone.Match(addr)` |
| `CountryConstraintValidator` | `addressing.ValidateCountry(code)` |
| `AddressFormatConstraintValidator` | `addressing.ValidateAddress(addr, opts...)` |

## Laravel adapter mapping (`galahad/laravel-addressing` 4.0.0)

| PHP (`Galahad\LaravelAddressing`) | Go (`laraveladdressing`) |
| --- | --- |
| `AddressingServiceProvider` | `laraveladdressing.New(configure...)` in `laravel.Options.Packages` |
| `config('addressing.routes.enabled')` | `Config.RoutesEnabled` (`ADDRESSING_ROUTES_ENABLED`) |
| `config('addressing.routes.prefix')` | `Config.RoutePrefix` (`ADDRESSING_ROUTE_PREFIX`) |
| `Addressing::country($code, $locale)` | `laraveladdressing.CountryOf(ctx, code, locale...)` |
| `Addressing::countryOrFail($code, $locale)` | `laraveladdressing.CountryOrFail(ctx, code, locale...)` |
| `Addressing::countries($locale)` | `laraveladdressing.Countries(ctx, locale...)` |
| `Addressing::countryByName($name)` | `laraveladdressing.CountryByName(ctx, name, locale...)` |
| `Addressing::findCountry($input)` | `laraveladdressing.FindCountry(ctx, input, locale...)` |
| `$country->administrativeAreas()->toSelectArray()` | `laraveladdressing.AdministrativeAreasToSelectOptions(...)` / `AdministrativeAreasToSelectMap(...)` |
| `'country'`, `'country_code'`, `'country_name'` | `CountryRule()`, `CountryCodeRule()`, `CountryNameRule()` |
| `'administrative_area'`, `'administrative_area_code'`, `'administrative_area_name'` | `AdministrativeAreaRule(...)`, `AdministrativeAreaCodeRule(...)`, `AdministrativeAreaNameRule(...)` |
| `'postal_code:country,state'` | `PostalCodeRule("country", "state")` |
| `GET /galahad/addressing/countries` | `GET /galahad/addressing/countries` (`galahad.addressing.countries`) |
| `GET /galahad/addressing/countries/{country_code}/administrative-areas` | `GET /galahad/addressing/countries/{country_code}/administrative-areas` (`galahad.addressing.administrative-areas`) |

## Before and after

PHP:

```php
$request->validate([
    'country' => ['required', 'country'],
    'state' => ['administrative_area:country'],
    'postal_code' => ['required', 'postal_code:country,state'],
]);

$belgium = Addressing::country('be', 'fr');
```

Go:

```go
type Form struct {
	Country    string `json:"country"`
	State      string `json:"state"`
	PostalCode string `json:"postal_code"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Country, rule.Required, laraveladdressing.CountryRule()),
		rule.Field(&f.State, laraveladdressing.AdministrativeAreaRule("country")),
		rule.Field(&f.PostalCode, rule.Required, laraveladdressing.PostalCodeRule("country", "state")),
	)
}

belgium, ok := laraveladdressing.CountryOf(ctx, "be", "fr")
```

## Differences from PHP

All 44 abilities in [`parity.toml`](../parity.toml) are accounted for (37 covered against 256 shared PHP 8.5 fixtures, 7 deliberately diverged):

- **Postal-code patterns on v2.4.0 (`laravel.rule.postal-code.pattern-type`):** `galahad/laravel-addressing` 4.0.0 targets `commerceguys/addressing` 1.x (`PatternType::START` vs unanchored `FULL`). Both our core and adapter run on `commerceguys/addressing` v2.4.0, where `PatternType` was removed and all 217 country and subdivision patterns are anchored full-string matches (so Belgian `PostalCodeRule` rejects `"10000"`, `"A1000"`, and non-strings).
- **Subdivision equality (`laravel.subdivision-entity.equality`):** `laraveladdressing.Subdivision.Is` compares the subdivision code, country, and parent chain properly (fixing PHP's `! $this->getCode() === $subdivision->getCode()` operator-precedence bug).
- **Per-call locale lookup (`laravel.locale-cache`):** `galahad/laravel-addressing` 4.0.0 caches countries in a single map keyed only by country code, ignoring `$locale` on later calls. `laraveladdressing.Service` caches the default country list and resolves other requested locales on demand, so `Country("BE", "fr")` and `Country("BE", "nl")` return `"Belgique"` and `"België"` accurately in any order.
- **Application locale configuration (`laravel.config.app-locale`):** `go.laravel.com` v0.3.0 does not yet expose typed `app.locale` fields on `config.Config`, so `laraveladdressing.Package` reads `APP_LOCALE` and `APP_FALLBACK_LOCALE` (with `ADDRESSING_LOCALE` and `ADDRESSING_FALLBACK_LOCALE` overrides).
- **Typed slices instead of mutable collections (`laravel.collections.mutable-and-macros`):** Go returns typed slices (`[]*Country`, `[]*AdministrativeArea`, `[]*Subdivision`) with select helpers (`ToSelectOptions`, `AdministrativeAreasToSelectOptions`, `SubdivisionsToSelectOptions`; call `area.Subdivision()` when converting an `*AdministrativeArea` to `*Subdivision`) rather than mutable `Illuminate\Support\Collection` subclasses or runtime `Macroable`.
- **Embedded datasets (`core.repositories.custom-data-paths`):** Data bundles are embedded and decoded lazily from gzip-compressed JSON instead of loading from a filesystem `$definitionPath`; customize lookups via `CountryRepositoryInterface`, `AddressFormatRepositoryInterface`, and `SubdivisionRepositoryInterface`.
- **RE2 regular expressions (`postal-code.helper.pcre-limits`):** `MatchPostalCode` accepts PCRE-style `/pattern/flags` strings (`i`, `m`, `s`, `u`), compiled with Go's linear-time `regexp` (RE2) engine. PCRE-only constructs such as lookarounds or backreferences return `addressing.ErrInvalidPattern`.
