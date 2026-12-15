// Ported from commerceguys/addressing v2.4.0 (commit 164051e14fde8e2805096035c83964f36af22e62, MIT).
package addressing

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"sync"
)

// AddressFormatDefinition contains the keys accepted by PHP AddressFormat::__construct.
// For example, the BE definition uses "%postalCode %locality" on its last line.
type AddressFormatDefinition struct {
	// CountryCode is the two-letter country code (PHP country_code).
	CountryCode string `json:"country_code,omitempty"`
	// Locale is the locale for the local template (PHP locale).
	Locale string `json:"locale,omitempty"`
	// Format is the international template (PHP format).
	Format string `json:"format,omitempty"`
	// LocalFormat is the local-script template (PHP local_format).
	LocalFormat string `json:"local_format,omitempty"`
	// RequiredFields is the required fields (PHP required_fields).
	RequiredFields []AddressField `json:"required_fields,omitempty"`
	// UppercaseFields is the fields to uppercase for postal labels (PHP uppercase_fields).
	UppercaseFields []AddressField `json:"uppercase_fields,omitempty"`
	// DefaultValues is the default values keyed by field (PHP default_values).
	DefaultValues map[AddressField]string `json:"default_values,omitempty"`
	// SubdivisionDataFields is the fields with predefined subdivision data (PHP subdivision_data_fields).
	SubdivisionDataFields []AddressField `json:"subdivision_data_fields,omitempty"`
	// SubdivisionDepth is the legacy subdivision depth (PHP subdivision_depth).
	SubdivisionDepth int `json:"subdivision_depth,omitempty"`
	// AdministrativeAreaType is the administrative area label type (PHP administrative_area_type).
	AdministrativeAreaType AdministrativeAreaType `json:"administrative_area_type,omitempty"`
	// LocalityType is the locality label type (PHP locality_type).
	LocalityType LocalityType `json:"locality_type,omitempty"`
	// DependentLocalityType is the dependent locality label type (PHP dependent_locality_type).
	DependentLocalityType DependentLocalityType `json:"dependent_locality_type,omitempty"`
	// PostalCodeType is the postal code label type (PHP postal_code_type).
	PostalCodeType PostalCodeType `json:"postal_code_type,omitempty"`
	// PostalCodePattern is the postal code validation pattern (PHP postal_code_pattern).
	PostalCodePattern string `json:"postal_code_pattern,omitempty"`
	// PostalCodePrefix is the international postal code prefix (PHP postal_code_prefix).
	PostalCodePrefix string `json:"postal_code_prefix,omitempty"`
}

// AddressFormat holds immutable metadata for PHP AddressFormat, such as a BE postal code pattern.
type AddressFormat struct {
	definition             AddressFormatDefinition
	used, usedSubdivisions []AddressField
}

var subdivisionFields = []AddressField{FieldAdministrativeArea, FieldLocality, FieldDependentLocality}

// NewAddressFormat validates a PHP AddressFormat definition containing at least a country and template.
func NewAddressFormat(def AddressFormatDefinition) (AddressFormat, error) {
	if phpEmpty(def.CountryCode) {
		return AddressFormat{}, fmt.Errorf("%w: missing country_code", ErrInvalidFormat)
	}
	return buildAddressFormat(def)
}

func buildAddressFormat(def AddressFormatDefinition) (AddressFormat, error) {
	if phpEmpty(def.Format) {
		return AddressFormat{}, fmt.Errorf("%w: missing format", ErrInvalidFormat)
	}
	for _, fields := range [][]AddressField{def.RequiredFields, def.UppercaseFields, def.SubdivisionDataFields} {
		for _, field := range fields {
			if !field.IsValid() {
				return AddressFormat{}, fmt.Errorf("%w: %w %q", ErrInvalidFormat, ErrInvalidField, field)
			}
		}
	}
	for field := range def.DefaultValues {
		if !field.IsValid() {
			return AddressFormat{}, fmt.Errorf("%w: %w %q", ErrInvalidFormat, ErrInvalidField, field)
		}
	}

	var used, usedSubdivisions []AddressField
	for _, field := range addressFields {
		if strings.Contains(def.Format, "%"+string(field)) {
			used = append(used, field)
			if slices.Contains(subdivisionFields, field) {
				usedSubdivisions = append(usedSubdivisions, field)
			}
		}
	}
	if def.SubdivisionDataFields != nil {
		def.SubdivisionDepth = 0
		for _, field := range def.SubdivisionDataFields {
			if slices.Contains(usedSubdivisions, field) {
				def.SubdivisionDepth++
			}
		}
	} else {
		depth := def.SubdivisionDepth
		if depth < 0 {
			depth += len(subdivisionFields)
		}
		def.SubdivisionDataFields = subdivisionFields[:min(max(depth, 0), len(subdivisionFields))]
	}

	if !slices.Contains(used, FieldAdministrativeArea) {
		def.AdministrativeAreaType = ""
	}
	if !slices.Contains(used, FieldLocality) {
		def.LocalityType = ""
	}
	if !slices.Contains(used, FieldDependentLocality) {
		def.DependentLocalityType = ""
	}
	if !slices.Contains(used, FieldPostalCode) {
		def.PostalCodeType, def.PostalCodePattern, def.PostalCodePrefix = "", "", ""
	}
	if invalidFormatType(def.AdministrativeAreaType) || invalidFormatType(def.LocalityType) ||
		invalidFormatType(def.DependentLocalityType) || invalidFormatType(def.PostalCodeType) {
		return AddressFormat{}, fmt.Errorf("%w: invalid field type", ErrInvalidFormat)
	}
	def.RequiredFields = slices.Clone(def.RequiredFields)
	def.UppercaseFields = slices.Clone(def.UppercaseFields)
	def.SubdivisionDataFields = slices.Clone(def.SubdivisionDataFields)
	def.DefaultValues = maps.Clone(def.DefaultValues)
	return AddressFormat{def, used, usedSubdivisions}, nil
}

