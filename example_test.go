package addressing_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-addressing"
)

func Example() {
	addr := addressing.NewAddress().
		WithCountryCode("BE").
		WithGivenName("Jane").
		WithFamilyName("Van Placeholder").
		WithAddressLine1("Rue de l'Exemple 10").
		WithPostalCode("1000").
		WithLocality("Exemple")

	label, err := addressing.NewPostalLabelFormatter().Format(addr,
		addressing.WithOriginCountry("NL"), addressing.WithLocale("nl"))
	if err != nil {
		panic(err)
	}
	fmt.Println(label)
	// Output:
	// Jane Van Placeholder
	// Rue de l'Exemple 10
	// 1000 EXEMPLE
	// BELGIË - BELGIUM
}

func ExampleCountryRepository_Get() {
	country, err := addressing.DefaultCountryRepository().Get("be", "fr")
	if err != nil {
		panic(err)
	}
	fmt.Println(country.Name(), country.ThreeLetterCode(), country.NumericCode(), country.CurrencyCode())
	// Output: Belgique BEL 056 EUR
}

func ExampleValidateAddress() {
	addr := addressing.NewAddress().WithCountryCode("BE").WithGivenName("Jane").
		WithFamilyName("Van Placeholder").WithAddressLine1("123 Example Street").WithLocality("Exemple").WithPostalCode("A1000")
	for _, v := range addressing.ValidateAddress(addr) {
		fmt.Println(v.Field, v.Kind)
	}
	// Output: postalCode invalid
}
