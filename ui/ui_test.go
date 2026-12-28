package ui

import (
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/mattn/go-runewidth"

	"github.com/BrandonEssex/9mm_journal/journal"
)

type clock struct{ t time.Time }

func start(files ...string) (*Model, *journal.Mem, *clock) {
	m := journal.NewMem()
	for i := 0; i < len(files); i += 2 {
		m.Files[files[i]] = []byte(files[i+1])
	}
	c := &clock{time.Date(2027, 1, 5, 9, 0, 0, 0, time.UTC)}
	return New(&journal.Journal{Store: m}, func() time.Time { return c.t }), m, c
}

// press takes key names in <>, and types everything else.
func press(m *Model, s string) {
	for s != "" {
		if s[0] == '<' {
			name, rest, _ := strings.Cut(s[1:], ">")
			m.Press(Key{Name: name})
			s = rest
			continue
		}
		r := []rune(s)[0]
		m.Press(Key{Text: string(r)})
		s = s[len(string(r)):]
	}
}

const day = "2027-01-05.txt"

func check(t *testing.T, m *journal.Mem, name, want string) {
	t.Helper()
	if got := string(m.Files[name]); got != want {
		t.Errorf("%s\n got %q\nwant %q", name, got, want)
	}
}

func TestWriteTickMoveUndo(t *testing.T) {
	m, f, _ := start()
	press(m, "call the plumber +kitchen<enter>- it drips<enter>o 2:00 dentist<enter>")
	check(t, f, day, "• call the plumber +kitchen\n– it drips\n○ 2:00 dentist\n")
	press(m, "<up><up><up> ")
	check(t, f, day, "x call the plumber +kitchen\n– it drips\n○ 2:00 dentist\n")
	press(m, " ")
	m.Press(Key{Text: ">"})
	check(t, f, day, "> call the plumber +kitchen\n– it drips\n○ 2:00 dentist\n")
	check(t, f, "2027-01-06.txt", "• call the plumber +kitchen\n")
	press(m, "<ctrl+z>")
	check(t, f, day, "• call the plumber +kitchen\n– it drips\n○ 2:00 dentist\n")
	press(m, "<ctrl+d><ctrl+z><ctrl+z><ctrl+z>")
	check(t, f, day, "• call the plumber +kitchen\n– it drips\n○ 2:00 dentist\n")
}

func TestEdit(t *testing.T) {
	m, f, _ := start(day, "x a\n• b\n")
	press(m, "<up><enter>ig<enter>")
	check(t, f, day, "x a\n• big\n")
	press(m, "<up><enter>!<enter>") // a done task stays done
	check(t, f, day, "x a!\n• big\n")
	press(m, "<enter>zzz<esc>")
	check(t, f, day, "x a!\n• big\n")
	press(m, "<enter><ctrl+u><enter>")
	check(t, f, day, "• big\n")
}

func TestEditKeepsWordsWhenThePageChanged(t *testing.T) {
	m, f, _ := start(day, "• a\n")
	press(m, "<up><enter>bc")
	f.Files[day] = []byte("• other\n")
	press(m, "<enter>")
	check(t, f, day, "• other\n")
	if string(m.input) != "abc" || m.msg == "" {
		t.Errorf("%q %q", string(m.input), m.msg)
	}
}

func TestProjectPage(t *testing.T) {
	m, f, _ := start(day, "• tap +kitchen\n• milk\n", "scrap.txt", "tile +kitchen\n")
	press(m, "<ctrl+n><ctrl+n><ctrl+n>")
	if m.tab != "+kitchen" {
		t.Fatal(m.tab)
	}
	press(m, "sink<enter>")
	check(t, f, day, "• tap +kitchen\n• milk\n• sink +kitchen\n")
	press(m, "<up><up> ") // past the scrap, onto the new line
	check(t, f, day, "• tap +kitchen\n• milk\nx sink +kitchen\n")
	press(m, "<ctrl+z><ctrl+n>")
	if m.tab != "today" {
		t.Error(m.tab)
	}
}

