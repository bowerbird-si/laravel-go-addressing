// Ported from commerceguys/addressing v2.4.0 (commit 164051e14fde8e2805096035c83964f36af22e62, MIT).
package addressing

import (
	"errors"
	"maps"
	"regexp"
	"slices"
	"testing"
)

func TestLocale(t *testing.T) {
	for input, want := range map[string]string{"BS_cyrl-ba": "bs-Cyrl-BA", "sr_rs_latn": "sr-RS-Latn", "en_US_POSIX": "en-US-POSIX", "": ""} {
		if got := CanonicalizeLocale(input); got != want {
			t.Errorf("CanonicalizeLocale(%q) = %q, want %q", input, got, want)
		}
	}
	for input, want := range map[string]string{"sr-Latn-RS": "sr-Latn", "sr-Latn": "", "hi-Latn": "", "zh-Hant-MO": "zh-Hant-HK", "en-BE": "en-150", "und-X": ""} {
		if got := LocaleParent(input); got != want {
			t.Errorf("LocaleParent(%q) = %q, want %q", input, got, want)
		}
	}
	if !MatchLocale("en-US", "EN_us") || MatchLocale("de", "de-AT") || MatchLocale("iw", "he") || MatchLocale("", "") {
		t.Fatal("unexpected exact match")
	}
	if !MatchLocaleCandidates("de", "de-AT") || !MatchLocaleCandidates("iw", "he") || MatchLocaleCandidates("zh", "zh-Hant") {
		t.Fatal("unexpected candidate match")
	}
	if got := ReplaceLocaleAlias("zh-CN"); got != "zh-Hans-CN" {
		t.Errorf("zh-CN alias = %q", got)
	}
	if got := LocaleCandidates("sh"); !slices.Equal(got, []string{"sr-Latn"}) {
		t.Errorf("sh candidates = %v", got)
	}
	if got := LocaleCandidates("en-AU", "en"); !slices.Equal(got, []string{"en-AU", "en-001", "en"}) {
		t.Errorf("en-AU candidates = %v", got)
	}
	if got := LocaleCandidates("zz", "no"); !slices.Equal(got, []string{"zz", "no"}) {
		t.Errorf("fall back without alias = %v", got)
	}
	available := []string{"bs-Cyrl", "bs", "en"}
	for input, want := range map[string]string{"bs-Cyrl-BA": "bs-Cyrl", "bs-Latn-BA": "bs", "de": "en"} {
		got, err := ResolveLocale(available, input, "en")
		if err != nil || got != want {
			t.Errorf("ResolveLocale(%q) = %q, %v", input, got, err)
		}
	}
	if _, err := ResolveLocale(available, "de"); !errors.Is(err, ErrUnknownLocale) {
		t.Errorf("unknown locale error = %v", err)
	}
}

func TestCountryRepository(t *testing.T) {
	repo := NewCountryRepository(WithDefaultLocale("fr"), WithFallbackLocale("de"))
	for locale, want := range map[string]string{"": "Belgique", "en": "Belgium", "nl": "België", "fr-BE": "Belgique", "xx": "Belgien"} {
		country, err := repo.Get("be", locale)
		if err != nil {
			t.Fatal(err)
		}
		if country.CountryCode() != "BE" || country.String() != "BE" || country.ThreeLetterCode() != "BEL" ||
			country.NumericCode() != "056" || country.CurrencyCode() != "EUR" || country.Name() != want ||
			!slices.Equal(country.Timezones(), []string{"Europe/Brussels"}) {
			t.Errorf("unexpected Belgium data for %q: %+v", locale, country)
		}
		tzus := country.Timezones()
		tzus[0] = "Example"
		if country.Timezones()[0] != "Europe/Brussels" {
			t.Fatal("timezone list shares storage")
		}
	}
	all, err := repo.GetAll("en")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 256 || all[0].CountryCode() != "AF" || all[1].CountryCode() != "AX" || all[2].CountryCode() != "AL" {
		t.Fatal("English country catalogue lost its CLDR order")
	}
	ordered, err := repo.GetOrderedList("en")
	if err != nil {
		t.Fatal(err)
	}
	lookup, err := repo.GetList("en")
	if err != nil {
		t.Fatal(err)
	}
	for i, c := range all {
		if ordered[i] != (CountryListEntry{c.CountryCode(), c.Name()}) || lookup[c.CountryCode()] != c.Name() || c.Locale() != "en" {
			t.Fatalf("inconsistent results for %v", c)
		}
	}
	if got := repo.AvailableLocales(); len(got) != 148 || !slices.Contains(got, "fr-BE") {
		t.Fatalf("available locales: %v", got)
	}
	if _, err := repo.Get("ZZ"); !errors.Is(err, ErrUnknownCountry) {
		t.Errorf("unknown country error = %v", err)
	}
	if _, err := NewCountryRepository(WithFallbackLocale("")).Get("BE", "xx"); !errors.Is(err, ErrUnknownLocale) {
		t.Errorf("unknown locale error = %v", err)
	}
	if c, err := repo.Get("IC"); err != nil || c.ThreeLetterCode() != "" || c.NumericCode() != "" {
		t.Errorf("Canary Islands data = %+v, %v", c, err)
	}
}

