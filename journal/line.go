// Package journal is the paper: a folder of plain text files, one page per day and one scrap sheet.
//
//	2027-01-05.txt   a day, one line per thing
//	scrap.txt        the scrap sheet, exactly as it looks on screen
//
// A line on a day starts with a mark: • task, x done, > moved to a later day, ○ event, – note. A line with no mark is
// kept as it is, so a page written by hand (or by another program) is safe here.
package journal

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	Plain     rune = 0
	Task      rune = '•'
	Done      rune = 'x'
	Moved     rune = '>'
	Scheduled rune = '<' // written by some other bullet journals; read as moved
	Event     rune = '○'
	Note      rune = '–'
	Waiting   rune = '~' // on someone else: it moves along like a task, but nothing counts it or asks about it
)

// Line is one line of a page. Raw is what the file says, and is written back untouched unless the line is changed here.
type Line struct {
	Raw  string
	Pre  string // leading space
	Mark rune
	Text string
}

// typed are the marks people can write from any keyboard.
var typed = map[rune]rune{'*': Task, '-': Note, 'o': Event, 'X': Done}

// cp1252 is what 0x80 to 0x9f are in Windows-1252. The rest of it is the same as Unicode.
var cp1252 = []rune("€\u0081‚ƒ„…†‡ˆ‰Š‹Œ\u008dŽ\u008f\u0090‘’“”•–—˜™š›œ\u009džŸ")

// decode reads a line that isn't UTF-8 the way older Windows programs wrote it, so its letters aren't lost.
func decode(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	out := make([]rune, len(s))
	for i := range len(s) {
		out[i] = rune(s[i])
		if s[i] >= 0x80 && s[i] < 0xa0 {
			out[i] = cp1252[s[i]-0x80]
		}
	}
	return string(out)
}

// ParseLine reads one line of a day's page.
func ParseLine(raw string) Line {
	text := decode(raw)
	body := strings.TrimLeft(text, " \t")
	l := Line{Raw: raw, Pre: text[:len(text)-len(body)], Text: strings.TrimSpace(body)}
	r := []rune(body)
	if len(r) < 2 || r[1] != ' ' {
		return l
	}
	m := r[0]
	if t, ok := typed[m]; ok {
		m = t
	}
	switch m {
	case Task, Done, Moved, Scheduled, Event, Note, Waiting:
		l.Mark, l.Text = m, strings.TrimSpace(string(r[2:]))
	}
	return l
}

// NewLine makes a line with a mark.
func NewLine(mark rune, text string) Line {
	l := Line{Mark: mark, Text: Clean(text)}
	return l.with()
}

func (l Line) with() Line {
	if l.Mark == Plain {
		l.Raw = l.Pre + l.Text
	} else {
		l.Raw = l.Pre + string(l.Mark) + " " + l.Text
	}
	return l
}

// Set gives the line another mark and other words.
func (l Line) Set(mark rune, text string) Line {
	l.Mark, l.Text = mark, Clean(text)
	return l.with()
}

// Open says the line follows along to the next day.
func (l Line) Open() bool { return l.Mark == Task || l.Mark == Waiting }

// Gone says the line has left this page for another day.
func (l Line) Gone() bool { return l.Mark == Moved || l.Mark == Scheduled }

// A line about an o ring isn't an event, and one about an x ray isn't done.
var (
	oRing = regexp.MustCompile(`(?i)^o rings?\b`)
	xRay  = regexp.MustCompile(`(?i)^x rays?\b`)
)

// boxRE is a task in a Markdown list, "- [ ] words" or "1. [x] words".
var boxRE = regexp.MustCompile(`^(?:[-*+]|\d+[.)])\s+\[([ xX])\]\s+(\S.*)$`)

