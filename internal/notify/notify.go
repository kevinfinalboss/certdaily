// Package notify queues the emails CertDaily sends on its own, such as streak
// reminders and the weekly report, and sends the queue.
//
// Jobs pick recipients and queue rendered emails in the email_outbox table,
// each under a dedupe key, so running a job twice sends nothing twice. The
// sender claims queued emails with SKIP LOCKED, so any number of senders can run.
package notify

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"time"

	"github.com/doublekt-corporate/certdaily/internal/catalog"
	"github.com/doublekt-corporate/certdaily/internal/emails"
	"github.com/doublekt-corporate/certdaily/internal/learning"
	"github.com/doublekt-corporate/certdaily/internal/mailer"
	"github.com/doublekt-corporate/certdaily/internal/store"
)

// MinReviewsDue is how many due questions it takes to send a review reminder.
const MinReviewsDue = 5

type Notifier struct {
	Store *store.Store
	// Catalog names lessons in emails. Optional: without it, lessons are left out.
	Catalog *catalog.Catalog
	// SiteURL is the public site, such as https://certdaily.com.
	SiteURL  string
	Location *time.Location
	Now      func() time.Time
	Mailer   mailer.Sender
	Log      *slog.Logger
	// SendEvery spaces out sends to stay under the provider's rate limit.
	SendEvery time.Duration
}

func (n *Notifier) today() time.Time { return learning.Day(n.Now(), n.Location) }

func (n *Notifier) dayStart() time.Time {
	y, m, d := n.Now().In(n.Location).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, n.Location)
}

func locale(l string) emails.Locale { return emails.LocaleFor(l) }

func tag(l emails.Locale) string {
	if l == emails.PTBR {
		return "pt-BR"
	}
	return "en"
}

// site returns the links for an email of kind to a user, with their unsubscribe
// links when the kind is optional. header is the one-click URL for List-Unsubscribe.
func (n *Notifier) site(ctx context.Context, userID string, l emails.Locale, kind store.EmailKind) (s emails.Site, header string, err error) {
	s = emails.Site{URL: n.SiteURL}
	if _, optional := store.OptionalEmails[kind]; !optional {
		return s, "", nil
	}
	token, err := n.Store.UnsubscribeToken(ctx, userID)
	if err != nil {
		return s, "", err
	}
	q := url.Values{"token": {token}, "kind": {string(kind)}}.Encode()
	s.ManageURL = n.SiteURL + "/" + string(l) + "/profile#emails"
	s.UnsubscribeURL = n.SiteURL + "/" + string(l) + "/emails/unsubscribe?" + q
	return s, n.SiteURL + "/api/v1/emails/unsubscribe?" + q, nil
}

func (n *Notifier) enqueue(ctx context.Context, r store.Recipient, kind store.EmailKind, key string, e emails.Email, header string) error {
	html, err := e.HTML()
	if err != nil {
		return err
	}
	added, err := n.Store.Enqueue(ctx, store.Outgoing{
		UserID: r.UserID, Kind: kind, DedupeKey: key, To: r.Email,
		Subject: e.Subject, Text: e.Text(), HTML: html, UnsubscribeURL: header,
	})
	if err == nil && added {
		n.Log.Info("Queued email", "kind", kind, "user", r.UserID)
	}
	return err
}

// Welcome queues the welcome email for a user who just created an account.
func (n *Notifier) Welcome(ctx context.Context, userID string) error {
	u, err := n.Store.User(ctx, userID)
	if err != nil {
		return err
	}
	l := locale(u.Locale)
	s, _, err := n.site(ctx, userID, l, store.EmailWelcome)
	if err != nil {
		return err
	}
	r := store.Recipient{UserID: u.ID, Email: u.Email, Name: u.Name}
	return n.enqueue(ctx, r, store.EmailWelcome, "welcome:"+u.ID, emails.Welcome(l, s, u.Name), "")
}

// Job names a scheduled job.
type Job string

const (
	JobStreakRisk Job = "streak-risk"
	JobStreakLost Job = "streak-lost"
	JobReviewDue  Job = "review-due"
	JobWeekly     Job = "weekly"
)

