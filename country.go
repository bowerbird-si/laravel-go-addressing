// Ported from commerceguys/addressing v2.4.0 (commit 164051e14fde8e2805096035c83964f36af22e62, MIT).
package addressing

import (
	"fmt"
	"slices"
	"sync"
)

type countryMetadata struct {
	ThreeLetterCode, NumericCode, CurrencyCode string
	Timezones                                  []string
}

type countryCatalog struct {
	AvailableLocales []string
	Metadata         map[string]countryMetadata
	Names            map[string][]CountryListEntry
}

// Country represents localized country data, as in PHP Country (for example, BE in French).
type Country struct {
	code, name, locale string
	metadata           countryMetadata
}

// CountryCode implements the equivalent of PHP Country::getCountryCode (e.g. "BE").
func (c Country) CountryCode() string { return c.code }

// Name implements the equivalent of PHP Country::getName (e.g. "Belgique").
func (c Country) Name() string { return c.name }

// ThreeLetterCode implements the equivalent of PHP Country::getThreeLetterCode (e.g. "BEL").
func (c Country) ThreeLetterCode() string { return c.metadata.ThreeLetterCode }

// NumericCode implements the equivalent of PHP Country::getNumericCode (e.g. "056").
func (c Country) NumericCode() string { return c.metadata.NumericCode }

// CurrencyCode implements the equivalent of PHP Country::getCurrencyCode (e.g. "EUR").
func (c Country) CurrencyCode() string { return c.metadata.CurrencyCode }

// Timezones implements the equivalent of PHP Country::getTimezones (e.g. ["Europe/Brussels"]).
func (c Country) Timezones() []string { return slices.Clone(c.metadata.Timezones) }

// Locale implements the equivalent of PHP Country::getLocale (e.g. "fr").
func (c Country) Locale() string { return c.locale }

// String returns the country code, like PHP Country::__toString (e.g. "BE").
func (c Country) String() string { return c.code }

// CountryListEntry is an ordered entry from PHP CountryRepository::getList (e.g. {"BE", "Belgium"}).
type CountryListEntry struct {
	// Code is the PHP getList key, such as "BE".
	Code string
	// Name is the PHP getList value, such as "Belgium".
	Name string
}

// CountryRepositoryInterface mirrors PHP CountryRepositoryInterface for lookups such as Get("BE", "nl").
type CountryRepositoryInterface interface {
	Get(code string, locale ...string) (Country, error)
	GetAll(locale ...string) ([]Country, error)
	GetList(locale ...string) (map[string]string, error)
	GetOrderedList(locale ...string) ([]CountryListEntry, error)
	AvailableLocales() []string
}

// CountryRepository provides the built-in PHP CountryRepository catalog, such as the "nl" country list.
type CountryRepository struct {
	config countryConfig
}

type countryConfig struct {
	defaultLocale, fallbackLocale string
}

// CountryOption configures PHP CountryRepository constructor settings, such as WithDefaultLocale("fr").
type CountryOption func(*countryConfig)

// WithDefaultLocale sets PHP CountryRepository's defaultLocale (e.g. "fr").
func WithDefaultLocale(locale string) CountryOption {
	return func(r *countryConfig) { r.defaultLocale = locale }
}

// WithFallbackLocale sets PHP CountryRepository's fallbackLocale (e.g. "en" or "" to disable it).
func WithFallbackLocale(locale string) CountryOption {
	return func(r *countryConfig) { r.fallbackLocale = locale }
}

// NewCountryRepository implements PHP CountryRepository::__construct with the embedded data.
func NewCountryRepository(opts ...CountryOption) *CountryRepository {
	config := countryConfig{defaultLocale: "en", fallbackLocale: "en"}
	for _, opt := range opts {
		opt(&config)
	}
	return &CountryRepository{config: config}
}

var (
	defaultCountries = NewCountryRepository()
	countriesData    = sync.OnceValue(func() countryCatalog { return readBundle[countryCatalog]("countries.json.gz") })
)

// DefaultCountryRepository returns the shared English-default PHP CountryRepository equivalent.
func DefaultCountryRepository() *CountryRepository { return defaultCountries }

// AvailableLocales returns the PHP CountryRepository locale catalog (including "fr-BE").
func (*CountryRepository) AvailableLocales() []string {
	return slices.Clone(countriesData().AvailableLocales)
}

func (r *CountryRepository) resolve(locales []string) (string, error) {
	locale := r.config.defaultLocale
	if len(locales) != 0 && !phpEmpty(locales[0]) {
		locale = locales[0]
	}
	if r.config.fallbackLocale == "" {
		return ResolveLocale(countriesData().AvailableLocales, locale)
	}
	return ResolveLocale(countriesData().AvailableLocales, locale, r.config.fallbackLocale)
}

// Get looks up a country, like PHP CountryRepository::get("be", "fr").
func (r *CountryRepository) Get(code string, locale ...string) (Country, error) {
	code = asciiUpper(code)
	data := countriesData()
	meta, ok := data.Metadata[code]
	if !ok {
		return Country{}, fmt.Errorf("%w: %q", ErrUnknownCountry, code)
	}
	resolved, err := r.resolve(locale)
	if err != nil {
		return Country{}, err
	}
	for _, entry := range data.Names[resolved] {
		if entry.Code == code {
			return Country{code, entry.Name, resolved, meta}, nil
		}
	}
	return Country{}, fmt.Errorf("%w: %q", ErrUnknownCountry, code)
}

// GetAll returns localized countries in CLDR order, like PHP CountryRepository::getAll("fr").
func (r *CountryRepository) GetAll(locale ...string) ([]Country, error) {
	resolved, err := r.resolve(locale)
	if err != nil {
		return nil, err
	}
	data := countriesData()
	names := data.Names[resolved]
	list := make([]Country, 0, len(names))
	for _, entry := range names {
		list = append(list, Country{entry.Code, entry.Name, resolved, data.Metadata[entry.Code]})
	}
	return list, nil
}

// GetList returns names keyed by code, like PHP CountryRepository::getList("fr")["BE"].
func (r *CountryRepository) GetList(locale ...string) (map[string]string, error) {
	resolved, err := r.resolve(locale)
	if err != nil {
		return nil, err
	}
	names := countriesData().Names[resolved]
	list := make(map[string]string, len(names))
	for _, entry := range names {
		list[entry.Code] = entry.Name
	}
	return list, nil
}

// GetOrderedList preserves the CLDR ordering of PHP CountryRepository::getList("fr").
func (r *CountryRepository) GetOrderedList(locale ...string) ([]CountryListEntry, error) {
	resolved, err := r.resolve(locale)
	if err != nil {
		return nil, err
	}
	return slices.Clone(countriesData().Names[resolved]), nil
}