// timeRE is a time of day with words after it: "2:00 dentist", "3pm call Ana", "14:30-15:00 standup".
var timeRE = regexp.MustCompile(`(?i)^(?:(?:[01]?\d|2[0-3]):[0-5]\d|(?:1[0-2]|0?[1-9])(?: ?[-–] ?(?:1[0-2]|0?[1-9]))? ?[ap]m\b)(?: ?[ap]m\b)?` +
	`(?: ?[-–] ?\d{1,2}(?::[0-5]\d)?(?: ?[ap]m\b)?)?,? +\S`)

// Typed reads what someone typed: "- words" is a note, "o words" or words after a time an event, "~ words" something to
// wait for, anything else a task. "* words" is a task whatever the words are.
func Typed(s string) (Line, bool) {
	s = strings.TrimSpace(Clean(s))
	mark := Task
	if oRing.MatchString(s) {
		return NewLine(Task, s), true
	}
	if m := boxRE.FindStringSubmatch(s); m != nil {
		if m[1] != " " {
			mark = Done
		}
		return NewLine(mark, m[2]), true
	}
	plain := true
	for _, p := range []struct {
		start string
		mark  rune
	}{{"- ", Note}, {"– ", Note}, {"o ", Event}, {"○ ", Event}, {"* ", Task}, {"• ", Task}, {"~ ", Waiting}} {
		if rest, ok := strings.CutPrefix(s, p.start); ok {
			mark, s, plain = p.mark, strings.TrimSpace(rest), false
			break
		}
	}
	if s == "" || s == "-" || s == "–" {
		return Line{}, false
	}
	if plain && timeRE.MatchString(s) {
		mark = Event
	}
	return NewLine(mark, s), true
}

// bulletRE is a bullet from a program that has its own, like the "o" and a tab that Word copies.
var bulletRE = regexp.MustCompile(`^\s*(?:[•o§\x{f0b7}\x{f0a7}]\t|[◦▪▫‣⁃·●■]\s)\s*(\S.*)$`)

// Copied reads a line from a list that came from somewhere else, where "x words" is a task that's done.
func Copied(s string) (Line, bool) {
	if m := bulletRE.FindStringSubmatch(s); m != nil {
		s = "* " + m[1]
	}
	l, ok := Typed(s)
	s = strings.TrimSpace(Clean(s))
	if rest, x := strings.CutPrefix(s, "x "); ok && x && !xRay.MatchString(s) {
		l, ok = Typed("* " + strings.TrimSpace(rest))
		return NewLine(Done, l.Text), ok
	}
	return l, ok
}

// Editable is the line as someone would type it, the opposite of Typed.
func (l Line) Editable() string {
	l.Text = Clean(l.Text)
	mark, starts := Task, []string{"", "* ", "• "}
	switch l.Mark {
	case Note:
		mark, starts = Note, []string{"- ", "– "}
	case Event:
		mark, starts = Event, []string{"o ", "○ "}
	case Waiting:
		mark, starts = Waiting, []string{"~ "}
	}
	for _, s := range starts {
		if t, ok := Typed(s + l.Text); ok && t.Mark == mark && t.Text == l.Text {
			return s + l.Text
		}
	}
	return starts[len(starts)-1] + l.Text
}

// Clean takes out control characters, so nothing in a page can steer the terminal.
func Clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\t' {
			return ' '
		}
		if unicode.IsControl(r) || r == '\ufeff' || (r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069) {
			return -1
		}
		return r
	}, decode(s))
}

var projectRE = regexp.MustCompile(`(?:^|\s)\+(\p{L}[\p{L}\p{N}_-]*)`)

// Projects are the +words on a line, lower case, without the plus.
func Projects(text string) []string {
	var out []string
	// one match can end where the next begins, so step through by hand
	for {
		m := projectRE.FindStringSubmatchIndex(text)
		if m == nil {
			return out
		}
		out = append(out, strings.ToLower(strings.TrimRight(text[m[2]:m[3]], "-_")))
		text = text[m[3]:]
	}
}

// In says whether a line belongs to a project.
func In(text, project string) bool {
	for _, p := range Projects(text) {
		if p == strings.ToLower(project) {
			return true
		}
	}
	return false
}
