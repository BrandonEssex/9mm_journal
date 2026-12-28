package journal

import (
	"errors"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
)

func book(files ...string) (*Journal, *Mem) {
	m := NewMem()
	for i := 0; i < len(files); i += 2 {
		m.Files[files[i]] = []byte(files[i+1])
	}
	return &Journal{Store: m}, m
}

func want(t *testing.T, m *Mem, name, text string) {
	t.Helper()
	if got := string(m.Files[name]); got != text {
		t.Errorf("%s\n got %q\nwant %q", name, got, text)
	}
}

func TestLines(t *testing.T) {
	for raw, w := range map[string]Line{
		"• a":     {Mark: Task, Text: "a"},
		"* a":     {Mark: Task, Text: "a"},
		"- a":     {Mark: Note, Text: "a"},
		"o a":     {Mark: Event, Text: "a"},
		"  x a":   {Pre: "  ", Mark: Done, Text: "a"},
		"on time": {Text: "on time"},
		"":        {},
		"•":       {Text: "•"},
	} {
		w.Raw = raw
		if got := ParseLine(raw); got != w {
			t.Errorf("%q: %+v", raw, got)
		}
	}
}

func TestTyped(t *testing.T) {
	for s, w := range map[string]string{"a": "• a", "- a": "– a", "o 2:00 a": "○ 2:00 a", "often": "• often", "\x1b[31mred": "• [31mred", "a\tb": "• a b"} {
		if l, ok := Typed(s); !ok || l.Raw != w {
			t.Errorf("%q gave %q", s, l.Raw)
		}
	}
	for _, s := range []string{"", "  ", "-", "- "} {
		if _, ok := Typed(s); ok {
			t.Errorf("%q was taken", s)
		}
	}
}

func TestProjects(t *testing.T) {
	for s, w := range map[string][]string{
		"fix +Kitchen tap": {"kitchen"}, "+a +b": {"a", "b"}, "1+1 and +3 and c++": nil,
		"see +kitchen, then": {"kitchen"}, "+étude": {"étude"}, "a+b": nil, "+two-words": {"two-words"},
	} {
		if got := Projects(s); !reflect.DeepEqual(got, w) {
			t.Errorf("%q: %v", s, got)
		}
	}
}

func TestHandWrittenPageIsKept(t *testing.T) {
	page := "# Tuesday\r\n\r\n* one\n\n  odd   spacing\n- [ ] box\n"
	j, m := book("2027-01-05.txt", page)
	if _, err := j.Add("2027-01-05", NewLine(Task, "two")); err != nil {
		t.Fatal(err)
	}
	want(t, m, "2027-01-05.txt", strings.ReplaceAll(page, "\r", "")+"• two\n")
}

func TestRoll(t *testing.T) {
	j, m := book(
		"2027-01-02.txt", "• old\nx done\n",
		"2027-01-04.txt", "• call\n– note\n• call\n",
		"2027-01-05.txt", "○ dentist\n• ahead\n",
		"2027-01-09.txt", "• later\n")
	if n, err := j.Roll("2027-01-05"); n != 3 || err != nil {
		t.Fatal(n, err)
	}
	want(t, m, "2027-01-02.txt", "> old\nx done\n")
	want(t, m, "2027-01-04.txt", "> call\n– note\n> call\n")
	want(t, m, "2027-01-05.txt", "• old\n• call\n• call\n○ dentist\n• ahead\n")
	want(t, m, "2027-01-09.txt", "• later\n")
	if n, _ := j.Roll("2027-01-05"); n != 0 {
		t.Error("rolled twice")
	}
}

// A run that stops after today's page is written, before the old one is marked, must not leave two of a task.
func TestRollStoppedHalfway(t *testing.T) {
	j, m := book("2027-01-04.txt", "• a\n• b\n", "2027-01-05.txt", "• a\n• b\n")
	if _, err := j.Roll("2027-01-05"); err != nil {
		t.Fatal(err)
	}
	want(t, m, "2027-01-05.txt", "• a\n• b\n")
	want(t, m, "2027-01-04.txt", "> a\n> b\n")
}

