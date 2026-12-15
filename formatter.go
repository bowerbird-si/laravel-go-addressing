// Ported from commerceguys/addressing v2.4.0 (commit 164051e14fde8e2805096035c83964f36af22e62, MIT).
package addressing

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// HTMLAttribute represents one PHP formatter html_attributes entry, such as {"translate", []string{"no"}}.
type HTMLAttribute struct {
	// Name is the attribute key, for example "class".
	Name string
	// Values are joined with spaces, like an array in PHP html_attributes.
	Values []string
}

// FormatOption configures PHP DefaultFormatter or PostalLabelFormatter options.
type FormatOption func(*formatterConfig)

type formatterConfig struct {
	locale, tag, originCountry string
	html, originSet, invalid   bool
	attributes                 []HTMLAttribute
	formats                    AddressFormatRepositoryInterface
	countries                  CountryRepositoryInterface
	subdivisions               SubdivisionRepositoryInterface
}

// WithLocale sets PHP's locale option for country names (e.g. "fr").
func WithLocale(locale string) FormatOption { return func(c *formatterConfig) { c.locale = locale } }

// WithHTML sets PHP's html option (e.g. false for plain text).
func WithHTML(html bool) FormatOption { return func(c *formatterConfig) { c.html = html } }

// WithHTMLTag sets PHP's html_tag option (e.g. "div"). Supply a trusted tag name.
func WithHTMLTag(tag string) FormatOption { return func(c *formatterConfig) { c.tag = tag } }

// WithHTMLAttributes sets PHP's html_attributes in the given order. Supply trusted names such as "class".
func WithHTMLAttributes(attributes []HTMLAttribute) FormatOption {
	attributes = slices.Clone(attributes)
	for i := range attributes {
		attributes[i].Values = slices.Clone(attributes[i].Values)
	}
	return func(c *formatterConfig) { c.attributes = attributes }
}

// WithOriginCountry sets PHP PostalLabelFormatter's origin_country option (e.g. "BE").
func WithOriginCountry(code string) FormatOption {
	return func(c *formatterConfig) { c.originCountry, c.originSet = code, true }
}

// WithFormatterRepositories supplies the repositories accepted by PHP DefaultFormatter::__construct.
// A nil repository uses the built-in default.
func WithFormatterRepositories(formats AddressFormatRepositoryInterface, countries CountryRepositoryInterface, subdivisions SubdivisionRepositoryInterface) FormatOption {
	return func(c *formatterConfig) {
		if formats != nil {
			c.formats = formats
		}
		if countries != nil {
			c.countries = countries
		}
		if subdivisions != nil {
			c.subdivisions = subdivisions
		}
	}
}

func defaultFormatterConfig(html bool) formatterConfig {
	return formatterConfig{
		locale: "en", tag: "p", html: html,
		attributes: []HTMLAttribute{{Name: "translate", Values: []string{"no"}}},
		formats:    DefaultAddressFormatRepository(), countries: DefaultCountryRepository(), subdivisions: DefaultSubdivisionRepository(),
	}
}

func (c formatterConfig) apply(opts []FormatOption) formatterConfig {
	for _, opt := range opts {
		if opt == nil {
			c.invalid = true
		} else {
			opt(&c)
		}
	}
	return c
}

// DefaultFormatter implements PHP DefaultFormatter for display, using HTML by default.
type DefaultFormatter struct{ config formatterConfig }

// NewDefaultFormatter creates a PHP DefaultFormatter equivalent, e.g. NewDefaultFormatter(WithHTML(false)).
func NewDefaultFormatter(opts ...FormatOption) *DefaultFormatter {
	return &DefaultFormatter{config: defaultFormatterConfig(true).apply(opts)}
}

// Format renders an address, like PHP DefaultFormatter::format, with optional settings such as WithLocale("nl").
func (f *DefaultFormatter) Format(addr Address, opts ...FormatOption) (string, error) {
	config := f.config
	if config.formats == nil {
		config = defaultFormatterConfig(true)
	}
	return formatAddress(addr, config.apply(opts), false)
}

// PostalLabelFormatter implements PHP PostalLabelFormatter for domestic and international mail.
type PostalLabelFormatter struct{ config formatterConfig }

