package laraveladdressing

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/bowerbird-si/laravel-go-addressing"
	"go.laravel.com/lang"
)

// Service is the equivalent of PHP Galahad\LaravelAddressing\LaravelAddressing.
// Construct it with [NewService]. It is safe for concurrent use.
type Service struct {
	followLanguage bool
	config         Config
	countries      addressing.CountryRepositoryInterface
	subdivisions   addressing.SubdivisionRepositoryInterface
	formats        addressing.AddressFormatRepositoryInterface

	// Each service caches its default list. Request-specific locales are read
	// directly from the repository so arbitrary locale strings cannot grow it.
	mu          sync.RWMutex
	defaultList []*Country
}

type serviceSettings struct {
	config       Config
	countries    addressing.CountryRepositoryInterface
	subdivisions addressing.SubdivisionRepositoryInterface
	formats      addressing.AddressFormatRepositoryInterface
}

// ServiceOption configures [NewService], like a PHP LaravelAddressing constructor argument.
type ServiceOption func(*serviceSettings)

// WithLocale sets PHP LaravelAddressing's locale argument, e.g. WithLocale("fr").
func WithLocale(locale string) ServiceOption {
	return func(s *serviceSettings) {
		s.config.Locale = locale
	}
}

// WithFallbackLocale sets PHP LaravelAddressing's fallback_locale argument, e.g. WithFallbackLocale("nl").
func WithFallbackLocale(locale string) ServiceOption {
	return func(s *serviceSettings) {
		s.config.FallbackLocale = locale
	}
}

// WithRepositories supplies PHP LaravelAddressing's country, subdivision, and
// address-format repositories. A nil repository uses the built-in repository.
// Supplied repositories must support concurrent reads.
func WithRepositories(
	countries addressing.CountryRepositoryInterface,
	subdivisions addressing.SubdivisionRepositoryInterface,
	formats addressing.AddressFormatRepositoryInterface,
) ServiceOption {
	return func(s *serviceSettings) {
		s.countries, s.subdivisions, s.formats = countries, subdivisions, formats
	}
}

// NewService creates a standalone PHP LaravelAddressing service, e.g. NewService(WithLocale("fr")).
func NewService(opts ...ServiceOption) *Service { return newService(DefaultConfig(), opts...) }

func newService(cfg Config, opts ...ServiceOption) *Service {
	settings := serviceSettings{config: cfg}
	for _, opt := range opts {
		if opt != nil {
			opt(&settings)
		}
	}
	if settings.countries == nil {
		settings.countries = addressing.NewCountryRepository(
			addressing.WithDefaultLocale(settings.config.Locale),
			addressing.WithFallbackLocale(settings.config.FallbackLocale),
		)
	}
	if settings.formats == nil {
		settings.formats = addressing.DefaultAddressFormatRepository()
	}
	if settings.subdivisions == nil {
		settings.subdivisions = addressing.NewSubdivisionRepository(addressing.WithSubdivisionAddressFormats(settings.formats))
	}
	return &Service{
		config:       settings.config,
		countries:    settings.countries,
		subdivisions: settings.subdivisions,
		formats:      settings.formats,
	}
}

// Keep the shared service and its cache unchanged when a request switches languages.
func (s *Service) forContext(ctx context.Context) *Service {
	if !s.followLanguage {
		return s
	}
	locale := lang.Locale(ctx)
	if locale == "" || locale == s.config.Locale {
		return s
	}
	cfg := s.config
	cfg.Locale = locale
	return &Service{config: cfg, countries: s.countries, subdivisions: s.subdivisions, formats: s.formats}
}

func (s *Service) locale(locales []string) string {
	if len(locales) != 0 && locales[0] != "" {
		return locales[0]
	}
	return s.config.Locale
}

// Country finds an ISO-2 code, like PHP LaravelAddressing::country("be", "fr").
func (s *Service) Country(code string, locale ...string) (*Country, bool) {
	if len(code) != 2 {
		return nil, false
	}
	base, err := s.countries.Get(strings.ToUpper(code), s.locale(locale))
	if err != nil {
		return nil, false
	}
	return s.decorateCountry(base), true
}

// CountryOrFail mirrors PHP LaravelAddressing::countryOrFail and wraps [ErrCountryNotFound].
func (s *Service) CountryOrFail(code string, locale ...string) (*Country, error) {
	if country, ok := s.Country(code, locale...); ok {
		return country, nil
	}
	return nil, lookupError{ErrCountryNotFound, fmt.Sprintf("Unable to find country '%s'.", code)}
}

// Countries returns a fresh slice in CLDR order, like PHP LaravelAddressing::countries("fr").
func (s *Service) Countries(locale ...string) []*Country {
	selected := s.locale(locale)
	if selected != s.config.Locale {
		list, _ := s.loadCountries(selected)
		return list
	}

	s.mu.RLock()
	list := s.defaultList
	s.mu.RUnlock()
	if list != nil {
		return slices.Clone(list)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.defaultList == nil {
		list, err := s.loadCountries(selected)
		if err != nil {
			return nil
		}
		s.defaultList = list
	}
	return slices.Clone(s.defaultList)
}

func (s *Service) loadCountries(locale string) ([]*Country, error) {
	base, err := s.countries.GetAll(locale)
	if err != nil {
		return nil, err
	}
	list := make([]*Country, len(base))
	for i, country := range base {
		list[i] = s.decorateCountry(country)
	}
	return list, nil
}

// CountryByName implements PHP LaravelAddressing::countryByName, e.g. with "belgique" in "fr".
func (s *Service) CountryByName(name string, locale ...string) (*Country, bool) {
	for _, country := range s.Countries(locale...) {
		if strings.EqualFold(name, country.Name()) {
			return country, true
		}
	}
	return nil, false
}

// FindCountry implements PHP LaravelAddressing::findCountry, trying code first and name second.
func (s *Service) FindCountry(input string, locale ...string) (*Country, bool) {
	if country, ok := s.Country(input, locale...); ok {
		return country, true
	}
	return s.CountryByName(input, locale...)
}
