package laraveladdressing

import (
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/bowerbird-si/laravel-go-addressing"
)

// Country decorates an [addressing.Country], like Galahad\LaravelAddressing\Entity\Country.
// Obtain one with [Service.Country], e.g. for "BE" in French.
type Country struct {
	base   addressing.Country
	format func() addressing.AddressFormat
	areas  func() []*AdministrativeArea
}

func (s *Service) decorateCountry(base addressing.Country) *Country {
	country := &Country{base: base}
	country.format = sync.OnceValue(func() addressing.AddressFormat {
		return s.formats.Get(country.CountryCode())
	})
	country.areas = sync.OnceValue(func() []*AdministrativeArea {
		subdivisions, err := s.subdivisions.GetAll([]string{country.CountryCode()})
		if err != nil {
			return nil
		}
		areas := make([]*AdministrativeArea, len(subdivisions))
		for i, base := range subdivisions {
			areas[i] = &AdministrativeArea{subdivision{base: base, country: country}}
		}
		return areas
	})
	return country
}

// CountryCode delegates to PHP Country::getCountryCode, e.g. "BE".
func (c *Country) CountryCode() string { return c.base.CountryCode() }

// Name delegates to PHP Country::getName, e.g. "Belgique".
func (c *Country) Name() string { return c.base.Name() }

// ThreeLetterCode delegates to PHP Country::getThreeLetterCode, e.g. "BEL".
func (c *Country) ThreeLetterCode() string { return c.base.ThreeLetterCode() }

// NumericCode delegates to PHP Country::getNumericCode, e.g. "056".
func (c *Country) NumericCode() string { return c.base.NumericCode() }

// CurrencyCode delegates to PHP Country::getCurrencyCode, e.g. "EUR".
func (c *Country) CurrencyCode() string { return c.base.CurrencyCode() }

// Timezones delegates to PHP Country::getTimezones, e.g. ["Europe/Brussels"].
func (c *Country) Timezones() []string { return c.base.Timezones() }

// Locale delegates to PHP Country::getLocale, e.g. "fr".
func (c *Country) Locale() string { return c.base.Locale() }

// Base returns the underlying value, equivalent to PHP Country::decoratedEntity.
func (c *Country) Base() addressing.Country { return c.base }

// AddressFormat mirrors PHP Country::addressFormat, returning the country's format.
func (c *Country) AddressFormat() addressing.AddressFormat { return c.format() }

// AdministrativeAreaLabel mirrors PHP Country::getAdministrativeAreaLabel, e.g. "state" for the US.
func (c *Country) AdministrativeAreaLabel() string {
	return string(c.AddressFormat().AdministrativeAreaType())
}

// LocalityLabel mirrors PHP Country::getLocalityLabel, e.g. "city" for the US.
func (c *Country) LocalityLabel() string { return string(c.AddressFormat().LocalityType()) }

// AdministrativeAreas mirrors PHP Country::administrativeAreas, preserving catalog order.
func (c *Country) AdministrativeAreas() []*AdministrativeArea { return slices.Clone(c.areas()) }

// AdministrativeArea mirrors PHP Country::administrativeArea, e.g. AdministrativeArea("co") for the US.
func (c *Country) AdministrativeArea(code string) (*AdministrativeArea, bool) {
	upper := strings.ToUpper(code)
	for _, area := range c.areas() {
		if area.ID() == upper || area.Code() == upper {
			return area, true
		}
	}
	for _, area := range c.areas() {
		if strings.EqualFold(area.Code(), code) || strings.EqualFold(area.ID(), code) {
			return area, true
		}
	}
	return nil, false
}

// AdministrativeAreaOrFail mirrors PHP Country::administrativeAreaOrFail and wraps [ErrAdministrativeAreaNotFound].
func (c *Country) AdministrativeAreaOrFail(code string) (*AdministrativeArea, error) {
	if area, ok := c.AdministrativeArea(code); ok {
		return area, nil
	}
	return nil, lookupError{ErrAdministrativeAreaNotFound, fmt.Sprintf("Unable to find administrative area '%s' in country '%s'.", code, c.CountryCode())}
}

// AdministrativeAreaByName mirrors PHP Country::administrativeAreaByName, e.g. for "colorado".
func (c *Country) AdministrativeAreaByName(name string) (*AdministrativeArea, bool) {
	for _, area := range c.areas() {
		if strings.EqualFold(area.Name(), name) {
			return area, true
		}
	}
	return nil, false
}

// FindAdministrativeArea mirrors PHP Country::findAdministrativeArea, trying a code then a name.
func (c *Country) FindAdministrativeArea(input string) (*AdministrativeArea, bool) {
	if area, ok := c.AdministrativeArea(input); ok {
		return area, true
	}
	return c.AdministrativeAreaByName(input)
}

// Is mirrors PHP Country::is, comparing country codes across locales.
func (c *Country) Is(other *Country) bool {
	return c != nil && other != nil && c.CountryCode() == other.CountryCode()
}

// Subdivision mirrors Galahad\LaravelAddressing\Entity\Subdivision, a decorated
// subdivision such as a district obtained through [AdministrativeArea.Children].
type Subdivision struct {
	base    *addressing.Subdivision
	country *Country
	parent  *Subdivision
}

// Country mirrors PHP Subdivision::getCountry, returning the decorated country.
func (s *Subdivision) Country() *Country { return s.country }

// Parent mirrors PHP Subdivision::getParent, returning nil for a first-level subdivision.
func (s *Subdivision) Parent() *Subdivision { return s.parent }