func TestMovesAndKeep(t *testing.T) {
	j, _ := book("2027-01-01.txt", "• a\n")
	n := 0
	for _, d := range []string{"2027-01-02", "2027-01-04", "2027-01-05"} {
		if _, err := j.Roll(d); err != nil {
			t.Fatal(err)
		}
		n++
		if got, _ := j.Moves(d, "a"); got != n {
			t.Errorf("%s: %d moves, want %d", d, got, n)
		}
	}
	if _, err := j.Keep("2027-01-05", "a"); err != nil {
		t.Fatal(err)
	}
	if got, _ := j.Moves("2027-01-05", "a"); got != 0 {
		t.Errorf("%d moves after keeping it", got)
	}
	j.Roll("2027-01-06")
	if got, _ := j.Moves("2027-01-06", "a"); got != 1 {
		t.Errorf("%d moves the day after keeping it", got)
	}
}

func TestProject(t *testing.T) {
	j, _ := book(
		"2027-01-04.txt", "> tap +kitchen\nx sink +kitchen\n",
		"2027-01-05.txt", "• tap +kitchen\n• milk\n",
		"scrap.txt", "  tile +kitchen    paint?\n+garden\n")
	f, err := j.Project("Kitchen")
	if err != nil || len(f) != 3 || f[0].Line.Text != "tap +kitchen" || f[1].Line.Text != "sink +kitchen" || f[2].Line.Text != "tile +kitchen" {
		t.Fatalf("%+v %v", f, err)
	}
	if ps, _ := j.ProjectNames(); !reflect.DeepEqual(ps, []string{"kitchen", "garden"}) {
		t.Error(ps)
	}
}

func TestChangeFindsTheLineOrLeavesIt(t *testing.T) {
	j, m := book("2027-01-05.txt", "• new\n• a\n")
	if _, err := j.Toggle(Ref{"2027-01-05.txt", 0, "• a"}); err != nil {
		t.Fatal(err)
	}
	want(t, m, "2027-01-05.txt", "• new\nx a\n")
	if _, err := j.Toggle(Ref{"2027-01-05.txt", 1, "• a"}); !errors.Is(err, ErrChanged) {
		t.Error(err)
	}
}

func TestUndo(t *testing.T) {
	j, m := book("2027-01-05.txt", "• a\n")
	u, err := j.MoveTo(Ref{"2027-01-05.txt", 0, "• a"}, "2027-01-06")
	if err != nil {
		t.Fatal(err)
	}
	want(t, m, "2027-01-05.txt", "> a\n")
	want(t, m, "2027-01-06.txt", "• a\n")
	if _, err := j.Undo(u); err != nil {
		t.Fatal(err)
	}
	want(t, m, "2027-01-05.txt", "• a\n")
	if _, ok := m.Files["2027-01-06.txt"]; ok {
		t.Error("tomorrow's page is still there")
	}
	u, _ = j.Add("2027-01-05", NewLine(Task, "b"))
	m.Files["2027-01-05.txt"] = []byte("• mine\n")
	if _, err := j.Undo(u); !errors.Is(err, ErrChanged) {
		t.Error("undo wrote over a change:", err)
	}
	want(t, m, "2027-01-05.txt", "• mine\n")
}

func TestDirTogether(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "pages")
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			j := &Journal{Store: NewDir(dir)}
			for k := 0; k < 25; k++ {
				if _, err := j.Add("2027-01-05", NewLine(Task, "a")); err != nil {
					t.Error(err)
				}
			}
		}()
	}
	wg.Wait()
	b, _ := os.ReadFile(filepath.Join(dir, "2027-01-05.txt"))
	if n := strings.Count(string(b), "\n"); n != 200 {
		t.Errorf("%d lines, want 200", n)
	}
	st, _ := os.Stat(filepath.Join(dir, "2027-01-05.txt"))
	if runtime.GOOS != "windows" && st.Mode().Perm() != 0o600 { // Windows goes by the folder's owner instead
		t.Error(st.Mode())
	}
	es, _ := os.ReadDir(dir)
	if len(es) != 2 {
		t.Errorf("left behind: %v", es)
	}
}

