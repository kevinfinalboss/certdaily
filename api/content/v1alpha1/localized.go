package v1alpha1

import (
	"slices"
	"strings"
)

// DefaultLocale is the fallback when a text has no translation for the
// requested language.
const DefaultLocale = "en"

// In returns the text for locale, falling back to another region of the same
// language (pt -> pt-BR), then to English, then to any locale the text has.
// Content written in a single language, such as a pt-BR-only track, is shown
// in that language everywhere.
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
	if v := t[DefaultLocale]; v != "" {
		return v
	}
	keys := make([]string, 0, len(t))
	for k, v := range t {
		if v != "" {
			keys = append(keys, k)
		}
	}
	if len(keys) == 0 {
		return ""
	}
	slices.Sort(keys)
	return t[keys[0]]
}

// Has reports whether the text is translated into locale.
func (t LocalizedText) Has(locale string) bool {
	return t[locale] != ""
}
