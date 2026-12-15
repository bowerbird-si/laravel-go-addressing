// Ported from commerceguys/addressing v2.4.0 (commit 164051e14fde8e2805096035c83964f36af22e62, MIT).
package addressing

import (
	"errors"
	"strings"
)

var (
	// ErrUnknownCountry corresponds to PHP UnknownCountryException (for example, country "ZZ").
	ErrUnknownCountry = errors.New("unknown country")
	// ErrUnknownLocale corresponds to PHP UnknownLocaleException (for example, locale "zz" without a fallback).
	ErrUnknownLocale = errors.New("unknown locale")
	// ErrEmptyParents reports a missing parent tuple, as in PHP SubdivisionRepository::getAll([]).
	ErrEmptyParents = errors.New("subdivision parents must not be empty")
	// ErrInvalidField corresponds to PHP AddressField::assertExists rejecting a value such as "city".
	ErrInvalidField = errors.New("invalid address field")
	// ErrInvalidOverride corresponds to PHP FieldOverride::assertExists rejecting a value such as "show".
	ErrInvalidOverride = errors.New("invalid field override")
	// ErrInvalidFormat reports an invalid PHP AddressFormat definition, such as a missing format.
	ErrInvalidFormat = errors.New("invalid address format")
	// ErrInvalidZone reports an invalid PHP Zone or ZoneTerritory definition, such as a missing country.
	ErrInvalidZone = errors.New("invalid zone")
	// ErrMissingOriginCountry reports an empty origin_country in PHP PostalLabelFormatter.
	ErrMissingOriginCountry = errors.New("postal label origin country must not be empty")
	// ErrInvalidPattern reports a postal rule such as "/[/" that cannot be compiled.
	ErrInvalidPattern = errors.New("invalid postal code pattern")
	// ErrInvalidOption reports an unsupported formatter option, such as origin_country on DefaultFormatter.
	ErrInvalidOption = errors.New("invalid formatter option")
)

func phpEmpty(value string) bool { return value == "" || value == "0" }

var (
	upperASCII = strings.NewReplacer("a", "A", "b", "B", "c", "C", "d", "D", "e", "E", "f", "F", "g", "G", "h", "H", "i", "I", "j", "J", "k", "K", "l", "L", "m", "M", "n", "N", "o", "O", "p", "P", "q", "Q", "r", "R", "s", "S", "t", "T", "u", "U", "v", "V", "w", "W", "x", "X", "y", "Y", "z", "Z")
	lowerASCII = strings.NewReplacer("A", "a", "B", "b", "C", "c", "D", "d", "E", "e", "F", "f", "G", "g", "H", "h", "I", "i", "J", "j", "K", "k", "L", "l", "M", "m", "N", "n", "O", "o", "P", "p", "Q", "q", "R", "r", "S", "s", "T", "t", "U", "u", "V", "v", "W", "w", "X", "x", "Y", "y", "Z", "z")
)

func asciiUpper(value string) string { return upperASCII.Replace(value) }
func asciiLower(value string) string { return lowerASCII.Replace(value) }