func TestSheetTyping(t *testing.T) {
	s := ParseSheet("tile  paint\n")
	for i, r := range "s!" {
		s.Type(4+i, 0, r)
	}
	if got := s.String(); got != "tiles! paint\n" {
		t.Errorf("%q", got)
	}
	s = ParseSheet("tie     paint\n")
	s.Type(2, 0, 'l') // inside a word: the gap gives way, paint stays put
	if got := s.String(); got != "tile    paint\n" {
		t.Errorf("%q", got)
	}
	s.Rub(3, 0)
	if got := s.String(); got != "tie     paint\n" {
		t.Errorf("%q", got)
	}
}

func TestSheetMove(t *testing.T) {
	s := ParseSheet("kitchen      paint\n  tile\n\nother\n")
	p := s.PieceAt(0, 0)
	if !p.Covers(3, 1) || p.Covers(13, 0) || p.Covers(0, 3) {
		t.Fatal(p)
	}
	p, ok := s.Move(p, 4, 0)
	if !ok || s.String() != "    kitchen  paint\n      tile\n\nother\n" {
		t.Errorf("%v %q", ok, s)
	}
	if _, ok := s.Move(p, 1, 0); ok {
		t.Error("ran into paint")
	}
	if _, ok := s.Move(p, 0, -1); ok {
		t.Error("left the paper")
	}
}

// Whatever is done to a scrap, the letters of the others stay where they were.
func TestSheetNothingElseMoves(t *testing.T) {
	r := rand.New(rand.NewSource(9))
	for n := 0; n < 20000; n++ {
		s := &Sheet{}
		for y := 0; y < 5; y++ {
			row := []rune{}
			for x := 0; x < 24; x++ {
				row = append(row, []rune("ab    ")[r.Intn(6)])
			}
			s.Rows = append(s.Rows, row)
		}
		x, y := r.Intn(24), r.Intn(5)
		p := s.PieceAt(x, y)
		if p == nil {
			continue
		}
		before := count(s)
		was := ParseSheet(s.String())
		to, _ := s.Move(p, r.Intn(5)-2, r.Intn(3)-1)
		if count(s) != before {
			t.Fatalf("letters lost\n%s\n%s", was, s)
		}
		for yy := 0; yy < 6; yy++ {
			for xx := 0; xx < 30; xx++ {
				if !p.Covers(xx, yy) && !to.Covers(xx, yy) && was.At(xx, yy) != s.At(xx, yy) {
					t.Fatalf("%d,%d moved\n%s\n%s", xx, yy, was, s)
				}
			}
		}
	}
}

func count(s *Sheet) int { return len(strings.Join(strings.Fields(s.String()), "")) }

func TestWeek(t *testing.T) {
	for _, d := range []string{"2027-01-04", "2027-01-07", "2027-01-10"} {
		if w := Week(d); w[0] != "2027-01-04" || w[6] != "2027-01-10" {
			t.Error(d, w)
		}
	}
}

func TestFind(t *testing.T) {
	m := NewMem()
	m.Files["2027-01-04.txt"] = []byte("> fix the tap\n– Émile has a wrench\n")
	m.Files["2027-01-05.txt"] = []byte("• fix the tap\n\nby hand\n")
	m.Files["scrap.txt"] = []byte("\ttap   wrench\n")
	j := &Journal{Store: m}
	for words, want := range map[string]string{
		"tap": "fix the tap|tap", "TAP fix": "fix the tap", "émile": "Émile has a wrench", "hand": "by hand", " ": "", "zz": "",
		"wrench": "Émile has a wrench|wrench",
	} {
		found, err := j.Find(words)
		var got []string
		for _, f := range found {
			got = append(got, f.Line.Text)
		}
		if err != nil || strings.Join(got, "|") != want {
			t.Errorf("%q: %q %v", words, got, err)
		}
	}
	if found, _ := j.Find("wrench"); found[1].X != 10 || found[1].Date != "" {
		t.Error(found[1])
	}
}

