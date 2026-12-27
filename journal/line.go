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
)

const (
	Plain     rune = 0
	Task      rune = '•'
	Done      rune = 'x'
	Moved     rune = '>'
	Scheduled rune = '<' // written by some other bullet journals; read as moved
	Event     rune = '○'
	Note      rune = '–'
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

// ParseLine reads one line of a day's page.
func ParseLine(raw string) Line {
	body := strings.TrimLeft(raw, " \t")
	l := Line{Raw: raw, Pre: raw[:len(raw)-len(body)], Text: strings.TrimSpace(body)}
	r := []rune(body)
	if len(r) < 2 || r[1] != ' ' {
		return l
	}
	m := r[0]
	if t, ok := typed[m]; ok {
		m = t
	}
	switch m {
	case Task, Done, Moved, Scheduled, Event, Note:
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

// Gone says the line has left this page for another day.
func (l Line) Gone() bool { return l.Mark == Moved || l.Mark == Scheduled }

// A line about an o ring isn't an event.
var oRing = regexp.MustCompile(`(?i)^o rings?\b`)

// Typed reads what someone typed: "- words" is a note, "o words" an event, anything else a task. "* words" is a task
// whatever the words are.
func Typed(s string) (Line, bool) {
	s = strings.TrimSpace(Clean(s))
	mark := Task
	if oRing.MatchString(s) {
		return NewLine(Task, s), true
	}
	for _, p := range []struct {
		start string
		mark  rune
	}{{"- ", Note}, {"– ", Note}, {"o ", Event}, {"○ ", Event}, {"* ", Task}, {"• ", Task}} {
		if rest, ok := strings.CutPrefix(s, p.start); ok {
			mark, s = p.mark, strings.TrimSpace(rest)
			break
		}
	}
	if s == "" || s == "-" || s == "–" {
		return Line{}, false
	}
	return NewLine(mark, s), true
}

// Copied reads a line from a list that came from somewhere else, where "x words" is a task that's done.
func Copied(s string) (Line, bool) {
	l, ok := Typed(s)
	if rest, x := strings.CutPrefix(l.Text, "x "); ok && x && l.Mark == Task {
		l = NewLine(Done, rest)
	}
	return l, ok
}

// Editable is the line as someone would type it, the opposite of Typed.
func (l Line) Editable() string {
	mark, plain, sure := Task, "", "* "
	switch l.Mark {
	case Note:
		mark, plain, sure = Note, "- ", "– "
	case Event:
		mark, plain, sure = Event, "o ", "○ "
	}
	if t, ok := Typed(plain + l.Text); ok && t.Mark == mark && t.Text == l.Text {
		return plain + l.Text
	}
	return sure + l.Text
}

// Clean takes out control characters, so nothing in a page can steer the terminal.
func Clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\t' {
			return ' '
		}
		if unicode.IsControl(r) || r == unicode.ReplacementChar || r == '\ufeff' || (r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069) {
			return -1
		}
		return r
	}, s)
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
