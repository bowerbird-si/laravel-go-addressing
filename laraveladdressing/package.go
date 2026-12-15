package laraveladdressing

import (
	"context"
	"fmt"
	"slices"
	"strings"

	laravel "go.laravel.com"
)

var _ laravel.Package = (*Package)(nil)

// Package installs the addressing service and routes, like PHP's
// Galahad\LaravelAddressing\Support\AddressingServiceProvider.
// Its zero value installs the defaults.
type Package struct {
	configure []func(cfg *Config)
}

// New creates the PHP AddressingServiceProvider equivalent. Configure callbacks
// run after environment settings. For example, New(func(c *Config) {
// c.RoutesEnabled = false }) installs the service alone.
func New(configure ...func(cfg *Config)) *Package {
	return &Package{configure: slices.Clone(configure)}
}

// Register implements PHP AddressingServiceProvider::register and boot.
// It creates fresh service state for each application.
func (p *Package) Register(app *laravel.Registrar) error {
	if p == nil {
		return fmt.Errorf("%w: nil package, construct it with New", ErrInvalidConfig)
	}

	cfg := DefaultConfig()
	env := app.Env()
	// Laravel for Go v0.3.0 keeps locale settings in the environment.
	// See https://github.com/laravel/go-framework/pull/640 for related localization work.
	cfg.Locale = env.String("APP_LOCALE", cfg.Locale)
	cfg.FallbackLocale = env.String("APP_FALLBACK_LOCALE", cfg.FallbackLocale)
	cfg.RoutesEnabled = env.Bool("ADDRESSING_ROUTES_ENABLED", cfg.RoutesEnabled)
	cfg.RoutePrefix = env.String("ADDRESSING_ROUTE_PREFIX", cfg.RoutePrefix)
	cfg.Locale = env.String("ADDRESSING_LOCALE", cfg.Locale)
	cfg.FallbackLocale = env.String("ADDRESSING_FALLBACK_LOCALE", cfg.FallbackLocale)
	if err := env.Err(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidConfig, err)
	}

	for _, configure := range p.configure {
		if configure != nil {
			configure(&cfg)
		}
	}
	if err := cfg.Validate(); err != nil {
		return err
	}
	cfg.RoutePrefix = strings.Trim(cfg.RoutePrefix, "/")

	svc := newService(cfg)
	app.Services(svc)
	if cfg.RoutesEnabled {
		app.Bare(svc.routes)
	}
	return nil
}

// From returns the service bound to ctx, like PHP's Addressing facade.
// It panics if ctx has no application with [Package] installed.
func From(ctx context.Context) *Service { return laravel.ServicesOf[*Service](ctx) }

// ConfigFrom returns a copy of the application's settings, like PHP's
// config('addressing') together with the addressing locale and fallback.
func ConfigFrom(ctx context.Context) Config { return From(ctx).config }

// CountryOf looks up an ISO-2 code using PHP Addressing::country, e.g. CountryOf(ctx, "BE", "fr").
func CountryOf(ctx context.Context, code string, locale ...string) (*Country, bool) {
	return From(ctx).Country(code, locale...)
}

// CountryOrFail mirrors PHP Addressing::countryOrFail, returning an error for an unknown code.
func CountryOrFail(ctx context.Context, code string, locale ...string) (*Country, error) {
	return From(ctx).CountryOrFail(code, locale...)
}

// Countries mirrors PHP Addressing::countries, returning the CLDR-ordered list for the locale.
func Countries(ctx context.Context, locale ...string) []*Country {
	return From(ctx).Countries(locale...)
}

// CountryByName mirrors PHP Addressing::countryByName, e.g. CountryByName(ctx, "Belgique", "fr").
func CountryByName(ctx context.Context, name string, locale ...string) (*Country, bool) {
	return From(ctx).CountryByName(name, locale...)
}

// FindCountry mirrors PHP Addressing::findCountry, accepting a code or a localized name.
func FindCountry(ctx context.Context, input string, locale ...string) (*Country, bool) {
	return From(ctx).FindCountry(input, locale...)
}