// Run runs a scheduled job and returns how many users it looked at.
func (n *Notifier) Run(ctx context.Context, job Job) (int, error) {
	switch job {
	case JobStreakRisk:
		return n.streakRisk(ctx)
	case JobStreakLost:
		return n.streakLost(ctx)
	case JobReviewDue:
		return n.reviewDue(ctx)
	case JobWeekly:
		return n.weekly(ctx)
	}
	return 0, fmt.Errorf("unknown job %q", job)
}

func (n *Notifier) each(ctx context.Context, rs []store.Recipient, err error, kind store.EmailKind,
	build func(r store.Recipient, l emails.Locale, s emails.Site) (emails.Email, error)) (int, error) {
	if err != nil {
		return 0, err
	}
	date := n.today().Format(time.DateOnly)
	for _, r := range rs {
		l := locale(r.Locale)
		s, header, err := n.site(ctx, r.UserID, l, kind)
		if err != nil {
			return 0, err
		}
		e, err := build(r, l, s)
		if err != nil {
			return 0, err
		}
		if err := n.enqueue(ctx, r, kind, fmt.Sprintf("%s:%s:%s", kind, r.UserID, date), e, header); err != nil {
			return 0, err
		}
	}
	return len(rs), nil
}

func (n *Notifier) streakRisk(ctx context.Context) (int, error) {
	rs, err := n.Store.StreakAtRisk(ctx, n.today(), n.dayStart())
	midnight := n.dayStart().AddDate(0, 0, 1)
	hours := max(1, int(midnight.Sub(n.Now()).Hours()))
	return n.each(ctx, rs, err, store.EmailStreakRisk, func(r store.Recipient, l emails.Locale, s emails.Site) (emails.Email, error) {
		return emails.StreakAtRisk(l, s, r.Name, r.Streak, hours, ""), nil
	})
}

func (n *Notifier) streakLost(ctx context.Context) (int, error) {
	rs, err := n.Store.StreakLost(ctx, n.today(), n.dayStart())
	return n.each(ctx, rs, err, store.EmailStreakLost, func(r store.Recipient, l emails.Locale, s emails.Site) (emails.Email, error) {
		return emails.StreakLost(l, s, r.Name, r.Streak, r.LongestStreak), nil
	})
}

func (n *Notifier) reviewDue(ctx context.Context) (int, error) {
	rs, err := n.Store.ReviewsDue(ctx, n.today(), n.dayStart(), MinReviewsDue)
	return n.each(ctx, rs, err, store.EmailReviewDue, func(r store.Recipient, l emails.Locale, s emails.Site) (emails.Email, error) {
		byLesson, err := n.Store.DueByLesson(ctx, r.UserID, n.today(), 3)
		if err != nil {
			return emails.Email{}, err
		}
		items := make([]emails.Item, 0, len(byLesson))
		for _, c := range byLesson {
			title := n.lessonTitle(ctx, c.Lesson, l)
			if title == "" {
				continue
			}
			items = append(items, emails.Item{Label: title, Detail: questions(l, c.Count)})
		}
		return emails.ReviewDue(l, s, r.Name, r.Due, items), nil
	})
}

func questions(l emails.Locale, count int) string {
	switch {
	case l == emails.PTBR && count == 1:
		return "1 questão"
	case l == emails.PTBR:
		return fmt.Sprintf("%d questões", count)
	case count == 1:
		return "1 question"
	}
	return fmt.Sprintf("%d questions", count)
}

func (n *Notifier) lessonTitle(ctx context.Context, name string, l emails.Locale) string {
	if n.Catalog == nil {
		return ""
	}
	lesson, err := n.Catalog.RawLesson(ctx, name)
	if err != nil {
		return ""
	}
	return lesson.Spec.Title.In(tag(l))
}