func TestFind(t *testing.T) {
	m, f, _ := start("2026-11-30.txt", "> fix the Tap\nx new tap washer +kitchen\n", day, "• milk\n• fix the tap\n", "scrap.txt", "one\n  who has a tap wrench?   tap\n")
	press(m, "<ctrl+n><ctrl+n><ctrl+f>TAP")
	if v := bare(m.View()); !strings.Contains(v, "find › TAP") || strings.Contains(v, "milk") {
		t.Fatal(v)
	}
	if n := len(m.items); n != 7 { // two days and the sheet, four lines
		t.Fatal(n, m.items)
	}
	if it := m.picked(); it == nil || it.line.Text != "fix the tap" {
		t.Fatal(it)
	}
	press(m, " wa")
	if it := m.picked(); it == nil || it.line.Text != "new tap washer +kitchen" {
		t.Fatal(it)
	}
	press(m, "<enter>") // to its page, with it picked
	if m.tab != today || m.date != "2026-11-30" || m.picked().line.Text != "new tap washer +kitchen" {
		t.Fatal(m.tab, m.date, m.picked())
	}
	press(m, " ")
	check(t, f, "2026-11-30.txt", "> fix the Tap\n> new tap washer +kitchen\n") // open again, so it goes to today
	press(m, "<ctrl+z><ctrl+f>wrench<enter>")
	if m.tab != scrap || m.cx != 2 || m.cy != 1 {
		t.Fatal(m.tab, m.cx, m.cy)
	}
	press(m, "<ctrl+f>zzz<enter><esc>")
	if m.tab != scrap || len(m.input) != 0 {
		t.Fatal(m.tab)
	}
	press(m, "<ctrl+n><right><ctrl+f><esc>") // back on the same week
	if m.tab != week || m.date != "2027-01-12" {
		t.Fatal(m.tab, m.date)
	}
	check(t, f, day, "• milk\n• fix the tap\n")
}

func TestWeek(t *testing.T) {
	m, f, _ := start("2026-12-28.txt", "x old\n", "2027-01-04.txt", "> milk\n– a note\n", day, "• milk\n", "2027-01-09.txt", "○ 2:00 dentist\n")
	press(m, "<ctrl+n><ctrl+n>")
	v := bare(m.View())
	for _, s := range []string{"January 4 to 10", "Monday, January 4", "a note", "Sunday, January 10", "dentist"} {
		if !strings.Contains(v, s) {
			t.Errorf("no %q in\n%s", s, v)
		}
	}
	if strings.Count(v, "milk") != 1 {
		t.Error(v)
	}
	press(m, "<up><up> ") // past the dentist, onto the milk
	check(t, f, day, "x milk\n")
	press(m, "<esc><left>")
	if v := bare(m.View()); !strings.Contains(v, "December 28, 2026 to January 3, 2027  (last week)") || !strings.Contains(v, "old") {
		t.Error(v)
	}
	press(m, "eggs<enter>") // always on today
	check(t, f, day, "x milk\n• eggs\n")
	if !strings.Contains(m.msg, "today") {
		t.Error(m.msg)
	}
	m.H = 10 // a small window still opens on today
	press(m, "<esc>")
	if v := bare(m.View()); !strings.Contains(v, "Tuesday, January 5") || !strings.Contains(v, "eggs") {
		t.Error(v)
	}
	for m.H = 9; m.H < 24; m.H++ { // and never starts with lines whose day is cut off
		if ls := strings.Split(bare(m.View()), "\n"); !strings.Contains(ls[3], "January") {
			t.Error(m.H, ls[3])
		}
	}
}

func TestMidnight(t *testing.T) {
	m, f, c := start(day, "• a\n")
	press(m, "typing")
	c.t = c.t.AddDate(0, 0, 1)
	m.Tick()
	press(m, "<enter>") // goes on the page it was typed on
	check(t, f, day, "• a\n• typing\n")
	m.Tick()
	check(t, f, day, "> a\n> typing\n")
	check(t, f, "2027-01-06.txt", "• a\n• typing\n")
	if m.date != "2027-01-06" {
		t.Error(m.date)
	}
}

func TestAskOnce(t *testing.T) {
	m, f, c := start(day, "• books\n")
	for i := 0; i < 3; i++ {
		c.t = c.t.AddDate(0, 0, 1)
		m.Tick()
	}
	if m.ask == nil || !strings.Contains(m.View(), "has moved 3 times") {
		t.Fatal(m.View())
	}
	press(m, "<ctrl+k>")
	if m.ask != nil {
		t.Error("asked again")
	}
	press(m, "<ctrl+z><ctrl+l>")
	check(t, f, "2027-01-08.txt", "")
}

