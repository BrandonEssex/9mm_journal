package phone

import (
	"encoding/json"
	"fmt"
	"maps"
	"math/rand"
	"strings"
	"testing"

	"github.com/BrandonEssex/9mm_journal/journal"
)

const today = "2027-01-05"

type phone struct {
	t *testing.T
	*App
}

func open(t *testing.T, page string) phone {
	p := phone{t, &App{}}
	p.ask(Ask{Do: "open", Dir: t.TempDir(), Base: t.TempDir()})
	if page != "" {
		if err := p.dir.Write(today+".txt", []byte(page)); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

func inMemory(t *testing.T) phone {
	p := phone{t, &App{}}
	p.open(journal.NewMem(), journal.NewMem())
	return p
}

func (p phone) ask(q Ask) Answer {
	p.t.Helper()
	b, _ := json.Marshal(q)
	var a Answer
	if err := json.Unmarshal(p.Call(b), &a); err != nil {
		p.t.Fatal(err)
	}
	if a.Error != "" {
		p.t.Fatalf("%s: %s", q.Do, a.Error)
	}
	return a
}

func (p phone) page() string { b, _ := p.dir.Read(today + ".txt"); return string(b) }

func (p phone) line(words string) *Ref {
	p.t.Helper()
	for _, l := range p.ask(Ask{Do: "day", Date: today}).Days[0].Lines {
		if l.Text == words {
			return &l.Ref
		}
	}
	p.t.Fatalf("no line %q on %q", words, p.page())
	return nil
}

func (p phone) is(want string) {
	p.t.Helper()
	if got := p.page(); got != want {
		p.t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestLines(t *testing.T) {
	p := open(t, "")
	p.ask(Ask{Do: "add", Date: today, Text: "plan the kitchen"})
	p.ask(Ask{Do: "add", Date: today, Text: "o 2:00 dentist"})
	kid := p.ask(Ask{Do: "add", Ref: p.line("plan the kitchen"), Text: "- not typed", Mark: "task"}).Ref
	next := p.ask(Ask{Do: "add", Ref: kid, By: 1, Text: "ask Sam", Mark: "waiting"}).Ref
	p.is("• plan the kitchen\n  • - not typed\n  ~ ask Sam\n○ 2:00 dentist\n")
	d := p.ask(Ask{Do: "day", Date: today}).Days[0]
	if d.Lines[0].Kids != 2 || d.Lines[2].Depth != 1 || d.Left != 2 {
		t.Fatalf("%+v", d)
	}
	next = p.ask(Ask{Do: "nest", Ref: next, By: 1}).Ref
	p.is("• plan the kitchen\n  • - not typed\n    ~ ask Sam\n○ 2:00 dentist\n")
	next = p.ask(Ask{Do: "words", Ref: next, Text: "ask Sam twice"}).Ref
	next = p.ask(Ask{Do: "mark", Ref: next, Mark: "note"}).Ref
	next = p.ask(Ask{Do: "nest", Ref: next, By: -1}).Ref
	p.ask(Ask{Do: "slide", Ref: next, By: -1})
	p.is("• plan the kitchen\n  – ask Sam twice\n  • - not typed\n○ 2:00 dentist\n")
	if got := p.ask(Ask{Do: "text", Ref: p.line("plan the kitchen")}).Text; got != "- [ ] plan the kitchen\n  - ask Sam twice\n  - [ ] - not typed\n" {
		t.Fatal(got)
	}
	r := p.ask(Ask{Do: "toggle", Ref: p.line("- not typed")}).Ref
	if r.Raw != "  x - not typed" {
		t.Fatal(r)
	}
	p.ask(Ask{Do: "move", Ref: p.line("plan the kitchen"), Date: "2027-01-07"})
	p.is("> plan the kitchen\n  > ask Sam twice\n  x - not typed\n○ 2:00 dentist\n")
	for range 11 {
		p.ask(Ask{Do: "undo"})
	}
	if a := p.ask(Ask{Do: "undo"}); a.Undo || p.page() != "" {
		t.Fatalf("%v %q", a.Undo, p.page())
	}
}

func TestChanged(t *testing.T) {
	p := open(t, "• a\n")
	r := p.line("a")
	p.ask(Ask{Do: "words", Ref: r, Text: "b"})
	var a Answer
	b, _ := json.Marshal(Ask{Do: "words", Ref: r, Text: "c"})
	json.Unmarshal(p.Call(b), &a)
	if a.Error != "changed" {
		t.Fatalf("%+v", a)
	}
	p.is("• b\n")
}

// folder is the shared folder, with the terminal app writing in it too.
type folder struct{ *journal.Mem }

func (f folder) sync(p phone) {
	files := map[string]string{}
	for n, b := range f.Files {
		files[n] = string(b)
	}
	out := p.ask(Ask{Do: "merge", Files: files}).Files
	for n, s := range out {
		f.Files[n] = []byte(s)
	}
	p.ask(Ask{Do: "merged", Files: out})
}

func TestShare(t *testing.T) {
	p := open(t, "• a\n")
	mac := folder{journal.NewMem()}
	mac.Files["2027-01-04.txt"] = []byte("x old\n")
	mac.Files["notes.md"] = []byte("not ours")
	mac.sync(p)
	if string(mac.Files[today+".txt"]) != "• a\n" || string(mac.Files["2027-01-04.txt"]) != "x old\n" {
		t.Fatal(mac.Files)
	}
	mac.Files[today+".txt"] = []byte("• a\n• from the mac\n")
	p.ask(Ask{Do: "toggle", Ref: p.line("a")})
	mac.sync(p)
	p.is("x a\n• from the mac\n")
	if string(mac.Files[today+".txt"]) != p.page() {
		t.Fatal(mac.Files)
	}
	// cleared on the mac, where the file goes away
	delete(mac.Files, today+".txt")
	mac.sync(p)
	p.is("")
	if b, _ := p.base.Read("cleared-" + today + ".txt"); string(b) != "x a\n• from the mac\n" {
		t.Fatalf("%q", b)
	}
	// cleared on the phone
	p.ask(Ask{Do: "add", Date: today, Text: "b"})
	mac.sync(p)
	p.ask(Ask{Do: "drop", Ref: p.line("b")})
	mac.sync(p)
	mac.sync(p)
	if p.is(""); len(mac.Files[today+".txt"]) != 0 {
		t.Fatal(mac.Files)
	}
	// a folder that hasn't arrived takes nothing away
	p.ask(Ask{Do: "add", Date: today, Text: "c"})
	mac.sync(p)
	empty := folder{journal.NewMem()}
	empty.sync(p)
	p.is("• c\n")
	if string(empty.Files["2027-01-04.txt"]) != "x old\n" {
		t.Fatal(empty.Files)
	}
	a := p.ask(Ask{Do: "merge", Files: map[string]string{"2027-01-04.txt": "x old\n"}, Coming: []string{today + ".txt"}})
	delete(a.Files, ".letgo") // what was cleared on the phone can still be found
	if p.is("• c\n"); len(a.Files) != 0 {
		t.Fatal(a.Files)
	}
}

// Two phones and a terminal write on the same days, sharing now and then. In the end all have the same pages, with
// every word that was written.
func TestShareAtRandom(t *testing.T) {
	for seed := range int64(1500) {
		r := rand.New(rand.NewSource(seed))
		mac := folder{journal.NewMem()}
		term := &journal.Journal{Store: mac.Mem}
		ps := []phone{inMemory(t), inMemory(t)}
		wrote := []string{}
		for n := range 60 {
			day := journal.AddDays(today, r.Intn(3)-1)
			words := fmt.Sprintf("w%d", n)
			k := r.Intn(4)
			if k == 3 {
				mac.sync(ps[r.Intn(2)])
				continue
			}
			if k == 2 {
				if ls := term.Lines(day); len(ls) > 0 && r.Intn(2) == 0 {
					f := ls[r.Intn(len(ls))]
					term.Toggle(f.Ref)
					if r.Intn(3) == 0 {
						term.Roll(today)
					}
					continue
				}
				term.Add(day, journal.NewLine(journal.Task, words))
				wrote = append(wrote, words)
				continue
			}
			p := ps[k]
			ls := p.ask(Ask{Do: "day", Date: day}).Days[0].Lines
			if len(ls) == 0 || r.Intn(3) == 0 {
				p.ask(Ask{Do: "add", Date: day, Text: words})
				wrote = append(wrote, words)
				continue
			}
			l := &ls[r.Intn(len(ls))].Ref
			switch r.Intn(6) {
			case 0:
				p.ask(Ask{Do: "add", Ref: l, Text: words})
				wrote = append(wrote, words)
			case 1:
				p.ask(Ask{Do: "toggle", Ref: l})
			case 2:
				p.ask(Ask{Do: "nest", Ref: l, By: 1})
			case 3:
				p.ask(Ask{Do: "slide", Ref: l, By: 1})
			case 4:
				p.ask(Ask{Do: "roll", Today: today})
			case 5:
				p.Call([]byte(`{"do":"undo"}`)) // it's fine if the line has changed since
				wrote = nil                     // an undo may take words off for good
			}
		}
		for range 3 {
			mac.sync(ps[0])
			mac.sync(ps[1])
		}
		all := map[string]string{}
		for n, b := range mac.Files {
			all[n] = string(b)
		}
		text := strings.Join(collect(all), "\n") + "\n"
		for _, w := range wrote {
			if !strings.Contains(text, " "+w+"\n") {
				t.Fatalf("seed %d: %s is gone from\n%s", seed, w, text)
			}
		}
		for _, p := range ps {
			for n, s := range all {
				if b, _ := p.dir.Read(n); string(b) != s {
					t.Fatalf("seed %d: %s says\n%s\nand the phone\n%s", seed, n, s, b)
				}
			}
		}
	}
}

func collect(m map[string]string) []string {
	var out []string
	for v := range maps.Values(m) {
		out = append(out, v)
	}
	return out
}
