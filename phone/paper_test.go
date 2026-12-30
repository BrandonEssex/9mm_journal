package phone

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/BrandonEssex/9mm_journal/journal"
)

// page lays rows out the way a phone reads them: a character is half as wide as it's high, and lines wobble.
func rowsAt(s string) []Box {
	var out []Box
	for i, r := range strings.Split(s, "\n") {
		words := strings.TrimLeft(r, " ")
		if words == "" {
			continue
		}
		x := float64(len(r)-len(words)) * 10
		wob := float64(i%3) * 3
		// a gap of three or more is another box
		for _, w := range strings.SplitAfter(words, "   ") {
			t := strings.TrimSpace(w)
			out = append(out, Box{X: 40 + x + wob, Y: float64(i)*32 + wob, W: float64(len([]rune(t))) * 10, H: 20, Text: t})
			x += float64(len([]rune(w))) * 10
		}
	}
	return out
}

func said(ls []Line) string {
	var b strings.Builder
	for _, l := range ls {
		fmt.Fprintf(&b, "%s%s: %s\n", strings.Repeat("  ", l.Depth), l.Mark, l.Text)
	}
	return b.String()
}

func TestPaper(t *testing.T) {
	for _, c := range []struct{ name, page, want string }{
		{"a page", `Tuesday, Dec 29
•   return the library books
. plan the kitchen
    · measure the counter
      - the wall isn't square
    O 3:00 plumber
X send Ana the draft
> call the bank
~ Sam: the spare keys
3pm dentist
-----`, `plain: Tuesday, Dec 29
task: return the library books
task: plan the kitchen
  task: measure the counter
    note: the wall isn't square
  event: 3:00 plumber
done: send Ana the draft
plain: call the bank
waiting: Sam: the spare keys
event: 3pm dentist
`},
		{"no marks", "milk\neggs\n    brown ones\nx ray at 2", "task: milk\ntask: eggs\n  task: brown ones\ntask: x ray at 2\n"},
		{"a mark that wasn't read", "• milk\n  eggs\n• bread", "task: milk\ntask: eggs\ntask: bread\n"},
		{"a long line", "• ask about the one that went missing\n  before the summer\n• bread", "task: ask about the one that went missing before the summer\ntask: bread\n"},
		{"two columns", "• milk                    • bread\n• eggs                    • jam", "task: milk\n  task: bread\ntask: eggs\n  task: jam\n"},
		{"nothing", "~\n--", ""},
	} {
		if got := said(paper(rowsAt(c.page))); got != c.want {
			t.Errorf("%s: got\n%s\nwant\n%s", c.name, got, c.want)
		}
	}
	if paper(nil) != nil {
		t.Error("nothing is nothing")
	}
}

func TestEnter(t *testing.T) {
	p := open(t, "• here already\n")
	a := p.ask(Ask{Do: "enter", Date: today, Lines: []Line{
		{Depth: 1, Mark: "task", Text: " its  parent was left out "}, {Depth: 2, Mark: "note", Text: "x marks the spot"},
		{Mark: "done", Text: "paid"}, {Mark: "task", Text: "  "}, {Depth: 3, Mark: "event", Text: "2:00 plumber"},
	}})
	p.is("• here already\n• its parent was left out\n  – x marks the spot\nx paid\n  ○ 2:00 plumber\n")
	if a.Count != 4 {
		t.Error(a.Count)
	}
	p.ask(Ask{Do: "undo"})
	p.is("• here already\n")
}

