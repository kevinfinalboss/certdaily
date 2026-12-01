package emails

import (
	"fmt"
	"strings"
)

// Locale is the locale segment of the site's URLs: "en" or "pt-br".
type Locale string

const (
	EN   Locale = "en"
	PTBR Locale = "pt-br"
)

// LocaleFor maps a language tag such as pt-BR to a Locale.
func LocaleFor(tag string) Locale {
	if strings.HasPrefix(strings.ToLower(tag), "pt") {
		return PTBR
	}
	return EN
}

func (l Locale) pick(en, pt string) string {
	if l == PTBR {
		return pt
	}
	return en
}

func (l Locale) lang() string { return l.pick("en", "pt-BR") }

// Site holds the links every email needs.
type Site struct {
	// URL is the public site, such as https://certdaily.com.
	URL string
	// ManageURL and UnsubscribeURL are the learner's email preferences and
	// a one-click unsubscribe for the category of the email.
	ManageURL      string
	UnsubscribeURL string
}

func (s Site) page(l Locale, path string) string { return s.URL + "/" + string(l) + path }

func base(l Locale, s Site, subject, preheader, kicker string, blocks ...Block) Email {
	return Email{
		Lang:      l.lang(),
		Subject:   subject,
		Preheader: preheader,
		Kicker:    kicker,
		Blocks:    blocks,
		AssetsURL: s.URL,
		Footer:    l.pick("CertDaily · daily practice for people who build and run software", "CertDaily · prática diária para quem constrói e opera software"),
	}
}

// optional adds the links to turn off an email the learner can opt out of.
func optional(e Email, l Locale, s Site, why string) Email {
	e.Footer = why
	e.ManageURL, e.UnsubscribeURL = s.ManageURL, s.UnsubscribeURL
	e.ManageLabel = l.pick("Email preferences", "Preferências de e-mail")
	e.UnsubLabel = l.pick("Unsubscribe", "Descadastrar")
	return e
}

func hello(l Locale, name string) string {
	if name == "" {
		return l.pick("Hi!", "Oi!")
	}
	return l.pick("Hi, ", "Oi, ") + name + "!"
}

// LoginLink is the single-use sign-in link.
func LoginLink(l Locale, s Site, link string) Email {
	return base(l, s,
		l.pick("Your CertDaily sign-in link", "Seu link de acesso ao CertDaily"),
		l.pick("It works once and expires in 15 minutes.", "Ele funciona uma vez e expira em 15 minutos."),
		l.pick("sign in", "entrar"),
		Block{Kind: Heading, Text: l.pick("Sign in to CertDaily", "Entrar no CertDaily")},
		Block{Kind: Paragraph, Text: l.pick("Use the button below to sign in. The link works once and expires in 15 minutes.", "Use o botão abaixo para entrar. O link funciona uma vez e expira em 15 minutos.")},
		Block{Kind: Button, Text: l.pick("Sign in", "Entrar"), URL: link},
		Block{Kind: Note, Text: l.pick("If you did not ask to sign in, you can ignore this email. Nobody gets in without this link.", "Se você não pediu para entrar, pode ignorar este e-mail. Ninguém entra sem este link.")},
	)
}

// Welcome greets a learner on their first sign-in with an account.
func Welcome(l Locale, s Site, name string) Email {
	return base(l, s,
		l.pick("Welcome to CertDaily", "Boas-vindas ao CertDaily"),
		l.pick("Five minutes a day, a real terminal, and an uptime you will not want to break.", "Cinco minutos por dia, um terminal de verdade e um uptime que você não vai querer quebrar."),
		l.pick("welcome", "boas-vindas"),
		Block{Kind: Heading, Text: hello(l, name) + " " + l.pick("Your account is up.", "Sua conta está no ar.")},
		Block{Kind: Paragraph, Text: l.pick(
			"CertDaily works like a service you keep running: practice a little every day to keep your uptime, and the questions you are about to forget come back on call.",
			"O CertDaily funciona como um serviço que você mantém no ar: pratique um pouco todo dia para manter seu uptime, e as questões que você está prestes a esquecer voltam no plantão.")},
		Block{Kind: List, Items: []Item{
			{Label: l.pick("1. Run your first lesson", "1. Rode sua primeira lição"), Detail: "~5 min"},
			{Label: l.pick("2. Read a page of the manual", "2. Leia uma página do manual"), Detail: "man"},
			{Label: l.pick("3. Fix something in a real cluster", "3. Conserte algo num cluster de verdade"), Detail: "lab"},
		}},
		Block{Kind: Button, Text: l.pick("Start the first lesson", "Começar a primeira lição"), URL: s.page(l, "/learn")},
		Block{Kind: Note, Text: l.pick("Questions or ideas? Just reply to this email.", "Dúvidas ou ideias? É só responder este e-mail.")},
	)
}