func TestAddressFormatDefinition(t *testing.T) {
	if _, err := NewAddressFormat(AddressFormatDefinition{CountryCode: "US"}); !errors.Is(err, ErrInvalidFormat) {
		t.Errorf("missing format error = %v", err)
	}
	def := AddressFormatDefinition{
		CountryCode: "US", Format: "%locality, %administrativeArea %postalCode", LocalFormat: "%dependentLocality",
		LocalityType: LocalityTypeCity, AdministrativeAreaType: AdministrativeAreaTypeState, PostalCodeType: PostalCodeTypeZIP,
		DependentLocalityType: "WRONG", SubdivisionDepth: 2, PostalCodePattern: `\d{5}`, PostalCodePrefix: "X-",
		RequiredFields: []AddressField{FieldLocality}, DefaultValues: map[AddressField]string{FieldAdministrativeArea: "CA"},
		UppercaseFields: []AddressField{FieldAdministrativeArea},
	}
	format, err := NewAddressFormat(def)
	if err != nil {
		t.Fatal(err)
	}
	if want := []AddressField{FieldAdministrativeArea, FieldLocality, FieldPostalCode}; !slices.Equal(format.UsedFields(), want) {
		t.Errorf("used fields = %v", format.UsedFields())
	}
	if format.DependentLocalityType() != "" || format.SubdivisionDepth() != 2 ||
		!slices.Equal(format.SubdivisionDataFields(), []AddressField{FieldAdministrativeArea, FieldLocality}) {
		t.Fatalf("unexpected format: %+v", format)
	}
	if format.Format() != def.Format || format.LocalFormat() != def.LocalFormat || format.PostalCodePrefix() != "X-" ||
		format.PostalCodePattern() != def.PostalCodePattern || format.AdministrativeAreaType() != def.AdministrativeAreaType ||
		!maps.Equal(format.DefaultValues(), def.DefaultValues) {
		t.Fatalf("format metadata = %+v", format)
	}
	def.DefaultValues[FieldAdministrativeArea] = "AK"
	def.RequiredFields[0] = FieldAddressLine1
	if format.DefaultValues()[FieldAdministrativeArea] != "CA" || format.RequiredFields()[0] != FieldLocality {
		t.Fatal("format references caller storage")
	}
	def.Format = "%locality"
	def.SubdivisionDataFields = []AddressField{FieldAdministrativeArea, FieldLocality}
	format, err = NewAddressFormat(def)
	if err != nil || format.SubdivisionDepth() != 1 || len(format.SubdivisionDataFields()) != 2 ||
		format.PostalCodePrefix() != "" || format.PostalCodePattern() != "" || format.PostalCodeType() != "" {
		t.Fatalf("gated format = %+v, %v", format, err)
	}
	def.LocalityType = "WRONG"
	if _, err := NewAddressFormat(def); !errors.Is(err, ErrInvalidFormat) {
		t.Errorf("used invalid type error = %v", err)
	}
	def.DefaultValues["unknown"] = "Example"
	if _, err := NewAddressFormat(def); !errors.Is(err, ErrInvalidField) {
		t.Errorf("invalid default field error = %v", err)
	}
}

