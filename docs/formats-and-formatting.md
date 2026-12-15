# Formats, subdivisions, and formatting

Use the standard-library `addressing` package to resolve locales, inspect country metadata and address formats, traverse subdivisions, format HTML or postal labels, match zones, and validate addresses.

## Locales

`Locale` functions implement CLDR canonicalization, alias expansion, parent fallback, and candidate matching:

```go
addressing.CanonicalizeLocale("nl_be")              // "nl-BE"
addressing.ReplaceLocaleAlias("zh-CN")              // "zh-Hans-CN"
addressing.LocaleParent("en-BE")                    // "en-150"
addressing.LocaleCandidates("nl-BE", "en")          // ["nl-BE", "nl", "en"]
addressing.MatchLocaleCandidates("zh-CN", "zh-Hans") // true
```

`ResolveLocale(available, locale, fallback...)` returns `addressing.ErrUnknownLocale` when no candidate matches an entry in `available`.

## Countries

`DefaultCountryRepository()` (or `NewCountryRepository(WithDefaultLocale(...), WithFallbackLocale(...))`) serves 256 countries across 148 CLDR v48 locales in each locale's CLDR collation order:

```go
repo := addressing.DefaultCountryRepository()
be, err := repo.Get("be", "fr")
// be.CountryCode() == "BE", be.Name() == "Belgique"
// be.ThreeLetterCode() == "BEL", be.NumericCode() == "056", be.CurrencyCode() == "EUR"
// be.Timezones() == []string{"Europe/Brussels"}
```

- `Get` uppercases the code and returns `addressing.ErrUnknownCountry` for unknown codes.
- `GetAll(locale...)` returns `[]Country` in CLDR collation order.
- `GetOrderedList(locale...)` returns `[]CountryListEntry` in collation order; `GetList(locale...)` returns `map[string]string`.

## Address formats and overrides

`DefaultAddressFormatRepository().Get(countryCode)` returns the `AddressFormat` for any of the 206 explicit country definitions and falls back to the generic `ZZ` format for unlisted codes (never returning an error):

```go
beFormat := addressing.DefaultAddressFormatRepository().Get("BE")
// Format: "%organization\n%givenName %familyName\n%addressLine1\n%addressLine2\n%addressLine3\n%postalCode %locality"
// RequiredFields: ["addressLine1", "locality", "postalCode", "givenName", "familyName"]
// PostalCodePattern: `\d{4}`
```

Use `NewFieldOverrides` with `GroupedFields` and `RequiredFieldsWithOverrides` to build dynamic address forms that hide, require, or relax specific fields:

```go
overrides, err := addressing.NewFieldOverrides(map[addressing.AddressField]addressing.FieldOverride{
	addressing.FieldOrganization: addressing.OverrideHidden,
	addressing.FieldGivenName:    addressing.OverrideOptional,
})
rows := addressing.GroupedFields(beFormat.Format(), &overrides)
required := addressing.RequiredFieldsWithOverrides(beFormat, overrides)
```

`NewFieldOverrides` returns `addressing.ErrInvalidField` or `addressing.ErrInvalidOverride` for unknown keys or values.

## Subdivisions and legacy migrations

`DefaultSubdivisionRepository()` loads hierarchical subdivisions up to three levels deep (`administrativeArea` -> `locality` -> `dependentLocality`):

```go
subs := addressing.DefaultSubdivisionRepository()
ca, err := subs.Get("CA", []string{"US"})
// ca.Code() == "CA", ca.Name() == "California"

names, err := subs.GetList([]string{"JP"}, "ja")
// names["13"] == "東京都"
```

- Passing an empty `parents` slice returns `addressing.ErrEmptyParents`.
- Countries with no predefined subdivisions (such as `BE`) return `(nil, nil)` from `Get` and an empty slice from `GetAll`.
- Use `UpdateSubdivisionValue(countryCode, value)` and `SubdivisionUpdateMap()` to migrate legacy subdivision values (for example `UpdateSubdivisionValue("JP", "Tokyo") == "13"`).

## Display and postal label formatters

`DefaultFormatter` formats an `Address` for screen display (HTML by default, wrapped in `<p translate="no">` with `<span class="...">` elements and `ENT_QUOTES` escaping; plain text strips HTML tags):

```go
addr := addressing.NewAddress().
	WithCountryCode("BE").
	WithOrganization("Example Logistics NV").
	WithGivenName("Jane").
	WithFamilyName("Van Placeholder").
	WithAddressLine1("Voorbeeldstraat 42").
	WithPostalCode("1000").
	WithLocality("Brussel")

htmlOut, err := addressing.NewDefaultFormatter().Format(addr, addressing.WithLocale("nl"))
textOut, err := addressing.NewDefaultFormatter().Format(addr, addressing.WithLocale("nl"), addressing.WithHTML(false))
```

`PostalLabelFormatter` defaults to plain text, requires `WithOriginCountry(code)` (returning `addressing.ErrMissingOriginCountry` when omitted), uppercases required fields, omits the country for domestic mail, prepends international postal code prefixes (for example `FI-`), and appends the transit country line in `LOCAL - ENGLISH` uppercase format when the destination differs from the origin.

## Postal-code rules and zones

`MatchPostalCode(postalCode, includeRule, excludeRule)` accepts either PCRE-style delimited regular expressions (`"/^1[0-9]{3}$/i"`, compiled with Go's RE2 engine; invalid patterns return `addressing.ErrInvalidPattern`) or comma-separated exact values and numeric ranges (`"1000:1299, 2000"`), evaluated in constant memory without expanding ranges.

Combine territories into a `Zone` to classify shipping or VAT regions:

```go
zone, err := addressing.NewZone(addressing.ZoneDefinition{
	ID:    "benelux",
	Label: "Benelux",
	Territories: []addressing.ZoneTerritoryDefinition{
		{CountryCode: "BE"},
		{CountryCode: "NL"},
		{CountryCode: "LU"},
	},
})
matched := zone.Match(addr) // true
```

## Core validation

- `ValidateCountry(code)` matches PHP's `CountryConstraintValidator`: empty string passes, uppercase known codes pass, and lowercase or unknown codes return `addressing.ErrUnknownCountry`.
- `ValidateAddress(addr, opts...)` matches `AddressFormatConstraintValidator`: checks required fields (`ViolationNotBlank`), unused or hidden fields (`ViolationBlank`), hierarchical subdivision membership (`ViolationInvalid`), and full-string case-insensitive postal-code patterns (`ViolationInvalid`, with subdivision patterns overriding the country pattern).
