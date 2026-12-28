package main

import (
	"strings"

	"github.com/BrandonEssex/9mm_journal/ui"
)

// pasted finds what was pasted among keys that came all at once. On Windows a paste comes as key presses, where Tab and
// Enter would do what those keys do.
func pasted(keys []ui.Key) []ui.Key {
	var out []ui.Key
	for i := 0; i < len(keys); {
		var b strings.Builder
		n := i
		for ; n < len(keys); n++ {
			k := keys[n]
			switch {
			case k.Name == "enter":
				b.WriteByte('\n')
			case k.Name == "tab":
				b.WriteByte('\t')
			case k.Name == "ctrl+j":
				if !strings.HasSuffix(b.String(), "\n") {
					b.WriteByte('\n')
				}
			case k.Name == "":
				b.WriteString(k.Text)
			case k.Name == "esc" && bracket(keys[n+1:]): // the marks around a paste
				n += len("[200~")
			default:
				goto end
			}
		}
	end:
		if s := b.String(); n-i > 3 && strings.ContainsAny(strings.TrimRight(s, "\n"), "\n\t") {
			out = append(out, ui.Key{Text: s, Paste: true})
		} else if n > i {
			for _, k := range keys[i:n] {
				out = append(out, k)
			}
		}
		if n < len(keys) {
			out = append(out, keys[n])
		}
		i = n + 1
	}
	return out
}

// bracket says these keys spell the rest of the mark at the start or the end of a paste.
func bracket(keys []ui.Key) bool {
	s := ""
	for _, k := range keys[:min(len(keys), 5)] {
		s += k.Text
	}
	return s == "[200~" || s == "[201~"
}
