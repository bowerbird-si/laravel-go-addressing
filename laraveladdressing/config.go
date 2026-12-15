package laraveladdressing

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/bowerbird-si/laravel-go-addressing"
)

// Config holds PHP's addressing.routes settings and the locales the PHP
// AddressingServiceProvider takes from the application.
type Config struct {
	// RoutesEnabled is PHP addressing.routes.enabled (ADDRESSING_ROUTES_ENABLED, default true).
	RoutesEnabled bool
	// RoutePrefix is PHP addressing.routes.prefix (ADDRESSING_ROUTE_PREFIX, default "galahad/addressing").
	RoutePrefix string
	// Locale is PHP app.locale unless ADDRESSING_LOCALE overrides it.
	Locale string
	// FallbackLocale is PHP app.fallback_locale unless ADDRESSING_FALLBACK_LOCALE overrides it.
	FallbackLocale string
}

// DefaultConfig returns PHP's route defaults with "en" as both locale settings.
func DefaultConfig() Config {
	return Config{RoutesEnabled: true, RoutePrefix: "galahad/addressing", Locale: "en", FallbackLocale: "en"}
}

// Validate checks the locales and, when enabled, that PHP's route prefix is a
// literal path such as "api/addressing". An empty prefix mounts at the root.
func (c Config) Validate() error {
	if strings.TrimSpace(c.Locale) == "" || strings.TrimSpace(c.FallbackLocale) == "" {
		return fmt.Errorf("%w: locale and fallback locale must be nonempty", ErrInvalidConfig)
	}
	if _, err := addressing.ResolveLocale(addressing.DefaultCountryRepository().AvailableLocales(), c.Locale, c.FallbackLocale); err != nil {
		return fmt.Errorf("%w: neither locale %q nor fallback locale %q resolves to a bundled CLDR locale", ErrInvalidConfig, c.Locale, c.FallbackLocale)
	}
	prefix := strings.Trim(c.RoutePrefix, "/")
	if !c.RoutesEnabled || prefix == "" {
		return nil
	}
	if strings.ContainsAny(prefix, "{}?#%\\") || strings.ContainsFunc(prefix, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	}) {
		return fmt.Errorf("%w: route prefix %q must be a literal URL path", ErrInvalidConfig, c.RoutePrefix)
	}
	for part := range strings.SplitSeq(prefix, "/") {
		if part == "" || part == "." || part == ".." {
			return fmt.Errorf("%w: invalid route prefix segment %q", ErrInvalidConfig, part)
		}
	}
	return nil
}
