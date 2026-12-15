// Ported from commerceguys/addressing v2.4.0 (commit 164051e14fde8e2805096035c83964f36af22e62, MIT).
package addressing

import (
	"errors"
	"strings"
	"testing"
)

func TestVersion(t *testing.T) {
	if Version == "" {
		t.Fatal("Version is empty")
	}
}

func belgianAddress() Address {
	return NewAddress().WithCountryCode("BE").WithLocality("Exemple").WithPostalCode("1000").
		WithAddressLine1("Rue de l'Exemple 10").WithGivenName("Jane").WithFamilyName("Van Placeholder")
}

func TestAddressBuilders(t *testing.T) {
	base := NewAddress()
	addr := base.WithCountryCode("BE").WithAdministrativeArea("Example Region").WithLocality("Example City").
		WithDependentLocality("Example District").WithPostalCode("1000").WithSortingCode("EX").
		WithAddressLine1("123 Example Street").WithAddressLine2("Example Suite").WithAddressLine3("Example Building").
		WithOrganization("Example Company").WithGivenName("Jane").WithAdditionalName("Example").
		WithFamilyName("Van Placeholder").WithLocale("fr-BE")
	want := Address{
		CountryCode: "BE", AdministrativeArea: "Example Region", Locality: "Example City", DependentLocality: "Example District",
		PostalCode: "1000", SortingCode: "EX", AddressLine1: "123 Example Street", AddressLine2: "Example Suite", AddressLine3: "Example Building",
		Organization: "Example Company", GivenName: "Jane", AdditionalName: "Example", FamilyName: "Van Placeholder", Locale: "fr-BE",
	}
	if addr != want || base != (Address{Locale: "und"}) {
		t.Errorf("address = %+v, base = %+v", addr, base)
	}
}

func TestBelgianFormatting(t *testing.T) {
	display, postal := NewDefaultFormatter(), NewPostalLabelFormatter()
	addr := belgianAddress()
	text := "Jane Van Placeholder\nRue de l'Exemple 10\n1000 Exemple"
	html := "<p translate=\"no\">\n" +
		"<span class=\"given-name\">Jane</span> <span class=\"family-name\">Van Placeholder</span><br>\n" +
		"<span class=\"address-line1\">Rue de l&#039;Exemple 10</span><br>\n" +
		"<span class=\"postal-code\">1000</span> <span class=\"locality\">Exemple</span><br>\n"
	for _, tc := range []struct{ locale, country, labelCountry string }{
		{"nl", "België", "BELGIË - BELGIUM"},
		{"fr", "Belgique", "BELGIQUE - BELGIUM"},
		{"de", "Belgien", "BELGIEN - BELGIUM"},
		{"en", "Belgium", "BELGIUM"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			check := func(want string, fmt func(Address, ...FormatOption) (string, error), options ...FormatOption) {
				t.Helper()
				got, err := fmt(addr, append([]FormatOption{WithLocale(tc.locale)}, options...)...)
				if err != nil || got != want {
					t.Errorf("formatted address = %q, %v; want %q", got, err, want)
				}
			}
			check(text+"\n"+tc.country, display.Format, WithHTML(false))
			check(html+"<span class=\"country\">"+tc.country+"</span>\n</p>", display.Format)
			check("Jane Van Placeholder\nRue de l'Exemple 10\n1000 EXEMPLE\n"+tc.labelCountry, postal.Format, WithOriginCountry("NL"))
			check("Jane Van Placeholder\nRue de l'Exemple 10\n1000 EXEMPLE", postal.Format, WithOriginCountry("BE"))
		})
	}
	if _, err := postal.Format(addr); !errors.Is(err, ErrMissingOriginCountry) {
		t.Errorf("missing origin error = %v", err)
	}
	if _, err := display.Format(addr, WithOriginCountry("BE")); !errors.Is(err, ErrInvalidOption) {
		t.Errorf("display origin error = %v", err)
	}
}

