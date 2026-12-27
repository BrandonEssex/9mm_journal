package ui

import (
	"strings"

	"github.com/mattn/go-runewidth"

	"github.com/BrandonEssex/9mm_journal/journal"
)

// The terminal's own 16 colors, so 9mm looks like the rest of someone's setup.
const (
	dim    = "90"
	bold   = "1"
	red    = "31"
	yellow = "33"
	cyan   = "36"
	invert = "7"
)

// Plain turns color off (NO_COLOR).
var Plain bool

func paint(code, s string) string {
	if s == "" || code == "" || Plain && code != invert {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

func width(s string) int { return runewidth.StringWidth(s) }

// wrap breaks words onto lines no wider than w.
func wrap(s string, w int) []string {
	if w < 4 {
		w = 4
	}
	var out []string
	line := ""
	for _, word := range strings.Fields(s) {
		for {
			gap := ""
			if line != "" {
				gap = " "
			}
			if len(line)+len(gap)+len(word) <= w || len(word) < 8*w && width(line+gap+word) <= w {
				line += gap + word
				break
			}
			if line != "" {
				out = append(out, line)
				line = ""
				continue
			}
			head, used := "", 0
			for i, r := range word {
				if used += runewidth.RuneWidth(r); used > w && i > 0 {
					head = word[:i]
					break
				}
			}
			if head == "" {
				head = word
			}
			out = append(out, head)
			if word = word[len(head):]; word == "" {
				break
			}
		}
	}
	return append(out, line)
}

// words colors a line, with its +projects picked out.
func words(s, base, project string) string {
	parts := strings.Split(s, " ")
	for i, p := range parts {
		if strings.HasPrefix(p, "+") && len(journal.Projects(p)) > 0 {
			parts[i] = paint(project, p)
		} else {
			parts[i] = paint(base, p)
		}
	}
	return strings.Join(parts, paint(base, " "))
}

func fit(s string, w int) string {
	if w < 1 {
		return ""
	}
	return runewidth.Truncate(s, w, "…")
}
