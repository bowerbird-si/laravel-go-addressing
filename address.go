// Ported from commerceguys/addressing v2.4.0 (commit 164051e14fde8e2805096035c83964f36af22e62, MIT).
package addressing

// Address mirrors PHP Address, with a value builder such as NewAddress().WithCountryCode("BE").
type Address struct {
	// CountryCode is the value returned by PHP Address::getCountryCode.
	CountryCode string
	// AdministrativeArea is the value returned by PHP Address::getAdministrativeArea.
	AdministrativeArea string
	// Locality is the value returned by PHP Address::getLocality.
	Locality string
	// DependentLocality is the value returned by PHP Address::getDependentLocality.
	DependentLocality string
	// PostalCode is the value returned by PHP Address::getPostalCode.
	PostalCode string
	// SortingCode is the value returned by PHP Address::getSortingCode.
	SortingCode string
	// AddressLine1 is the value returned by PHP Address::getAddressLine1.
	AddressLine1 string
	// AddressLine2 is the value returned by PHP Address::getAddressLine2.
	AddressLine2 string
	// AddressLine3 is the value returned by PHP Address::getAddressLine3.
	AddressLine3 string
	// Organization is the value returned by PHP Address::getOrganization.
	Organization string
	// GivenName is the value returned by PHP Address::getGivenName.
	GivenName string
	// AdditionalName is the value returned by PHP Address::getAdditionalName.
	AdditionalName string
	// FamilyName is the value returned by PHP Address::getFamilyName.
	FamilyName string
	// Locale is the value returned by PHP Address::getLocale.
	Locale string
}

// NewAddress creates an empty PHP Address with locale "und".
func NewAddress() Address { return Address{Locale: "und"} }

// WithCountryCode returns a copy with CountryCode set, like PHP Address::withCountryCode.
func (a Address) WithCountryCode(value string) Address {
	a.CountryCode = value
	return a
}

// WithAdministrativeArea returns a copy with AdministrativeArea set, like PHP Address::withAdministrativeArea.
func (a Address) WithAdministrativeArea(value string) Address {
	a.AdministrativeArea = value
	return a
}

// WithLocality returns a copy with Locality set, like PHP Address::withLocality.
func (a Address) WithLocality(value string) Address {
	a.Locality = value
	return a
}

// WithDependentLocality returns a copy with DependentLocality set, like PHP Address::withDependentLocality.
func (a Address) WithDependentLocality(value string) Address {
	a.DependentLocality = value
	return a
}

// WithPostalCode returns a copy with PostalCode set, like PHP Address::withPostalCode.
func (a Address) WithPostalCode(value string) Address {
	a.PostalCode = value
	return a
}

// WithSortingCode returns a copy with SortingCode set, like PHP Address::withSortingCode.
func (a Address) WithSortingCode(value string) Address {
	a.SortingCode = value
	return a
}

// WithAddressLine1 returns a copy with AddressLine1 set, like PHP Address::withAddressLine1.
func (a Address) WithAddressLine1(value string) Address {
	a.AddressLine1 = value
	return a
}

// WithAddressLine2 returns a copy with AddressLine2 set, like PHP Address::withAddressLine2.
func (a Address) WithAddressLine2(value string) Address {
	a.AddressLine2 = value
	return a
}

// WithAddressLine3 returns a copy with AddressLine3 set, like PHP Address::withAddressLine3.
func (a Address) WithAddressLine3(value string) Address {
	a.AddressLine3 = value
	return a
}

// WithOrganization returns a copy with Organization set, like PHP Address::withOrganization.
func (a Address) WithOrganization(value string) Address {
	a.Organization = value
	return a
}

// WithGivenName returns a copy with GivenName set, like PHP Address::withGivenName.
func (a Address) WithGivenName(value string) Address {
	a.GivenName = value
	return a
}

// WithAdditionalName returns a copy with AdditionalName set, like PHP Address::withAdditionalName.
func (a Address) WithAdditionalName(value string) Address {
	a.AdditionalName = value
	return a
}

// WithFamilyName returns a copy with FamilyName set, like PHP Address::withFamilyName.
func (a Address) WithFamilyName(value string) Address {
	a.FamilyName = value
	return a
}

// WithLocale returns a copy with Locale set, like PHP Address::withLocale.
func (a Address) WithLocale(value string) Address {
	a.Locale = value
	return a
}

func (a Address) values() map[AddressField]string {
	return map[AddressField]string{
		FieldAdministrativeArea: a.AdministrativeArea,
		FieldLocality:           a.Locality,
		FieldDependentLocality:  a.DependentLocality,
		FieldPostalCode:         a.PostalCode,
		FieldSortingCode:        a.SortingCode,
		FieldAddressLine1:       a.AddressLine1,
		FieldAddressLine2:       a.AddressLine2,
		FieldAddressLine3:       a.AddressLine3,
		FieldOrganization:       a.Organization,
		FieldGivenName:          a.GivenName,
		FieldAdditionalName:     a.AdditionalName,
		FieldFamilyName:         a.FamilyName,
	}
}