func TestScrap(t *testing.T) {
	m, f, _ := start()
	press(m, "<ctrl+n><right><right>kitchen<enter>tile +kitchen<enter>")
	check(t, f, "scrap.txt", "  kitchen\n  tile +kitchen\n")
	press(m, "<up><shift+right><shift+right><shift+down>")
	check(t, f, "scrap.txt", "\n    kitchen\n    tile +kitchen\n")
	press(m, "<ctrl+z>") // one undo for one slide
	check(t, f, "scrap.txt", "  kitchen\n  tile +kitchen\n")
	press(m, "<up><ctrl+t>")
	if !strings.Contains(string(f.Files[day]), "tile +kitchen") && !strings.Contains(string(f.Files[day]), "kitchen") {
		t.Errorf("%q", f.Files[day])
	}
	press(m, "<ctrl+z><ctrl+z>") // a line at a time
	check(t, f, "scrap.txt", "  kitchen\n")
	press(m, "<ctrl+z>")
	check(t, f, "scrap.txt", "")
	press(m, "<ctrl+y><ctrl+y>")
	check(t, f, "scrap.txt", "  kitchen\n  tile +kitchen\n")
	press(m, "<ctrl+z><down>x<ctrl+y>") // something new clears what could be redone
	check(t, f, "scrap.txt", "  kitchen\n\n    x\n")
}

// A task written or opened again on an older page comes to today at once.
func TestOlderPage(t *testing.T) {
	m, f, _ := start("2027-01-04.txt", "x tap +kitchen\n", day, "• a\n")
	press(m, "<left>late<enter>- note<enter>")
	check(t, f, "2027-01-04.txt", "x tap +kitchen\n> late\n– note\n")
	check(t, f, day, "• late\n• a\n")
	press(m, "<ctrl+z><ctrl+z>")
	check(t, f, "2027-01-04.txt", "x tap +kitchen\n")
	check(t, f, day, "• a\n")
	press(m, "<ctrl+y>")
	check(t, f, day, "• late\n• a\n")
	press(m, "<ctrl+z><ctrl+n><ctrl+n><ctrl+n><up> ") // the kitchen page
	check(t, f, "2027-01-04.txt", "> tap +kitchen\n")
	check(t, f, day, "• tap +kitchen\n• a\n")
	if !strings.Contains(bare(m.View()), "on today's page now") {
		t.Error(m.msg)
	}
}

func TestSayWhatWent(t *testing.T) {
	m, f, c := start(day, "• books\n")
	press(m, "<up><ctrl+d>")
	if v := bare(m.View()); !strings.Contains(v, "Deleted. ^z brings back “books”.") {
		t.Error(v)
	}
	press(m, "<ctrl+z>")
	for i := 0; i < 3; i++ {
		c.t = c.t.AddDate(0, 0, 1)
		m.Tick()
	}
	press(m, "<ctrl+l>")
	if v := bare(m.View()); !strings.Contains(v, "Let go. ^z brings back “books”.") {
		t.Error(v)
	}
	check(t, f, "2027-01-08.txt", "")
	press(m, "<ctrl+f>book") // it's still where it was last seen
	if it := m.picked(); it == nil || it.ref.File != "2027-01-07.txt" || len(m.items) != 2 {
		t.Error(m.items)
	}
}

// The gauge is all there however many tabs there are.
func TestGauge(t *testing.T) {
	for n := 1; n < 16; n++ {
		page := ""
		for i := 0; i < n; i++ {
			page += "• a +" + strings.Repeat(string(rune('a'+i)), 1+i%7) + "\n"
		}
		m, _, _ := start(day, page)
		for m.W = 56; m.W < 120; m.W++ {
			for range m.tabs() {
				top := strings.Split(bare(m.View()), "\n")[0]
				if m.tab == today && !strings.HasSuffix(strings.TrimSuffix(top, "  ⊕"), "  "+strings.Repeat("▮", n)) || !strings.Contains(top, m.tab) {
					t.Fatalf("%d tasks, %d wide: %q", n, m.W, top)
				}
				press(m, "<ctrl+n>")
			}
		}
	}
}

func TestPaste(t *testing.T) {
	m, f, _ := start()
	m.Press(Key{Text: "a\n- b\n\nc", Paste: true})
	check(t, f, day, "• a\n– b\n• c\n")
	press(m, "<ctrl+z>") // one paste, one undo
	check(t, f, day, "")
	press(m, "end<home>")
	m.Press(Key{Text: "a\nb", Paste: true})
	if string(m.input) != "bend" {
		t.Errorf("%q", string(m.input))
	}
}

