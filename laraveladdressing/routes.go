package laraveladdressing

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/str"
	"go.laravel.com/web"
)

func (s *Service) routes(route *routing.Router, _ *config.Config) {
	base := "/countries"
	if prefix := s.config.RoutePrefix; prefix != "" {
		base = "/" + prefix + base
	}
	route.Get(base, CountriesHandler(s)).Name("galahad.addressing.countries")
	route.Get(base+"/{country_code}/administrative-areas", AdministrativeAreasHandler(s)).Name("galahad.addressing.administrative-areas")
}

// CountriesHandler mirrors PHP CountriesController. Mount it on GET
// /countries to list localized countries, optionally with ?locale=fr.
func CountriesHandler(svc *Service) web.Handler {
	return func(r *web.Request) *web.Response {
		return web.JSON(selection{
			Label:   "Countries",
			Options: orderedOptions(ToSelectOptions(svc.forContext(r).Countries(r.URL.Query().Get("locale")))),
		})
	}
}

// AdministrativeAreasHandler mirrors PHP AdministrativeAreasController.
// Mount it on GET /countries/{country_code}/administrative-areas.
func AdministrativeAreasHandler(svc *Service) web.Handler {
	return func(r *web.Request) *web.Response {
		code := r.PathValue("country_code")
		country, ok := svc.forContext(r).Country(code, r.URL.Query().Get("locale"))
		if !ok {
			return web.Abortf(http.StatusNotFound, "No country found for code '%s'", code)
		}
		areas := country.AdministrativeAreas()
		options := make(orderedOptions, 0, len(areas))
		for _, area := range areas {
			// PHP's controller preserves the repository keys. These IDs can
			// differ from the display codes used by toSelectArray.
			options = append(options, SelectOption{Code: area.ID(), Name: area.Name()})
		}
		return web.JSON(selection{
			Label:       areaLabel(country.AdministrativeAreaLabel(), len(areas)),
			CountryCode: code,
			Options:     options,
		})
	}
}

type selection struct {
	Label       string         `json:"label"`
	CountryCode string         `json:"country_code,omitempty"`
	Options     orderedOptions `json:"options"`
}

type orderedOptions []SelectOption

// MarshalJSON writes catalog order. PHP encodes an empty collection as [].
func (options orderedOptions) MarshalJSON() ([]byte, error) {
	if len(options) == 0 {
		return []byte("[]"), nil
	}
	var body bytes.Buffer
	body.WriteByte('{')
	for i, option := range options {
		if i != 0 {
			body.WriteByte(',')
		}
		// UTF-8 strings always marshal successfully.
		code, _ := json.Marshal(option.Code)
		name, _ := json.Marshal(option.Name)
		body.Write(code)
		body.WriteByte(':')
		body.Write(name)
	}
	body.WriteByte('}')
	return body.Bytes(), nil
}

func areaLabel(areaType string, count int) string {
	if areaType == "" {
		areaType = "state"
	}
	// PHP ucwords leaves the underscore in "do_si" intact.
	label := str.Plural(areaType, count)
	return strings.ToUpper(label[:1]) + label[1:]
}