// NewPostalLabelFormatter creates a PHP PostalLabelFormatter equivalent, e.g. with WithOriginCountry("BE").
func NewPostalLabelFormatter(opts ...FormatOption) *PostalLabelFormatter {
	return &PostalLabelFormatter{config: defaultFormatterConfig(false).apply(opts)}
}

// Format renders a shipping label, like PHP PostalLabelFormatter::format.
func (f *PostalLabelFormatter) Format(addr Address, opts ...FormatOption) (string, error) {
	config := f.config
	if config.formats == nil {
		config = defaultFormatterConfig(false)
	}
	return formatAddress(addr, config.apply(opts), true)
}

func formatAddress(addr Address, config formatterConfig, postal bool) (string, error) {
	if config.invalid || (!postal && config.originSet) {
		return "", ErrInvalidOption
	}
	if postal && phpEmpty(config.originCountry) {
		return "", ErrMissingOriginCountry
	}
	format := config.formats.Get(addr.CountryCode)
	template := format.Format() + "\n%country"
	if MatchLocaleCandidates(format.Locale(), addr.Locale) {
		template = "%country\n" + format.LocalFormat()
	}

	countries, err := config.countries.GetList(config.locale)
	if err != nil {
		return "", err
	}
	country, ok := countries[addr.CountryCode]
	if !ok {
		country = addr.CountryCode
	}

	values := addr.values()
	parents := []string{addr.CountryCode}
	for _, field := range format.definition.SubdivisionDataFields {
		id := values[field]
		if phpEmpty(id) {
			break
		}
		sub, err := config.subdivisions.Get(id, parents)
		if err != nil {
			return "", err
		}
		if sub == nil {
			break
		}
		parents = append(parents, id)
		values[field] = sub.Code()
		if MatchLocaleCandidates(addr.Locale, sub.Locale()) {
			values[field] = sub.LocalCode()
		}
		if !sub.HasChildren() {
			break
		}
	}

	if postal {
		for _, field := range format.definition.UppercaseFields {
			values[field] = unicodeUpper(values[field])
		}
		if addr.CountryCode == config.originCountry {
			country = ""
		} else {
			if slices.Contains(format.used, FieldPostalCode) {
				values[FieldPostalCode] = format.PostalCodePrefix() + values[FieldPostalCode]
			}
			english, err := config.countries.GetList("en")
			if err != nil {
				return "", err
			}
			if country != english[addr.CountryCode] {
				country += " - " + english[addr.CountryCode]
			}
			country = unicodeUpper(country)
		}
	}

	replacements := make(map[string]string, len(format.used)+1)
	replacements["%country"] = renderField(country, "country", config.html)
	for _, field := range format.used {
		replacements["%"+string(field)] = renderField(values[field], field.CSSClass(), config.html)
	}
	output := cleanupOutput(insertValues(template, replacements))
	if config.html {
		output = htmlNewline.ReplaceAllStringFunc(output, func(lineBreak string) string { return "<br>" + lineBreak })
		output = "<" + config.tag + " " + renderAttributes(config.attributes) + ">\n" + output + "\n</" + config.tag + ">"
	}
	return output, nil
}

var (
	formatToken = regexp.MustCompile(`%[a-zA-Z0-9]+`)
	excessSpace = regexp.MustCompile(`[\t\n\v\f\r ]{2,}`)
	htmlNewline = regexp.MustCompile(`\r\n|\n\r|\r|\n`)
	htmlEscape  = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "'", "&#039;", `"`, "&quot;")
)

func renderField(value, class string, html bool) string {
	if phpEmpty(value) {
		return ""
	}
	if !html {
		return stripTags(value)
	}
	return `<span class="` + class + `">` + escapeHTML(value) + "</span>"
}

func escapeHTML(value string) string {
	if !utf8.ValidString(value) {
		return ""
	}
	return htmlEscape.Replace(value)
}

func renderAttributes(attributes []HTMLAttribute) string {
	values := make([]string, 0, len(attributes))
	for _, attr := range attributes {
		values = append(values, attr.Name+`="`+escapeHTML(strings.Join(attr.Values, " "))+`"`)
	}
	return strings.Join(values, " ")
}

