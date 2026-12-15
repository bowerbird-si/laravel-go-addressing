package laraveladdressing_test

import (
	"context"
	"fmt"

	"github.com/bowerbird-si/laravel-go-addressing/laraveladdressing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

func ExampleService_Country() {
	service := laraveladdressing.NewService(laraveladdressing.WithLocale("fr"))
	country, ok := service.Country("be")
	if ok {
		fmt.Println(country.CountryCode(), country.Name())
	}
	// Output: BE Belgique
}

func ExampleCountry_AdministrativeArea() {
	service := laraveladdressing.NewService()
	country, _ := service.Country("us")
	area, ok := country.AdministrativeArea("co")
	if ok {
		fmt.Println(area.Code(), area.Name())
	}
	// Output: CO Colorado
}

func ExamplePostalCodeRule() {
	form := struct {
		Country    string `json:"country"`
		PostalCode string `json:"postal_code"`
	}{Country: "BE", PostalCode: "10000"}
	errs, _ := validation.Validate(context.Background(), &form,
		rule.Field(&form.Country, laraveladdressing.CountryCodeRule()),
		rule.Field(&form.PostalCode, laraveladdressing.PostalCodeRule()),
	)
	fmt.Println(len(errs.Messages("postal_code")))
	// Output: 1
}