// The bar stays on the line that was changed, so pressing twice does two things to one line.
func TestFollow(t *testing.T) {
	m, f, _ := start("2027-01-04.txt", "x one\nx two\n")
	press(m, "<ctrl+n><ctrl+n><up><up>  ")
	check(t, f, "2027-01-04.txt", "> one\nx two\n")
	check(t, f, day, "x one\n")
	m, f, _ = start(day, "• a +k\n• b\n")
	press(m, "<ctrl+n><ctrl+n><up><up>")
	m.Press(Key{Text: ">"})
	m.Press(Key{Text: ">"})
	check(t, f, day, "> a +k\n• b\n")
	check(t, f, "2027-01-07.txt", "• a +k\n")
	if it := m.picked(); it == nil || it.line.Text != "a +k" {
		t.Error(it)
	}
}

// Looking at a line isn't changing it.
func TestEditNothing(t *testing.T) {
	page := "- a note\n* task\n• -\n• * star\n"
	m, f, _ := start(day, page)
	press(m, "<up><enter><enter><up><enter><enter><up><enter><enter><up><enter><enter>")
	check(t, f, day, page)
	if len(m.undo) > 0 || m.msg != "" {
		t.Error(m.undo, m.msg)
	}
}

func TestScrapToToday(t *testing.T) {
	m, f, _ := start("scrap.txt", "stays\n")
	press(m, "<ctrl+n><down><down>buy clamps<enter>- and hose<ctrl+t>") // right after typing
	check(t, f, day, "• buy clamps\n– and hose\n")
	check(t, f, "scrap.txt", "stays\n")
	press(m, "<ctrl+z>")
	check(t, f, day, "")
	check(t, f, "scrap.txt", "stays\n\nbuy clamps\n- and hose\n")
}

func TestWideScrap(t *testing.T) {
	m, _, _ := start()
	m.W = 40
	press(m, "<ctrl+n>"+strings.Repeat("漢", 21)+"END")
	if v := m.View(); !strings.Contains(bare(v), "漢END") || !strings.Contains(v, "\x1b[7m") {
		t.Error(v)
	}
}

func TestPageCantSteer(t *testing.T) {
	m, _, _ := start(day, "• pay\x1b]2;x\x07 now\n")
	press(m, "<up><enter>")
	if strings.Contains(m.View(), "\x1b]") {
		t.Error("a page steered the terminal")
	}
}

func TestWrapLong(t *testing.T) {
	at := time.Now()
	if ls := wrap(strings.Repeat("a", 200000), 40); len(ls) != 5000 {
		t.Error(len(ls))
	}
	if time.Since(at) > time.Second {
		t.Error("slow", time.Since(at))
	}
}

func TestOtherDays(t *testing.T) {
	m, f, _ := start(day, "• call\n○ 2:00 dentist\n")
	press(m, "<up><ctrl+g>1/20")
	if v := bare(m.View()); !strings.Contains(v, "Wednesday, January 20") || !strings.Contains(v, "send it there") {
		t.Error(v)
	}
	press(m, "<enter>")
	check(t, f, day, "• call\n> 2:00 dentist\n")
	check(t, f, "2027-01-20.txt", "○ 2:00 dentist\n")
	press(m, "<ctrl+z>")
	check(t, f, day, "• call\n○ 2:00 dentist\n")
	press(m, "<esc><ctrl+g>-3<enter>") // nothing is picked, so it turns the page
	if m.date != "2027-01-02" {
		t.Error(m.date)
	}
	press(m, "<ctrl+g>nonsense<enter>")
	if m.Tab() != "day" || m.date != "2027-01-02" {
		t.Error(m.Tab(), m.date)
	}
	press(m, "<esc>oil +car<enter>") // on a past page, it still comes to today
	check(t, f, "2027-01-02.txt", "> oil +car\n")
	press(m, "<ctrl+n><ctrl+g>thu<enter>")
	if m.tab != today || m.date != "2027-01-07" {
		t.Error(m.tab, m.date)
	}
	m, f, _ = start(day, "• a\n")
	press(m, "<up><ctrl+g>-1<enter>") // not to the past
	check(t, f, day, "• a\n")
}