func TestFormatRepositoryAndOverrides(t *testing.T) {
	repo := DefaultAddressFormatRepository()
	if formats := repo.GetAll(); len(formats) != 206 {
		t.Errorf("explicit formats count = %d", len(formats))
	}
	be := repo.Get("be")
	generic := repo.Get("zz")
	if be.CountryCode() != "BE" || be.PostalCodePattern() != `\d{4}` || be.Format() != "%organization\n%givenName %familyName\n%addressLine1\n%addressLine2\n%addressLine3\n%postalCode %locality" {
		t.Fatalf("Belgian format = %+v", be)
	}
	if !slices.Equal(be.RequiredFields(), []AddressField{FieldAddressLine1, FieldLocality, FieldPostalCode, FieldGivenName, FieldFamilyName}) {
		t.Errorf("Belgian required fields = %v", be.RequiredFields())
	}
	if generic.CountryCode() != "ZZ" || generic.PostalCodeType() != "" || generic.LocalityType() != LocalityTypeCity {
		t.Errorf("fallback = %+v", generic)
	}
	if !DefaultAdministrativeAreaType().IsValid() || !DefaultLocalityType().IsValid() ||
		!DefaultDependentLocalityType().IsValid() || !DefaultPostalCodeType().IsValid() ||
		(PostalCodeType("wrong")).IsValid() || FieldAddressLine3.CSSClass() != "address-line3" || len(AddressFieldTokens()) != 12 {
		t.Error("unexpected field or type enumeration")
	}
	overrides, err := NewFieldOverrides(map[AddressField]FieldOverride{FieldOrganization: OverrideRequired, FieldGivenName: OverrideHidden, FieldAddressLine1: OverrideOptional})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(overrides.HiddenFields(), []AddressField{FieldGivenName}) || !slices.Equal(overrides.OptionalFields(), []AddressField{FieldAddressLine1}) ||
		!slices.Equal(overrides.RequiredFields(), []AddressField{FieldOrganization}) {
		t.Fatalf("overrides = %+v", overrides)
	}
	if required := RequiredFieldsWithOverrides(be, overrides); !slices.Equal(required, []AddressField{FieldLocality, FieldPostalCode, FieldFamilyName, FieldOrganization}) {
		t.Errorf("required fields = %v", required)
	}
	groups := GroupedFields("%givenName %familyName\n\n%ignore\n%postalCode %locality", &overrides)
	if !slices.EqualFunc(groups, [][]AddressField{{FieldFamilyName}, {FieldPostalCode, FieldLocality}}, slices.Equal[[]AddressField, AddressField]) {
		t.Errorf("grouped fields = %v", groups)
	}
	for defs, want := range []error{ErrInvalidField, ErrInvalidOverride} {
		input := []map[AddressField]FieldOverride{{"unknown": OverrideHidden}, {FieldLocality: "unknown"}}[defs]
		if _, err := NewFieldOverrides(input); !errors.Is(err, want) {
			t.Errorf("overrides %v: got %v, want %v", input, err, want)
		}
	}
}

func TestSubdivisionRepository(t *testing.T) {
	repo := DefaultSubdivisionRepository()
	records, err := repo.GetAll([]string{"AD"})
	if err != nil || len(records) != 7 {
		t.Fatalf("AD subdivisions = %v, %v", records, err)
	}
	if first := records[0]; first.ID() != "07" || first.Name() != "Andorra la Vella" || first.Parent() != nil || first.HasChildren() {
		t.Errorf("unexpected first AD locality: %+v", first)
	}
	if records[1].ID() != "02" || records[1].Name() != records[1].Code() {
		t.Error("lost declared key order or name default")
	}
	jp, err := repo.Get("01", []string{"JP"})
	if err != nil || jp == nil || jp.Code() != "Hokkaido" || jp.LocalCode() != "北海道" || jp.LocalName() != "北海道" || jp.Locale() != "ja" || jp.CountryCode() != "JP" {
		t.Fatalf("JP subdivision = %+v, %v", jp, err)
	}
	names, err := repo.GetOrderedList([]string{"JP"}, "ja-JP")
	if err != nil || len(names) == 0 || names[0] != (SubdivisionListEntry{"01", "北海道"}) {
		t.Errorf("Japanese names = %v, %v", names, err)
	}
	us, err := repo.Get("CA", []string{"US"})
	if err != nil || us == nil || us.Name() != "California" || us.Code() != "CA" {
		t.Fatalf("US subdivision = %+v, %v", us, err)
	}
	root, err := repo.Get("TAO", []string{"TW"})
	if err != nil || root == nil || !root.HasChildren() {
		t.Fatalf("TW subdivision = %+v, %v", root, err)
	}
	for _, child := range root.Children() {
		if parent := child.Parent(); parent == nil || parent.ID() != "TAO" || parent.Parent() != nil {
			t.Fatalf("wrong parent: %+v", parent)
		}
	}
	if missing, err := repo.Get("ZZZ", []string{"US"}); missing != nil || err != nil {
		t.Errorf("unknown subdivision = %v, %v", missing, err)
	}
	if _, err := repo.GetAll(nil); !errors.Is(err, ErrEmptyParents) {
		t.Errorf("empty parents error = %v", err)
	}
	if be, err := repo.GetList([]string{"BE"}); err != nil || len(be) != 0 {
		t.Errorf("BE subdivisions = %v, %v", be, err)
	}
	if got := UpdateSubdivisionValue("JP", "Hokkaido"); got != "01" || UpdateSubdivisionValue("ZZ", "Example") != "Example" {
		t.Errorf("unexpected update = %q", got)
	}
	update := SubdivisionUpdateMap()
	update["JP"]["Hokkaido"] = "example"
	if UpdateSubdivisionValue("JP", "Hokkaido") != "01" {
		t.Error("update map shares state")
	}
}

