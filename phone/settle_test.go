package phone

import (
	"strings"
	"testing"
)

const d1, d2, d3 = "2027-01-05", "2027-01-06", "2027-01-07"

// synced is a phone that matched the shared folder when both had these pages.
func synced(t *testing.T, pages map[string]string) phone {
	p := inMemory(t)
	for n, s := range pages {
		if err := p.dir.Write(n, []byte(s)); err != nil {
			t.Fatal(err)
		}
		if err := p.base.Write(n, []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

func (p phone) file(n string) string { b, _ := p.dir.Read(n); return string(b) }

// The phone turned the day before iCloud brought what the Mac did last night.
func TestWhatTheMacFinishedStaysFinished(t *testing.T) {
	for name, c := range map[string]struct{ was, mac, today, yesterday string }{
		"ticked":           {"• call Ana\n• buy milk\n", "x call Ana\n• buy milk\n", "• buy milk\n", "x call Ana\n> buy milk\n"},
		"let go":           {"• call Ana\n• buy milk\n", "• buy milk\n", "• buy milk\n", "> call Ana\n> buy milk\n"},
		"other words":      {"• call Ana\n", "• call Ana at 3\n", "", ""},
		"one of two":       {"• call\n• call\n", "x call\n• call\n", "• call\n", ""},
		"lines under it":   {"• trip\n  • pack\n", "x trip\n  • pack\n", "x trip\n  • pack\n", ""},
		"still to do":      {"• call Ana\n", "• call Ana\n• new\n", "• call Ana\n", "> call Ana\n• new\n"},
		"waiting, then in": {"~ Sam: keys\n", "x Sam: keys\n", "", "x Sam: keys\n"},
	} {
		t.Run(name, func(t *testing.T) {
			p := synced(t, map[string]string{d1 + ".txt": c.was})
			p.ask(Ask{Do: "roll", Today: d2})
			a := p.ask(Ask{Do: "merge", Files: map[string]string{d1 + ".txt": c.mac}})
			if got := p.file(d2 + ".txt"); got != c.today {
				t.Errorf("today is %q, not %q", got, c.today)
			}
			if got := p.file(d1 + ".txt"); c.yesterday != "" && got != c.yesterday {
				t.Errorf("yesterday is %q, not %q", got, c.yesterday)
			}
			if got := a.Files[d2+".txt"]; got != p.file(d2+".txt") {
				t.Errorf("the folder gets %q", got)
			}
		})
	}
}

// The same the other way around, and when the page arrives after today's has been sent.
func TestWhatThePhoneFinishedStaysFinished(t *testing.T) {
	p := synced(t, map[string]string{d1 + ".txt": "• call Ana\n"})
	l := p.ask(Ask{Do: "day", Date: d1}).Days[0].Lines[0]
	p.ask(Ask{Do: "toggle", Ref: &l.Ref})
	p.ask(Ask{Do: "merge", Files: map[string]string{d1 + ".txt": "> call Ana\n", d2 + ".txt": "• call Ana\n"}})
	if got := p.file(d2 + ".txt"); got != "" {
		t.Errorf("today is %q", got)
	}

	p = synced(t, map[string]string{d1 + ".txt": "• call Ana\n• b\n"})
	p.ask(Ask{Do: "roll", Today: d2})
	a := p.ask(Ask{Do: "merge", Files: map[string]string{}, Coming: []string{d1 + ".txt"}})
	p.ask(Ask{Do: "merged", Files: a.Files})
	p.ask(Ask{Do: "roll", Today: d3})
	a = p.ask(Ask{Do: "merge", Files: map[string]string{d1 + ".txt": "x call Ana\n• b\n", d2 + ".txt": a.Files[d2+".txt"]}})
	if got := p.file(d3 + ".txt"); got != "• b\n" || a.Files[d3+".txt"] != got {
		t.Errorf("two days on it's %q, and the folder gets %q", got, a.Files[d3+".txt"])
	}
}

// Both brought it along, and one let it go.
func TestLetGoStaysLetGo(t *testing.T) {
	pages := map[string]string{d1 + ".txt": "• old idea\n• b\n"}
	mac := map[string]string{d1 + ".txt": "> old idea\n> b\n", d2 + ".txt": "• old idea\n• b\n"}
	p := synced(t, pages)
	p.ask(Ask{Do: "roll", Today: d2})
	l := p.ask(Ask{Do: "day", Date: d2}).Days[0].Lines[0]
	p.ask(Ask{Do: "drop", Ref: &l.Ref})
	a := p.ask(Ask{Do: "merge", Files: mac})
	if got := p.file(d2 + ".txt"); got != "• b\n" || a.Files[d2+".txt"] != got {
		t.Errorf("let go on the phone: today is %q, and the folder gets %q", got, a.Files[d2+".txt"])
	}

	p = synced(t, pages)
	p.ask(Ask{Do: "roll", Today: d2})
	mac[d2+".txt"], mac[".letgo"] = "• b\n", d2+" old idea\n"
	p.ask(Ask{Do: "merge", Files: mac})
	if got := p.file(d2 + ".txt"); got != "• b\n" {
		t.Errorf("let go on the Mac: today is %q", got)
	}

	// written again after everyone knew it was let go
	p = synced(t, map[string]string{d2 + ".txt": "• b\n", ".letgo": d2 + " old idea\n"})
	p.ask(Ask{Do: "merge", Files: map[string]string{d2 + ".txt": "• b\n• old idea\n", ".letgo": d2 + " old idea\n"}})
	if got := p.file(d2 + ".txt"); !strings.Contains(got, "old idea") {
		t.Errorf("a line that was written again is gone: %q", got)
	}
}

func TestPaste(t *testing.T) {
	p := inMemory(t)
	top := p.ask(Ask{Do: "add", Date: d1, Text: "groceries"})
	p.ask(Ask{Do: "add", Date: d1, Text: "call Ana"})
	a := p.ask(Ask{Do: "paste", Ref: top.Ref, Text: "- [ ] milk\r\n- [x] eggs\r\n\r\n3pm shop\r\n\tbags"})
	want := "• groceries\n  • milk\n  x eggs\n  ○ 3pm shop\n    • bags\n• call Ana\n"
	if got := p.file(d1 + ".txt"); got != want || a.Count != 4 || a.Ref == nil || a.Ref.At != 4 {
		t.Errorf("got %q, %+v", got, a)
	}
	p.ask(Ask{Do: "undo"})
	if got := p.file(d1 + ".txt"); got != "• groceries\n• call Ana\n" {
		t.Errorf("one undo leaves %q", got)
	}
	if a := p.ask(Ask{Do: "paste", Date: d2, Text: "one\ntwo"}); p.file(d2+".txt") != "• one\n• two\n" || a.Ref.At != 1 {
		t.Errorf("on an empty day: %q", p.file(d2+".txt"))
	}
	if a := p.ask(Ask{Do: "paste", Date: d2, Text: " \n\n"}); a.Count != 0 {
		t.Error("nothing was pasted")
	}
}

// The line that's being written is only on the screen, so the app asks where it will go.
func TestPlace(t *testing.T) {
	p := inMemory(t)
	p.dir.Write(d1+".txt", []byte("• a\n  • b\n    • c\n• d\n"))
	ls := p.ask(Ask{Do: "day", Date: d1}).Days[0].Lines
	for _, c := range []struct{ line, by, at, deep int }{{0, 0, 3, 1}, {0, 1, 3, 0}, {2, 0, 3, 3}, {2, 1, 3, 2}, {2, 3, 3, 0}, {3, 1, 4, 0}, {3, 5, 4, 0}} {
		a := p.ask(Ask{Do: "place", Ref: &ls[c.line].Ref, By: c.by})
		if a.At != c.at || a.Deep != c.deep {
			t.Errorf("by %d from %q: before line %d, %d deep", c.by, ls[c.line].Text, a.At, a.Deep)
		}
		b := p.ask(Ask{Do: "add", Ref: &ls[c.line].Ref, By: c.by, Text: "new"})
		got := p.ask(Ask{Do: "day", Date: d1}).Days[0].Lines[c.at]
		if b.Ref.At != c.at || got.Text != "new" || got.Depth != c.deep {
			t.Errorf("by %d from %q it went to %d, %d deep", c.by, ls[c.line].Text, b.Ref.At, got.Depth)
		}
		p.ask(Ask{Do: "undo"})
	}
}

func TestKindFollowsTheWords(t *testing.T) {
	for _, c := range []struct{ was, words, now string }{
		{"• milk", "3pm milk", "○ 3pm milk"}, {"○ 3pm milk", "milk", "• milk"}, {"– it drips", "3pm it drips", "– 3pm it drips"},
		{"x milk", "3pm milk", "x 3pm milk"}, {"• milk", "- milk", "– milk"}, {"○ party", "big party", "○ big party"},
	} {
		p := inMemory(t)
		p.dir.Write(d1+".txt", []byte(c.was+"\n"))
		l := p.ask(Ask{Do: "day", Date: d1}).Days[0].Lines[0]
		a := p.ask(Ask{Do: "words", Ref: &l.Ref, Text: c.words})
		if got := p.file(d1 + ".txt"); got != c.now+"\n" || a.Ref.Raw != c.now {
			t.Errorf("%q with the words %q is %q", c.was, c.words, got)
		}
	}
}

func TestTidy(t *testing.T) {
	p := inMemory(t)
	p.dir.Write(d1+".txt", []byte("• a\n> …\n• b…\n"))
	p.dir.Write(d2+".txt", []byte("• …\n• a\n"))
	p.ask(Ask{Do: "tidy"})
	if a, b := p.file(d1+".txt"), p.file(d2+".txt"); a != "• a\n• b…\n" || b != "• a\n" {
		t.Errorf("%q and %q", a, b)
	}
}