// A line that's half written is still there after a look somewhere else.
func TestHalfTyped(t *testing.T) {
	m, f, _ := start(day, "• a\n")
	press(m, "buy <ctrl+f>a<enter>milk<ctrl+n><ctrl+g>thu<enter> and eggs<enter>")
	check(t, f, "2027-01-07.txt", "• buy milk and eggs\n")
}

func TestOrder(t *testing.T) {
	m, f, _ := start(day, "• a\n• b\n• c\n")
	press(m, "<up><shift+up><shift+up><shift+up> ")
	check(t, f, day, "x c\n• a\n• b\n")
	press(m, "<shift+down><ctrl+z><ctrl+z>")
	check(t, f, day, "• c\n• a\n• b\n")
}

func TestJump(t *testing.T) {
	m, f, _ := start(day, "x tap +kitchen\n", "2025-01-01.txt", "x a +boat\n")
	if v := bare(m.View()); strings.Contains(v, "+boat") {
		t.Error("an old project has a tab")
	}
	press(m, "+boat<enter>")
	if v := bare(m.View()); m.tab != "+boat" || !strings.Contains(v, "x a") && !strings.Contains(v, "▬  a") {
		t.Error(m.tab, v)
	}
	press(m, "<ctrl+n>")
	if m.tab != "+kitchen" {
		t.Error(m.tab)
	}
	press(m, "+zoo<enter>")
	if !strings.Contains(m.msg, "Nothing says +zoo") {
		t.Error(m.msg)
	}
	check(t, f, day, "x tap +kitchen\n")
	press(m, "<ctrl+u>:q<enter>")
	if !m.Quit {
		t.Error("still open")
	}
}

func TestWait(t *testing.T) {
	m, f, _ := start(day, "• Dave: rules\n• b\n")
	press(m, "<up><up>~")
	check(t, f, day, "~ Dave: rules\n• b\n")
	if s, n := m.gauge(); n != 1 {
		t.Error(s)
	}
	press(m, " ")
	check(t, f, day, "• Dave: rules\n• b\n")
	press(m, "<esc>~ Lee: ladder<enter>")
	check(t, f, day, "• Dave: rules\n• b\n~ Lee: ladder\n")
}

func TestHelpFits(t *testing.T) {
	for _, tab := range []string{today, scrap} {
		m, _, _ := start()
		for _, h := range []int{40, 24, 19} {
			m.goTo(tab)
			m.W, m.H = 80, h
			m.help = true
			v := bare(m.View())
			if n := strings.Count(v, "\n") + 1; n > h || !strings.Contains(v, "^c") || !strings.Contains(v, "9mm") || !strings.Contains(v, "2:00 dentist") || tab == scrap && !strings.Contains(v, "On today's page") {
				t.Errorf("%s %d: %d rows\n%s", tab, h, n, v)
			}
			m.help = false
		}
	}
}

// Any keys, any size: it never falls over, never draws outside the window, and undoing everything leaves the start.
func TestAnyKeys(t *testing.T) {
	names := strings.Fields("ctrl+n ctrl+n ctrl+p tab shift+tab up down left right enter enter esc tab tab shift+tab backspace delete home end ctrl+d ctrl+f ctrl+f ctrl+k ctrl+l ctrl+t ctrl+u ctrl+w ctrl+y ctrl+z shift+up shift+down shift+left shift+right")
	text := []string{" ", " ", ">", "?", "- ", "o ", "a", "b", "+den", "漢", "é", "\x1b[2J", "one\ntwo", "a longer line that has to wrap somewhere +kitchen"}
	for seed := int64(0); seed < 40; seed++ {
		r := rand.New(rand.NewSource(seed))
		m, f, c := start("2027-01-04.txt", "• a\n– n +kitchen\n", day, "x done +den\n# by hand\n\n• b\n", "scrap.txt", "one   two\n  +kitchen\n")
		first := map[string]string{}
		for k, v := range f.Files {
			first[k] = string(v)
		}
		hop := r.Intn(2) == 0
		for i := 0; i < 250; i++ {
			switch n := r.Intn(12); {
			case n == 0:
				m.W, m.H = 1+r.Intn(90), 1+r.Intn(35)
			case n == 1 && hop:
				c.t = c.t.AddDate(0, 0, r.Intn(3))
				m.Tick()
			case n < 7:
				m.Press(Key{Name: names[r.Intn(len(names))]})
			default:
				m.Press(Key{Text: text[r.Intn(len(text))], Paste: r.Intn(3) == 0})
			}
			ls := strings.Split(m.View(), "\n")
			if len(ls) != max(m.H, 4) {
				t.Fatalf("seed %d: %d lines in %d", seed, len(ls), m.H)
			}
			for _, l := range ls {
				if w := runewidth.StringWidth(bare(l)); w > max(m.W, 10) {
					t.Fatalf("seed %d step %d: %d wide in %d: %q", seed, i, w, m.W, l)
				}
			}
			if strings.Contains(m.View(), "\x1b[2J") {
				t.Fatal("a page steered the terminal")
			}
		}
		if hop || len(m.undo) >= 200 {
			continue
		}
		press(m, "<esc><esc><esc>")
		for i := 0; len(m.undo) > 0 && i < 300; i++ {
			press(m, "<ctrl+z>")
		}
		for k, v := range first {
			if string(f.Files[k]) != v {
				t.Fatalf("seed %d: %s is %q, was %q", seed, k, f.Files[k], v)
			}
		}
	}
}

