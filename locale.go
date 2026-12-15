// Ported from commerceguys/addressing v2.4.0 (commit 164051e14fde8e2805096035c83964f36af22e62, MIT).
package addressing

import (
	"fmt"
	"slices"
	"strings"
)

var localeAliases = map[string]string{
	"az-AZ":    "az-Latn-AZ",
	"bs-BA":    "bs-Latn-BA",
	"ha-GH":    "ha-Latn-GH",
	"ha-NE":    "ha-Latn-NE",
	"ha-NG":    "ha-Latn-NG",
	"in":       "id",
	"in-ID":    "id-ID",
	"iw":       "he",
	"iw-IL":    "he-IL",
	"kk-KZ":    "kk-Cyrl-KZ",
	"ks-IN":    "ks-Arab-IN",
	"ky-KG":    "ky-Cyrl-KG",
	"mn-MN":    "mn-Cyrl-MN",
	"mo":       "ro-MD",
	"ms-BN":    "ms-Latn-BN",
	"ms-MY":    "ms-Latn-MY",
	"ms-SG":    "ms-Latn-SG",
	"no":       "nb",
	"no-NO":    "nb-NO",
	"no-NO-NY": "nn-NO",
	"pa-IN":    "pa-Guru-IN",
	"pa-PK":    "pa-Arab-PK",
	"sh":       "sr-Latn",
	"sh-BA":    "sr-Latn-BA",
	"sh-CS":    "sr-Latn-RS",
	"sh-YU":    "sr-Latn-RS",
	"shi-MA":   "shi-Tfng-MA",
	"sr-BA":    "sr-Cyrl-BA",
	"sr-ME":    "sr-Latn-ME",
	"sr-RS":    "sr-Cyrl-RS",
	"sr-XK":    "sr-Cyrl-XK",
	"tl":       "fil",
	"tl-PH":    "fil-PH",
	"tzm-MA":   "tzm-Latn-MA",
	"ug-CN":    "ug-Arab-CN",
	"uz-AF":    "uz-Arab-AF",
	"uz-UZ":    "uz-Latn-UZ",
	"vai-LR":   "vai-Vaii-LR",
	"zh-CN":    "zh-Hans-CN",
	"zh-HK":    "zh-Hant-HK",
	"zh-MO":    "zh-Hant-MO",
	"zh-SG":    "zh-Hans-SG",
	"zh-TW":    "zh-Hant-TW",
}
var localeParents = map[string]string{
	"en-150":     "en-001",
	"en-AG":      "en-001",
	"en-AI":      "en-001",
	"en-AT":      "en-150",
	"en-AU":      "en-001",
	"en-BB":      "en-001",
	"en-BE":      "en-150",
	"en-BM":      "en-001",
	"en-BS":      "en-001",
	"en-BW":      "en-001",
	"en-BZ":      "en-001",
	"en-CC":      "en-001",
	"en-CH":      "en-150",
	"en-CK":      "en-001",
	"en-CM":      "en-001",
	"en-CX":      "en-001",
	"en-CY":      "en-001",
	"en-CZ":      "en-150",
	"en-DE":      "en-150",
	"en-DG":      "en-001",
	"en-DK":      "en-150",
	"en-DM":      "en-001",
	"en-ER":      "en-001",
	"en-ES":      "en-150",
	"en-FI":      "en-150",
	"en-FJ":      "en-001",
	"en-FK":      "en-001",
	"en-FM":      "en-001",
	"en-FR":      "en-150",
	"en-GB":      "en-001",
	"en-GD":      "en-001",
	"en-GG":      "en-001",
	"en-GH":      "en-001",
	"en-GI":      "en-001",
	"en-GM":      "en-001",
	"en-GS":      "en-001",
	"en-GY":      "en-001",
	"en-HK":      "en-001",
	"en-HU":      "en-150",
	"en-ID":      "en-001",
	"en-IE":      "en-001",
	"en-IL":      "en-001",
	"en-IM":      "en-001",
	"en-IN":      "en-001",
	"en-IO":      "en-001",
	"en-IT":      "en-150",
	"en-JE":      "en-001",
	"en-JM":      "en-001",
	"en-KE":      "en-001",
	"en-KI":      "en-001",
	"en-KN":      "en-001",
	"en-KY":      "en-001",
	"en-LC":      "en-001",
	"en-LR":      "en-001",
	"en-LS":      "en-001",
	"en-MG":      "en-001",
	"en-MO":      "en-001",
	"en-MS":      "en-001",
	"en-MT":      "en-001",
	"en-MU":      "en-001",
	"en-MV":      "en-001",
	"en-MW":      "en-001",
	"en-MY":      "en-001",
	"en-NA":      "en-001",
	"en-NF":      "en-001",
	"en-NG":      "en-001",
	"en-NL":      "en-150",
	"en-NO":      "en-150",
	"en-NR":      "en-001",
	"en-NU":      "en-001",
	"en-NZ":      "en-001",
	"en-PG":      "en-001",
	"en-PK":      "en-001",
	"en-PL":      "en-150",
	"en-PN":      "en-001",
	"en-PT":      "en-150",
	"en-PW":      "en-001",
	"en-RO":      "en-150",
	"en-RW":      "en-001",
	"en-SB":      "en-001",
	"en-SC":      "en-001",
	"en-SD":      "en-001",
	"en-SE":      "en-150",
	"en-SG":      "en-001",
	"en-SH":      "en-001",
	"en-SI":      "en-150",
	"en-SK":      "en-150",
	"en-SL":      "en-001",
	"en-SS":      "en-001",
	"en-SX":      "en-001",
	"en-SZ":      "en-001",
	"en-TC":      "en-001",
	"en-TK":      "en-001",
	"en-TO":      "en-001",
	"en-TT":      "en-001",
	"en-TV":      "en-001",
	"en-TZ":      "en-001",
	"en-UG":      "en-001",
	"en-VC":      "en-001",
	"en-VG":      "en-001",
	"en-VU":      "en-001",
	"en-WS":      "en-001",
	"en-ZA":      "en-001",
	"en-ZM":      "en-001",
	"en-ZW":      "en-001",
	"es-AR":      "es-419",
	"es-BO":      "es-419",
	"es-BR":      "es-419",
	"es-BZ":      "es-419",
	"es-CL":      "es-419",
	"es-CO":      "es-419",
	"es-CR":      "es-419",
	"es-CU":      "es-419",
	"es-DO":      "es-419",
	"es-EC":      "es-419",
	"es-GT":      "es-419",
	"es-HN":      "es-419",
	"es-MX":      "es-419",
	"es-NI":      "es-419",
	"es-PA":      "es-419",
	"es-PE":      "es-419",
	"es-PR":      "es-419",
	"es-PY":      "es-419",
	"es-SV":      "es-419",
	"es-US":      "es-419",
	"es-UY":      "es-419",
	"es-VE":      "es-419",
	"hi-Latn":    "und",
	"ht":         "fr-HT",
	"nb":         "no",
	"nn":         "no",
	"pt-AO":      "pt-PT",
	"pt-CH":      "pt-PT",
	"pt-CV":      "pt-PT",
	"pt-GQ":      "pt-PT",
	"pt-GW":      "pt-PT",
	"pt-LU":      "pt-PT",
	"pt-MO":      "pt-PT",
	"pt-MZ":      "pt-PT",
	"pt-ST":      "pt-PT",
	"pt-TL":      "pt-PT",
	"az-Arab":    "und",
	"az-Cyrl":    "und",
	"bal-Latn":   "und",
	"blt-Latn":   "und",
	"bs-Cyrl":    "und",
	"byn-Latn":   "und",
	"en-Dsrt":    "und",
	"en-Shaw":    "und",
	"iu-Latn":    "und",
	"kk-Arab":    "und",
	"ks-Deva":    "und",
	"ku-Arab":    "und",
	"ky-Arab":    "und",
	"ky-Latn":    "und",
	"ml-Arab":    "und",
	"mn-Mong":    "und",
	"mni-Mtei":   "und",
	"ms-Arab":    "und",
	"pa-Arab":    "und",
	"sat-Deva":   "und",
	"sd-Deva":    "und",
	"sd-Khoj":    "und",
	"sd-Sind":    "und",
	"so-Arab":    "und",
	"sr-Latn":    "und",
	"sw-Arab":    "und",
	"tg-Arab":    "und",
	"uz-Arab":    "und",
	"uz-Cyrl":    "und",
	"yue-Hans":   "und",
	"zh-Hant":    "und",
	"zh-Hant-MO": "zh-Hant-HK",
}

