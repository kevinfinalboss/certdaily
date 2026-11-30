package v1alpha1

import "strings"

// DefaultLocale is always present in a LocalizedText and is the fallback.
const DefaultLocale = "en"

// In returns the text for locale, falling back to another region of the same
// language (pt -> pt-BR) and then to English.
func (t LocalizedText) In(locale string) string {
	if v, ok := t[locale]; ok && v != "" {
		return v
	}
	lang, _, _ := strings.Cut(locale, "-")
	for k, v := range t {
		if v == "" {
			continue
		}
		if kl, _, _ := strings.Cut(k, "-"); strings.EqualFold(kl, lang) {
			return v
		}
	}
	return t[DefaultLocale]
}

// Has reports whether the text is translated into locale.
func (t LocalizedText) Has(locale string) bool {
	return t[locale] != ""
}
