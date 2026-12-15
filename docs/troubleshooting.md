# Troubleshooting

Diagnose common sentinel errors, locale fallbacks, postal-code regex rejections, and Laravel for Go form validation issues.

## `PostalLabelFormatter.Format` returns `ErrMissingOriginCountry`

**Symptom:** Calling `NewPostalLabelFormatter().Format(addr)` fails with `addressing.ErrMissingOriginCountry`.

**Cause:** UPU postal label formatting needs the sending country to decide whether the shipment is domestic (no country line, no postal prefix) or international (postal prefix plus transit country line).

**Fix:** Pass `addressing.WithOriginCountry("BE")` to `NewPostalLabelFormatter(...)` or per call in `Format(addr, addressing.WithOriginCountry("BE"))`.

## `ValidateCountry` rejects lowercase `"be"` while `CountryRule` accepts it

**Symptom:** `addressing.ValidateCountry("be")` returns `addressing.ErrUnknownCountry`, whereas `laraveladdressing.CountryCodeRule()` passes `"be"`.

**Cause:** This matches PHP directly. `CommerceGuys\Addressing\Validator\Constraints\CountryConstraintValidator` performs a case-sensitive lookup against `CountryRepository::getList()`, while `Galahad\LaravelAddressing` uppercases country codes before lookup.

**Fix:** Uppercase codes before calling `addressing.ValidateCountry`, or use `laraveladdressing.CountryCodeRule()` / `CountryRule()` when validating case-insensitive user input.

## `MatchPostalCode` returns `ErrInvalidPattern`

**Symptom:** A custom zone regex such as `"/(?!1000)\d{4}/"` returns `addressing.ErrInvalidPattern`.

**Cause:** Go's standard `regexp` package implements RE2, which runs in guaranteed linear time and intentionally omits PCRE lookarounds and backreferences. All 217 built-in country and subdivision postal-code patterns in `commerceguys/addressing` v2.4.0 are RE2-compatible.

**Fix:** Express exclusions using `ZoneTerritoryDefinition.ExcludedPostalCodes` (or the `excludeRule` parameter of `MatchPostalCode`) instead of negative lookaheads.

## `CountryRepository.Get` returns `ErrUnknownLocale`

**Symptom:** `NewCountryRepository(WithFallbackLocale("")).Get("BE", "zz")` returns `addressing.ErrUnknownLocale`.

**Cause:** No candidate in the locale fallback chain matched the 148 bundled CLDR locales, and no fallback locale was configured.

**Fix:** Keep the default fallback locale (`"en"`) or set `WithFallbackLocale("en")` so unsupported locales fall back cleanly.

## Optional blank postal code or state fails or skips unexpectedly on HTTP forms

**Symptom:** Submitting an empty string for an optional field like an Irish county or postal code behaves differently across HTTP requests and direct `validation.For` calls.

**Cause:** Laravel for Go's `ConvertEmptyStrings` middleware converts blank form strings to `nil`, and non-implicit validation rules are skipped on missing/null/blank values unless paired with `rule.Required`. When non-string values (such as slices or maps) are passed to field rules, they fail validation.

**Fix:** Bind string fields on your form struct, attach `rule.Required` only when the field is unconditionally required, and let `AdministrativeAreaRule` / `PostalCodeRule` enforce country-specific requirements when non-empty values are supplied.

## `laraveladdressing.From(ctx)` panics

**Symptom:** Calling `laraveladdressing.From(ctx)` or `laraveladdressing.CountryOf(ctx, "BE")` panics at runtime.

**Cause:** The `context.Context` does not carry an initialized Laravel application with `laraveladdressing.New()` registered in `laravel.Options.Packages`.

**Fix:** Register `laraveladdressing.New()` when building the application and pass the request or job context. Outside a Laravel application, construct a standalone `laraveladdressing.NewService()` instead.

## 32-bit `GOARCH=386` build fails on `laraveladdressing`

**Symptom:** Running `GOARCH=386 go test ./...` fails inside `go.laravel.com/pagination`.

**Cause:** `go.laravel.com` v0.3.0's `pagination` package overflows a 32-bit `int` constant. The root `addressing` package does not import `go.laravel.com` and passes on 32-bit targets.

**Fix:** Test the framework-free core on 32-bit with `GOARCH=386 go test . ./internal/...` (already configured via `test_386_exclude` in `kit.toml`).