func insertValues(template string, replacements map[string]string) string {
	var lines []string
	for line := range strings.SplitSeq(template, "\n") {
		var rendered strings.Builder
		separator := ""
		skipped := false
		consume := func(part string) {
			value, known := replacements[part]
			switch {
			case !known:
				if !skipped {
					separator = part
				}
			case value == "":
				skipped = true
			default:
				if rendered.Len() != 0 || !skipped {
					rendered.WriteString(separator)
				}
				rendered.WriteString(value)
				separator = ""
				skipped = false
			}
		}
		pos := 0
		for _, token := range formatToken.FindAllStringIndex(line, -1) {
			consume(line[pos:token[0]])
			consume(line[token[0]:token[1]])
			pos = token[1]
		}
		lines = append(lines, rendered.String())
	}
	return strings.Join(lines, "\n")
}

// cleanupOutput mirrors PHP DefaultFormatter::cleanupOutput: trims punctuation,
// collapses repeated horizontal whitespace on each line, and drops empty lines.
func cleanupOutput(output string) string {
	var lines []string
	for line := range strings.SplitSeq(output, "\n") {
		text := excessSpace.ReplaceAllString(strings.Trim(line, " -,"), " ")
		if !phpEmpty(text) {
			lines = append(lines, text)
		}
	}
	return strings.Join(lines, "\n")
}

// unicodeUpper matches PHP mb_strtoupper(..., 'UTF-8') for unconditional
// multi-rune Unicode SpecialCasing uppercase mappings (such as 'ß' -> "SS").
func unicodeUpper(value string) string {
	var out strings.Builder
	out.Grow(len(value))
	for _, r := range value {
		if special, ok := specialUppercase[r]; ok {
			out.WriteString(special)
			continue
		}
		out.WriteRune(unicode.ToUpper(r))
	}
	return out.String()
}

var specialUppercase = map[rune]string{
	'\u00df': "SS",
	'\u0149': "\u02bcN",
	'\u01f0': "J\u030c",
	'\u0390': "\u0399\u0308\u0301",
	'\u03b0': "\u03a5\u0308\u0301",
	'\u0587': "\u0535\u0552",
	'\u1e96': "H\u0331",
	'\u1e97': "T\u0308",
	'\u1e98': "W\u030a",
	'\u1e99': "Y\u030a",
	'\u1e9a': "A\u02be",
	'\ufb00': "FF",
	'\ufb01': "FI",
	'\ufb02': "FL",
	'\ufb03': "FFI",
	'\ufb04': "FFL",
	'\ufb05': "ST",
	'\ufb06': "ST",
}

// stripTags preserves ordinary text, removing tags, remarks and processing instructions.
func stripTags(value string) string {
	if !strings.ContainsAny(value, "<\x00") {
		return value
	}
	var rendered strings.Builder
	for i := 0; i < len(value); i++ {
		switch {
		case value[i] == 0:
		case value[i] != '<' || (i+1 < len(value) && strings.ContainsRune(" \t\r\n\f\v", rune(value[i+1]))):
			rendered.WriteByte(value[i])
		case strings.HasPrefix(value[i:], "<!-->"):
			i += 4
		case strings.HasPrefix(value[i:], "<!--->"):
			i += 5
		case strings.HasPrefix(value[i:], "<!--"):
			end := strings.Index(value[i+4:], "-->")
			if end < 0 {
				return rendered.String()
			}
			i += 4 + end + 2
		case isPHPProcessingTag(value[i:]):
			i = endTag(value, i+2, true)
		default:
			i = endTag(value, i+1, false)
		}
	}
	return rendered.String()
}

func isPHPProcessingTag(s string) bool {
	if strings.HasPrefix(s, "<?=") {
		return true
	}
	if len(s) >= 5 && strings.EqualFold(s[:5], "<?php") {
		if len(s) == 5 {
			return true
		}
		return strings.ContainsRune(" \t\r\n\f\v", rune(s[5]))
	}
	return false
}

func endTag(value string, start int, instruction bool) int {
	var quote byte
	depth := 1
	for i := start; i < len(value); i++ {
		ch := value[i]
		switch {
		case quote != 0:
			if ch == quote {
				quote = 0
			}
			if instruction && ch == '\\' && i+1 < len(value) {
				i++
			}
		case ch == '\'' || ch == '"':
			quote = ch
		case instruction:
			if ch == '>' && value[i-1] == '?' {
				return i
			}
		case ch == '<':
			depth++
		case ch == '>':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return len(value)
}
