package phone

import (
	"math/rand"
	"sort"
	"strings"
	"testing"

	"github.com/BrandonEssex/9mm_journal/journal"
)

func (p phone) sheet() string {
	b, _ := p.dir.Read(journal.ScrapFile)
	return string(b)
}

func TestScrap(t *testing.T) {
	p := inMemory(t)
	if a := p.ask(Ask{Do: "scrap"}); a.Error != "" || len(a.Scraps) != 0 {
		t.Fatal(a)
	}
	a := p.ask(Ask{Do: "scrapwrite", X: 2, Y: 1, Text: "kitchen\n  tile:  40 sq ft\n\n  green one? "})
	want := "\n  kitchen\n    tile: 40 sq ft\n    green one?\n"
	if p.sheet() != want || len(a.Scraps) != 1 || a.Scraps[0] != (Scrap{2, 1, "kitchen\n  tile: 40 sq ft\n  green one?"}) {
		t.Fatalf("%q %+v", p.sheet(), a)
	}
	one := a.Scraps[0]
	// the next one lands beside it, not on it
	a = p.ask(Ask{Do: "scrapwrite", X: 4, Y: 2, Text: "who can lift a stove"})
	two := a.Scraps[0]
	all := p.ask(Ask{Do: "scrap"}).Scraps
	if len(all) != 2 {
		t.Fatalf("%+v\n%s", all, p.sheet())
	}
	a = p.ask(Ask{Do: "scrapmove", Scrap: &one, X: 0, Y: 12})
	if a.Error != "" || a.Scraps[0] != (Scrap{0, 12, one.Text}) {
		t.Fatalf("%+v\n%s", a, p.sheet())
	}
	if _, err := p.answer(Ask{Do: "scrapmove", Scrap: &one, X: 0, Y: 0}); err != journal.ErrChanged {
		t.Error("it isn't there any more", err)
	}
	one = a.Scraps[0]
	p.ask(Ask{Do: "scraplift", Scrap: &one, Date: today})
	if got := p.page(); got != "• kitchen\n  • tile: 40 sq ft\n  • green one?\n" {
		t.Errorf("%q", got)
	}
	p.ask(Ask{Do: "scrapwrite", Scrap: &two, X: two.X, Y: two.Y})
	if p.sheet() != "" {
		t.Errorf("%q", p.sheet())
	}
	p.ask(Ask{Do: "undo"})
	p.ask(Ask{Do: "undo"})
	if all := p.ask(Ask{Do: "scrap"}).Scraps; len(all) != 2 || p.page() != "" {
		t.Errorf("%+v %q", all, p.page())
	}
}

// Whatever is written and moved, every scrap keeps its words and stays one scrap.
func TestScrapsStayApart(t *testing.T) {
	words := []string{"a", "stove", "who can lift it?", "12 x 40", "+kitchen", "é ü 40°", "a long line about the drain"}
	for seed := range 300 {
		r := rand.New(rand.NewSource(int64(seed)))
		p := inMemory(t)
		var have []Scrap
		for range 25 {
			i := 0
			if len(have) > 0 {
				i = r.Intn(len(have))
			}
			x, y := r.Intn(40), r.Intn(20)
			switch {
			case len(have) < 3 || r.Intn(3) == 0:
				var rows []string
				for range 1 + r.Intn(3) {
					rows = append(rows, strings.Repeat(" ", r.Intn(12))+words[r.Intn(len(words))])
				}
				have = append(have, p.ask(Ask{Do: "scrapwrite", X: x, Y: y, Text: strings.Join(rows, "\n")}).Scraps[0])
			default:
				a := p.ask(Ask{Do: "scrapmove", Scrap: &have[i], X: x, Y: y})
				if a.Error != "" || a.Scraps[0].Text != have[i].Text {
					t.Fatalf("%d: %+v\n%s", seed, a, p.sheet())
				}
				have[i] = a.Scraps[0]
			}
			got := p.ask(Ask{Do: "scrap"}).Scraps
			by := func(s []Scrap) []Scrap {
				s = append([]Scrap{}, s...)
				sort.Slice(s, func(a, b int) bool { return s[a].Y*1000+s[a].X < s[b].Y*1000+s[b].X })
				return s
			}
			g, h := by(got), by(have)
			for k := range h {
				if len(g) != len(h) || g[k] != h[k] {
					t.Fatalf("%d:\n%+v\n%+v\n%s", seed, g, h, p.sheet())
				}
			}
		}
	}
}

func TestSearch(t *testing.T) {
	p := open(t, "• tile +kitchen\n• milk\n> call Sam +kitchen\n")
	p.ask(Ask{Do: "add", Date: "2027-01-06", Text: "3pm plumber +Kitchen"})
	if a := p.ask(Ask{Do: "find"}); len(a.Projects) != 1 || a.Projects[0] != "kitchen" {
		t.Errorf("%+v", a)
	}
	a := p.ask(Ask{Do: "find", Text: "+kitchen"})
	if len(a.Days) != 2 || a.Days[0].Date != "2027-01-06" || a.Days[0].Lines[0].Mark != "event" || len(a.Days[1].Lines) != 1 {
		t.Errorf("%+v", a)
	}
	if a := p.ask(Ask{Do: "find", Text: "MIL"}); len(a.Days) != 1 || a.Days[0].Lines[0].Text != "milk" {
		t.Errorf("%+v", a)
	}
}
