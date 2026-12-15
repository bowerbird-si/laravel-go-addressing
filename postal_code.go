// Ported from commerceguys/addressing v2.4.0 (commit 164051e14fde8e2805096035c83964f36af22e62, MIT).
package addressing

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// MatchPostalCode applies PHP PostalCodeHelper::match to rules like "1000:1999" and "/^12/i".
// Regular expressions use Go's RE2 syntax with slash delimiters and i, m, s, and u modifiers.
func MatchPostalCode(postalCode, includeRule, excludeRule string) (bool, error) {
	included := true
	if !phpEmpty(includeRule) {
		match, err := matchPostalRule(postalCode, includeRule)
		if err != nil {
			return false, err
		}
		included = match
	}
	if phpEmpty(excludeRule) {
		return included, nil
	}
	excluded, err := matchPostalRule(postalCode, excludeRule)
	return included && !excluded, err
}

func matchPostalRule(code, rule string) (bool, error) {
	if strings.HasPrefix(rule, "/") {
		re, err := postalRuleRegexp(rule)
		if err != nil {
			return false, err
		}
		return re.MatchString(code), nil
	}
	number := parsePostalNumber(code)
	for item := range strings.SplitSeq(rule, ",") {
		item = strings.Trim(item, " \t\n\r\x00\v")
		start, rest, ranged := strings.Cut(item, ":")
		if ranged {
			end, _, _ := strings.Cut(rest, ":")
			if number.inRange(parsePostalNumber(start), parsePostalNumber(end)) {
				return true, nil
			}
			continue
		}
		if code == item || number.equal(parsePostalNumber(item)) {
			return true, nil
		}
	}
	return false, nil
}

func postalRuleRegexp(rule string) (*regexp.Regexp, error) {
	closing := 0
	for i := 1; i < len(rule); i++ {
		if rule[i] == '\\' {
			i++
			continue
		}
		if rule[i] == '/' {
			closing = i
			break
		}
	}
	if closing == 0 {
		return nil, fmt.Errorf("%w: missing closing slash in %q", ErrInvalidPattern, rule)
	}
	var flags strings.Builder
	for _, flag := range rule[closing+1:] {
		switch flag {
		case 'i', 'm', 's':
			flags.WriteRune(flag)
		case 'u':
			// Go's regular expressions already read UTF-8.
		default:
			return nil, fmt.Errorf("%w: unsupported flag %q", ErrInvalidPattern, flag)
		}
	}
	pattern := rule[1:closing]
	if flags.Len() > 0 {
		pattern = "(?" + flags.String() + ")" + pattern
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidPattern, err)
	}
	return re, nil
}

var numericPostal = regexp.MustCompile(`^[+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]+)?$`)

type postalNumber struct {
	numeric, integer bool
	whole            int64
	decimal          float64
}

func parsePostalNumber(value string) postalNumber {
	value = strings.Trim(value, " \t\n\r\v\f")
	if !numericPostal.MatchString(value) {
		return postalNumber{}
	}
	if whole, err := strconv.ParseInt(value, 10, 64); err == nil {
		return postalNumber{numeric: true, integer: true, whole: whole, decimal: float64(whole)}
	}
	decimal, _ := strconv.ParseFloat(value, 64)
	return postalNumber{numeric: true, decimal: decimal}
}

func (n postalNumber) equal(other postalNumber) bool {
	if !n.numeric || !other.numeric {
		return false
	}
	if n.integer && other.integer {
		return n.whole == other.whole
	}
	return n.decimal == other.decimal
}

func (n postalNumber) inRange(start, end postalNumber) bool {
	if !n.numeric || !start.numeric || !end.numeric {
		return false
	}
	if start.integer && end.integer {
		if n.integer {
			return n.whole >= min(start.whole, end.whole) && n.whole <= max(start.whole, end.whole)
		}
		return n.decimal == math.Trunc(n.decimal) && n.decimal >= min(start.decimal, end.decimal) && n.decimal <= max(start.decimal, end.decimal)
	}
	// PHP range() starts at the first endpoint and takes whole steps of size one.
	a, b, value := start.decimal, end.decimal, n.decimal
	if math.IsInf(a, 0) || math.IsInf(b, 0) || value < min(a, b) || value > max(a, b) {
		return false
	}
	if a == b {
		return value == a
	}
	if math.Abs(a-b) < 1 {
		return false
	}
	step := math.Round(value - a)
	return a+step == value
}
