// Ported from commerceguys/addressing v2.4.0 (commit 164051e14fde8e2805096035c83964f36af22e62, MIT).
package addressing

import (
	"fmt"
	"regexp"
	"slices"
)

// ViolationKind identifies a PHP AddressFormatConstraint message category, such as ViolationNotBlank.
type ViolationKind string

const (
	// ViolationNotBlank corresponds to PHP AddressFormatConstraint::$notBlankMessage.
	ViolationNotBlank ViolationKind = "not_blank"
	// ViolationBlank corresponds to PHP AddressFormatConstraint::$blankMessage.
	ViolationBlank ViolationKind = "blank"
	// ViolationInvalid corresponds to PHP AddressFormatConstraint::$invalidMessage.
	ViolationInvalid ViolationKind = "invalid"
)

// Violation is a PHP AddressFormatConstraintValidator violation, such as an invalid postal code.
type Violation struct {
	// Field is the address field in the PHP violation path.
	Field AddressField
	// Kind indicates the PHP constraint's message category.
	Kind ViolationKind
	// InvalidValue is the value passed to PHP's setInvalidValue.
	InvalidValue string
	// Message is the PHP AddressFormatConstraint message.
	Message string
}

// ValidateCountry checks a code like PHP CountryConstraintValidator::validate (e.g. "BE").
func ValidateCountry(code string) error {
	if code == "" {
		return nil
	}
	if _, ok := countriesData().Metadata[code]; !ok {
		return fmt.Errorf("%w: %q", ErrUnknownCountry, code)
	}
	return nil
}

// ValidateOption configures the PHP AddressFormatConstraintValidator equivalent.
type ValidateOption func(*validationConfig)

type validationConfig struct {
	overrides       FieldOverrides
	postalCode      bool
	formats         AddressFormatRepositoryInterface
	subdivisions    SubdivisionRepositoryInterface
	blankMessage    string
	notBlankMessage string
	invalidMessage  string
}

// WithBlankMessage sets PHP AddressFormatConstraint::$blankMessage.
func WithBlankMessage(message string) ValidateOption {
	return func(c *validationConfig) { c.blankMessage = message }
}

// WithNotBlankMessage sets PHP AddressFormatConstraint::$notBlankMessage.
func WithNotBlankMessage(message string) ValidateOption {
	return func(c *validationConfig) { c.notBlankMessage = message }
}

// WithInvalidMessage sets PHP AddressFormatConstraint::$invalidMessage.
func WithInvalidMessage(message string) ValidateOption {
	return func(c *validationConfig) { c.invalidMessage = message }
}

// WithFieldOverrides sets PHP AddressFormatConstraint::$fieldOverrides, for example to hide organization.
func WithFieldOverrides(overrides FieldOverrides) ValidateOption {
	return func(c *validationConfig) { c.overrides = overrides }
}

// WithValidatePostalCode sets PHP AddressFormatConstraint::$validatePostalCode (true by default).
func WithValidatePostalCode(enabled bool) ValidateOption {
	return func(c *validationConfig) { c.postalCode = enabled }
}

// WithRepositories accepts the repositories from PHP AddressFormatConstraintValidator::__construct.
// A nil repository uses the built-in default.
func WithRepositories(formats AddressFormatRepositoryInterface, subdivisions SubdivisionRepositoryInterface) ValidateOption {
	return func(c *validationConfig) {
		if formats != nil {
			c.formats = formats
		}
		if subdivisions != nil {
			c.subdivisions = subdivisions
		}
	}
}

// ValidateAddress returns field violations in the order of PHP AddressFormatConstraintValidator::validate.
func ValidateAddress(addr Address, opts ...ValidateOption) []Violation {
	if addr.CountryCode == "" {
		return nil
	}
	config := validationConfig{
		postalCode:      true,
		formats:         DefaultAddressFormatRepository(),
		subdivisions:    DefaultSubdivisionRepository(),
		blankMessage:    "This value should be blank",
		notBlankMessage: "This value should not be blank",
		invalidMessage:  "This value is invalid.",
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&config)
		}
	}
	format := config.formats.Get(addr.CountryCode)
	values := addr.values()
	hidden := config.overrides.hidden
	used := func(field AddressField) bool {
		return slices.Contains(format.used, field) && !slices.Contains(hidden, field)
	}

	var violations []Violation
	add := func(field AddressField, kind ViolationKind, message string) {
		violations = append(violations, Violation{field, kind, values[field], message})
	}
	for _, field := range RequiredFieldsWithOverrides(format, config.overrides) {
		if phpEmpty(values[field]) {
			add(field, ViolationNotBlank, config.notBlankMessage)
		}
	}
	for _, field := range addressFields {
		if !used(field) && !phpEmpty(values[field]) {
			add(field, ViolationBlank, config.blankMessage)
		}
	}

	pattern := format.PostalCodePattern()
	subdivisionPattern := false
	parents := []string{format.CountryCode()}
	for _, field := range format.definition.SubdivisionDataFields {
		value := values[field]
		if phpEmpty(value) || slices.Contains(hidden, field) {
			break
		}
		sub, err := config.subdivisions.Get(value, parents)
		if err != nil || sub == nil {
			add(field, ViolationInvalid, config.invalidMessage)
			break
		}
		if p := sub.PostalCodePattern(); !subdivisionPattern && !phpEmpty(p) {
			pattern, subdivisionPattern = p, true
		}
		if !sub.HasChildren() {
			break
		}
		parents = append(parents, value)
	}
	if config.postalCode && used(FieldPostalCode) && !phpEmpty(addr.PostalCode) && !phpEmpty(pattern) && !matchesFullPostalCode(addr.PostalCode, pattern) {
		add(FieldPostalCode, ViolationInvalid, config.invalidMessage)
	}
	return violations
}

func matchesFullPostalCode(code, pattern string) bool {
	re, err := regexp.Compile("(?i)" + pattern)
	if err != nil {
		return false
	}
	match := re.FindStringIndex(code)
	return match != nil && match[0] == 0 && match[1] == len(code)
}