// Notepad can leave a mark at the start of a file.
func TestByteOrderMark(t *testing.T) {
	m := NewMem()
	m.Files["2027-01-05.txt"] = []byte("\ufeff• milk\r\n• eggs\r\n")
	m.Files["scrap.txt"] = []byte("\ufefftap\r\n")
	j := &Journal{Store: m}
	ls := j.Lines("2027-01-05")
	if len(ls) != 2 || ls[0].Line.Mark != Task {
		t.Fatal(ls)
	}
	if _, err := j.Toggle(ls[0].Ref); err != nil || string(m.Files["2027-01-05.txt"]) != "x milk\n• eggs\n" {
		t.Errorf("%v %q", err, m.Files["2027-01-05.txt"])
	}
	if s, _ := j.Scrap(); s.Text(0, 0) != "tap" {
		t.Errorf("%q", s.Text(0, 0))
	}
}

// What someone types comes back the same when they edit it, whatever it starts with.
func TestEditable(t *testing.T) {
	for typed, want := range map[string]string{
		"o ring for the pump": "• o ring for the pump", "O rings": "• O rings", "x ray the weld": "• x ray the weld",
		"* o dentist": "• o dentist", "* - 5 degrees": "• - 5 degrees", "o dentist": "○ dentist", "○ ring mom": "○ ring mom",
		"- o ring size?": "– o ring size?", "o ringing sound": "○ ringing sound",
	} {
		l, ok := Typed(typed)
		if !ok || l.Raw != want {
			t.Errorf("%q: %q, want %q", typed, l.Raw, want)
		}
		if p := ParseLine(l.Raw); p.Mark != l.Mark || p.Text != l.Text {
			t.Errorf("%q reads back as %q %q", l.Raw, p.Mark, p.Text)
		}
		if again, ok := Typed(l.Editable()); !ok || again.Raw != want {
			t.Errorf("%q: edited, it becomes %q", want, again.Raw)
		}
	}
	if l, _ := Copied("x done thing"); l.Raw != "x done thing" || l.Mark != Done {
		t.Error(l)
	}
	if l, _ := Copied("- x marks it"); l.Raw != "– x marks it" {
		t.Error(l)
	}
}

// A page from an old Windows editor keeps its letters.
func TestNotUTF8(t *testing.T) {
	j, m := book("2027-01-04.txt", "* caf\xe9 with Zo\xeb \x96 5\x80\r\n- caf\xe9 note\r\n", "scrap.txt", "caf\xe9\n")
	if _, err := j.Roll("2027-01-05"); err != nil {
		t.Fatal(err)
	}
	want(t, m, "2027-01-05.txt", "• café with Zoë – 5€\n")
	want(t, m, "2027-01-04.txt", "> café with Zoë – 5€\n- caf\xe9 note\n") // the line that didn't change is as it was
	if s, _ := j.Scrap(); s.Text(0, 0) != "café" {
		t.Error(s.Text(0, 0))
	}
}

func TestCarryKeepsIndent(t *testing.T) {
	j, m := book("2027-01-04.txt", "* parent\n  * nested\n")
	j.Roll("2027-01-05")
	want(t, m, "2027-01-05.txt", "• parent\n  • nested\n")
}

func TestLetGo(t *testing.T) {
	j, m := book("2027-01-04.txt", "• fix tap\n• old\n", "2027-01-05.txt", "• new\n")
	j.Roll("2027-01-05")
	ls, _ := j.Day("2027-01-05")
	if _, err := j.Change(Ref{"2027-01-05.txt", 0, ls[0].Raw}, func(l Line) *Line { l = l.Set(Task, "fix tap today"); return &l }); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"• old", "• new"} {
		if _, err := j.LetGo(Ref{"2027-01-05.txt", 1, s}); err != nil {
			t.Fatal(err)
		}
	}
	want(t, m, "2027-01-05.txt", "• fix tap today\n")
	want(t, m, ".letgo", "2027-01-05 old\n") // new never was anywhere else
	for words, n := range map[string]int{"tap": 1, "old": 1, "new": 0} {
		if found, _ := j.Find(words); len(found) != n {
			t.Errorf("%s: %v", words, found)
		}
	}
}

type broken struct{ *Mem }

func (b broken) Read(name string) ([]byte, error) {
	if name == "2020-01-01.txt" {
		return nil, errors.New("no")
	}
	return b.Mem.Read(name)
}

