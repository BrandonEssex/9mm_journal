package main

import (
	"reflect"
	"testing"

	"github.com/BrandonEssex/9mm_journal/ui"
)

func TestPasted(t *testing.T) {
	keys := func(s string) (out []ui.Key) {
		for _, r := range s {
			switch r {
			case '\r':
				out = append(out, ui.Key{Name: "enter"})
			case '\t':
				out = append(out, ui.Key{Name: "tab"})
			case '\x1b':
				out = append(out, ui.Key{Name: "esc"})
			case '^':
				out = append(out, ui.Key{Name: "up"})
			default:
				out = append(out, ui.Key{Text: string(r)})
			}
		}
		return out
	}
	paste := func(s string) []ui.Key { return []ui.Key{{Text: s, Paste: true}} }
	for in, want := range map[string][]ui.Key{
		"one\r\ttwo\r":               paste("one\n\ttwo\n"),
		"\x1b[200~one\rtwo\x1b[201~": paste("one\ntwo"),
		"^one\rtwo":                  append(keys("^"), paste("one\ntwo")...),
		"milk\r":                     keys("milk\r"), // typed fast
		"a\t":                        keys("a\t"),
		" ":                          keys(" "),
		"\x1b\x1b^":                  keys("\x1b\x1b^"),
	} {
		if got := pasted(keys(in)); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: %v", in, got)
		}
	}
}