func TestFirst(t *testing.T) {
	p := open(t, "Tuesday\n• a\n  – about a\n• b\n  • under b\n    – deep\n• c\n")
	r := p.ask(Ask{Do: "first", Ref: p.line("b")}).Ref
	p.is("Tuesday\n• b\n  • under b\n    – deep\n• a\n  – about a\n• c\n")
	if r.At != 1 || r.Raw != "• b" {
		t.Error(r)
	}
	p.ask(Ask{Do: "first", Ref: p.line("under b")}) // stays under b
	p.is("Tuesday\n• b\n  • under b\n    – deep\n• a\n  – about a\n• c\n")
	p.ask(Ask{Do: "first", Ref: r})
	p.is("Tuesday\n• b\n  • under b\n    – deep\n• a\n  – about a\n• c\n")
	for range 3 {
		p.ask(Ask{Do: "undo"})
	}
	p.is("Tuesday\n• a\n  – about a\n• b\n  • under b\n    – deep\n• c\n")
	if b, _ := p.dir.Read(".kept"); len(b) != 0 {
		t.Errorf("%q", b)
	}
}

// moved is a journal where a task has come along for three days.
func moved(t *testing.T) phone {
	p := inMemory(t)
	for n := 1; n <= 3; n++ {
		p.dir.Write(journal.AddDays(today, -n)+".txt", []byte("> clean the garage\n"))
	}
	p.dir.Write(today+".txt", []byte("• milk\n• clean the garage\n  ○ 2:00 truck comes\n  x sweep\n  – the door  sticks\n• bread\n"))
	return p
}

func (p phone) days(words string) int {
	for _, l := range p.ask(Ask{Do: "day", Date: today, Today: today}).Days[0].Lines {
		if l.Text == words {
			return l.Days
		}
	}
	return -1
}

func (p phone) all() string {
	names, _ := p.dir.List()
	var b strings.Builder
	for _, n := range append(names, ".kept", ".letgo") {
		s, _ := p.dir.Read(n)
		fmt.Fprintf(&b, "%s\n%s\n", n, s)
	}
	return b.String()
}

func TestThirdTime(t *testing.T) {
	p := moved(t)
	was := p.all()
	if n := p.days("clean the garage"); n != 3 {
		t.Fatal(n)
	}

	p.ask(Ask{Do: "first", Ref: p.line("clean the garage")})
	if n := p.days("clean the garage"); n != 0 {
		t.Error("it still asks", n)
	}
	if !strings.HasPrefix(p.page(), "• clean the garage\n") {
		t.Error(p.page())
	}
	p.ask(Ask{Do: "undo"})
	if p.all() != was {
		t.Errorf("first, undone: %s", p.all())
	}

	p.dir.Write(journal.ScrapFile, []byte("  kitchen\n    paint? green\n"))
	was = p.all()
	p.ask(Ask{Do: "shelve", Ref: p.line("clean the garage")})
	p.is("• milk\n> clean the garage\n  > 2:00 truck comes\n  x sweep\n  > the door  sticks\n• bread\n")
	if got := p.sheet(); got != "  kitchen\n    paint? green\n\n  clean the garage\n    2:00 truck comes\n    - the door sticks\n" {
		t.Errorf("%q", got)
	}
	if n := len(p.ask(Ask{Do: "scrap"}).Scraps); n != 2 {
		t.Error("it's one scrap of its own", n)
	}
	a := p.ask(Ask{Do: "find", Text: "garage"})
	if a.Count != 1 || a.Days[0].Date != "" || len(a.Gone) != 0 {
		t.Errorf("find has it once, on the sheet: %+v", a)
	}
	// it doesn't come along by itself
	p.j.Roll("2027-01-06")
	if b, _ := p.dir.Read("2027-01-06.txt"); strings.Contains(string(b), "garage") {
		t.Errorf("%s", b)
	}
	p.dir.Write("2027-01-06.txt", nil)
	p.dir.Write(today+".txt", []byte("• milk\n> clean the garage\n  > 2:00 truck comes\n  x sweep\n  > the door  sticks\n• bread\n"))
	p.ask(Ask{Do: "undo"})
	if p.all() != was {
		t.Errorf("shelve, undone:\n%s\nwas\n%s", p.all(), was)
	}

	// and back from the sheet, with the count starting again
	p.ask(Ask{Do: "shelve", Ref: p.line("clean the garage")})
	for _, s := range p.ask(Ask{Do: "scrap"}).Scraps {
		if strings.HasPrefix(s.Text, "clean") {
			p.ask(Ask{Do: "scraplift", Scrap: &s, Date: today})
		}
	}
	if got := p.page(); !strings.HasSuffix(got, "• bread\n• clean the garage\n  ○ 2:00 truck comes\n  – the door sticks\n") {
		t.Error(got)
	}
	if n := p.days("clean the garage"); n != 0 {
		t.Error("it asks right away", n)
	}
	if p.sheet() != "  kitchen\n    paint? green\n" {
		t.Errorf("%q", p.sheet())
	}
}