func bare(s string) string {
	var b strings.Builder
	esc := false
	for _, r := range s {
		switch {
		case esc:
			esc = r != 'm'
		case r == 0x1b:
			esc = true
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Tab goes under a line and shift+tab comes back out, the way an outline does.
func TestNested(t *testing.T) {
	m, f, _ := start()
	press(m, "<tab>")
	if len(m.items) != 0 || !strings.Contains(m.msg, "Write a line first") {
		t.Error(m.msg)
	}
	press(m, "plan the kitchen<enter><tab>measure<enter>o 2:00 plumber<enter><tab>- ask about the drain<enter><shift+tab>pick tile<enter><shift+tab>milk<enter>eggs<enter>")
	check(t, f, day, "• plan the kitchen\n  • measure\n  ○ 2:00 plumber\n    – ask about the drain\n  • pick tile\n• milk\n• eggs\n")
	press(m, "<up><up><up><up><up><up><tab>x") // under the one that's picked, shown where it will be
	v := strings.Split(bare(m.View()), "\n")
	if !strings.Contains(v[4], "measure") || !strings.HasPrefix(v[5], " ▌     ▬▸ x") {
		t.Error(strings.Join(v, "\n"))
	}
	press(m, "<esc><up>")
	if m.picked().line.Text != "eggs" && m.picked().line.Text != "plan the kitchen" {
		t.Error(m.picked())
	}
	press(m, "<esc><esc>bread<tab><tab> and butter<enter><esc>jam<enter>") // half typed, it can still go under
	if !strings.HasSuffix(string(f.Files[day]), "• eggs\n  • bread and butter\n• jam\n") {
		t.Errorf("%q", f.Files[day])
	}
	press(m, "<ctrl+z><ctrl+z>")
	if !strings.HasSuffix(string(f.Files[day]), "• milk\n• eggs\n") {
		t.Errorf("%q", f.Files[day])
	}
}

func TestNestedLeave(t *testing.T) {
	const page = "• a\n  • b\n• c\n"
	m, f, _ := start(day, page)
	for keys, want := range map[string]string{"<up><up><tab><up>": "b", "<up><up><up><tab><down>": "c", "<up><up><tab><esc>": "b", "<up><up><tab><enter>": "b"} {
		press(m, "<esc>"+keys)
		if it := m.picked(); it == nil || it.line.Text != want || m.nest != nil {
			t.Error(keys, it)
		}
	}
	press(m, "<esc><up><tab>gone") // the line it goes under is changed elsewhere, and what was typed stays
	f.Files[day] = []byte("• a\n")
	press(m, "!<enter>")
	check(t, f, day, "• a\n• gone!\n")
	m, f, _ = start(day, page)
	m.H = 9
	press(m, "<up><up><up><tab>"+strings.Repeat("long ", 40))
	if v := bare(m.View()); !strings.Contains(v, "long  ") {
		t.Error(v)
	}
}

func TestShift(t *testing.T) {
	m, f, _ := start(day, "• a\n• b\n  – c\n• d\n")
	press(m, "<up><up><up><shift+right>")
	check(t, f, day, "• a\n  • b\n    – c\n• d\n")
	if it := m.picked(); it == nil || it.line.Text != "b" {
		t.Error(it)
	}
	press(m, "<shift+tab><shift+down>")
	check(t, f, day, "• a\n• d\n• b\n  – c\n")
	press(m, "<shift+up><shift+up>")
	check(t, f, day, "• b\n  – c\n• a\n• d\n")
	press(m, "<ctrl+d>")
	check(t, f, day, "• a\n• d\n")
	if !strings.Contains(m.msg, "“b” and what's under it") {
		t.Error(m.msg)
	}
	press(m, "<ctrl+z><ctrl+z><ctrl+z><ctrl+z><ctrl+z><ctrl+z>")
	check(t, f, day, "• a\n• b\n  – c\n• d\n")
}

// The pick is on a line, not on a row, whatever another program does to the page.
func TestPickStays(t *testing.T) {
	m, f, _ := start(day, "• a\n• b\n• c\n")
	press(m, "<up>")
	f.Files[day] = []byte("• new\n• a\n• b\n• c\n")
	press(m, " ")
	check(t, f, day, "• new\n• a\n• b\nx c\n")
	press(m, "<shift+up><ctrl+z> ")
	check(t, f, day, "• new\n• a\n• b\n• c\n")
	f.Files[day] = []byte("• a\n• b\n") // the picked line is gone, so nothing happens to another
	press(m, "<ctrl+d>")
	check(t, f, day, "• a\n• b\n")
	if m.picked() != nil || !strings.Contains(m.msg, "somewhere else") {
		t.Error(m.picked(), m.msg)
	}
}

// A half typed line keeps its place while another page is open.
func TestNestedAway(t *testing.T) {
	for _, keys := range []string{"<ctrl+n><ctrl+p>", "<ctrl+f>b<esc>", "<ctrl+g><esc>", "<ctrl+z>"} {
		m, f, _ := start(day, "• a\n• b\n")
		press(m, "<up><up> <tab>drip"+keys+"s<enter>")
		if s := string(f.Files[day]); !strings.HasSuffix(s, " a\n  • drips\n• b\n") {
			t.Errorf("%s: %q", keys, s)
		}
	}
	m, f, _ := start(day, "• a\n• b\n")
	press(m, "<tab>drip<ctrl+g>thu<enter>s<enter>") // it was finished there instead
	check(t, f, "2027-01-07.txt", "• drips\n")
	press(m, "<esc>")
	press(m, "c<enter>")
	check(t, f, day, "• a\n• b\n• c\n")
}

func TestPasteOutline(t *testing.T) {
	m, f, _ := start(day, "• a\n• b\n")
	m.Press(Key{Text: "one\n\t- two\n\t\tthree\nfour\n    five", Paste: true})
	check(t, f, day, "• a\n• b\n• one\n  – two\n    • three\n• four\n  • five\n")
	press(m, "<ctrl+z><up><up><tab>")
	m.Press(Key{Text: "one\n  two\nthree\n", Paste: true})
	press(m, "four<enter>")
	check(t, f, day, "• a\n  • one\n    • two\n  • three\n  • four\n• b\n")
	m, f, _ = start()
	press(m, "<ctrl+n><tab>shopping<enter><tab>tape<enter>o 2:00 store<enter><ctrl+t>") // from under the last line
	check(t, f, day, "• shopping\n  • tape\n  ○ 2:00 store\n")
}

// What's pasted on a line goes under it, side by side, and an outline stays one.
func TestPasteUnder(t *testing.T) {
	const page = "• a\n  • old\n• b\n"
	for text, want := range map[string]string{
		"one\ntwo\nthree":                  "• a\n  • old\n  • one\n  • two\n  • three\n• b\n",
		"    one\n    two\n":               "• a\n  • old\n  • one\n  • two\n• b\n",
		"• one\r\n* two\r\n1. three\r\n":   "• a\n  • old\n  • one\n  • two\n  • 1. three\n• b\n",
		"one\n\ttwo\n\t\tthree\nfour\n":    "• a\n  • old\n  • one\n    • two\n      • three\n  • four\n• b\n",
		"•\tone\no\ttwo\n◦ three\n- [ ] x": "• a\n  • old\n  • one\n  • two\n  • three\n  • x\n• b\n",
	} {
		m, f, _ := start(day, page)
		press(m, "<up><up><up>")
		m.Press(Key{Text: text, Paste: true})
		check(t, f, day, want)
		press(m, "<ctrl+z>")
		check(t, f, day, page)
	}
	m, f, _ := start(day, page)
	press(m, "<up><up><up><tab>")
	m.Press(Key{Text: "one\n  in\n    deep\n", Paste: true})
	m.Press(Key{Text: "two\n", Paste: true}) // beside one, not beside deep
	check(t, f, day, "• a\n  • old\n  • one\n    • in\n      • deep\n  • two\n• b\n")
	big := strings.Repeat("line\n\tin\n", 5000)
	m.Press(Key{Text: big, Paste: true})
	if n := strings.Count(string(f.Files[day]), "\n"); n != 10007 {
		t.Error(n)
	}
	press(m, "<ctrl+z>")
	check(t, f, day, "• a\n  • old\n  • one\n    • in\n      • deep\n  • two\n• b\n")
}

// On a project's page, and on the week, tab needs to know which line.
func TestNestedElsewhere(t *testing.T) {
	m, f, _ := start("2027-01-04.txt", "x tap +kitchen\n", day, "• sink +kitchen\n• milk\n")
	press(m, "<ctrl+p><tab>")
	if m.tab != "+kitchen" || !strings.Contains(m.msg, "Pick a line") {
		t.Fatal(m.tab, m.msg)
	}
	press(m, "<up><up><tab>- new trap<enter>")
	check(t, f, day, "• sink +kitchen\n  – new trap +kitchen\n• milk\n")
	press(m, "<esc><ctrl+p><up><up><up><up><tab>- done early<enter>") // the week, under Monday's
	check(t, f, "2027-01-04.txt", "x tap +kitchen\n  – done early\n")
	press(m, "washer<enter>") // an open task still comes to today
	check(t, f, "2027-01-04.txt", "x tap +kitchen\n  – done early\n  > washer\n")
	if !strings.HasPrefix(string(f.Files[day]), "• washer\n") {
		t.Errorf("%q", f.Files[day])
	}
}

func TestScrapTab(t *testing.T) {
	m, f, _ := start()
	press(m, "<ctrl+n>kitchen<enter><tab>tile<enter>paint<enter><shift+tab>one<esc>")
	check(t, f, "scrap.txt", "kitchen\n    tile\n    paint\none\n")
	if m.tab != today {
		t.Error(m.tab)
	}
}

// Tab never turns a page, wherever it's pressed. Shift+tab does, when there's nothing to come out of.
func TestTabStays(t *testing.T) {
	pages := []string{"2027-01-04.txt", "x a +den\n  – b\n", day, "• c +den\n  • d\n", "scrap.txt", "one\n"}
	for _, files := range [][]string{nil, pages} {
		for _, first := range []string{"", "<up>", "<up><up>", "x", "<left>", "<esc>", "<ctrl+z>"} {
			m, _, _ := start(files...)
			n := len(m.tabs())
			for i := range n {
				open := m.tab
				if open != m.tabs()[i] {
					t.Fatalf("%q: on %s, not %s", first, open, m.tabs()[i])
				}
				if first != "<esc>" && first != "x" {
					press(m, first)
				}
				press(m, "<tab><tab><tab>")
				if m.tab != open {
					t.Errorf("%q: tab went from %s to %s", first, open, m.tab)
				}
				for k := 0; m.tab == open && k < 9; k++ {
					press(m, "<shift+tab>")
				}
			}
			if m.tab != today {
				t.Errorf("%q: once around ends on %s", first, m.tab)
			}
		}
	}
	m, f, _ := start(day, "• a\n  • b\n")
	press(m, "<up><shift+tab>") // out first, and the page after that
	check(t, f, day, "• a\n• b\n")
	press(m, "<shift+tab>")
	if m.tab != scrap {
		t.Error(m.tab)
	}
}

func TestFirstPage(t *testing.T) {
	m, f, _ := start()
	if v := bare(m.View()); !strings.Contains(v, "This is today's page") || !strings.Contains(v, "ctrl+c close 9mm") {
		t.Error(v)
	}
	press(m, "call mom<enter>")
	if !strings.Contains(m.msg, "press ↑") {
		t.Error(m.msg)
	}
	press(m, "2:00 dentist<enter>")
	if !strings.Contains(m.msg, "space") {
		t.Error(m.msg)
	}
	press(m, "milk<enter>")
	if m.msg != "" {
		t.Error(m.msg)
	}
	check(t, f, day, "• call mom\n○ 2:00 dentist\n• milk\n")
	press(m, "help<enter>")
	if !m.help {
		t.Error("help should show the keys")
	}
	press(m, "<esc>exit<enter>")
	if !m.Quit {
		t.Error("exit should close it")
	}
	check(t, f, day, "• call mom\n○ 2:00 dentist\n• milk\n")
}