// One page that can't be read doesn't stop the others.
func TestUnreadablePage(t *testing.T) {
	_, m := book("2020-01-01.txt", "• lost +a\n", "2027-01-04.txt", "• milk +b\n")
	j := &Journal{Store: broken{m}}
	if n, err := j.Roll("2027-01-05"); n != 1 || err != nil || j.Skipped == nil {
		t.Error(n, err, j.Skipped)
	}
	if ps, err := j.ProjectNames(); len(ps) != 1 || err != nil {
		t.Error(ps, err)
	}
	if found, err := j.Find("milk"); len(found) != 1 || err != nil {
		t.Error(found, err)
	}
}

func TestCopied(t *testing.T) {
	for s, w := range map[string]string{"x done": "x done", "x ray the weld": "• x ray the weld", "* x marks it": "• x marks it", "x o ring": "x o ring"} {
		if l, ok := Copied(s); !ok || l.Raw != w {
			t.Errorf("%q gave %q", s, l.Raw)
		}
	}
}

func TestParseDay(t *testing.T) {
	const today = "2027-01-05" // a Tuesday
	for s, w := range map[string]string{
		"today": today, "Tomorrow": "2027-01-06", "yesterday": "2027-01-04",
		"thu": "2027-01-07", "tuesday": "2027-01-12", "mon": "2027-01-11", "last fri": "2027-01-01", "last tue": "2026-12-29",
		"last mon": "2027-01-04", "next mon": "2027-01-11", "next thu": "2027-01-14", "next sun": "2027-01-17",
		"+21": "2027-01-26", "+3w": "2027-01-26", "-1": "2027-01-04", "+2d": "2027-01-07",
		"1/14": "2027-01-14", "1/4": "2028-01-04", "jan 14": "2027-01-14", "14 January": "2027-01-14", "sept. 3": "2027-09-03",
		"jan 14, 2029": "2029-01-14", "2/29": "2028-02-29", "2027-03-01": "2027-03-01", "15": "2027-01-15", "3rd": "2027-02-03",
		"2/30": "", "13/1": "", "someday": "", "th": "", "": "", "0": "", "last": "", "0/3": "", "2027-02-30": "", "last 5": "",
	} {
		if d, ok := ParseDay(s, today, false); d != w && (ok || w != "") {
			t.Errorf("%q: %q, not %q", s, d, w)
		}
	}
	for s, w := range map[string]string{"1/4": "2027-01-04", "12/20": "2026-12-20", "1/14": "2027-01-14"} {
		if d, _ := ParseDay(s, today, true); d != w {
			t.Errorf("near %q: %q, not %q", s, d, w)
		}
	}
}

func TestChores(t *testing.T) {
	for s, on := range map[string]string{
		"mon trash": "2027-01-11", "mon,thu water": "2027-01-07", "weekday stretch": "2027-01-08", "day x": "2027-01-10",
		"31 rent": "2027-02-28", "1 rent": "2027-02-01", "4/15 taxes": "2027-04-15", "Mondays trash": "2027-01-11",
	} {
		if c, ok := ParseChore(s); !ok || !c.On(on) || c.On(AddDays(on, 1)) && !strings.HasPrefix(s, "day") {
			t.Error(s, ok)
		}
	}
	for _, s := range []string{"mon", "", "someday x", "32 x", "13/1 x", "mon, x", "# a comment", "mon -"} {
		if _, ok := ParseChore(s); ok {
			t.Error(s)
		}
	}
	every := "# mine\nmon take out trash\n1 pay rent +house\nsun o 10:00 market\ntue water plants\n"
	j, m := book("every.txt", every, "2027-01-05.txt", "• water plants\n")
	j.Roll("2027-01-05") // the first time, only today's, and it's there already
	want(t, m, "2027-01-05.txt", "• water plants\n")
	want(t, m, ".every", "2027-01-05\n")
	m.Files["2027-01-05.txt"] = []byte("x water plants\n")
	j.Roll("2027-01-05")
	want(t, m, "2027-01-05.txt", "x water plants\n")
	j.Roll("2027-02-02") // four weeks away: a missed chore comes once, a missed event doesn't
	want(t, m, "2027-02-02.txt", "• take out trash\n• pay rent +house\n• water plants\n")
	want(t, m, "every.txt", every)
	j, m = book("every.txt", "sun take out trash\n", ".every", "2027-01-06\n")
	if n, _ := j.Roll("2027-01-05"); n != 0 || len(m.Files) != 2 { // a clock set back
		t.Error(n, m.Files)
	}
	c, _ := ParseChore("tue call Mom")
	u, err := j.AddChore(c, "2027-01-05")
	if err != nil {
		t.Fatal(err)
	}
	want(t, m, "every.txt", "sun take out trash\ntue call Mom\n")
	want(t, m, "2027-01-05.txt", "• call Mom\n")
	j.Undo(u)
	want(t, m, "every.txt", "sun take out trash\n")
}