// Whatever is shelved, its words are on the sheet, nothing else on it changes, and undo puts all of it back.
func TestShelveKeepsWords(t *testing.T) {
	for _, page := range []string{
		"• a\n", "– - a dash\n", "~ Sam: keys\n", "○ no time\n", "• x ray at 2\n", "• o ring\n", "• é ü 40° 🙂\n", "• - not a note\n",
		"• a\n  • a longer one under it\n      • deeper than it needs to be\n  • b\n", "• " + strings.Repeat("long ", 60) + "\n",
		"• a\n\t– tab\n\t\t• more\n",
	} {
		p := inMemory(t)
		p.dir.Write(today+".txt", []byte(page+"• stays\n"))
		p.dir.Write(journal.ScrapFile, []byte("a\n\n\n   b  c\n"))
		was := p.all()
		d := p.ask(Ask{Do: "day", Date: today}).Days[0]
		p.ask(Ask{Do: "shelve", Ref: &d.Lines[0].Ref})
		if !strings.HasPrefix(p.sheet(), "a\n\n\n   b  c\n") {
			t.Errorf("%q moved something: %q", page, p.sheet())
		}
		if n := len(p.ask(Ask{Do: "scrap"}).Scraps); n != 4 {
			t.Errorf("%q isn't one scrap: %q", page, p.sheet())
		}
		all := p.ask(Ask{Do: "scrap"}).Scraps
		p.ask(Ask{Do: "scraplift", Scrap: &all[len(all)-1], Date: today})
		back := p.ask(Ask{Do: "day", Date: today}).Days[0].Lines[1:]
		if len(back) != len(d.Lines)-1 {
			t.Errorf("%q came back as %+v", page, back)
			continue
		}
		for i, l := range back {
			if w := d.Lines[i]; l.Mark != w.Mark || l.Text != strings.Join(strings.Fields(w.Text), " ") {
				t.Errorf("%q came back as %s %q", page, l.Mark, l.Text)
			}
		}
		p.ask(Ask{Do: "undo"})
		p.ask(Ask{Do: "undo"})
		if p.all() != was {
			t.Errorf("%q isn't back: %s", page, p.all())
		}
	}
}

func TestFinish(t *testing.T) {
	p := open(t, "• a\n~ b\n○ c\n")
	p.ask(Ask{Do: "finish", Ref: p.line("a")})
	p.ask(Ask{Do: "finish", Ref: p.line("b")})
	p.ask(Ask{Do: "finish", Ref: p.line("c")}) // an event has nothing to finish
	p.is("x a\nx b\n○ c\n")
	r := p.ask(Ask{Do: "finish", Ref: p.line("a")}).Ref
	p.is("• a\nx b\n○ c\n")
	if r.Raw != "• a" {
		t.Error(r)
	}
	for range 3 {
		p.ask(Ask{Do: "undo"})
	}
	p.is("• a\n~ b\n○ c\n")
}

func TestMonth(t *testing.T) {
	p := open(t, "• a\n")
	p.dir.Write("2027-02-01.txt", []byte("• b\n"))
	ds := p.ask(Ask{Do: "month", Date: today}).Days
	if len(ds) != 31 || ds[0].Date != "2027-01-01" || ds[4].Left != 1 || ds[30].Date != "2027-01-31" {
		t.Errorf("%d %+v", len(ds), ds)
	}
	if n := len(p.ask(Ask{Do: "month", Date: "2028-02-29"}).Days); n != 29 {
		t.Error(n)
	}
}

