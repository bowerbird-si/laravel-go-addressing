package laraveladdressing

import "errors"

var (
	// ErrCountryNotFound is the Go equivalent of PHP CountryNotFoundException, e.g. for "XX".
	ErrCountryNotFound = errors.New("laraveladdressing: country not found")

	// ErrAdministrativeAreaNotFound is the Go equivalent of PHP AdministrativeAreaNotFoundException.
	ErrAdministrativeAreaNotFound = errors.New("laraveladdressing: administrative area not found")

	// ErrInvalidConfig identifies invalid adapter configuration, e.g. a prefix containing a wildcard.
	ErrInvalidConfig = errors.New("laraveladdressing: invalid configuration")
)