func TestWaiting(t *testing.T) {
	j, m := book("2027-01-01.txt", "~ Dave: rules +work\n")
	for i := 2; i <= 6; i++ {
		j.Roll("2027-01-0" + string(rune('0'+i)))
	}
	want(t, m, "2027-01-06.txt", "~ Dave: rules +work\n")
	want(t, m, "2027-01-05.txt", "> Dave: rules +work\n")
	if left, done := j.Left("2027-01-06"); left+done != 0 {
		t.Error(left, done)
	}
	ls, _ := j.Day("2027-01-06")
	if _, err := j.Toggle(Ref{"2027-01-06.txt", 0, ls[0].Raw}); err != nil {
		t.Fatal(err)
	}
	want(t, m, "2027-01-06.txt", "• Dave: rules +work\n")
	if n, _ := j.Moves("2027-01-06", "Dave: rules +work"); n != 0 {
		t.Error("the wait counted against it", n)
	}
	j.Wait(Ref{"2027-01-06.txt", 0, "• Dave: rules +work"})
	want(t, m, "2027-01-06.txt", "~ Dave: rules +work\n")
}

func all(Line) bool { return true }

const tree = "• a\n  • b\n    – c\n  x d\n\n• e\n"

func ref(m *Mem, i int) Ref {
	return Ref{"2027-01-05.txt", i, strings.Split(string(m.Files["2027-01-05.txt"]), "\n")[i]}
}

func TestSlide(t *testing.T) {
	for _, c := range []struct {
		line, by int
		want     string
	}{
		{0, 1, "• e\n\n• a\n  • b\n    – c\n  x d\n"},
		{5, -1, "• e\n\n• a\n  • b\n    – c\n  x d\n"},
		{1, 1, "• a\n  x d\n  • b\n    – c\n\n• e\n"},
		{3, -1, "• a\n  x d\n  • b\n    – c\n\n• e\n"},
		{1, -1, tree}, {3, 1, tree}, {2, -1, tree}, {0, -1, tree}, {5, 1, tree},
	} {
		j, m := book("2027-01-05.txt", tree)
		r := ref(m, c.line)
		u, to, err := j.Slide(r, c.by, all)
		if err != nil {
			t.Fatal(err)
		}
		want(t, m, "2027-01-05.txt", c.want)
		if ref(m, to.Index).Raw != r.Raw {
			t.Errorf("line %d by %d is said to be at %d", c.line, c.by, to.Index)
		}
		j.Undo(u)
		want(t, m, "2027-01-05.txt", tree)
	}
	j, m := book("2027-01-05.txt", "* a\nplain\n> gone\n• b\n") // past what isn't shown
	j.Slide(ref(m, 3), -1, func(l Line) bool { return !l.Gone() })
	want(t, m, "2027-01-05.txt", "* a\n• b\n> gone\nplain\n")
}

func TestNest(t *testing.T) {
	for _, c := range []struct {
		line, by int
		want     string
	}{
		{5, 1, "• a\n  • b\n    – c\n  x d\n\n  • e\n"},
		{3, 1, "• a\n  • b\n    – c\n    x d\n\n• e\n"},
		{1, -1, "• a\n  x d\n• b\n  – c\n\n• e\n"},
		{2, -1, "• a\n  • b\n  – c\n  x d\n\n• e\n"},
		{0, 1, tree}, {1, 1, tree}, {0, -1, tree},
	} {
		j, m := book("2027-01-05.txt", tree)
		u, to, err := j.Nest(ref(m, c.line), c.by)
		if err != nil {
			t.Fatal(err)
		}
		want(t, m, "2027-01-05.txt", c.want)
		if got := ref(m, to.Index).Raw; got != to.Raw {
			t.Errorf("line %d by %d: %q at %d, not %q", c.line, c.by, got, to.Index, to.Raw)
		}
		j.Undo(u)
		want(t, m, "2027-01-05.txt", tree)
	}
	j, m := book("2027-01-05.txt", "* a\n\t- b\n* c\n") // a page that uses tabs goes on using them
	j.Nest(ref(m, 2), 1)
	want(t, m, "2027-01-05.txt", "* a\n\t- b\n\t* c\n")
}