func TestFormatterEdgeCases(t *testing.T) {
	formatter := NewDefaultFormatter()
	addr := belgianAddress().WithGivenName("<b>Jane</b>").WithAddressLine1("123  Example Street").WithOrganization("Example & \"Example\"")
	plain, err := formatter.Format(addr, WithHTML(false))
	if err != nil || plain != "Example & \"Example\"\nJane Van Placeholder\n123 Example Street\n1000 Exemple\nBelgium" {
		t.Errorf("plain = %q, %v", plain, err)
	}

	attrs := []HTMLAttribute{{Name: "class", Values: []string{"address", "example"}}, {Name: "data-example", Values: []string{"'\"&<>"}}}
	html, err := formatter.Format(addr, WithHTMLTag("div"), WithHTMLAttributes(attrs))
	if err != nil || !strings.HasPrefix(html, "<div class=\"address example\" data-example=\"&#039;&quot;&amp;&lt;&gt;\">\n") ||
		!strings.Contains(html, "&lt;b&gt;Jane&lt;/b&gt;") || !strings.HasSuffix(html, "</div>") {
		t.Errorf("HTML = %q, %v", html, err)
	}

	us := NewAddress().WithCountryCode("US").WithLocality("Example City").WithPostalCode("00001")
	if got, err := formatter.Format(us, WithHTML(false)); err != nil || got != "Example City, 00001\nUnited States" {
		t.Errorf("preserving first separator = %q, %v", got, err)
	}
	if got, err := formatter.Format(us.WithLocality("").WithAdministrativeArea("CA"), WithHTML(false)); err != nil || got != "CA 00001\nUnited States" {
		t.Errorf("leading separator and subdivision handling = %q, %v", got, err)
	}
	jp := NewAddress().WithCountryCode("JP").WithAdministrativeArea("01").WithLocality("例市").
		WithAddressLine1("例通り123").WithGivenName("Jane").WithFamilyName("Van Placeholder").WithPostalCode("000-0001").WithLocale("ja-JP")
	if got, err := formatter.Format(jp, WithHTML(false), WithLocale("ja")); err != nil || got != "日本\n〒000-0001\n北海道例市\n例通り123\nVan Placeholder Jane" {
		t.Errorf("Japanese local format = %q, %v", got, err)
	}
	ad := NewAddress().WithCountryCode("AD").WithLocality("07").WithPostalCode("AD100")
	if got, err := formatter.Format(ad, WithHTML(false)); err != nil || got != "AD100 Parròquia d'Andorra la Vella\nAndorra" {
		t.Errorf("Andorra subdivision code = %q, %v", got, err)
	}
	if got, err := NewPostalLabelFormatter(WithOriginCountry("BE")).Format(NewAddress().WithCountryCode("AX").WithPostalCode("22100")); err != nil || got != "AX-22100\nÅLAND ISLANDS" {
		t.Errorf("international postal prefix = %q, %v", got, err)
	}
}

func TestBelgianValidation(t *testing.T) {
	addr := belgianAddress()
	if got := ValidateAddress(addr); len(got) != 0 {
		t.Errorf("valid address = %v", got)
	}
	for _, postalCode := range []string{"123", "12345", "A1000", "1000X", "1000\n", "１２３４"} {
		got := ValidateAddress(addr.WithPostalCode(postalCode))
		want := Violation{FieldPostalCode, ViolationInvalid, postalCode, "This value is invalid."}
		if len(got) != 1 || got[0] != want {
			t.Errorf("%q violations = %v, want %v", postalCode, got, want)
		}
	}
	if got := ValidateAddress(addr.WithPostalCode("0")); len(got) != 1 || got[0].Kind != ViolationNotBlank {
		t.Errorf("empty postal code = %v", got)
	}
	for _, code := range []string{"", "BE", "IC"} {
		if err := ValidateCountry(code); err != nil {
			t.Errorf("ValidateCountry(%q) = %v", code, err)
		}
	}
	for _, code := range []string{"ZZ", "be", " BE"} {
		if err := ValidateCountry(code); !errors.Is(err, ErrUnknownCountry) {
			t.Errorf("ValidateCountry(%q) = %v", code, err)
		}
	}
	if violations := ValidateAddress(NewAddress()); len(violations) != 0 {
		t.Errorf("empty address = %v", violations)
	}
}