func invalidFormatType[T interface {
	~string
	IsValid() bool
}](value T) bool {
	return value != "" && !value.IsValid()
}

// CountryCode returns the two-letter country code, like PHP AddressFormat::getCountryCode.
func (f AddressFormat) CountryCode() string { return f.definition.CountryCode }

// Locale returns the locale for the local template, like PHP AddressFormat::getLocale.
func (f AddressFormat) Locale() string { return f.definition.Locale }

// Format returns the international template, like PHP AddressFormat::getFormat.
func (f AddressFormat) Format() string { return f.definition.Format }

// LocalFormat returns the local-script template, like PHP AddressFormat::getLocalFormat.
func (f AddressFormat) LocalFormat() string { return f.definition.LocalFormat }

// RequiredFields returns the required fields, like PHP AddressFormat::getRequiredFields.
func (f AddressFormat) RequiredFields() []AddressField {
	return slices.Clone(f.definition.RequiredFields)
}

// UppercaseFields returns the fields to uppercase for postal labels, like PHP AddressFormat::getUppercaseFields.
func (f AddressFormat) UppercaseFields() []AddressField {
	return slices.Clone(f.definition.UppercaseFields)
}

// DefaultValues returns the default values keyed by field, like PHP AddressFormat::getDefaultValues.
func (f AddressFormat) DefaultValues() map[AddressField]string {
	return maps.Clone(f.definition.DefaultValues)
}

// SubdivisionDataFields returns the fields with predefined subdivision data, like PHP AddressFormat::getSubdivisionDataFields.
func (f AddressFormat) SubdivisionDataFields() []AddressField {
	return slices.Clone(f.definition.SubdivisionDataFields)
}

// SubdivisionDepth returns the legacy subdivision depth, like PHP AddressFormat::getSubdivisionDepth.
func (f AddressFormat) SubdivisionDepth() int { return f.definition.SubdivisionDepth }

// AdministrativeAreaType returns the administrative area label type, like PHP AddressFormat::getAdministrativeAreaType.
func (f AddressFormat) AdministrativeAreaType() AdministrativeAreaType {
	return f.definition.AdministrativeAreaType
}

// LocalityType returns the locality label type, like PHP AddressFormat::getLocalityType.
func (f AddressFormat) LocalityType() LocalityType { return f.definition.LocalityType }

// DependentLocalityType returns the dependent locality label type, like PHP AddressFormat::getDependentLocalityType.
func (f AddressFormat) DependentLocalityType() DependentLocalityType {
	return f.definition.DependentLocalityType
}

// PostalCodeType returns the postal code label type, like PHP AddressFormat::getPostalCodeType.
func (f AddressFormat) PostalCodeType() PostalCodeType { return f.definition.PostalCodeType }

// PostalCodePattern returns the postal code validation pattern, like PHP AddressFormat::getPostalCodePattern.
func (f AddressFormat) PostalCodePattern() string { return f.definition.PostalCodePattern }

// PostalCodePrefix returns the international postal code prefix, like PHP AddressFormat::getPostalCodePrefix.
func (f AddressFormat) PostalCodePrefix() string { return f.definition.PostalCodePrefix }

// UsedFields lists fields in the main format, like PHP AddressFormat::getUsedFields.
func (f AddressFormat) UsedFields() []AddressField { return slices.Clone(f.used) }

