package laraveladdressing

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"github.com/bowerbird-si/laravel-go-addressing"
	"go.laravel.com/validation"
)

type matchKind uint8

const (
	matchEither matchKind = iota
	matchCode
	matchName
)

type ruleSettings struct {
	service *Service
	message string
}

var defaultService = NewService()

func (r ruleSettings) serviceFor(ctx context.Context) *Service {
	if r.service != nil {
		return r.service
	}
	if svc := registeredService(ctx); svc != nil {
		return svc
	}
	return defaultService
}

func registeredService(ctx context.Context) (svc *Service) {
	// Laravel v0.3.0's ServicesOf panics when the scope or service is
	// absent. Keep recovery around that lookup so validation can also run
	// in standalone tools and apps without this package installed.
	defer func() { _ = recover() }()
	return From(ctx)
}

func (r ruleSettings) fail(field validation.Field, svc *Service, key, label string) error {
	if r.message == "" {
		return field.Fail(ValidationMessage(svc.config.Locale, key, label))
	}
	message := r.message
	if label != "" {
		message = strings.ReplaceAll(message, ":type", label)
	}
	return field.Fail(message)
}

func (k matchKind) translationKey(base string) string {
	switch k {
	case matchCode:
		return base + "_code"
	case matchName:
		return base + "_name"
	default:
		return base
	}
}

// CountryValidationRule checks one string using PHP's country rules.
// Construct it with [CountryRule], [CountryCodeRule], or [CountryNameRule].
type CountryValidationRule struct {
	settings ruleSettings
	kind     matchKind
}

// CountryRule mirrors PHP's country validator (LooseCountryRule), e.g. for "BE" or "Belgium".
func CountryRule() CountryValidationRule { return CountryValidationRule{} }

// CountryCodeRule mirrors PHP's country_code validator (CountryCodeRule), e.g. for "be".
func CountryCodeRule() CountryValidationRule { return CountryValidationRule{kind: matchCode} }

// CountryNameRule mirrors PHP's country_name validator (CountryNameRule), e.g. for "belgium".
func CountryNameRule() CountryValidationRule { return CountryValidationRule{kind: matchName} }

// Message overrides the PHP country validation message. Use :attribute for the field label.
func (r CountryValidationRule) Message(message string) CountryValidationRule {
	r.settings.message = message
	return r
}

// WithService supplies the service used by PHP's country validators, e.g. a service with locale "fr".
func (r CountryValidationRule) WithService(svc *Service) CountryValidationRule {
	r.settings.service = svc
	return r
}

// Implicit tells Laravel to run the country rule on blank input so an empty country fails.
func (CountryValidationRule) Implicit() bool { return true }

// Validate checks the field, equivalent to PHP's country rules' passes method.
func (r CountryValidationRule) Validate(ctx context.Context, field validation.Field) error {
	svc := r.settings.serviceFor(ctx)
	if input, ok := field.Value.(string); ok {
		var found bool
		switch r.kind {
		case matchCode:
			_, found = svc.Country(input)
		case matchName:
			_, found = svc.CountryByName(input)
		default:
			_, found = svc.FindCountry(input)
		}
		if found {
			return nil
		}
	}
	return r.settings.fail(field, svc, r.kind.translationKey("country"), "")
}

// AdministrativeAreaValidationRule checks a string against a country, like
// PHP's administrative area rules.
type AdministrativeAreaValidationRule struct {
	settings     ruleSettings
	kind         matchKind
	countryField string
	country      *Country
}

// AdministrativeAreaRule mirrors PHP's administrative_area validator
// (LooseAdministrativeAreaRule). It reads the "country" field by default.
func AdministrativeAreaRule(countryField ...string) AdministrativeAreaValidationRule {
	return administrativeRule(matchEither, countryField)
}

// AdministrativeAreaCodeRule mirrors PHP's administrative_area_code validator,
// e.g. accepting "CO" in the US.
func AdministrativeAreaCodeRule(countryField ...string) AdministrativeAreaValidationRule {
	return administrativeRule(matchCode, countryField)
}

