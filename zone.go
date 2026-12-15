// Ported from commerceguys/addressing v2.4.0 (commit 164051e14fde8e2805096035c83964f36af22e62, MIT).
package addressing

import (
	"fmt"
	"slices"
)

// ZoneTerritoryDefinition contains the keys accepted by PHP ZoneTerritory::__construct.
type ZoneTerritoryDefinition struct {
	// CountryCode is the country_code value in the PHP territory definition.
	CountryCode string `json:"country_code,omitempty"`
	// AdministrativeArea is the administrative_area value in the PHP territory definition.
	AdministrativeArea string `json:"administrative_area,omitempty"`
	// Locality is the locality value in the PHP territory definition.
	Locality string `json:"locality,omitempty"`
	// DependentLocality is the dependent_locality value in the PHP territory definition.
	DependentLocality string `json:"dependent_locality,omitempty"`
	// IncludedPostalCodes is the included_postal_codes value in the PHP territory definition.
	IncludedPostalCodes string `json:"included_postal_codes,omitempty"`
	// ExcludedPostalCodes is the excluded_postal_codes value in the PHP territory definition.
	ExcludedPostalCodes string `json:"excluded_postal_codes,omitempty"`
}

// ZoneTerritory represents a PHP ZoneTerritory, such as a postal region in BE.
type ZoneTerritory struct{ definition ZoneTerritoryDefinition }

// NewZoneTerritory validates a PHP ZoneTerritory definition such as {CountryCode: "BE"}.
func NewZoneTerritory(def ZoneTerritoryDefinition) (ZoneTerritory, error) {
	if phpEmpty(def.CountryCode) {
		return ZoneTerritory{}, fmt.Errorf("%w: missing country_code", ErrInvalidZone)
	}
	for _, value := range []*string{&def.AdministrativeArea, &def.Locality, &def.DependentLocality, &def.IncludedPostalCodes, &def.ExcludedPostalCodes} {
		if phpEmpty(*value) {
			*value = ""
		}
	}
	return ZoneTerritory{definition: def}, nil
}

// CountryCode returns the configured value, like PHP ZoneTerritory::getCountryCode.
func (t ZoneTerritory) CountryCode() string { return t.definition.CountryCode }

// AdministrativeArea returns the configured value, like PHP ZoneTerritory::getAdministrativeArea.
func (t ZoneTerritory) AdministrativeArea() string { return t.definition.AdministrativeArea }

// Locality returns the configured value, like PHP ZoneTerritory::getLocality.
func (t ZoneTerritory) Locality() string { return t.definition.Locality }

// DependentLocality returns the configured value, like PHP ZoneTerritory::getDependentLocality.
func (t ZoneTerritory) DependentLocality() string { return t.definition.DependentLocality }

// IncludedPostalCodes returns the configured value, like PHP ZoneTerritory::getIncludedPostalCodes.
func (t ZoneTerritory) IncludedPostalCodes() string { return t.definition.IncludedPostalCodes }

// ExcludedPostalCodes returns the configured value, like PHP ZoneTerritory::getExcludedPostalCodes.
func (t ZoneTerritory) ExcludedPostalCodes() string { return t.definition.ExcludedPostalCodes }

// Match reports if an address belongs to the territory, like PHP ZoneTerritory::match.
func (t ZoneTerritory) Match(addr Address) bool {
	d := t.definition
	if d.CountryCode == "" || d.CountryCode != addr.CountryCode ||
		(d.AdministrativeArea != "" && d.AdministrativeArea != addr.AdministrativeArea) ||
		(d.Locality != "" && d.Locality != addr.Locality) ||
		(d.DependentLocality != "" && d.DependentLocality != addr.DependentLocality) {
		return false
	}
	matches, err := MatchPostalCode(addr.PostalCode, d.IncludedPostalCodes, d.ExcludedPostalCodes)
	return err == nil && matches
}

// ZoneDefinition contains the keys accepted by PHP Zone::__construct.
type ZoneDefinition struct {
	// ID is the zone identifier, e.g. "be".
	ID string `json:"id"`
	// Label is the zone name, e.g. "Belgium".
	Label string `json:"label"`
	// Territories are the zone's alternative matches, e.g. a BE territory.
	Territories []ZoneTerritoryDefinition `json:"territories"`
}

// Zone groups PHP Zone territories, such as a shipping zone containing BE and NL.
type Zone struct {
	id, label   string
	territories []ZoneTerritory
}

// NewZone validates a PHP Zone definition with an ID, a label and at least one territory.
func NewZone(def ZoneDefinition) (Zone, error) {
	if phpEmpty(def.ID) || phpEmpty(def.Label) || len(def.Territories) == 0 {
		return Zone{}, fmt.Errorf("%w: id, label and territories are required", ErrInvalidZone)
	}
	zone := Zone{id: def.ID, label: def.Label, territories: make([]ZoneTerritory, 0, len(def.Territories))}
	for _, definition := range def.Territories {
		territory, err := NewZoneTerritory(definition)
		if err != nil {
			return Zone{}, err
		}
		zone.territories = append(zone.territories, territory)
	}
	return zone, nil
}

// ID returns the zone identifier, like PHP Zone::getId (e.g. "be").
func (z Zone) ID() string { return z.id }

// Label returns the zone name, like PHP Zone::getLabel (e.g. "Belgium").
func (z Zone) Label() string { return z.label }

// Territories returns the configured alternatives, like PHP Zone::getTerritories.
func (z Zone) Territories() []ZoneTerritory { return slices.Clone(z.territories) }

// Match reports if an address belongs to any territory, like PHP Zone::match.
func (z Zone) Match(addr Address) bool {
	return slices.ContainsFunc(z.territories, func(t ZoneTerritory) bool { return t.Match(addr) })
}