// CanonicalizeLocale standardizes locale separators and case, like PHP Locale::canonicalize("sr_rs_latn").
func CanonicalizeLocale(locale string) string {
	parts := strings.Split(strings.ReplaceAll(asciiLower(locale), "_", "-"), "-")
	for i := 1; i < len(parts); i++ {
		if len(parts[i]) == 4 {
			parts[i] = asciiUpper(parts[i][:1]) + parts[i][1:]
		} else {
			parts[i] = asciiUpper(parts[i])
		}
	}
	return strings.Join(parts, "-")
}

// ReplaceLocaleAlias replaces an exact alias, like PHP Locale::replaceAlias("zh-CN").
func ReplaceLocaleAlias(locale string) string {
	if alias, ok := localeAliases[locale]; ok {
		return alias
	}
	return locale
}

// LocaleParent returns the parent or an empty string, like PHP Locale::getParent("en-AU").
func LocaleParent(locale string) string {
	parent, ok := localeParents[locale]
	if !ok {
		if last := strings.LastIndexByte(locale, '-'); last >= 0 {
			parent = locale[:last]
		}
	}
	if parent == "und" {
		return ""
	}
	return parent
}

// LocaleCandidates walks the locale and fallback chains, like PHP Locale::getCandidates("en-AU", "fr").
func LocaleCandidates(locale string, fallback ...string) []string {
	candidates := []string{ReplaceLocaleAlias(locale)}
	for parent := LocaleParent(candidates[0]); !phpEmpty(parent); parent = LocaleParent(parent) {
		candidates = append(candidates, parent)
	}
	if len(fallback) > 0 {
		candidate := fallback[0]
		for {
			if !slices.Contains(candidates, candidate) {
				candidates = append(candidates, candidate)
			}
			candidate = LocaleParent(candidate)
			if phpEmpty(candidate) {
				break
			}
		}
	}
	return candidates
}

// MatchLocale reports canonical equality, like PHP Locale::match("en-US", "EN_us").
func MatchLocale(first, second string) bool {
	return !phpEmpty(first) && !phpEmpty(second) && CanonicalizeLocale(first) == CanonicalizeLocale(second)
}

// MatchLocaleCandidates reports a shared candidate, like PHP Locale::matchCandidates("de", "de-AT").
func MatchLocaleCandidates(first, second string) bool {
	if phpEmpty(first) || phpEmpty(second) {
		return false
	}
	right := LocaleCandidates(CanonicalizeLocale(second))
	return slices.ContainsFunc(LocaleCandidates(CanonicalizeLocale(first)), func(locale string) bool {
		return slices.Contains(right, locale)
	})
}

// ResolveLocale finds an available locale, like PHP Locale::resolve(["en"], "en-US").
func ResolveLocale(available []string, locale string, fallback ...string) (string, error) {
	locale = CanonicalizeLocale(locale)
	for _, candidate := range LocaleCandidates(locale, fallback...) {
		if slices.Contains(available, candidate) {
			if phpEmpty(candidate) {
				break
			}
			return candidate, nil
		}
	}
	return "", fmt.Errorf("%w: %q", ErrUnknownLocale, locale)
}
