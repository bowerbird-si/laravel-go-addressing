// Ported from commerceguys/addressing v2.4.0 (commit 164051e14fde8e2805096035c83964f36af22e62, MIT).
package addressing

import "slices"

// AddressField mirrors the PHP AddressField enum (for example, FieldPostalCode).
type AddressField string

const (
	// FieldAdministrativeArea is PHP AddressField::ADMINISTRATIVE_AREA.
	FieldAdministrativeArea AddressField = "administrativeArea"
	// FieldLocality is PHP AddressField::LOCALITY.
	FieldLocality AddressField = "locality"
	// FieldDependentLocality is PHP AddressField::DEPENDENT_LOCALITY.
	FieldDependentLocality AddressField = "dependentLocality"
	// FieldPostalCode is PHP AddressField::POSTAL_CODE.
	FieldPostalCode AddressField = "postalCode"
	// FieldSortingCode is PHP AddressField::SORTING_CODE.
	FieldSortingCode AddressField = "sortingCode"
	// FieldAddressLine1 is PHP AddressField::ADDRESS_LINE1.
	FieldAddressLine1 AddressField = "addressLine1"
	// FieldAddressLine2 is PHP AddressField::ADDRESS_LINE2.
	FieldAddressLine2 AddressField = "addressLine2"
	// FieldAddressLine3 is PHP AddressField::ADDRESS_LINE3.
	FieldAddressLine3 AddressField = "addressLine3"
	// FieldOrganization is PHP AddressField::ORGANIZATION.
	FieldOrganization AddressField = "organization"
	// FieldGivenName is PHP AddressField::GIVEN_NAME.
	FieldGivenName AddressField = "givenName"
	// FieldAdditionalName is PHP AddressField::ADDITIONAL_NAME.
	FieldAdditionalName AddressField = "additionalName"
	// FieldFamilyName is PHP AddressField::FAMILY_NAME.
	FieldFamilyName AddressField = "familyName"
)

var addressFields = []AddressField{FieldAdministrativeArea, FieldLocality, FieldDependentLocality, FieldPostalCode, FieldSortingCode, FieldAddressLine1, FieldAddressLine2, FieldAddressLine3, FieldOrganization, FieldGivenName, FieldAdditionalName, FieldFamilyName}

// AllAddressFields returns the PHP AddressField::getAll values in declaration order.
func AllAddressFields() []AddressField { return slices.Clone(addressFields) }

// AddressFieldTokens returns the PHP AddressField::getTokens values, such as "%postalCode".
func AddressFieldTokens() []string {
	tokens := make([]string, 0, len(addressFields))
	for _, field := range addressFields {
		tokens = append(tokens, "%"+string(field))
	}
	return tokens
}

// IsValid checks whether this value exists in PHP AddressField (e.g. "postalCode").
func (f AddressField) IsValid() bool { return slices.Contains(addressFields, f) }

// CSSClass returns the PHP DefaultFormatter field class, such as "postal-code".
func (f AddressField) CSSClass() string {
	switch f {
	case FieldAdministrativeArea:
		return "administrative-area"
	case FieldLocality:
		return "locality"
	case FieldDependentLocality:
		return "dependent-locality"
	case FieldPostalCode:
		return "postal-code"
	case FieldSortingCode:
		return "sorting-code"
	case FieldAddressLine1:
		return "address-line1"
	case FieldAddressLine2:
		return "address-line2"
	case FieldAddressLine3:
		return "address-line3"
	case FieldOrganization:
		return "organization"
	case FieldGivenName:
		return "given-name"
	case FieldAdditionalName:
		return "additional-name"
	case FieldFamilyName:
		return "family-name"
	default:
		return ""
	}
}

// AdministrativeAreaType mirrors PHP AdministrativeAreaType, such as AdministrativeAreaTypeProvince.
type AdministrativeAreaType string

const (
	// AdministrativeAreaTypeArea is PHP AdministrativeAreaType::AREA.
	AdministrativeAreaTypeArea AdministrativeAreaType = "area"
	// AdministrativeAreaTypeCanton is PHP AdministrativeAreaType::CANTON.
	AdministrativeAreaTypeCanton AdministrativeAreaType = "canton"
	// AdministrativeAreaTypeCounty is PHP AdministrativeAreaType::COUNTY.
	AdministrativeAreaTypeCounty AdministrativeAreaType = "county"
	// AdministrativeAreaTypeDepartment is PHP AdministrativeAreaType::DEPARTMENT.
	AdministrativeAreaTypeDepartment AdministrativeAreaType = "department"
	// AdministrativeAreaTypeDistrict is PHP AdministrativeAreaType::DISTRICT.
	AdministrativeAreaTypeDistrict AdministrativeAreaType = "district"
	// AdministrativeAreaTypeDoSi is PHP AdministrativeAreaType::DO_SI.
	AdministrativeAreaTypeDoSi AdministrativeAreaType = "do_si"
	// AdministrativeAreaTypeEmirate is PHP AdministrativeAreaType::EMIRATE.
	AdministrativeAreaTypeEmirate AdministrativeAreaType = "emirate"
	// AdministrativeAreaTypeIsland is PHP AdministrativeAreaType::ISLAND.
	AdministrativeAreaTypeIsland AdministrativeAreaType = "island"
	// AdministrativeAreaTypeParish is PHP AdministrativeAreaType::PARISH.
	AdministrativeAreaTypeParish AdministrativeAreaType = "parish"
	// AdministrativeAreaTypePrefecture is PHP AdministrativeAreaType::PREFECTURE.
	AdministrativeAreaTypePrefecture AdministrativeAreaType = "prefecture"
	// AdministrativeAreaTypeProvince is PHP AdministrativeAreaType::PROVINCE.
	AdministrativeAreaTypeProvince AdministrativeAreaType = "province"
	// AdministrativeAreaTypeRegion is PHP AdministrativeAreaType::REGION.
	AdministrativeAreaTypeRegion AdministrativeAreaType = "region"
	// AdministrativeAreaTypeState is PHP AdministrativeAreaType::STATE.
	AdministrativeAreaTypeState AdministrativeAreaType = "state"
)

