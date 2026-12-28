package phone

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/BrandonEssex/9mm_journal/journal"
)

// Chore is a line that comes back.
type Chore struct {
	When string `json:"when"` // the way it's written in every.txt
	Raw  string `json:"raw"`  // the words as they are there: "o 10:00 market"
	Mark string `json:"mark"`
	Text string `json:"text"`
	Said string `json:"said"` // "every Monday"
}

// chore reads, adds or takes away what comes back.
func (a *App) chore(q Ask) (*Answer, error) {
	var u journal.Undo
	var err error
	if q.Do == "said" { // when this is, in words
		c, ok := journal.ParseChore(q.When + " x")
		if !ok {
			return nil, nil
		}
		return &Answer{Text: c.Said()}, nil
	}
	if q.Do != "chores" {
		l, ok := read(q)
		if q.Do == "unchore" {
			l, ok = journal.Line{Text: strings.TrimSpace(q.Text)}, true
		} else {
			l.Text = l.Editable() // every.txt keeps it the way someone would type it
		}
		c, fine := journal.ParseChore(q.When + " " + l.Text)
		if !ok || !fine {
			return nil, nil
		}
		if q.Do == "unchore" {
			u, err = a.j.DropChore(c)
		} else {
			u, err = a.j.AddChore(c, q.Today)
		}
		if err != nil {
			return nil, err
		}
		a.did(u)
	}
	out := &Answer{Chores: []Chore{}}
	cs, err := a.j.Chores()
	for _, c := range cs {
		l, _ := journal.Typed(c.Words)
		out.Chores = append(out.Chores, Chore{c.When, c.Words, markName(l.Mark), l.Text, c.Said()})
	}
	return out, err
}

// Glance is one day for the Lock Screen: how much is left, what comes first, and the events by the minute they start.
type Glance struct {
	Date   string `json:"date"`
	Left   int    `json:"left"`
	First  string `json:"first"`
	Events []At   `json:"events"`
}

// At is an event and the minute of the day it starts.
type At struct {
	Minute int    `json:"minute"`
	Text   string `json:"text"`
}

// glance is this day and the ones after it, so the Lock Screen can turn the page by itself.
func (a *App) glance(today string, days int) []Glance {
	var out []Glance
	for n, ls := range a.j.Ahead(today, days) {
		g := Glance{Date: journal.AddDays(today, n), Events: []At{}}
		for _, l := range ls {
			switch l.Mark {
			case journal.Task:
				if g.Left++; g.Left == 1 {
					g.First = journal.Clean(l.Text)
				}
			case journal.Event:
				if m, ok := minute(l.Text); ok {
					g.Events = append(g.Events, At{m, journal.Clean(l.Text)})
				}
			}
		}
		out = append(out, g)
	}
	return out
}

var clockRE = regexp.MustCompile(`(?i)^(\d{1,2})(?::([0-5]\d))?(?: ?[-–] ?\d{1,2}(?::[0-5]\d)?)? ?([ap]m\b)?`)

// minute reads the time in front of an event. "2:00" with nothing said is the afternoon, and "9:00" the morning.
func minute(text string) (int, bool) {
	m := clockRE.FindStringSubmatch(text)
	if m == nil || m[2] == "" && m[3] == "" {
		return 0, false
	}
	h, _ := strconv.Atoi(m[1])
	min, _ := strconv.Atoi(m[2])
	switch half := strings.ToLower(m[3]); {
	case half == "pm" && h < 12, half == "" && h < 7 && len(m[1]) == 1:
		h += 12
	case half == "am" && h == 12:
		h = 0
	}
	return h*60 + min, h < 24
}
