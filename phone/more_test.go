package phone

import "testing"

func TestChores(t *testing.T) {
	p := inMemory(t)
	// d1 is a Tuesday
	a := p.ask(Ask{Do: "chore", Text: "take out the trash", When: "tue,fri", Today: d1})
	if len(a.Chores) != 1 || a.Chores[0].Said != "every Tuesday and Friday" || p.file(d1+".txt") != "• take out the trash\n" {
		t.Fatalf("%+v and %q", a.Chores, p.file(d1+".txt"))
	}
	p.ask(Ask{Do: "chore", Text: "10:00 market", When: "sun", Today: d1})
	p.ask(Ask{Do: "chore", Text: "journal", Mark: "note", When: "day", Today: d1})
	for i, want := range []string{"every Tuesday and Friday", "every Sunday", "every day"} {
		if got := p.ask(Ask{Do: "chores"}).Chores[i].Said; got != want {
			t.Errorf("%q, not %q", got, want)
		}
	}
	if got := p.file("every.txt"); got != "tue,fri take out the trash\nsun o 10:00 market\nday - journal\n" {
		t.Errorf("%q", got)
	}
	c := p.ask(Ask{Do: "chores"}).Chores[0]
	if a := p.ask(Ask{Do: "unchore", When: c.When, Text: c.Raw}); len(a.Chores) != 2 {
		t.Errorf("%+v", a.Chores)
	}
	p.ask(Ask{Do: "undo"})
	if a := p.ask(Ask{Do: "chores"}); len(a.Chores) != 3 {
		t.Errorf("undo: %+v", a.Chores)
	}
	for when, said := range map[string]string{"1": "the 1st of every month", "22": "the 22nd of every month", "11": "the 11th of every month",
		"31": "the last day of every month", "4/15": "every April 15", "weekday": "every weekday"} {
		p.ask(Ask{Do: "unchore", When: when, Text: "x"}.but("chore", "stretch"))
		cs := p.ask(Ask{Do: "chores"}).Chores
		if got := cs[len(cs)-1].Said; got != said {
			t.Errorf("%s is %q, not %q", when, got, said)
		}
	}
}

func (q Ask) but(do, text string) Ask { q.Do, q.Text, q.Today = do, text, d1; return q }

func TestKeepOrLetGo(t *testing.T) {
	p := inMemory(t)
	p.ask(Ask{Do: "add", Date: "2027-01-02", Text: "clean the garage"})
	days := func() int {
		d := p.ask(Ask{Do: "day", Date: d1, Today: d1}).Days[0]
		return d.Lines[0].Days
	}
	for _, d := range []string{"2027-01-03", "2027-01-04", d1} {
		if d == d1 && p.ask(Ask{Do: "day", Date: "2027-01-04", Today: "2027-01-04"}).Days[0].Lines[0].Days != 0 {
			t.Error("two days is too soon to ask")
		}
		p.ask(Ask{Do: "roll", Today: d})
	}
	if days() != 3 {
		t.Fatalf("%d days", days())
	}
	p.ask(Ask{Do: "keep", Date: d1, Text: "clean the garage"})
	if days() != 0 {
		t.Error("it was kept")
	}
	p.ask(Ask{Do: "undo"})
	if days() != 3 {
		t.Error("undo asks again")
	}
}

func TestFindsScrapAndDeleted(t *testing.T) {
	p := inMemory(t)
	p.dir.Write("scrap.txt", []byte("\n   green paint?\n"))
	p.ask(Ask{Do: "add", Date: d1, Text: "buy paint +hall"})
	p.ask(Ask{Do: "add", Date: d1, Text: "paint the fence"})
	l := p.ask(Ask{Do: "day", Date: d1}).Days[0].Lines[1]
	p.ask(Ask{Do: "drop", Ref: &l.Ref})
	a := p.ask(Ask{Do: "find", Text: "paint", Today: d1})
	if len(a.Days) != 2 || a.Days[1].Date != "" || a.Days[1].Lines[0].Text != "green paint?" || a.Days[1].Lines[0].Ref.At != 1 {
		t.Errorf("%+v", a.Days)
	}
	if len(a.Gone) != 1 || a.Gone[0].Text != "paint the fence" || a.Gone[0].Ref.Date != d1 {
		t.Errorf("%+v", a.Gone)
	}
	p.ask(Ask{Do: "add", Date: d2, Text: "paint the fence"})
	if a := p.ask(Ask{Do: "find", Text: "paint", Today: d1}); len(a.Gone) != 0 {
		t.Errorf("it's back, so it isn't deleted: %+v", a.Gone)
	}
	p.dir.Write("scrap.txt", []byte("roof +shed\n"))
	p.dir.Write("2026-01-01.txt", []byte("x a +boat\n"))
	if ps := p.ask(Ask{Do: "find", Today: d1}).Projects; len(ps) != 3 || ps[2] != "boat" {
		t.Errorf("%v", ps)
	}
}

func TestGlance(t *testing.T) {
	p := inMemory(t)
	p.dir.Write(d1+".txt", []byte("○ 2:00 dentist\n• call Ana\nx milk\n○ party\n○ 9:30am standup\n• b\n"))
	p.dir.Write(d2+".txt", []byte("• c\n"))
	p.dir.Write("every.txt", []byte("thu bins\n"))
	was := p.file(d2 + ".txt")
	g := p.ask(Ask{Do: "glance", Today: d1}).Glance
	if len(g) != 7 || g[0].Left != 2 || g[0].First != "call Ana" || len(g[0].Events) != 2 || g[0].Events[0].Minute != 14*60 || g[0].Events[1].Minute != 9*60+30 {
		t.Errorf("%+v", g[0])
	}
	if g[1].Left != 3 || g[1].First != "call Ana" || g[2].Left != 4 {
		t.Errorf("%+v and %+v", g[1], g[2])
	}
	if p.file(d2+".txt") != was {
		t.Error("looking writes nothing")
	}
	for s, want := range map[string]int{"14:30-15:00 x": 870, "3pm x": 900, "12am x": 0, "12:15 x": 735, "06:00 x": 360, "7:00 x": 420, "3-4pm x": 900} {
		if got, ok := minute(s); got != want || !ok {
			t.Errorf("%s is %d", s, got)
		}
	}
	if _, ok := minute("4 friends"); ok {
		t.Error("4 friends isn't a time")
	}
}
