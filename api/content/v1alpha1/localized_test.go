package v1alpha1

import "testing"

func TestIn(t *testing.T) {
	both := LocalizedText{"en": "Region", "pt-BR": "Região"}
	ptOnly := LocalizedText{"pt-BR": "Região"}
	cases := []struct {
		text   LocalizedText
		locale string
		want   string
	}{
		{both, "pt-BR", "Região"},
		{both, "pt", "Região"},
		{both, "fr", "Region"},
		{ptOnly, "en", "Região"},
		{ptOnly, "en-US", "Região"},
		{LocalizedText{}, "en", ""},
	}
	for _, c := range cases {
		if got := c.text.In(c.locale); got != c.want {
			t.Errorf("%v.In(%q) = %q, want %q", c.text, c.locale, got, c.want)
		}
	}
}
