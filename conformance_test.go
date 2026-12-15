package addressing

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-addressing/internal/conformance"
)

const phpFixtures = "testdata/conformance"

func replayPHP[T any](t *testing.T, suite string, check func(*testing.T, T)) {
	t.Helper()
	count := conformance.Replay(t, phpFixtures+"/"+suite+".json", check)
	conformance.CheckCount(t, phpFixtures, suite, count)
}

func TestLocalesMatchPHPFixtures(t *testing.T) {
	type fixture struct {
		conformance.Case
		Input, Locale, First, Second string
		Fallback                     *string
		Available                    []string
	}
	replayPHP(t, "locales", func(t *testing.T, c fixture) {
		var fallback []string
		if c.Fallback != nil {
			fallback = []string{*c.Fallback}
		}

		var got any
		switch c.Op {
		case "canonicalize":
			got = CanonicalizeLocale(c.Input)
		case "replace_alias":
			got = ReplaceLocaleAlias(c.Input)
		case "parent":
			got = conformance.Nullable(LocaleParent(c.Input))
		case "candidates":
			got = LocaleCandidates(c.Locale, fallback...)
		case "match":
			got = MatchLocale(c.First, c.Second)
		case "match_candidates":
			got = MatchLocaleCandidates(c.First, c.Second)
		case "resolve":
			value, err := ResolveLocale(c.Available, c.Locale, fallback...)
			got = phpResult(t, value, err, ErrUnknownLocale, "CommerceGuys\\Addressing\\Exception\\UnknownLocaleException")
		default:
			t.Fatalf("unsupported locale operation %q", c.Op)
		}
		conformance.Equal(t, got, c.Expected)
	})
}

func phpResult(t *testing.T, value any, err, sentinel error, exception string) map[string]any {
	t.Helper()
	if err == nil {
		return map[string]any{"ok": true, "value": value}
	}
	if !errors.Is(err, sentinel) {
		t.Fatalf("unexpected error: %v", err)
	}
	message := strings.TrimPrefix(err.Error(), sentinel.Error()+": ")
	if unquoted, err := strconv.Unquote(message); err == nil {
		message = unquoted
	}
	return map[string]any{"ok": false, "exception": exception, "message": message}
}

func countryFields(c Country) map[string]any {
	return map[string]any{
		"country_code": c.CountryCode(), "name": c.Name(),
		"three_letter_code": conformance.Nullable(c.ThreeLetterCode()),
		"numeric_code":      conformance.Nullable(c.NumericCode()), "currency_code": conformance.Nullable(c.CurrencyCode()),
	}
}

func TestCountriesMatchPHPFixtures(t *testing.T) {
	type fixture struct {
		conformance.Case
		CountryCode string `json:"country_code"`
		Locale      string
		Count       int
		FirstFive   [][2]string `json:"first_five"`
		LastFive    [][2]string `json:"last_five"`
		FirstCode   string      `json:"first_code"`
		LastCode    string      `json:"last_code"`
		BE          json.RawMessage
		Sample      map[string]string
	}
	repo := DefaultCountryRepository()
	replayPHP(t, "countries", func(t *testing.T, c fixture) {
		switch c.Op {
		case "get":
			country, err := repo.Get(c.CountryCode, c.Locale)
			fields := countryFields(country)
			fields["locale"] = country.Locale()
			fields["timezones"] = append([]string{}, country.Timezones()...)
			conformance.Equal(t, phpResult(t, fields, err, ErrUnknownCountry, "CommerceGuys\\Addressing\\Exception\\UnknownCountryException"), c.Expected)
		case "get_list":
			list, err := repo.GetList(c.Locale)
			conformance.NoError(t, err)
			ordered, err := repo.GetOrderedList(c.Locale)
			conformance.NoError(t, err)
			pairs := make([][2]string, 0, len(ordered))
			for _, entry := range ordered {
				pairs = append(pairs, [2]string{entry.Code, entry.Name})
				conformance.Value(t, list[entry.Code], entry.Name)
			}
			conformance.Value(t, len(list), c.Count)
			checkList(t, pairs, c.Count, c.FirstFive, c.LastFive)
			for code, name := range c.Sample {
				conformance.Value(t, list[code], name)
			}
		case "get_all_summary":
			all, err := repo.GetAll(c.Locale)
			conformance.NoError(t, err)
			if len(all) != c.Count || len(all) == 0 {
				t.Fatalf("country count = %d, want %d", len(all), c.Count)
			}
			conformance.Value(t, all[0].CountryCode(), c.FirstCode)
			conformance.Value(t, all[len(all)-1].CountryCode(), c.LastCode)
			i := slices.IndexFunc(all, func(country Country) bool { return country.CountryCode() == "BE" })
			if i < 0 {
				t.Fatal("GetAll omitted BE")
			}
			conformance.Equal(t, countryFields(all[i]), c.BE)
		default:
			t.Fatalf("unsupported country operation %q", c.Op)
		}
	})
}

