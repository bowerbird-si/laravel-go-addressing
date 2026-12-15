// Ported from galahad/laravel-addressing v4.0.0 (commit 38292f29022bd89cc3068a048badfec48517e260, MIT).
package laraveladdressing

import (
	"maps"
	"strings"
)

var validationMessages = map[string]map[string]string{
	"en": {
		"country":                  "The :attribute field is not a valid country.",
		"country_name":             "The :attribute field is not a valid country name.",
		"country_code":             "The :attribute field is not a valid country code.",
		"administrative_area":      "The :attribute field is not a valid :type.",
		"administrative_area_code": "The :attribute field is not a valid :type code.",
		"administrative_area_name": "The :attribute field is not a valid :type name.",
		"postal_code":              "The :attribute field does not seem to be a valid :type.",
	},
	"pt-br": {
		"country":                  "O campo :attribute não possui um nome de país válido.",
		"country_name":             "O campo :attribute não possui um nome de país válido.",
		"country_code":             "O campo :attribute não possui um código de país válido.",
		"administrative_area":      "O campo :attribute não possui uma área administrativa válida.",
		"administrative_area_code": "O campo :attribute não possui um código válido de área administrativa.",
		"administrative_area_name": "O campo :attribute não possui um nome válido de área administrativa.",
		"postal_code":              "O campo :attribute para não ter um código postal válido.",
	},
}

func messagesForLocale(locale string) map[string]string {
	if messages, ok := validationMessages[strings.ToLower(strings.ReplaceAll(locale, "_", "-"))]; ok {
		return messages
	}
	return validationMessages["en"]
}

// ValidationMessages returns a copy of the PHP lang/<locale>/validation.php
// templates. For example, "pt_BR" selects the Brazilian Portuguese messages.
func ValidationMessages(locale string) map[string]string {
	return maps.Clone(messagesForLocale(locale))
}

// ValidationMessage retrieves a PHP validation translation by key, e.g.
// ValidationMessage("en", "postal_code", "zip"). It returns "" for an unknown key.
func ValidationMessage(locale, key, fieldType string) string {
	message := messagesForLocale(locale)[key]
	if fieldType != "" {
		message = strings.ReplaceAll(message, ":type", fieldType)
	}
	return message
}
