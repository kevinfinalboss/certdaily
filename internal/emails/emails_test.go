package emails

import (
	"strings"
	"testing"
)

func all(l Locale, s Site) []Email {
	days := [7]Bar{{Label: "mon", Value: 10}, {Label: "tue", Value: 40}, {Label: "wed"}}
	return []Email{
		LoginLink(l, s, s.URL+"/login/verify?token=t&next=%2Flearn"),
		Welcome(l, s, "Ana"),
		StreakAtRisk(l, s, "Ana", 3, 4, "Lesson"),
		StreakLost(l, s, "", 3, 9),
		WeeklyDigest(l, s, "Ana", Week{XP: 50, PreviousXP: 100, Days: days}),
		ReviewDue(l, s, "Ana", 2, []Item{{Label: "Lesson", Detail: "2"}}),
	}
}

func TestEveryEmailRenders(t *testing.T) {
	s := Site{URL: "https://certdaily.test", ManageURL: "https://certdaily.test/prefs", UnsubscribeURL: "https://certdaily.test/unsub"}
	for _, l := range []Locale{EN, PTBR} {
		for _, e := range all(l, s) {
			html, err := e.HTML()
			if err != nil {
				t.Fatalf("%s: %v", e.Subject, err)
			}
			text := e.Text()
			if e.Subject == "" || !strings.Contains(html, `lang="`+l.lang()+`"`) || !strings.Contains(html, "https://certdaily.test/email/mark.png") || text == "" {
				t.Fatalf("%s (%s): incomplete email", e.Subject, l)
			}
			for _, b := range e.Blocks {
				if b.Kind == Button && (!strings.Contains(text, b.URL) || !strings.Contains(html, strings.ReplaceAll(b.URL, "&", "&amp;"))) {
					t.Fatalf("%s: button link missing", e.Subject)
				}
			}
			if (e.UnsubscribeURL != "") != strings.Contains(html, "https://certdaily.test/unsub") {
				t.Fatalf("%s: unsubscribe link mismatch", e.Subject)
			}
		}
	}
}

func TestOptionalEmailsCanBeTurnedOff(t *testing.T) {
	s := Site{URL: "https://x", ManageURL: "https://x/m", UnsubscribeURL: "https://x/u"}
	for _, e := range all(PTBR, s) {
		transactional := strings.Contains(e.Subject, "acesso") || strings.Contains(e.Subject, "Boas-vindas")
		if transactional == (e.UnsubscribeURL != "") {
			t.Errorf("%q: unsubscribe=%q", e.Subject, e.UnsubscribeURL)
		}
	}
}

func TestNamesAreEscaped(t *testing.T) {
	html, err := Welcome(EN, Site{URL: "https://x"}, `<script>alert(1)</script>`).HTML()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(html, "<script>alert") {
		t.Fatal("name not escaped")
	}
}

func TestWeeklyHighlightsTheBestDay(t *testing.T) {
	e := WeeklyDigest(EN, Site{URL: "https://x"}, "", Week{Days: [7]Bar{{Value: 10}, {Value: 50}, {Value: 20}}})
	for _, b := range e.Blocks {
		if b.Kind == Bars {
			for i, bar := range b.Bars {
				if bar.Highlight != (i == 1) {
					t.Fatalf("bar %d highlight=%v", i, bar.Highlight)
				}
			}
		}
	}
}