func TestAddressValidationRules(t *testing.T) {
	overrides, err := NewFieldOverrides(map[AddressField]FieldOverride{FieldPostalCode: OverrideHidden, FieldAddressLine1: OverrideOptional, FieldOrganization: OverrideRequired})
	if err != nil {
		t.Fatal(err)
	}
	addr := belgianAddress().WithAddressLine1("").WithAdministrativeArea("Example Region")
	got := ValidateAddress(addr, WithFieldOverrides(overrides))
	if len(got) != 3 || got[0].Field != FieldOrganization || got[0].Kind != ViolationNotBlank ||
		got[1].Field != FieldAdministrativeArea || got[1].Kind != ViolationBlank || got[2].Field != FieldPostalCode || got[2].Kind != ViolationBlank {
		t.Errorf("overridden validation = %v", got)
	}
	if got := ValidateAddress(belgianAddress().WithPostalCode("ABCD"), WithValidatePostalCode(false)); len(got) != 0 {
		t.Errorf("disabled postal validation = %v", got)
	}

	ca := belgianAddress().WithCountryCode("CA").WithAdministrativeArea("QC").WithPostalCode("H0H 0h0")
	if got := ValidateAddress(ca); len(got) != 0 {
		t.Errorf("case-insensitive validation = %v", got)
	}
	if got := ValidateAddress(ca.WithAdministrativeArea("ZZ")); len(got) != 1 || got[0].Field != FieldAdministrativeArea || got[0].Kind != ViolationInvalid {
		t.Errorf("invalid subdivision = %v", got)
	}
	hk := belgianAddress().WithCountryCode("CN").WithAdministrativeArea("HK").WithLocality("ZZ").WithPostalCode("123456")
	if got := ValidateAddress(hk); len(got) != 2 || got[0].Field != FieldLocality || got[1].Field != FieldPostalCode {
		t.Errorf("subdivision chain and postal override = %v", got)
	}
	if got := ValidateAddress(hk.WithPostalCode("999077")); len(got) != 1 || got[0].Field != FieldLocality {
		t.Errorf("valid subdivision postal code = %v", got)
	}
}

func TestPostalCodeRules(t *testing.T) {
	for _, tc := range []struct {
		code, include, exclude string
		want                   bool
	}{
		{"123", "", "", true},
		{"203", "/(20)[0-9]{1}/", "/(20)[0-2]{1}/", true},
		{"202", "/(20)[0-9]{1}/", "/(20)[0-2]{1}/", false},
		{"ze1 1aa", "/ZE[0-9]/i", "", true},
		{"abc\nze1\nend", "/^ZE.\\nend$/imsu", "", true},
		{"AB/CD", `/^AB\/CD$/`, "", true},
		{"34", "10, 20, 30:40", "35", true},
		{"35", "10, 20, 30:40", "35", false},
		{"03.0", "5:1", "", true},
		{"2.5", "5:1", "", false},
		{"2.5", "4.5:1.2", "", true},
		{"2.5", "1.5:4.2", "", true},
		{"2.6", "1.5:4.2", "", false},
		{"03e0", "003", "", true},
		{"1000x", "1000:1999", "", false},
		{"5", "not:a:number, 1:6:ignored", "", true},
		{"9223372036854775806", "-9223372036854775808:9223372036854775807", "", true},
	} {
		got, err := MatchPostalCode(tc.code, tc.include, tc.exclude)
		if err != nil || got != tc.want {
			t.Errorf("%+v: got %t, %v", tc, got, err)
		}
	}
	for _, pattern := range []string{"/[/", "/abc", "/abc/q", "/foo/bar/"} {
		if _, err := MatchPostalCode("abc", pattern, ""); !errors.Is(err, ErrInvalidPattern) {
			t.Errorf("%q pattern error = %v", pattern, err)
		}
	}
}

func TestBelgianZones(t *testing.T) {
	if _, err := NewZone(ZoneDefinition{}); !errors.Is(err, ErrInvalidZone) {
		t.Errorf("zone definition error = %v", err)
	}
	if _, err := NewZoneTerritory(ZoneTerritoryDefinition{}); !errors.Is(err, ErrInvalidZone) {
		t.Errorf("territory definition error = %v", err)
	}
	zone, err := NewZone(ZoneDefinition{ID: "be-example", Label: "Example Belgian Region", Territories: []ZoneTerritoryDefinition{
		{CountryCode: "BE", Locality: "Exemple", IncludedPostalCodes: "1999:1000", ExcludedPostalCodes: "1010"},
		{CountryCode: "NL", IncludedPostalCodes: "/^1[0-9]{3} [A-Z]{2}$/i"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	addr := belgianAddress()
	if zone.ID() != "be-example" || zone.Label() != "Example Belgian Region" || len(zone.Territories()) != 2 || !zone.Match(addr) ||
		zone.Match(addr.WithPostalCode("1010")) || zone.Match(addr.WithPostalCode("2000")) || zone.Match(addr.WithLocality("Other Example")) ||
		!zone.Match(addr.WithCountryCode("NL").WithPostalCode("1000 aa")) || zone.Match(addr.WithCountryCode("be")) {
		t.Errorf("unexpected zone result: %+v", zone)
	}
	first := zone.Territories()[0]
	if first.CountryCode() != "BE" || first.Locality() != "Exemple" || first.IncludedPostalCodes() != "1999:1000" ||
		first.ExcludedPostalCodes() != "1010" || first.AdministrativeArea() != "" || first.DependentLocality() != "" {
		t.Errorf("unexpected territory: %+v", first)
	}
}