// StreakAtRisk reminds a learner who has not practiced today.
func StreakAtRisk(l Locale, s Site, name string, streak, hoursLeft int, lessonTitle string) Email {
	e := base(l, s,
		l.pick(fmt.Sprintf("Your %d-day uptime ends at midnight", streak), fmt.Sprintf("Seu uptime de %d dias acaba à meia-noite", streak)),
		l.pick("One five-minute lesson keeps it running.", "Uma lição de cinco minutos mantém ele no ar."),
		l.pick("uptime at risk", "uptime em risco"),
		Block{Kind: Status, Tone: Pend, Text: l.pick(
			fmt.Sprintf("uptime %dd · no practice today · %dh left", streak, hoursLeft),
			fmt.Sprintf("uptime %dd · sem prática hoje · faltam %dh", streak, hoursLeft))},
		Block{Kind: Heading, Text: l.pick("Don't let your uptime drop", "Não deixe seu uptime cair")},
		Block{Kind: Paragraph, Text: hello(l, name) + " " + l.pick(
			fmt.Sprintf("You have practiced %d days in a row. One lesson before midnight keeps the streak alive.", streak),
			fmt.Sprintf("Você praticou %d dias seguidos. Uma lição antes da meia-noite mantém a sequência viva.", streak))},
		Block{Kind: List, Items: []Item{{Label: l.pick("Next up: ", "Próxima: ") + lessonTitle, Detail: "~5 min"}}},
		Block{Kind: Button, Text: l.pick("Run a 5-minute lesson", "Rodar uma lição de 5 min"), URL: s.page(l, "/learn")},
	)
	return optional(e, l, s, l.pick("You get this when your uptime is at risk.", "Você recebe este e-mail quando seu uptime está em risco."))
}

// StreakLost tells a learner, gently, that their streak ended, and invites them back.
func StreakLost(l Locale, s Site, name string, lost, longest int) Email {
	e := base(l, s,
		l.pick(fmt.Sprintf("Incident: your %d-day uptime ended", lost), fmt.Sprintf("Incidente: seu uptime de %d dias caiu", lost)),
		l.pick("Every good team writes the postmortem and gets back up.", "Todo bom time escreve o postmortem e volta pro ar."),
		l.pick("incident", "incidente"),
		Block{Kind: Status, Tone: Fail, Text: l.pick(
			fmt.Sprintf("uptime 0d · down after %d days", lost),
			fmt.Sprintf("uptime 0d · caiu depois de %d dias", lost))},
		Block{Kind: Heading, Text: l.pick("It happens. Let's get back up.", "Acontece. Bora voltar pro ar.")},
		Block{Kind: Paragraph, Text: hello(l, name) + " " + l.pick(
			fmt.Sprintf("Your %d-day streak ended yesterday. What you learned is still there, and your on-call queue kept the questions that need a refresh.", lost),
			fmt.Sprintf("Sua sequência de %d dias terminou ontem. O que você aprendeu continua aí, e o plantão guardou as questões que precisam de revisão.", lost))},
		Block{Kind: Stats, Items: []Item{
			{Label: l.pick("last uptime", "último uptime"), Detail: fmt.Sprintf("%dd", lost)},
			{Label: l.pick("best uptime", "melhor uptime"), Detail: fmt.Sprintf("%dd", longest)},
		}},
		Block{Kind: Button, Text: l.pick("Restart today", "Recomeçar hoje"), URL: s.page(l, "/learn")},
	)
	return optional(e, l, s, l.pick("You get this when your uptime ends.", "Você recebe este e-mail quando seu uptime cai."))
}

// Week is what a learner did in the last week.
type Week struct {
	XP, PreviousXP int
	Lessons, Labs  int
	Rank           int // 0 when not ranked
	Streak         int
	ReviewsDue     int
	// Days holds the XP of each day, Monday first, with their short names.
	// The best day is highlighted.
	Days [7]Bar
}