func TestUnder(t *testing.T) {
	for _, c := range []struct {
		line, up int
		want     string
	}{
		{0, 0, "• a\n  • b\n    – c\n  x d\n  • new\n\n• e\n"},
		{2, 0, "• a\n  • b\n    – c\n      • new\n  x d\n\n• e\n"},
		{2, 1, "• a\n  • b\n    – c\n    • new\n  x d\n\n• e\n"},
		{2, 2, "• a\n  • b\n    – c\n  x d\n  • new\n\n• e\n"},
		{2, 3, "• a\n  • b\n    – c\n  x d\n• new\n\n• e\n"},
		{2, 9, "• a\n  • b\n    – c\n  x d\n• new\n\n• e\n"},
		{5, 0, "• a\n  • b\n    – c\n  x d\n\n• e\n  • new\n"},
	} {
		j, m := book("2027-01-05.txt", tree)
		_, last, err := j.Under(ref(m, c.line), c.up, NewLine(Task, "new"))
		if err != nil {
			t.Fatal(err)
		}
		want(t, m, "2027-01-05.txt", c.want)
		if got := ref(m, last.Index).Raw; got != last.Raw {
			t.Errorf("line %d up %d: %q at %d", c.line, c.up, got, last.Index)
		}
	}
	j, m := book("2027-01-05.txt", tree)
	if _, _, err := j.Under(Ref{"2027-01-05.txt", 0, "• other"}, 0, NewLine(Task, "new")); err != ErrChanged {
		t.Error(err)
	}
	want(t, m, "2027-01-05.txt", tree)
}

// What's under a line goes where it goes. What's done stays, and so does an event when the day turns.
func TestTogether(t *testing.T) {
	const page = "• a\n  • b\n  x c\n    – d\n  ○ e\n    ~ f\n• g\n"
	j, m := book("2027-01-05.txt", page)
	u, err := j.MoveTo(ref(m, 0), "2027-01-07")
	if err != nil {
		t.Fatal(err)
	}
	want(t, m, "2027-01-05.txt", "> a\n  > b\n  x c\n    > d\n  > e\n    > f\n• g\n")
	want(t, m, "2027-01-07.txt", "• a\n  • b\n  – d\n  ○ e\n    ~ f\n")
	j.Undo(u)
	want(t, m, "2027-01-05.txt", page)
	u, _ = j.MoveTo(ref(m, 5), "2027-01-07") // on its own, it's under nothing there
	want(t, m, "2027-01-07.txt", "~ f\n")
	j.Undo(u)
	u, _ = j.LetGo(ref(m, 0))
	want(t, m, "2027-01-05.txt", "• g\n")
	j.Undo(u)
	j.Roll("2027-01-06")
	want(t, m, "2027-01-05.txt", "> a\n  > b\n  x c\n    – d\n  ○ e\n    > f\n> g\n")
	want(t, m, "2027-01-06.txt", "• a\n  • b\n  ~ f\n• g\n")
}

func TestProjectsNow(t *testing.T) {
	j, _ := book("2026-01-05.txt", "x a +old\n• b +open\n", "2027-01-01.txt", "x c +new\n", "2027-02-01.txt", "○ d +ahead\n", "scrap.txt", "+idea\n")
	all, live, err := j.ProjectsNow("2027-01-05")
	if err != nil || strings.Join(live, " ") != "ahead idea new open" || len(all) != 5 {
		t.Error(all, live, err)
	}
}

