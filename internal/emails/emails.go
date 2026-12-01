// Package emails builds the emails CertDaily sends, in English and Brazilian Portuguese.
//
// Every email is a list of blocks rendered by one layout, so they share a look
// and each gets a plain text version for free.
package emails

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"strings"
)

// BlockKind says how a block is drawn.
type BlockKind string

const (
	Heading   BlockKind = "heading"
	Paragraph BlockKind = "paragraph"
	// Status is a one-line status, like a service on a dashboard: a colored dot and mono text.
	Status BlockKind = "status"
	// Stats is a row of big numbers with labels.
	Stats BlockKind = "stats"
	// List is a list of items with an optional detail on the right.
	List BlockKind = "list"
	// Bars is a small bar chart, one bar per day.
	Bars   BlockKind = "bars"
	Button BlockKind = "button"
	// Note is small print under the button.
	Note BlockKind = "note"
)

// Tone colors a status.
type Tone string

const (
	Run  Tone = "run"
	Pend Tone = "pend"
	Fail Tone = "fail"
)

type Item struct {
	Label  string
	Detail string
}

type Bar struct {
	Label string
	Value int
	// Highlight draws the bar in the accent color, such as the best day of the week.
	Highlight bool
}

type Block struct {
	Kind  BlockKind
	Text  string
	Tone  Tone
	Items []Item
	Bars  []Bar
	URL   string
}

// Email is a rendered-ready message.
type Email struct {
	Lang      string // BCP 47, for <html lang>
	Subject   string
	Preheader string // the preview line inbox lists show after the subject
	Kicker    string
	Blocks    []Block
	Footer    string
	// ManageURL and UnsubscribeURL are set on emails a learner can turn off.
	ManageURL      string
	UnsubscribeURL string
	ManageLabel    string
	UnsubLabel     string
	// AssetsURL is where the site serves /email/mark.png.
	AssetsURL string
}

//go:embed layout.html
var layoutHTML string

var layout = template.Must(template.New("layout").Funcs(template.FuncMap{
	"barHeight": func(v, max int) int {
		if max <= 0 || v <= 0 {
			return 4
		}
		return 4 + v*68/max
	},
	"statWidth": func(items []Item) int { return 100 / max(len(items), 1) },
	"maxBar": func(bars []Bar) int {
		m := 0
		for _, b := range bars {
			m = max(m, b.Value)
		}
		return m
	},
	"toneColor": func(t Tone) string {
		switch t {
		case Run:
			return "#0E9F59"
		case Fail:
			return "#DD3B50"
		default:
			return "#C77700"
		}
	},
}).Parse(layoutHTML))

// HTML renders the email for clients that show HTML.
func (e Email) HTML() (string, error) {
	var b bytes.Buffer
	if err := layout.Execute(&b, e); err != nil {
		return "", err
	}
	return b.String(), nil
}

// Text renders the plain text alternative.
func (e Email) Text() string {
	var b strings.Builder
	for _, bl := range e.Blocks {
		switch bl.Kind {
		case Heading:
			b.WriteString(bl.Text + "\n\n")
		case Paragraph, Note:
			b.WriteString(bl.Text + "\n\n")
		case Status:
			b.WriteString("● " + bl.Text + "\n\n")
		case Stats, List:
			for _, it := range bl.Items {
				if it.Detail != "" {
					fmt.Fprintf(&b, "- %s: %s\n", it.Label, it.Detail)
				} else {
					fmt.Fprintf(&b, "- %s\n", it.Label)
				}
			}
			b.WriteString("\n")
		case Bars:
			for _, bar := range bl.Bars {
				fmt.Fprintf(&b, "%s %s %d xp\n", bar.Label, strings.Repeat("▇", min(bar.Value/10, 20)), bar.Value)
			}
			b.WriteString("\n")
		case Button:
			b.WriteString(bl.Text + ": " + bl.URL + "\n\n")
		}
	}
	b.WriteString("--\n" + e.Footer + "\n")
	if e.ManageURL != "" {
		b.WriteString(e.ManageLabel + ": " + e.ManageURL + "\n")
	}
	if e.UnsubscribeURL != "" {
		b.WriteString(e.UnsubLabel + ": " + e.UnsubscribeURL + "\n")
	}
	return b.String()
}
