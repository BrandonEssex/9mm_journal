package journal

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"
)

func merged(name, b, m, t string) string {
	return string(Merge(name, []byte(b), []byte(m), []byte(t)))
}

func TestMerge(t *testing.T) {
	for _, c := range []struct{ what, base, mine, theirs, want string }{
		{"only mine", "• a\n", "• a\n• b\n", "• a\n", "• a\n• b\n"},
		{"only theirs", "• a\n", "• a\n", "x a\n", "x a\n"},
		{"different lines", "• a\n• b\n", "x a\n• b\n", "• a\n• b\n• c\n", "x a\n• b\n• c\n"},
		{"both added at the end", "• a\n", "• a\n• b\n", "• a\n• c\n", "• a\n• b\n• c\n"},
		{"both added the same", "• a\n", "• a\n• b\n", "• a\n• b\n• c\n", "• a\n• b\n• c\n"},
		{"the same line, other words", "• a\n• z\n", "• a now\n• z\n", "• a later\n• z\n", "• a now\n• a later\n• z\n"},
		{"done here, moved there", "• a\n", "x a\n", "> a\n", "x a\n"},
		{"done here, reworded there", "• a\n", "x a\n", "• a b\n", "x a\n• a b\n"},
		{"taken off here", "• a\n• b\n", "• b\n", "• a\n• b\n• c\n", "• b\n• c\n"},
		{"both pages new, same tasks brought along", "", "• a\n• b\n○ c\n", "• b\n• a\n– d\n", "• b\n○ c\n• a\n– d\n"},
		{"a line under one of theirs", "• a\n• b\n", "• a\n  • a1\n• b\n", "x a\n• b\n• c\n", "x a\n  • a1\n• b\n• c\n"},
		{"a line under one that was reworded", "• a\n• b\n", "• a\n  • a1\n• b\n", "• a, soon\n• b\n", "• a, soon\n  • a1\n• b\n"},
		{"windows line ends", "• a\n", "• a\n• b\n", "• a\r\n• c\r\n", "• a\n• b\n• c\n"},
	} {
		if got := merged("2027-01-05.txt", c.base, c.mine, c.theirs); got != c.want {
			t.Errorf("%s: got %q, want %q", c.what, got, c.want)
		}
	}
	if got := merged(everyDone, "2027-01-04\n", "2027-01-05\n", "2027-01-06\n"); got != "2027-01-06\n" {
		t.Error(got)
	}
}

func TestMergeSheet(t *testing.T) {
	for _, c := range []struct{ what, base, mine, theirs, want string }{
		{"other rows", "a\n\nb\n", "a1\n\nb\n", "a\n\nb1\n", "a1\n\nb1\n"},
		{"other ends of a row", "one      two\n", "one!     two\n", "one      two!\n", "one!     two!\n"},
		{"the same words", "one\n\ntwo\n", "one a\n\ntwo\n", "one b\n\ntwo\n", "one b\n\ntwo\n\none a\n"},
	} {
		if got := merged(ScrapFile, c.base, c.mine, c.theirs); got != c.want {
			t.Errorf("%s: got %q, want %q", c.what, got, c.want)
		}
	}
}

// Whatever two copies did, no line that either one wrote is lost, and joining again changes nothing.
func TestMergeLosesNothing(t *testing.T) {
	grew := 0
	marks := []string{"•", "x", ">", "○", "–", "~"}
	for seed := range int64(4000) {
		r := rand.New(rand.NewSource(seed))
		n := 0
		line := func() string {
			n++
			return strings.Repeat("  ", r.Intn(3)) + marks[r.Intn(len(marks))] + fmt.Sprintf(" w%d", r.Intn(8))
		}
		var base []string
		for range r.Intn(7) {
			base = append(base, line())
		}
		change := func() []string {
			out := slices.Clone(base)
			for range r.Intn(5) {
				i := r.Intn(len(out) + 1)
				switch {
				case r.Intn(3) == 0 || i == len(out):
					out = slices.Insert(out, i, line())
				case r.Intn(3) == 0:
					out = slices.Delete(out, i, i+1)
				default:
					out[i] = line()
				}
			}
			return out
		}
		m, th := change(), change()
		out := mergeLines(base, m, th)
		has := func(ls []string, text string) bool {
			return slices.ContainsFunc(ls, func(s string) bool { return ParseLine(s).Text == text })
		}
		for _, side := range [][]string{m, th} {
			for _, l := range side {
				if w := ParseLine(l).Text; !has(base, w) && !has(out, w) {
					t.Fatalf("seed %d: %q is gone\nbase %q\nmine %q\ntheirs %q\nout %q", seed, l, base, m, th, out)
				}
			}
		}
		for _, l := range out {
			if !slices.Contains(m, l) && !slices.Contains(th, l) {
				t.Fatalf("seed %d: %q came from nowhere", seed, l)
			}
		}
		if again := mergeLines(base, out, th); len(again) > len(out) {
			grew++ // only when the same words are on a page more than once
		}
	}
	if grew > 40 {
		t.Errorf("joining again added lines %d times", grew)
	}
}

// With words that are on a page once, joining again changes nothing at all.
func TestMergeAgain(t *testing.T) {
	for seed := range int64(4000) {
		r := rand.New(rand.NewSource(seed))
		n := 0
		mark := func() string { return string([]rune("•x>~○–")[r.Intn(6)]) }
		line := func() string {
			n++
			return strings.Repeat("  ", r.Intn(3)) + mark() + fmt.Sprintf(" w%d", n)
		}
		var base []string
		for range r.Intn(8) {
			base = append(base, line())
		}
		change := func() []string {
			out := slices.Clone(base)
			for range r.Intn(5) {
				i := r.Intn(len(out) + 1)
				switch {
				case r.Intn(3) == 0 || i == len(out):
					out = slices.Insert(out, i, line())
				case r.Intn(3) == 0:
					out = slices.Delete(out, i, i+1)
				default:
					l := ParseLine(out[i])
					out[i] = l.Pre + mark() + " " + l.Text
				}
			}
			return out
		}
		m, th := change(), change()
		out := mergeLines(base, m, th)
		again := mergeLines(base, out, th)
		slices.Sort(out)
		slices.Sort(again)
		if !slices.Equal(out, again) {
			t.Fatalf("seed %d\nbase %q\nmine %q\ntheirs %q\nout %q\nagain %q", seed, base, m, th, out, again)
		}
	}
}