// DefaultAdministrativeAreaType returns PHP AdministrativeAreaType::getDefault ("province").
func DefaultAdministrativeAreaType() AdministrativeAreaType { return AdministrativeAreaTypeProvince }

// IsValid checks whether this value exists in PHP AdministrativeAreaType, such as "province".
func (v AdministrativeAreaType) IsValid() bool {
	switch v {
	case AdministrativeAreaTypeArea, AdministrativeAreaTypeCanton, AdministrativeAreaTypeCounty, AdministrativeAreaTypeDepartment, AdministrativeAreaTypeDistrict, AdministrativeAreaTypeDoSi, AdministrativeAreaTypeEmirate, AdministrativeAreaTypeIsland, AdministrativeAreaTypeParish, AdministrativeAreaTypePrefecture, AdministrativeAreaTypeProvince, AdministrativeAreaTypeRegion, AdministrativeAreaTypeState:
		return true
	default:
		return false
	}
}

// LocalityType mirrors PHP LocalityType, such as LocalityTypeCity.
type LocalityType string

const (
	// LocalityTypeCity is PHP LocalityType::CITY.
	LocalityTypeCity LocalityType = "city"
	// LocalityTypeDistrict is PHP LocalityType::DISTRICT.
	LocalityTypeDistrict LocalityType = "district"
	// LocalityTypePostTown is PHP LocalityType::POST_TOWN.
	LocalityTypePostTown LocalityType = "post_town"
	// LocalityTypeSuburb is PHP LocalityType::SUBURB.
	LocalityTypeSuburb LocalityType = "suburb"
	// LocalityTypeTownCity is PHP LocalityType::TOWN_CITY.
	LocalityTypeTownCity LocalityType = "town_city"
)

// DefaultLocalityType returns PHP LocalityType::getDefault ("city").
func DefaultLocalityType() LocalityType { return LocalityTypeCity }

// IsValid checks whether this value exists in PHP LocalityType, such as "city".
func (v LocalityType) IsValid() bool {
	switch v {
	case LocalityTypeCity, LocalityTypeDistrict, LocalityTypePostTown, LocalityTypeSuburb, LocalityTypeTownCity:
		return true
	default:
		return false
	}
}

// DependentLocalityType mirrors PHP DependentLocalityType, such as DependentLocalityTypeSuburb.
type DependentLocalityType string

const (
	// DependentLocalityTypeDistrict is PHP DependentLocalityType::DISTRICT.
	DependentLocalityTypeDistrict DependentLocalityType = "district"
	// DependentLocalityTypeNeighborhood is PHP DependentLocalityType::NEIGHBORHOOD.
	DependentLocalityTypeNeighborhood DependentLocalityType = "neighborhood"
	// DependentLocalityTypeVillageTownship is PHP DependentLocalityType::VILLAGE_TOWNSHIP.
	DependentLocalityTypeVillageTownship DependentLocalityType = "village_township"
	// DependentLocalityTypeSuburb is PHP DependentLocalityType::SUBURB.
	DependentLocalityTypeSuburb DependentLocalityType = "suburb"
	// DependentLocalityTypeTownland is PHP DependentLocalityType::TOWNLAND.
	DependentLocalityTypeTownland DependentLocalityType = "townland"
)

// DefaultDependentLocalityType returns PHP DependentLocalityType::getDefault ("suburb").
func DefaultDependentLocalityType() DependentLocalityType { return DependentLocalityTypeSuburb }

// IsValid checks whether this value exists in PHP DependentLocalityType, such as "suburb".
func (v DependentLocalityType) IsValid() bool {
	switch v {
	case DependentLocalityTypeDistrict, DependentLocalityTypeNeighborhood, DependentLocalityTypeVillageTownship, DependentLocalityTypeSuburb, DependentLocalityTypeTownland:
		return true
	default:
		return false
	}
}

// PostalCodeType mirrors PHP PostalCodeType, such as PostalCodeTypePostal.
type PostalCodeType string

const (
	// PostalCodeTypeEIR is PHP PostalCodeType::EIR.
	PostalCodeTypeEIR PostalCodeType = "eircode"
	// PostalCodeTypePIN is PHP PostalCodeType::PIN.
	PostalCodeTypePIN PostalCodeType = "pin"
	// PostalCodeTypePostal is PHP PostalCodeType::POSTAL.
	PostalCodeTypePostal PostalCodeType = "postal"
	// PostalCodeTypeZIP is PHP PostalCodeType::ZIP.
	PostalCodeTypeZIP PostalCodeType = "zip"
)

// DefaultPostalCodeType returns PHP PostalCodeType::getDefault ("postal").
func DefaultPostalCodeType() PostalCodeType { return PostalCodeTypePostal }

// IsValid checks whether this value exists in PHP PostalCodeType, such as "postal".
func (v PostalCodeType) IsValid() bool {
	switch v {
	case PostalCodeTypeEIR, PostalCodeTypePIN, PostalCodeTypePostal, PostalCodeTypeZIP:
		return true
	default:
		return false
	}
}