func checkList(t *testing.T, pairs [][2]string, count int, first, last [][2]string) {
	t.Helper()
	if len(pairs) != count || count < max(len(first), len(last)) {
		t.Fatalf("list count = %d, want %d", len(pairs), count)
	}
	conformance.Value(t, pairs[:len(first)], first)
	conformance.Value(t, pairs[count-len(last):], last)
}

func TestAddressFormatsMatchPHPFixtures(t *testing.T) {
	type fixture struct {
		conformance.Case
		CountryCode string `json:"country_code"`
		Overrides   json.RawMessage
		Count       int
		Codes       []string
	}
	repo := DefaultAddressFormatRepository()
	replayPHP(t, "address_formats", func(t *testing.T, c fixture) {
		switch c.Op {
		case "get":
			conformance.Equal(t, formatFields(repo.Get(c.CountryCode)), c.Expected)
		case "get_all_summary":
			all := repo.GetAll()
			conformance.Value(t, len(all), c.Count)
			conformance.Value(t, slices.Sorted(maps.Keys(all)), c.Codes)
		case "grouped_fields":
			overrides := fixtureOverrides(t, c.Overrides)
			conformance.Equal(t, GroupedFields(repo.Get(c.CountryCode).Format(), &overrides), c.Expected)
		case "required_fields":
			conformance.Equal(t, RequiredFieldsWithOverrides(repo.Get(c.CountryCode), fixtureOverrides(t, c.Overrides)), c.Expected)
		default:
			t.Fatalf("unsupported address format operation %q", c.Op)
		}
	})
}

func formatFields(f AddressFormat) map[string]any {
	var defaults any = []string{}
	if values := f.DefaultValues(); len(values) != 0 {
		defaults = values
	}
	return map[string]any{
		"country_code": f.CountryCode(), "locale": conformance.Nullable(f.Locale()),
		"format": f.Format(), "local_format": conformance.Nullable(f.LocalFormat()),
		"used_fields":              append([]AddressField{}, f.UsedFields()...),
		"used_subdivision_fields":  append([]AddressField{}, f.UsedSubdivisionFields()...),
		"subdivision_data_fields":  append([]AddressField{}, f.SubdivisionDataFields()...),
		"subdivision_depth":        f.SubdivisionDepth(),
		"required_fields":          append([]AddressField{}, f.RequiredFields()...),
		"uppercase_fields":         append([]AddressField{}, f.UppercaseFields()...),
		"default_values":           defaults,
		"administrative_area_type": conformance.Nullable(f.AdministrativeAreaType()),
		"locality_type":            conformance.Nullable(f.LocalityType()),
		"dependent_locality_type":  conformance.Nullable(f.DependentLocalityType()),
		"postal_code_type":         conformance.Nullable(f.PostalCodeType()),
		"postal_code_pattern":      conformance.Nullable(f.PostalCodePattern()),
		"postal_code_prefix":       conformance.Nullable(f.PostalCodePrefix()),
	}
}

func fixtureOverrides(t *testing.T, raw json.RawMessage) FieldOverrides {
	t.Helper()
	if bytes.Equal(raw, []byte("[]")) {
		return FieldOverrides{}
	}
	values := conformance.Decode[map[AddressField]FieldOverride](t, raw)
	overrides, err := NewFieldOverrides(values)
	conformance.NoError(t, err)
	return overrides
}