// The Mac takes the page along to the next day while the phone shelves a task on it. It ends up on the sheet only.
func TestShelvedWhileTheMacRolled(t *testing.T) {
	p := inMemory(t)
	page := "• clean the garage\n• milk\n"
	for _, s := range []journal.Store{p.dir, p.base} {
		s.Write(today+".txt", []byte(page))
	}
	p.ask(Ask{Do: "shelve", Ref: p.line("clean the garage")})
	a := p.ask(Ask{Do: "merge", Files: map[string]string{
		today + ".txt": "> clean the garage\n> milk\n", "2027-01-06.txt": "• clean the garage\n• milk\n",
	}})
	b, _ := p.dir.Read("2027-01-06.txt")
	t.Logf("%q %q %v", b, p.sheet(), a.Files)
	if !strings.Contains(p.sheet(), "clean the garage") || !strings.Contains(string(b), "milk") {
		t.Error("something is lost")
	}
}

// Whatever is done to a line, in whatever order, its words are still somewhere, and taking everything back gives the
// same files, byte for byte.
func TestNoWordsAreLost(t *testing.T) {
	for seed := range int64(300) {
		r := rand.New(rand.NewSource(seed))
		p := inMemory(t)
		marks := []string{"•", "•", "•", "~", "○", "–", "x"}
		n := 0
		var words []string
		for d := -4; d <= 0; d++ {
			var b strings.Builder
			for i, in := range r.Perm(6) {
				if in = min(in, i, 3); i == 0 {
					in = 0
				}
				n++
				w := fmt.Sprintf("word%d and more", n)
				words = append(words, fmt.Sprintf("word%d and", n))
				fmt.Fprintf(&b, "%s%s %s\n", strings.Repeat("  ", in), marks[r.Intn(len(marks))], w)
			}
			p.dir.Write(journal.AddDays(today, d)+".txt", []byte(b.String()))
		}
		p.ask(Ask{Do: "scrapwrite", X: 3, Y: 2, Text: "word0 and\n  a sketch"})
		words = append(words, "word0 and")
		p.j.Roll(today)
		p.undo = nil
		was, steps := p.all(), 0
		for range 25 {
			ls := p.ask(Ask{Do: "day", Date: today, Today: today}).Days[0].Lines
			q := Ask{Do: []string{"finish", "first", "shelve", "move", "drop", "enter", "scraplift", "toggle", "shelve"}[r.Intn(9)], Date: today, Today: today}
			switch q.Do {
			case "enter":
				n++
				q.Lines = []Line{{Mark: "task", Text: fmt.Sprintf("word%d and", n)}, {Depth: 1, Mark: "note", Text: "under it"}}
				words = append(words, fmt.Sprintf("word%d and", n))
			case "scraplift":
				all := p.ask(Ask{Do: "scrap"}).Scraps
				if len(all) == 0 {
					continue
				}
				q.Scrap = &all[r.Intn(len(all))]
			default:
				if len(ls) == 0 {
					continue
				}
				l := ls[r.Intn(len(ls))]
				q.Ref = &l.Ref
				if q.Do == "move" {
					q.Date = journal.AddDays(today, 1+r.Intn(3))
				}
				if (q.Do == "move" || q.Do == "shelve") && l.Mark == "done" {
					continue
				}
			}
			had := len(p.undo)
			p.ask(q)
			steps += len(p.undo) - had
			now := p.all()
			for _, w := range words {
				if !strings.Contains(now, w) {
					t.Fatalf("seed %d: %s lost %q\n%s", seed, q.Do, w, now)
				}
			}
		}
		for range steps {
			p.ask(Ask{Do: "undo"})
		}
		if p.all() != was {
			t.Fatalf("seed %d isn't back:\n%s\nwas\n%s", seed, p.all(), was)
		}
	}
}
