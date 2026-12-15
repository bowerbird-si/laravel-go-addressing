// Ported from commerceguys/addressing v2.4.0 (commit 164051e14fde8e2805096035c83964f36af22e62, MIT).
package main

type countryMetadata struct {
	ThreeLetterCode string
	NumericCode     string
	CurrencyCode    string
	Timezones       []string
}

type countryName struct{ Code, Name string }

type countries struct {
	Provenance       string
	AvailableLocales []string
	Metadata         map[string]countryMetadata
	Names            map[string][]countryName
}

type subdivision struct {
	ID                string
	Name              *string `json:"name,omitempty"`
	LocalName         *string `json:"local_name,omitempty"`
	Code              *string `json:"code,omitempty"`
	LocalCode         *string `json:"local_code,omitempty"`
	PostalCodePattern string  `json:"postal_code_pattern,omitempty"`
	HasChildren       bool    `json:"has_children,omitempty"`
}

type subdivisionGroup struct {
	CountryCode  string        `json:"country_code"`
	Locale       *string       `json:"locale,omitempty"`
	Subdivisions []subdivision `json:"subdivisions"`
}

type subdivisions struct {
	Provenance string
	Groups     map[string]subdivisionGroup
	Updates    map[string]map[string]string
}