func TestSubdivisionsMatchPHPFixtures(t *testing.T) {
	type fixture struct {
		conformance.Case
		CountryCode   string `json:"country_code"`
		SubdivisionID string `json:"subdivision_id"`
		Value, Locale string
		Parents       []string
		Count         int
		FirstFive     [][2]string `json:"first_five"`
		LastThree     [][2]string `json:"last_three"`
	}
	repo := DefaultSubdivisionRepository()
	replayPHP(t, "subdivisions", func(t *testing.T, c fixture) {
		switch c.Op {
		case "get":
			sub, err := repo.Get(c.SubdivisionID, c.Parents)
			conformance.NoError(t, err)
			conformance.Equal(t, subdivisionFieldsForFixture(sub), c.Expected)
		case "get_list":
			all, err := repo.GetAll(c.Parents)
			conformance.NoError(t, err)
			ordered, err := repo.GetOrderedList(c.Parents, c.Locale)
			conformance.NoError(t, err)
			list, err := repo.GetList(c.Parents, c.Locale)
			conformance.NoError(t, err)
			conformance.Value(t, len(all), c.Count)
			conformance.Value(t, len(list), c.Count)
			pairs := make([][2]string, 0, len(ordered))
			for i, entry := range ordered {
				if i < len(all) {
					conformance.Value(t, all[i].ID(), entry.ID)
				}
				conformance.Value(t, list[entry.ID], entry.Name)
				pairs = append(pairs, [2]string{entry.ID, entry.Name})
			}
			checkList(t, pairs, c.Count, c.FirstFive, c.LastThree)
		case "update_value":
			conformance.Equal(t, UpdateSubdivisionValue(c.CountryCode, c.Value), c.Expected)
			if want := conformance.Decode[string](t, c.Expected); want != c.Value {
				conformance.Value(t, SubdivisionUpdateMap()[c.CountryCode][c.Value], want)
			}
		default:
			t.Fatalf("unsupported subdivision operation %q", c.Op)
		}
	})
}

func subdivisionFieldsForFixture(s *Subdivision) any {
	if s == nil {
		return nil
	}
	var parentID any
	if parent := s.Parent(); parent != nil {
		parentID = parent.ID()
	}
	return map[string]any{
		"country_code": s.CountryCode(), "parent_id": parentID, "id": s.ID(), "code": s.Code(),
		"local_code": conformance.Nullable(s.LocalCode()), "name": s.Name(),
		"local_name": conformance.Nullable(s.LocalName()), "locale": conformance.Nullable(s.Locale()),
		"postal_code_pattern": conformance.Nullable(s.PostalCodePattern()),
		"has_children":        s.HasChildren(), "children_count": len(s.Children()),
	}
}

type phpAddress struct {
	CountryCode        string `json:"country_code"`
	AdministrativeArea string `json:"administrative_area"`
	Locality           string
	DependentLocality  string `json:"dependent_locality"`
	PostalCode         string `json:"postal_code"`
	SortingCode        string `json:"sorting_code"`
	AddressLine1       string `json:"address_line1"`
	AddressLine2       string `json:"address_line2"`
	AddressLine3       string `json:"address_line3"`
	Organization       string
	GivenName          string `json:"given_name"`
	AdditionalName     string `json:"additional_name"`
	FamilyName         string `json:"family_name"`
	Locale             *string
}

func (a phpAddress) address() Address {
	address := NewAddress().
		WithCountryCode(a.CountryCode).WithAdministrativeArea(a.AdministrativeArea).
		WithLocality(a.Locality).WithDependentLocality(a.DependentLocality).
		WithPostalCode(a.PostalCode).WithSortingCode(a.SortingCode).
		WithAddressLine1(a.AddressLine1).WithAddressLine2(a.AddressLine2).WithAddressLine3(a.AddressLine3).
		WithOrganization(a.Organization).WithGivenName(a.GivenName).
		WithAdditionalName(a.AdditionalName).WithFamilyName(a.FamilyName)
	if a.Locale != nil {
		address = address.WithLocale(*a.Locale)
	}
	return address
}

func TestFormattersMatchPHPFixtures(t *testing.T) {
	type fixture struct {
		conformance.Case
		Address   phpAddress
		Formatter string
		Options   json.RawMessage
	}
	replayPHP(t, "formatters", func(t *testing.T, c fixture) {
		opts := fixtureFormatOptions(t, c.Options)
		var rendered string
		var err error
		switch c.Formatter {
		case "default":
			rendered, err = NewDefaultFormatter().Format(c.Address.address(), opts...)
		case "postal_label":
			rendered, err = NewPostalLabelFormatter().Format(c.Address.address(), opts...)
		default:
			t.Fatalf("unsupported formatter %q", c.Formatter)
		}
		if errors.Is(err, ErrMissingOriginCountry) {
			expected := conformance.Decode[map[string]any](t, c.Expected)
			conformance.Value(t, expected["ok"], false)
			conformance.Value(t, expected["exception"], "InvalidArgumentException")
			return
		}
		conformance.Equal(t, phpResult(t, rendered, err, ErrMissingOriginCountry, "InvalidArgumentException"), c.Expected)
	})
}