// AdministrativeAreaNameRule mirrors PHP's administrative_area_name validator,
// e.g. accepting "Colorado" in the US.
func AdministrativeAreaNameRule(countryField ...string) AdministrativeAreaValidationRule {
	return administrativeRule(matchName, countryField)
}

func administrativeRule(kind matchKind, fields []string) AdministrativeAreaValidationRule {
	return AdministrativeAreaValidationRule{kind: kind, countryField: fieldName(fields, 0, "country")}
}

func fieldName(fields []string, index int, fallback string) string {
	if index < len(fields) && fields[index] != "" {
		return fields[index]
	}
	return fallback
}

// Message overrides the PHP administrative area validation message. The placeholders
// :attribute and :type refer to the field label and the area's type.
func (r AdministrativeAreaValidationRule) Message(message string) AdministrativeAreaValidationRule {
	r.settings.message = message
	return r
}

// WithService supplies the service used to resolve the country, as in PHP's administrative area validator.
func (r AdministrativeAreaValidationRule) WithService(svc *Service) AdministrativeAreaValidationRule {
	r.settings.service = svc
	return r
}

// ForCountry binds a country directly, like PHP's administrative area rule constructors.
func (r AdministrativeAreaValidationRule) ForCountry(country *Country) AdministrativeAreaValidationRule {
	r.country = country
	return r
}

// Implicit tells Laravel to let the area rule check blank input against the country's requirements.
func (AdministrativeAreaValidationRule) Implicit() bool { return true }

// Validate checks the field, equivalent to the PHP administrative area rules' passes method.
func (r AdministrativeAreaValidationRule) Validate(ctx context.Context, field validation.Field) error {
	svc := r.settings.serviceFor(ctx)
	country := resolveCountry(field, r.countryField, r.country, svc)
	label := "administrative area"
	if country != nil {
		if areaType := country.AdministrativeAreaLabel(); areaType != "" {
			label = areaType
		}
		if input, ok := optionalStringValue(field.Value); ok && r.matches(country, input) {
			return nil
		}
	}
	return r.settings.fail(field, svc, r.kind.translationKey("administrative_area"), label)
}

func (r AdministrativeAreaValidationRule) matches(country *Country, input string) bool {
	if (input == "" && !slices.Contains(country.AddressFormat().RequiredFields(), addressing.FieldAdministrativeArea)) ||
		len(country.areas()) == 0 {
		return true
	}

	var found bool
	switch r.kind {
	case matchCode:
		_, found = country.AdministrativeArea(input)
	case matchName:
		_, found = country.AdministrativeAreaByName(input)
	default:
		_, found = country.FindAdministrativeArea(input)
	}
	return found
}

func resolveCountry(field validation.Field, path string, country *Country, svc *Service) *Country {
	if country != nil {
		return country
	}
	input, _ := field.Other(path).Value.(string)
	if input == "" {
		return nil
	}
	country, _ = svc.FindCountry(input)
	return country
}

// PostalCodeValidationRule checks a string against PHP PostalCodeRule's
// country and subdivision patterns.
type PostalCodeValidationRule struct {
	settings     ruleSettings
	countryField string
	areaField    string
	country      *Country
	subdivision  *Subdivision
}

// PostalCodeRule mirrors PHP's postal_code validator. Pass the country field
// and optionally the area field, e.g. PostalCodeRule("nation", "department").
// Defaults are "country" and the first nonempty value among
// "administrative_area", "state", and "province".
func PostalCodeRule(fields ...string) PostalCodeValidationRule {
	return PostalCodeValidationRule{
		countryField: fieldName(fields, 0, "country"),
		areaField:    fieldName(fields, 1, ""),
	}
}

// Message overrides the PHP postal code validation message. Use :attribute
// for the field label and :type for the postal-code type.
func (r PostalCodeValidationRule) Message(message string) PostalCodeValidationRule {
	r.settings.message = message
	return r
}

// WithService supplies the service used by PHP's postal-code validator to resolve the country.
func (r PostalCodeValidationRule) WithService(svc *Service) PostalCodeValidationRule {
	r.settings.service = svc
	return r
}