// weekly queues last week's report. It runs on Mondays: "last week" is the
// seven days before the start of the current week.
func (n *Notifier) weekly(ctx context.Context) (int, error) {
	thisWeek := learning.WeekStart(n.Now(), n.Location)
	from, before := thisWeek.AddDate(0, 0, -7), thisWeek.AddDate(0, 0, -14)
	rs, err := n.Store.WeeklyRecipients(ctx, thisWeek)
	return n.each(ctx, rs, err, store.EmailWeekly, func(r store.Recipient, l emails.Locale, s emails.Site) (emails.Email, error) {
		w, err := n.week(ctx, r.UserID, l, before, from, thisWeek)
		if err != nil {
			return emails.Email{}, err
		}
		u, err := n.Store.User(ctx, r.UserID)
		if err != nil {
			return emails.Email{}, err
		}
		w.Streak = learning.CurrentStreak(u.Streak, u.LastActiveDate, n.today())
		return emails.WeeklyDigest(l, s, r.Name, w), nil
	})
}

var dayNames = map[emails.Locale][7]string{
	emails.EN:   {"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"},
	emails.PTBR: {"seg", "ter", "qua", "qui", "sex", "sáb", "dom"},
}

func (n *Notifier) week(ctx context.Context, userID string, l emails.Locale, before, from, to time.Time) (emails.Week, error) {
	var w emails.Week
	cur, err := n.Store.StatsBetween(ctx, userID, from, to)
	if err != nil {
		return w, err
	}
	prev, err := n.Store.StatsBetween(ctx, userID, before, from)
	if err != nil {
		return w, err
	}
	w.XP, w.PreviousXP, w.Lessons, w.Labs = cur.XP, prev.XP, cur.Lessons, cur.Labs
	if w.Rank, err = n.Store.RankBetween(ctx, userID, from, to); err != nil {
		return w, err
	}
	if w.ReviewsDue, err = n.Store.DueCount(ctx, userID, n.today()); err != nil {
		return w, err
	}
	days, err := n.Store.XPByDay(ctx, userID, from, n.Location)
	if err != nil {
		return w, err
	}
	first := learning.Day(from, n.Location)
	for i := range w.Days {
		w.Days[i].Label = dayNames[l][i]
	}
	for _, d := range days {
		if i := int(d.Day.Sub(first).Hours() / 24); i >= 0 && i < 7 {
			w.Days[i].Value = d.XP
		}
	}
	return w, nil
}

// Send sends queued emails until ctx is done. Once an hour it also deletes
// old sent emails, which are kept for store.EmailRetention.
func (n *Notifier) Send(ctx context.Context) error {
	var purged time.Time
	for {
		if time.Since(purged) > time.Hour {
			if gone, err := n.Store.PurgeEmails(ctx); err != nil {
				n.Log.Error("Could not delete old emails", "err", err)
			} else if gone > 0 {
				n.Log.Info("Deleted old emails", "count", gone)
			}
			purged = time.Now()
		}
		sent, err := n.SendOnce(ctx, 10)
		if err != nil {
			n.Log.Error("Could not read the email queue", "err", err)
		}
		if sent == 0 {
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(5 * time.Second):
			}
		}
	}
}

// SendOnce claims up to limit queued emails and sends them. It returns how many it tried.
func (n *Notifier) SendOnce(ctx context.Context, limit int) (int, error) {
	batch, err := n.Store.ClaimEmails(ctx, limit)
	if err != nil {
		return 0, err
	}
	for i, q := range batch {
		if i > 0 && n.SendEvery > 0 {
			time.Sleep(n.SendEvery)
		}
		msg := mailer.Message{To: q.To, Subject: q.Subject, Text: q.Text, HTML: q.HTML}
		if q.UnsubscribeURL != "" {
			msg.Headers = map[string]string{
				"List-Unsubscribe":      "<" + q.UnsubscribeURL + ">",
				"List-Unsubscribe-Post": "List-Unsubscribe=One-Click",
			}
		}
		sendCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		err := n.Mailer.Send(sendCtx, msg)
		cancel()
		if err != nil {
			n.Log.Warn("Could not send email", "id", q.ID, "kind", q.Kind, "attempt", q.Attempts, "err", err)
			if err := n.Store.MarkFailed(ctx, q.ID, q.Attempts, err); err != nil {
				return i, err
			}
			continue
		}
		if err := n.Store.MarkSent(ctx, q.ID); err != nil {
			return i, err
		}
		n.Log.Info("Sent email", "id", q.ID, "kind", q.Kind)
	}
	return len(batch), nil
}