// Children mirrors PHP Subdivision::getChildren, preserving catalog order.
func (s *Subdivision) Children() []*Subdivision {
	base := s.base.Children()
	children := make([]*Subdivision, len(base))
	for i, child := range base {
		children[i] = &Subdivision{base: child, country: s.country, parent: s}
	}
	return children
}

// Base returns the underlying value, equivalent to PHP Subdivision::decoratedEntity.
func (s *Subdivision) Base() *addressing.Subdivision { return s.base }

// ID delegates to PHP Subdivision::getId, e.g. "QC".
func (s *Subdivision) ID() string { return s.base.ID() }

// Code delegates to PHP Subdivision::getCode, e.g. "QC".
func (s *Subdivision) Code() string { return s.base.Code() }

// LocalCode delegates to PHP Subdivision::getLocalCode, e.g. "QC".
func (s *Subdivision) LocalCode() string { return s.base.LocalCode() }

// Name delegates to PHP Subdivision::getName, e.g. "Quebec".
func (s *Subdivision) Name() string { return s.base.Name() }

// LocalName delegates to PHP Subdivision::getLocalName, e.g. "Québec".
func (s *Subdivision) LocalName() string { return s.base.LocalName() }

// HasChildren delegates to PHP Subdivision::hasChildren.
func (s *Subdivision) HasChildren() bool { return s.base.HasChildren() }

// PostalCodePattern mirrors PHP Subdivision::getPostalCodePattern, using the
// country format when the subdivision has no pattern.
func (s *Subdivision) PostalCodePattern() string {
	if pattern := s.base.PostalCodePattern(); pattern != "" {
		return pattern
	}
	return s.country.AddressFormat().PostalCodePattern()
}

// Locale mirrors PHP Subdivision::getLocale, using the country locale as a fallback.
func (s *Subdivision) Locale() string {
	if locale := s.base.Locale(); locale != "" {
		return locale
	}
	return s.country.Locale()
}

// Is compares the code, country, and parent path, as intended by PHP Subdivision::is.
func (s *Subdivision) Is(other *Subdivision) bool {
	if s == nil || other == nil || s.Code() != other.Code() || !s.Country().Is(other.Country()) {
		return false
	}
	if s.parent == nil {
		return other.parent == nil
	}
	return s.parent.Is(other.parent)
}

// AdministrativeArea mirrors Galahad\LaravelAddressing\Entity\AdministrativeArea,
// a subdivision without a parent, e.g. Colorado in the US.
type AdministrativeArea struct{ subdivision }

type subdivision = Subdivision

// Subdivision returns the area as a [Subdivision] for APIs such as
// [PostalCodeValidationRule.ForCountry], mirroring PHP's Subdivision base class.
func (a *AdministrativeArea) Subdivision() *Subdivision { return &a.subdivision }

// Is mirrors PHP AdministrativeArea::is, comparing the country and area codes.
func (a *AdministrativeArea) Is(other *AdministrativeArea) bool {
	return a != nil && other != nil && a.Subdivision().Is(other.Subdivision())
}

// SelectOption is an ordered entry in PHP CountryCollection::toSelectArray
// or SubdivisionCollection::toSelectArray, such as {"BE", "Belgium"}.
type SelectOption struct {
	// Code is the PHP select array key.
	Code string
	// Name is the PHP select array label.
	Name string
}

// ToSelectOptions mirrors PHP CountryCollection::toSelectArray in input order.
func ToSelectOptions(countries []*Country) []SelectOption {
	options := make([]SelectOption, 0, len(countries))
	for _, country := range countries {
		options = append(options, SelectOption{Code: country.CountryCode(), Name: country.Name()})
	}
	return options
}

// ToSelectMap mirrors PHP CountryCollection::toSelectArray as an unordered Go map.
func ToSelectMap(countries []*Country) map[string]string {
	options := make(map[string]string, len(countries))
	for _, country := range countries {
		options[country.CountryCode()] = country.Name()
	}
	return options
}

// SubdivisionsToSelectOptions mirrors PHP SubdivisionCollection::toSelectArray in input order.
func SubdivisionsToSelectOptions(subdivisions []*Subdivision) []SelectOption {
	options := make([]SelectOption, 0, len(subdivisions))
	for _, subdivision := range subdivisions {
		options = append(options, SelectOption{Code: subdivision.Code(), Name: subdivision.Name()})
	}
	return options
}

// SubdivisionsToSelectMap mirrors PHP SubdivisionCollection::toSelectArray as an unordered Go map.
func SubdivisionsToSelectMap(subdivisions []*Subdivision) map[string]string {
	options := make(map[string]string, len(subdivisions))
	for _, subdivision := range subdivisions {
		options[subdivision.Code()] = subdivision.Name()
	}
	return options
}

// AdministrativeAreasToSelectOptions mirrors PHP AdministrativeAreaCollection::toSelectArray in input order.
func AdministrativeAreasToSelectOptions(areas []*AdministrativeArea) []SelectOption {
	options := make([]SelectOption, 0, len(areas))
	for _, area := range areas {
		options = append(options, SelectOption{Code: area.Code(), Name: area.Name()})
	}
	return options
}

// AdministrativeAreasToSelectMap mirrors PHP AdministrativeAreaCollection::toSelectArray as an unordered Go map.
func AdministrativeAreasToSelectMap(areas []*AdministrativeArea) map[string]string {
	options := make(map[string]string, len(areas))
	for _, area := range areas {
		options[area.Code()] = area.Name()
	}
	return options
}
