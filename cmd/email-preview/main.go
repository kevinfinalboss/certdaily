// Command email-preview renders every email with sample data, to review the
// design: as HTML files in a folder, and optionally sent to an SMTP server
// such as Mailpit.
//
//	go run ./cmd/email-preview -out /tmp/emails -smtp localhost:1025
package main

import (
	"context"
	"flag"
	"fmt"
	"html"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/doublekt-corporate/certdaily/internal/emails"
	"github.com/doublekt-corporate/certdaily/internal/mailer"
)

func samples(l emails.Locale, s emails.Site) map[string]emails.Email {
	pick := func(en, pt string) string {
		if l == emails.PTBR {
			return pt
		}
		return en
	}
	days := [7]emails.Bar{}
	names := strings.Split(pick("Mon Tue Wed Thu Fri Sat Sun", "seg ter qua qui sex sáb dom"), " ")
	for i, xp := range []int{30, 45, 0, 30, 60, 15, 40} {
		days[i] = emails.Bar{Label: names[i], Value: xp}
	}
	return map[string]emails.Email{
		"1-login-link": emails.LoginLink(l, s, s.URL+"/"+string(l)+"/login/verify?token=sample"),
		"2-welcome":    emails.Welcome(l, s, "Kevin"),
		"3-streak-at-risk": emails.StreakAtRisk(l, s, "Kevin", 12, 5,
			pick("Ports and volumes", "Portas e volumes")),
		"4-streak-lost": emails.StreakLost(l, s, "Kevin", 12, 21),
		"5-weekly-digest": emails.WeeklyDigest(l, s, "Kevin", emails.Week{
			XP: 220, PreviousXP: 180, Lessons: 7, Labs: 1, Rank: 3, Streak: 12, ReviewsDue: 9, Days: days,
		}),
		"6-review-due": emails.ReviewDue(l, s, "Kevin", 9, []emails.Item{
			{Label: pick("First commands", "Primeiros comandos"), Detail: pick("4 questions", "4 questões")},
			{Label: pick("Ports and volumes", "Portas e volumes"), Detail: pick("3 questions", "3 questões")},
			{Label: "Dockerfile", Detail: pick("2 questions", "2 questões")},
		}),
	}
}

func main() {
	out := flag.String("out", "email-preview", "folder for the HTML files")
	site := flag.String("site", "https://certdaily.com", "public site URL, for links and the logo")
	smtpAddr := flag.String("smtp", "",
		"also send every email to this SMTP server, such as localhost:1025 (Mailpit)")
	to := flag.String("to", "preview@certdaily.localhost", "recipient when sending")
	flag.Parse()

	s := emails.Site{
		URL:            *site,
		ManageURL:      *site + "/pt-br/profile#emails",
		UnsubscribeURL: *site + "/api/v1/emails/unsubscribe?token=sample",
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	var index strings.Builder
	index.WriteString(`<!doctype html><meta charset="utf-8"><title>CertDaily emails</title>` +
		`<body style="font-family:system-ui;background:#E9EDF4;margin:0;padding:24px">`)
	for _, l := range []emails.Locale{emails.PTBR, emails.EN} {
		all := samples(l, s)
		for _, name := range sortedKeys(all) {
			e := all[name]
			body, err := e.HTML()
			if err != nil {
				log.Fatal(err)
			}
			file := fmt.Sprintf("%s-%s.html", name, l)
			if err := os.WriteFile(filepath.Join(*out, file), []byte(body), 0o644); err != nil {
				log.Fatal(err)
			}
			textFile := filepath.Join(*out, strings.TrimSuffix(file, ".html")+".txt")
			if err := os.WriteFile(textFile, []byte(e.Text()), 0o644); err != nil {
				log.Fatal(err)
			}
			fmt.Fprintf(&index, `<h2 style="font-size:15px">%s · %s</h2>`+
				`<iframe src="%s" style="width:640px;height:900px;border:0;border-radius:12px;background:#fff"></iframe>`,
				html.EscapeString(e.Subject), l, file)
			if *smtpAddr != "" {
				m := mailer.Message{To: *to, Subject: "[" + string(l) + "] " + e.Subject, Text: e.Text(), HTML: body}
				sender := mailer.SMTP{Addr: *smtpAddr, From: "CertDaily <oi@certdaily.com>"}
				if err := sender.Send(context.Background(), m); err != nil {
					log.Fatal(err)
				}
			}
		}
	}
	if err := os.WriteFile(filepath.Join(*out, "index.html"), []byte(index.String()), 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Println("wrote", *out)
}

func sortedKeys(m map[string]emails.Email) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