func fixtureFormatOptions(t *testing.T, raw json.RawMessage) []FormatOption {
	t.Helper()
	if bytes.Equal(raw, []byte("[]")) {
		return nil
	}
	var opts []FormatOption
	for key, value := range conformance.Decode[map[string]json.RawMessage](t, raw) {
		switch key {
		case "html":
			opts = append(opts, WithHTML(conformance.Decode[bool](t, value)))
		case "html_tag":
			opts = append(opts, WithHTMLTag(conformance.Decode[string](t, value)))
		case "locale":
			opts = append(opts, WithLocale(conformance.Decode[string](t, value)))
		case "origin_country":
			opts = append(opts, WithOriginCountry(conformance.Decode[string](t, value)))
		case "html_attributes":
			dec := json.NewDecoder(bytes.NewReader(value))
			token, err := dec.Token()
			conformance.NoError(t, err)
			conformance.Value[json.Token](t, token, json.Delim('{'))
			var attributes []HTMLAttribute
			for dec.More() {
				name, err := dec.Token()
				conformance.NoError(t, err)
				var values json.RawMessage
				conformance.NoError(t, dec.Decode(&values))
				var attrValues []string
				if values[0] == '[' {
					attrValues = conformance.Decode[[]string](t, values)
				} else {
					attrValues = []string{conformance.Decode[string](t, values)}
				}
				attributes = append(attributes, HTMLAttribute{Name: name.(string), Values: attrValues})
			}
			opts = append(opts, WithHTMLAttributes(attributes))
		default:
			t.Fatalf("unsupported formatter option %q", key)
		}
	}
	return opts
}

func TestZonesMatchPHPFixtures(t *testing.T) {
	type fixture struct {
		conformance.Case
		Zone        ZoneDefinition
		Address     phpAddress
		PostalCode  string `json:"postal_code"`
		IncludeRule string `json:"include_rule"`
		ExcludeRule string `json:"exclude_rule"`
	}
	replayPHP(t, "zones", func(t *testing.T, c fixture) {
		var result bool
		switch c.Op {
		case "zone_match":
			zone, err := NewZone(c.Zone)
			conformance.NoError(t, err)
			result = zone.Match(c.Address.address())
		case "postal_code_match":
			matched, err := MatchPostalCode(c.PostalCode, c.IncludeRule, c.ExcludeRule)
			conformance.NoError(t, err)
			result = matched
		default:
			t.Fatalf("unsupported zone operation %q", c.Op)
		}
		conformance.Equal(t, result, c.Expected)
	})
}

func TestValidationMatchesPHPFixtures(t *testing.T) {
	type violation struct {
		Field   AddressField
		Message string
	}
	type fixture struct {
		conformance.Case
		CountryCode        string `json:"country_code"`
		Address            phpAddress
		Overrides          json.RawMessage
		ValidatePostalCode bool `json:"validate_postal_code"`
		Valid              bool
		ViolationCount     int `json:"violation_count"`
		Violations         []violation
	}
	replayPHP(t, "validation", func(t *testing.T, c fixture) {
		switch c.Op {
		case "country_constraint":
			err := ValidateCountry(c.CountryCode)
			conformance.Value(t, err == nil, c.Valid)
			count := 0
			if err != nil {
				if !errors.Is(err, ErrUnknownCountry) {
					t.Fatalf("unexpected country error: %v", err)
				}
				count = 1
			}
			conformance.Value(t, count, c.ViolationCount)
		case "address_format_constraint":
			result := ValidateAddress(c.Address.address(), WithFieldOverrides(fixtureOverrides(t, c.Overrides)), WithValidatePostalCode(c.ValidatePostalCode))
			got := make([]violation, 0, len(result))
			for _, v := range result {
				got = append(got, violation{v.Field, v.Message})
			}
			conformance.Value(t, len(got) == 0, c.Valid)
			conformance.Value(t, got, c.Violations)
		default:
			t.Fatalf("unsupported validation operation %q", c.Op)
		}
	})
}

func TestSubdivisionUpdateMapIsIndependent(t *testing.T) {
	updates := SubdivisionUpdateMap()
	updates["JP"]["Tokyo"] = "00"
	delete(updates, "JP")
	conformance.Value(t, UpdateSubdivisionValue("JP", "Tokyo"), "13")
	conformance.Value(t, UpdateSubdivisionValue("jp", "Tokyo"), "Tokyo")
	conformance.Value(t, UpdateSubdivisionValue("JP", "tokyo"), "tokyo")
	conformance.Value(t, UpdateSubdivisionValue("JP", ""), "")
}