func TestEmbeddedPostalPatternsCompile(t *testing.T) {
	check := func(pattern string) {
		if pattern != "" {
			if _, err := regexp.Compile(pattern); err != nil {
				t.Errorf("invalid embedded postal pattern %q: %v", pattern, err)
			}
		}
	}
	for _, format := range DefaultAddressFormatRepository().GetAll() {
		check(format.PostalCodePattern())
	}
	for _, group := range subdivisionsData().Groups {
		for _, sub := range group.Subdivisions {
			check(sub.PostalCodePattern)
		}
	}
}

func TestFormatterMultilineAndUnicodeUppercase(t *testing.T) {
	addr := NewAddress().
		WithCountryCode("BE").
		WithGivenName("Jane").
		WithFamilyName("Van Placeholder").
		WithAddressLine1("Example\n\n Suite").
		WithPostalCode("1000").
		WithLocality("Straße")

	textOut, err := NewDefaultFormatter().Format(addr, WithHTML(false), WithLocale("en"))
	if err != nil {
		t.Fatalf("DefaultFormatter text: %v", err)
	}
	wantText := "Jane Van Placeholder\nExample\nSuite\n1000 Straße\nBelgium"
	if textOut != wantText {
		t.Fatalf("multiline text = %q, want %q", textOut, wantText)
	}

	htmlOut, err := NewDefaultFormatter().Format(addr, WithHTML(true), WithLocale("en"))
	if err != nil {
		t.Fatalf("DefaultFormatter html: %v", err)
	}
	wantHTML := "<p translate=\"no\">\n<span class=\"given-name\">Jane</span> <span class=\"family-name\">Van Placeholder</span><br>\n<span class=\"address-line1\">Example<br>\nSuite</span><br>\n<span class=\"postal-code\">1000</span> <span class=\"locality\">Straße</span><br>\n<span class=\"country\">Belgium</span>\n</p>"
	if htmlOut != wantHTML {
		t.Fatalf("multiline html = %q, want %q", htmlOut, wantHTML)
	}

	label, err := NewPostalLabelFormatter().Format(addr, WithOriginCountry("BE"), WithLocale("de"))
	if err != nil {
		t.Fatalf("PostalLabelFormatter: %v", err)
	}
	wantLabel := "Jane Van Placeholder\nExample\nSuite\n1000 STRASSE"
	if label != wantLabel {
		t.Fatalf("postal label = %q, want %q", label, wantLabel)
	}

	greekLabel, err := NewPostalLabelFormatter().Format(addr.WithLocality("ᾀδικος"), WithOriginCountry("BE"), WithLocale("el"))
	if err != nil {
		t.Fatalf("PostalLabelFormatter greek: %v", err)
	}
	wantGreek := "Jane Van Placeholder\nExample\nSuite\n1000 ἈΙΔΙΚΟΣ"
	if greekLabel != wantGreek {
		t.Fatalf("greek postal label = %q, want %q", greekLabel, wantGreek)
	}
}

func TestValidateAddressCustomMessages(t *testing.T) {
	addr := NewAddress().
		WithCountryCode("BE").
		WithAdministrativeArea("unused").
		WithPostalCode("BAD")

	violations := ValidateAddress(
		addr,
		WithNotBlankMessage("custom not blank"),
		WithBlankMessage("custom blank"),
		WithInvalidMessage("custom invalid"),
	)
	seen := map[ViolationKind]string{}
	for _, v := range violations {
		seen[v.Kind] = v.Message
	}
	if seen[ViolationNotBlank] != "custom not blank" || seen[ViolationBlank] != "custom blank" || seen[ViolationInvalid] != "custom invalid" {
		t.Fatalf("unexpected custom messages: %#v", seen)
	}
}

func TestPostalCodeRangeInclusiveUpperBound(t *testing.T) {
	ok, err := MatchPostalCode("40", "10, 20, 30:40", "")
	if err != nil || !ok {
		t.Fatalf("expected inclusive upper bound 40 to match, got ok=%v err=%v", ok, err)
	}
	ok, err = MatchPostalCode("41", "10, 20, 30:40", "")
	if err != nil || ok {
		t.Fatalf("expected 41 outside 30:40 to fail, got ok=%v err=%v", ok, err)
	}
}