// UsedSubdivisionFields lists geographic fields in the main format, like PHP AddressFormat::getUsedSubdivisionFields.
func (f AddressFormat) UsedSubdivisionFields() []AddressField {
	return slices.Clone(f.usedSubdivisions)
}

// AddressFormatRepositoryInterface mirrors PHP AddressFormatRepositoryInterface (for example, Get("BE")).
type AddressFormatRepositoryInterface interface {
	Get(countryCode string) AddressFormat
	GetAll() map[string]AddressFormat
}

// AddressFormatRepository provides embedded PHP AddressFormatRepository definitions.
type AddressFormatRepository struct{}

// NewAddressFormatRepository creates the equivalent of a PHP AddressFormatRepository with built-in data.
func NewAddressFormatRepository() *AddressFormatRepository { return &AddressFormatRepository{} }

var (
	defaultFormats = NewAddressFormatRepository()
	addressFormats = sync.OnceValue(func() map[string]AddressFormat {
		raw := readBundle[struct {
			Definitions map[string]AddressFormatDefinition
		}]("formats.json.gz")
		result := make(map[string]AddressFormat, len(raw.Definitions))
		for code, def := range raw.Definitions {
			result[code] = repositoryFormat(code, def)
		}
		return result
	})
)

// DefaultAddressFormatRepository returns the shared PHP AddressFormatRepository equivalent.
func DefaultAddressFormatRepository() *AddressFormatRepository { return defaultFormats }

// Get resolves a country format, like PHP AddressFormatRepository::get("be"), with generic fallback.
func (*AddressFormatRepository) Get(countryCode string) AddressFormat {
	code := asciiUpper(countryCode)
	if format, ok := addressFormats()[code]; ok {
		return format
	}
	return repositoryFormat(code, AddressFormatDefinition{})
}

// GetAll returns explicit formats keyed by country, like PHP AddressFormatRepository::getAll.
func (*AddressFormatRepository) GetAll() map[string]AddressFormat {
	return maps.Clone(addressFormats())
}

func repositoryFormat(code string, def AddressFormatDefinition) AddressFormat {
	def.CountryCode = code
	if def.Format == "" {
		def.Format = "%givenName %familyName\n%organization\n%addressLine1\n%addressLine2\n%addressLine3\n%locality"
	}
	if def.RequiredFields == nil {
		def.RequiredFields = []AddressField{FieldAddressLine1, FieldLocality}
	}
	if def.UppercaseFields == nil {
		def.UppercaseFields = []AddressField{FieldLocality}
	}
	if def.AdministrativeAreaType == "" {
		def.AdministrativeAreaType = DefaultAdministrativeAreaType()
	}
	if def.LocalityType == "" {
		def.LocalityType = DefaultLocalityType()
	}
	if def.DependentLocalityType == "" {
		def.DependentLocalityType = DefaultDependentLocalityType()
	}
	if def.PostalCodeType == "" {
		def.PostalCodeType = DefaultPostalCodeType()
	}
	def.RequiredFields = append(slices.Clone(def.RequiredFields), FieldGivenName, FieldFamilyName)
	format, err := buildAddressFormat(def)
	if err != nil {
		panic(err)
	}
	return format
}

var fieldPattern = regexp.MustCompile(strings.Join(AddressFieldTokens(), "|"))

// GroupedFields groups visible fields by template line, like PHP AddressFormatHelper::getGroupedFields("%postalCode %locality").
func GroupedFields(formatString string, overrides *FieldOverrides) [][]AddressField {
	var groups [][]AddressField
	for line := range strings.SplitSeq(formatString, "\n") {
		var group []AddressField
		for _, token := range fieldPattern.FindAllString(line, -1) {
			field := AddressField(token[1:])
			if overrides == nil || !slices.Contains(overrides.hidden, field) {
				group = append(group, field)
			}
		}
		if len(group) > 0 {
			groups = append(groups, group)
		}
	}
	return groups
}

// RequiredFieldsWithOverrides applies PHP AddressFormatHelper::getRequiredFields rules.
func RequiredFieldsWithOverrides(format AddressFormat, overrides FieldOverrides) []AddressField {
	var fields []AddressField
	for _, field := range format.definition.RequiredFields {
		if slices.Contains(overrides.hidden, field) || slices.Contains(overrides.optional, field) {
			continue
		}
		if len(overrides.required) == 0 || !slices.Contains(fields, field) {
			fields = append(fields, field)
		}
	}
	for _, field := range overrides.required {
		if !slices.Contains(fields, field) {
			fields = append(fields, field)
		}
	}
	return fields
}