func TestBoxes(t *testing.T) {
	for s, w := range map[string]string{"- [ ] buy milk": "• buy milk", "* [x] buy milk": "x buy milk", "1. [ ] buy": "• buy", "- [X] a": "x a", "- [link] a": "– [link] a", "~ Dave": "~ Dave"} {
		if l, ok := Typed(s); !ok || l.Raw != w {
			t.Errorf("%q: %q", s, l.Raw)
		}
	}
}

// Undo works when another program has written on the same page since, as long as the lines are still there.
func TestUndoBesideOthers(t *testing.T) {
	const f = "2027-01-05.txt"
	at := func(j *Journal, i int) Ref { ls, _ := j.Day("2027-01-05"); return Ref{f, i, ls[i].Raw} }
	for _, c := range []struct {
		name, after, want, again string
		act                      func(*Journal) (Undo, error)
	}{
		{"delete", "x a\n• c\n• new\n", "x a\n• b\n• c\n• new\n", "x a\n• c\n• new\n",
			func(j *Journal) (Undo, error) { return j.LetGo(at(j, 1)) }},
		{"tick", "• new\n• a\nx b\n", "• new\n• a\n• b\n", "• new\n• a\nx b\n",
			func(j *Journal) (Undo, error) { return j.Toggle(at(j, 1)) }},
		{"swap", "• b\n• a\nx c\n", "• a\n• b\nx c\n", "• b\n• a\nx c\n",
			func(j *Journal) (Undo, error) { u, _, err := j.Slide(at(j, 0), 1, all); return u, err }},
		{"add", "x a\n• b\n• c\n• d\n", "x a\n• b\n• c\n", "x a\n• b\n• c\n• d\n",
			func(j *Journal) (Undo, error) { return j.Add("2027-01-05", NewLine(Task, "d")) }},
	} {
		j, m := book(f, "• a\n• b\n• c\n")
		u, err := c.act(j)
		if err != nil {
			t.Fatal(err)
		}
		m.Files[f] = []byte(c.after)
		r, err := j.Undo(u)
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
		}
		want(t, m, f, c.want)
		if _, err := j.Undo(r); err != nil {
			t.Errorf("%s: %v", c.name, err)
		}
		want(t, m, f, c.again)
	}
}

// A nested task whose parent stays behind has nothing to hang from on the new page.
func TestCarryAlone(t *testing.T) {
	j, m := book("2027-01-03.txt", "• oscar\n", "2027-01-04.txt", "x papa\n  • seal kit\n• bay\n  – a note\n  • sweep\n    • corners\n")
	j.Roll("2027-01-05")
	want(t, m, "2027-01-05.txt", "• oscar\n• seal kit\n• bay\n  – a note\n  • sweep\n    • corners\n")
}

// A chore another program already wrote down, on a day 9mm wasn't opened, doesn't come again.
func TestChoreDoneElsewhere(t *testing.T) {
	j, m := book("every.txt", "sat trash\nsun rake\nsat sweep\n", ".every", "2027-01-01\n", "2027-01-02.txt", "x trash\n", ".letgo", "2027-01-03 sweep\n")
	j.Roll("2027-01-05")
	want(t, m, "2027-01-05.txt", "• rake\n")
}

func TestTimesAreEvents(t *testing.T) {
	for _, s := range []string{"2:00 dentist", "3pm call Ana", "3 PM call Ana", "14:30 standup", "9:30am bus", "9-10am class", "2:00-3:00 review", "2:00 pm – 3:00 pm review", "12:15, lunch"} {
		if l, _ := Typed(s); l.Mark != Event || l.Text != s {
			t.Errorf("%q: %q %q", s, l.Mark, l.Text)
		}
	}
	for _, s := range []string{"2 eggs", "3:1 mix for the grout", "3pm", "2:00", "25:00 late", "10 am", "5 amp fuse", "call at 3pm", "1/14 pay rent"} {
		if l, _ := Typed(s); l.Mark != Task {
			t.Errorf("%q: %q", s, l.Mark)
		}
	}
	l, _ := Typed("* 2:00 is when it leaks")
	if l.Mark != Task || l.Editable() != "* 2:00 is when it leaks" {
		t.Errorf("%q %q", l.Mark, l.Editable())
	}
}
