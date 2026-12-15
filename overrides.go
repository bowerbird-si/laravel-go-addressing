// Ported from commerceguys/addressing v2.4.0 (commit 164051e14fde8e2805096035c83964f36af22e62, MIT).
package addressing

import (
	"fmt"
	"slices"
)

// FieldOverride mirrors PHP FieldOverride, for example OverrideOptional on an organization field.
type FieldOverride string

const (
	// OverrideHidden is PHP FieldOverride::HIDDEN.
	OverrideHidden FieldOverride = "hidden"
	// OverrideOptional is PHP FieldOverride::OPTIONAL.
	OverrideOptional FieldOverride = "optional"
	// OverrideRequired is PHP FieldOverride::REQUIRED.
	OverrideRequired FieldOverride = "required"
)

// FieldOverrides mirrors PHP FieldOverrides. The zero value leaves every field unchanged.
type FieldOverrides struct{ hidden, optional, required []AddressField }

// NewFieldOverrides validates PHP FieldOverrides input, such as {FieldOrganization: OverrideRequired}.
// Overrides in the Go map are returned in AddressField declaration order.
func NewFieldOverrides(definition map[AddressField]FieldOverride) (FieldOverrides, error) {
	for field := range definition {
		if !field.IsValid() {
			return FieldOverrides{}, fmt.Errorf("%w: %q", ErrInvalidField, field)
		}
	}
	var overrides FieldOverrides
	for _, field := range addressFields {
		override, ok := definition[field]
		if !ok {
			continue
		}
		switch override {
		case OverrideHidden:
			overrides.hidden = append(overrides.hidden, field)
		case OverrideOptional:
			overrides.optional = append(overrides.optional, field)
		case OverrideRequired:
			overrides.required = append(overrides.required, field)
		default:
			return FieldOverrides{}, fmt.Errorf("%w: %q", ErrInvalidOverride, override)
		}
	}
	return overrides, nil
}

// HiddenFields returns fields configured as hidden, like PHP FieldOverrides::getHiddenFields.
func (o FieldOverrides) HiddenFields() []AddressField { return slices.Clone(o.hidden) }

// OptionalFields returns fields configured as optional, like PHP FieldOverrides::getOptionalFields.
func (o FieldOverrides) OptionalFields() []AddressField { return slices.Clone(o.optional) }

// RequiredFields returns fields configured as required, like PHP FieldOverrides::getRequiredFields.
func (o FieldOverrides) RequiredFields() []AddressField { return slices.Clone(o.required) }