// ForCountry assigns the country and optionally a subdivision, like PHP
// PostalCodeRule::__construct. Use area.Subdivision() for an administrative area.
func (r PostalCodeValidationRule) ForCountry(country *Country, subdivision ...*Subdivision) PostalCodeValidationRule {
	r.country, r.subdivision = country, nil
	if len(subdivision) > 0 {
		r.subdivision = subdivision[0]
	}
	return r
}

// Implicit tells Laravel to let the postal-code rule check blank input against the country's requirements.
func (PostalCodeValidationRule) Implicit() bool { return true }

// Validate checks the field, equivalent to PHP PostalCodeRule::passes.
func (r PostalCodeValidationRule) Validate(ctx context.Context, field validation.Field) error {
	svc := r.settings.serviceFor(ctx)
	country := resolveCountry(field, r.countryField, r.country, svc)
	label := "postal code"
	if country != nil {
		format := country.AddressFormat()
		if postalType := format.PostalCodeType(); postalType != "" {
			label = string(postalType)
		}
		if input, ok := optionalStringValue(field.Value); ok && r.matches(field, country, format, input) {
			return nil
		}
	}
	return r.settings.fail(field, svc, "postal_code", label)
}

func optionalStringValue(v any) (string, bool) {
	if v == nil {
		return "", true
	}
	s, ok := v.(string)
	return s, ok
}

func (r PostalCodeValidationRule) matches(field validation.Field, country *Country, format addressing.AddressFormat, input string) bool {
	if input == "" && !slices.Contains(format.RequiredFields(), addressing.FieldPostalCode) {
		return true
	}
	pattern := format.PostalCodePattern()
	if r.subdivision != nil {
		pattern = r.subdivision.PostalCodePattern()
	} else if area, ok := country.FindAdministrativeArea(r.areaInput(field)); ok {
		pattern = area.PostalCodePattern()
	}
	if pattern == "" {
		return true
	}
	matches, err := regexp.MatchString(`(?i)\A(?:`+pattern+`)\z`, input)
	return err == nil && matches
}

func (r PostalCodeValidationRule) areaInput(field validation.Field) string {
	if r.areaField != "" {
		input, _ := field.Other(r.areaField).Value.(string)
		return input
	}
	for _, path := range [...]string{"administrative_area", "state", "province"} {
		if input, ok := field.Other(path).Value.(string); ok && input != "" {
			return input
		}
	}
	return ""
}

// AddressValidationRule validates an [addressing.Address] using the Go
// equivalent of CommerceGuys' AddressValidator.
type AddressValidationRule struct {
	opts    []addressing.ValidateOption
	message string
}

// AddressRule validates a full address with [addressing.ValidateAddress], like
// CommerceGuys' AddressValidator, e.g. AddressRule(addressing.WithValidatePostalCode(false)).
func AddressRule(opts ...addressing.ValidateOption) AddressValidationRule {
	return AddressValidationRule{opts: slices.Clone(opts)}
}

// Message overrides the full-address validation message. Use :attribute for the field label.
func (r AddressValidationRule) Message(message string) AddressValidationRule {
	r.message = message
	return r
}

// Implicit tells Laravel to run full-address validation on blank input.
func (AddressValidationRule) Implicit() bool { return true }

// Validate delegates to [addressing.ValidateAddress], the Go equivalent of checking the full PHP address.
func (r AddressValidationRule) Validate(_ context.Context, field validation.Field) error {
	value := field.Value
	if bound, ok := field.Bound(); ok {
		value = bound
	}
	switch addr := value.(type) {
	case addressing.Address:
		if len(addressing.ValidateAddress(addr, r.opts...)) == 0 {
			return nil
		}
	case *addressing.Address:
		if addr != nil && len(addressing.ValidateAddress(*addr, r.opts...)) == 0 {
			return nil
		}
	}
	message := r.message
	if message == "" {
		message = "The :attribute field is not a valid address."
	}
	return field.Fail(message)
}

var (
	_ validation.Rule = CountryValidationRule{}
	_ validation.Rule = AdministrativeAreaValidationRule{}
	_ validation.Rule = PostalCodeValidationRule{}
	_ validation.Rule = AddressValidationRule{}
)