// WeeklyDigest sums up the learner's week every Monday.
func WeeklyDigest(l Locale, s Site, name string, w Week) Email {
	trend := ""
	switch {
	case w.PreviousXP == 0:
	case w.XP >= w.PreviousXP:
		trend = l.pick(fmt.Sprintf(" That is %d%% more than the week before.", (w.XP-w.PreviousXP)*100/w.PreviousXP), fmt.Sprintf(" São %d%% a mais que na semana anterior.", (w.XP-w.PreviousXP)*100/w.PreviousXP))
	default:
		trend = l.pick(" A bit less than the week before; this week is a fresh start.", " Um pouco menos que na semana anterior; esta semana é um recomeço.")
	}
	best := 0
	for i, d := range w.Days {
		w.Days[i].Highlight = false
		if d.Value > w.Days[best].Value {
			best = i
		}
	}
	if w.Days[best].Value > 0 {
		w.Days[best].Highlight = true
	}
	rank := "-"
	if w.Rank > 0 {
		rank = fmt.Sprintf("#%d", w.Rank)
	}
	blocks := []Block{
		{Kind: Heading, Text: l.pick("Your week in review", "Sua semana em revisão")},
		{Kind: Paragraph, Text: hello(l, name) + " " + l.pick(fmt.Sprintf("You earned %d XP last week.", w.XP), fmt.Sprintf("Você ganhou %d XP na semana passada.", w.XP)) + trend},
		{Kind: Stats, Items: []Item{
			{Label: "xp", Detail: fmt.Sprint(w.XP)},
			{Label: l.pick("lessons", "lições"), Detail: fmt.Sprint(w.Lessons)},
			{Label: "labs", Detail: fmt.Sprint(w.Labs)},
			{Label: "ranking", Detail: rank},
		}},
		{Kind: Bars, Bars: w.Days[:]},
		{Kind: Status, Tone: Run, Text: l.pick(fmt.Sprintf("uptime %dd", w.Streak), fmt.Sprintf("uptime %dd", w.Streak))},
	}
	if w.ReviewsDue > 0 {
		blocks = append(blocks, Block{Kind: Paragraph, Text: l.pick(
			fmt.Sprintf("%d questions are waiting on call. Clearing them is the fastest way to keep what you learned.", w.ReviewsDue),
			fmt.Sprintf("%d questões estão esperando no plantão. Limpar a fila é o jeito mais rápido de não esquecer o que aprendeu.", w.ReviewsDue))})
	}
	blocks = append(blocks, Block{Kind: Button, Text: l.pick("Plan this week", "Planejar esta semana"), URL: s.page(l, "/learn")})
	e := base(l, s,
		l.pick(fmt.Sprintf("Your week: %d XP, %s on the leaderboard", w.XP, rank), fmt.Sprintf("Sua semana: %d XP, %s no ranking", w.XP, rank)),
		l.pick("Lessons, labs, uptime and what is waiting on call.", "Lições, labs, uptime e o que está esperando no plantão."),
		l.pick("weekly report", "relatório semanal"),
		blocks...)
	return optional(e, l, s, l.pick("You get this weekly report every Monday.", "Você recebe este relatório toda segunda-feira."))
}

// ReviewDue tells a learner that questions are waiting in their review queue.
func ReviewDue(l Locale, s Site, name string, due int, lessons []Item) Email {
	e := base(l, s,
		l.pick(fmt.Sprintf("%d alerts on call", due), fmt.Sprintf("%d alertas no plantão", due)),
		l.pick("Questions you are about to forget. A shift takes about five minutes.", "Questões que você está prestes a esquecer. Um plantão leva uns cinco minutos."),
		l.pick("on call", "plantão"),
		Block{Kind: Status, Tone: Pend, Text: l.pick(fmt.Sprintf("%d alerts in the queue", due), fmt.Sprintf("%d alertas na fila", due))},
		Block{Kind: Heading, Text: l.pick("Time for an on-call shift", "Hora de assumir o plantão")},
		Block{Kind: Paragraph, Text: hello(l, name) + " " + l.pick(
			"These questions come from lessons you already passed, picked right when you are about to forget them. The first shift of the day counts as a lesson.",
			"Essas questões vêm de lições que você já passou, escolhidas bem quando você está prestes a esquecer. O primeiro plantão do dia vale como uma lição.")},
		Block{Kind: List, Items: lessons},
		Block{Kind: Button, Text: l.pick("Take the shift", "Assumir o plantão"), URL: s.page(l, "/review")},
	)
	return optional(e, l, s, l.pick("You get this when questions are waiting on call.", "Você recebe este e-mail quando há questões esperando no plantão."))
}
