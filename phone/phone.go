// Package phone is what the iPhone app asks of the journal. The app draws the pages and takes the taps; everything that
// reads or changes a page happens here, with the same code the terminal app uses. Questions and answers are JSON.
package phone

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/BrandonEssex/9mm_journal/journal"
)

// App is one open journal.
type App struct {
	j    *journal.Journal
	dir  journal.Store // the pages on this phone
	base journal.Store // what they said when they last matched the shared folder
	undo []journal.Undo
}

const undos = 50

// Ref is one line on a page.
type Ref struct {
	Date string `json:"date"`
	At   int    `json:"at"`
	Raw  string `json:"raw"`
}

func (r Ref) ref() journal.Ref { return journal.Ref{File: r.Date + ".txt", Index: r.At, Raw: r.Raw} }

func from(r journal.Ref) *Ref {
	return &Ref{Date: strings.TrimSuffix(r.File, ".txt"), At: r.Index, Raw: r.Raw}
}

// Line is a line as the app shows it.
type Line struct {
	Ref   Ref    `json:"ref"`
	Depth int    `json:"depth"` // how many lines it's under
	Kids  int    `json:"kids"`  // how many are under it
	Mark  string `json:"mark"`
	Text  string `json:"text"`
	Days  int    `json:"days,omitempty"` // how many days in a row it has come along, when that's worth asking about
}

// Day is a page.
type Day struct {
	Date  string `json:"date"`
	Lines []Line `json:"lines"`
	Left  int    `json:"left"`
}

// Ask is a question. Do says which one; the rest is what that one needs.
type Ask struct {
	Do    string            `json:"do"`
	Dir   string            `json:"dir"`
	Base  string            `json:"base"`
	Date  string            `json:"date"`
	Today string            `json:"today"`
	Ref   *Ref              `json:"ref"`
	Text  string            `json:"text"`
	Mark  string            `json:"mark"`
	By    int               `json:"by"`
	Files map[string]string `json:"files"`
	Scrap *Scrap            `json:"scrap"` // the one on the sheet it's about
	X     int               `json:"x"`
	Y     int               `json:"y"`
	// Coming are files the shared folder has but this phone hasn't fetched yet.
	Coming []string `json:"coming"`
	When   string   `json:"when"`  // when a chore comes back: "mon,thu"
	Boxes  []Box    `json:"boxes"` // what was read on a photo
	Lines  []Line   `json:"lines"` // lines to write as they are
}

// Answer is what comes back. Error is empty when it worked, and "changed" when the line is no longer what it was.
type Answer struct {
	Error    string            `json:"error,omitempty"`
	Days     []Day             `json:"days,omitempty"`
	Ref      *Ref              `json:"ref,omitempty"` // the line it was about, where it is now
	Text     string            `json:"text,omitempty"`
	Undo     bool              `json:"undo"` // there's something to undo
	Files    map[string]string `json:"files,omitempty"`
	Scraps   []Scrap           `json:"scraps,omitempty"`
	Projects []string          `json:"projects,omitempty"`
	At       int               `json:"at"`
	Deep     int               `json:"deep"`
	Count    int               `json:"count"`          // how many lines were written
	Gone     []Line            `json:"gone,omitempty"` // found, but deleted
	Chores   []Chore           `json:"chores,omitempty"`
	Glance   []Glance          `json:"glance,omitempty"`
	Lines    []Line            `json:"lines,omitempty"` // what a photo says
}

// Call answers one question.
func (a *App) Call(ask []byte) []byte {
	var q Ask
	out := &Answer{}
	err := json.Unmarshal(ask, &q)
	if err == nil {
		out, err = a.answer(q)
	}
	if out == nil {
		out = &Answer{}
	}
	if errors.Is(err, journal.ErrChanged) {
		out.Error = "changed"
	} else if err != nil {
		out.Error = err.Error()
	}
	out.Undo = len(a.undo) > 0
	b, _ := json.Marshal(out)
	return b
}

func (a *App) open(dir, base journal.Store) {
	a.dir, a.base = dir, base
	a.j, a.undo = &journal.Journal{Store: dir}, nil
}

var marks = map[string]rune{"task": journal.Task, "done": journal.Done, "event": journal.Event, "note": journal.Note, "waiting": journal.Waiting}

func markName(r rune) string {
	for n, m := range marks {
		if m == r {
			return n
		}
	}
	return "plain"
}

func (a *App) answer(q Ask) (*Answer, error) {
	if q.Do == "open" {
		a.open(journal.NewDir(q.Dir), journal.NewDir(q.Base))
		return nil, nil
	}
	if a.j == nil {
		return nil, errors.New("the journal isn't open")
	}
	switch q.Do {
	case "undo":
		if len(a.undo) == 0 {
			return nil, nil
		}
		last := a.undo[len(a.undo)-1]
		a.undo = a.undo[:len(a.undo)-1]
		_, err := a.j.Undo(last)
		return nil, err
	case "roll":
		_, err := a.j.Roll(q.Today)
		return nil, err
	case "tidy":
		return nil, a.tidy()
	case "place": // where a line that's about to be written goes: which line it comes before, and how deep it is
		if q.Ref == nil {
			ls, err := a.j.Day(q.Date)
			return &Answer{At: len(ls)}, err
		}
		at, _, deep, err := a.j.Place(q.Ref.ref(), q.By)
		return &Answer{At: at, Deep: max(0, deep+1-q.By)}, err
	case "paste":
		return a.paste(q)
	case "paper": // a photo of a written page, as lines to look over
		return &Answer{Lines: paper(q.Boxes)}, nil
	case "enter":
		return a.enter(q)
	case "day":
		d := a.day(q.Date)
		if q.Date == q.Today {
			for i, l := range d.Lines {
				if l.Mark != "task" {
					continue
				}
				if n, err := a.j.Moves(q.Date, l.Text); err == nil && n >= journal.AskAfter {
					d.Lines[i].Days = n
				}
			}
		}
		return &Answer{Days: []Day{d}}, nil
	case "keep":
		u, err := a.j.Keep(q.Date, q.Text)
		if err == nil {
			a.did(u)
		}
		return nil, err
	case "chore", "unchore", "chores", "said":
		return a.chore(q)
	case "glance":
		return &Answer{Glance: a.glance(q.Today, 7)}, nil
	case "week":
		out := &Answer{}
		for _, d := range journal.Week(q.Date) {
			out.Days = append(out.Days, a.day(d))
		}
		return out, nil
	case "month": // every day of the month this date is in
		if !journal.IsDate(q.Date) {
			return nil, fmt.Errorf("%q isn't a day", q.Date)
		}
		out := &Answer{}
		for d := q.Date[:8] + "01"; d[:7] == q.Date[:7]; d = journal.AddDays(d, 1) {
			out.Days = append(out.Days, a.day(d))
		}
		return out, nil
	case "scrap", "scrapwrite", "scrapmove", "scraplift":
		return a.scrap(q)
	case "find":
		return a.search(q.Text, q.Today)
	case "kind": // what a line would be, if nothing else is picked for it
		if l, ok := journal.Typed(q.Text); ok {
			return &Answer{Text: markName(l.Mark)}, nil
		}
		return nil, nil
	case "fresh": // nothing has been written yet, on any day
		ds, err := a.j.Days()
		if err == nil && len(ds) == 0 {
			return &Answer{Text: "yes"}, nil
		}
		return nil, err
	case "merge":
		return a.merge(q.Files, q.Coming)
	case "take":
		return nil, a.take(q.Files)
	case "merged":
		return nil, a.merged(q.Files)
	}
	if q.Do == "add" && q.Ref == nil {
		l, ok := read(q)
		if !ok || !journal.IsDate(q.Date) {
			return nil, nil
		}
		u, err := a.j.Add(q.Date, l)
		if err != nil {
			return nil, err
		}
		a.did(u)
		ls, err := a.j.Day(q.Date)
		return &Answer{Ref: &Ref{q.Date, len(ls) - 1, l.Raw}}, err
	}
	if q.Ref == nil {
		return nil, fmt.Errorf("%q needs a line", q.Do)
	}
	return a.line(q)
}

// line does something to one line.
func (a *App) line(q Ask) (*Answer, error) {
	r := q.Ref.ref()
	var u journal.Undo
	var err error
	at := r
	same := func(f func(l journal.Line) journal.Line) {
		u, err = a.j.Change(r, func(l journal.Line) *journal.Line {
			l = f(l)
			at.Raw = l.Raw
			return &l
		})
	}
	switch q.Do {
	case "add": // by 0 goes under the line, 1 beside it
		l, ok := read(q)
		if !ok {
			return nil, nil
		}
		u, at, err = a.j.Under(r, q.By, l)
	case "words":
		text := strings.TrimSpace(journal.Clean(q.Text))
		if text == "" {
			return nil, nil
		}
		same(func(l journal.Line) journal.Line {
			// "milk" that becomes "3pm milk" is an event now, as long as nobody had picked the kind by hand
			if was, ok := journal.Typed(l.Text); ok && was.Mark == l.Mark {
				if now, ok := journal.Typed(text); ok && now.Mark != journal.Done {
					return l.Set(now.Mark, now.Text)
				}
			}
			return l.Set(l.Mark, text)
		})
	case "mark":
		m, ok := marks[q.Mark]
		if !ok {
			return nil, fmt.Errorf("no mark called %q", q.Mark)
		}
		if m == journal.Task && journal.ParseLine(q.Ref.Raw).Mark == journal.Waiting {
			if u, err = a.j.Wait(r); err == nil { // the days it waited aren't held against it
				at = a.now(r)
			}
			break
		}
		same(func(l journal.Line) journal.Line { return l.Set(m, l.Text) })
	case "toggle":
		if u, err = a.j.Toggle(r); err == nil {
			at = a.now(r)
		}
	case "finish": // like toggle, but something that was waiting is done too
		if journal.ParseLine(r.Raw).Open() {
			u, err = a.j.Finish(r)
		} else {
			u, err = a.j.Toggle(r)
		}
		if err == nil {
			at = a.now(r)
		}
	case "first":
		u, at, err = a.j.First(r)
	case "shelve":
		u, err = a.j.Shelve(r, func(s *journal.Sheet, rows []string) {
			rows = rowsOf(strings.Join(rows, "\n"))
			x, y := near(s, rows, 2, len(s.Rows)+1)
			write(s, rows, x, y)
		})
	case "nest":
		u, at, err = a.j.Nest(r, q.By)
	case "slide":
		u, at, err = a.j.Slide(r, q.By, func(l journal.Line) bool { return !l.Gone() })
	case "move":
		if !journal.IsDate(q.Date) {
			return nil, fmt.Errorf("%q isn't a day", q.Date)
		}
		u, err = a.j.MoveTo(r, q.Date)
	case "drop":
		u, err = a.j.Delete(r)
	case "text":
		return a.text(r)
	default:
		return nil, fmt.Errorf("no such thing as %q", q.Do)
	}
	if err != nil {
		return nil, err
	}
	a.did(u)
	return &Answer{Ref: from(at)}, nil
}

// paste writes a list that was copied somewhere else: every row a line, and what's under what stays that way.
func (a *App) paste(q Ask) (*Answer, error) {
	rows := strings.Split(strings.NewReplacer("\r\n", "\n", "\r", "\n", "\u2028", "\n", "\u2029", "\n").Replace(q.Text), "\n")
	add := journal.Outline(rows, journal.Copied)
	if len(add) == 0 {
		return nil, nil
	}
	var u journal.Undo
	var last journal.Ref
	var err error
	if q.Ref != nil {
		u, last, err = a.j.Under(q.Ref.ref(), q.By, add...)
	} else if !journal.IsDate(q.Date) {
		return nil, fmt.Errorf("%q isn't a day", q.Date)
	} else if u, err = a.j.Add(q.Date, add...); err == nil {
		var ls []journal.Line
		ls, err = a.j.Day(q.Date)
		last = journal.Ref{File: q.Date + ".txt", Index: len(ls) - 1, Raw: add[len(add)-1].Raw}
	}
	if err != nil {
		return nil, err
	}
	a.did(u)
	return &Answer{Ref: from(last), Count: len(add)}, nil
}

// tidy takes away the "…" that the first build of the app could leave behind when it was closed while a line was
// being written.
func (a *App) tidy() error {
	days, err := a.j.Days()
	if err != nil {
		return err
	}
	for _, d := range days[max(0, len(days)-30):] {
		for _, f := range a.j.Written(d) {
			if f.Line.Text == "…" {
				if _, err := a.j.Change(f.Ref, func(journal.Line) *journal.Line { return nil }); err != nil {
					return err
				}
				break // the lines after it have moved up; the rest wait for the next time
			}
		}
	}
	return nil
}

// now is a line after its mark changed: the words are the same and so is the place.
func (a *App) now(r journal.Ref) journal.Ref {
	ls, _ := a.j.Day(strings.TrimSuffix(r.File, ".txt"))
	was := journal.ParseLine(r.Raw)
	for i, l := range ls {
		if l.Text == was.Text && l.Pre == was.Pre && (r.Raw == l.Raw || i == r.Index) {
			r.Index, r.Raw = i, l.Raw
			if i == r.Index {
				break
			}
		}
	}
	return r
}

func (a *App) did(u journal.Undo) {
	if len(u) > 0 {
		a.undo = append(a.undo, u)
		a.undo = a.undo[max(0, len(a.undo)-undos):]
	}
}

// read is a line someone typed. With a mark picked the words are taken as they are; without one "- words" is a note and
// "o words" an event, like in the terminal.
func read(q Ask) (journal.Line, bool) {
	if m, ok := marks[q.Mark]; ok {
		text := strings.TrimSpace(journal.Clean(q.Text))
		return journal.NewLine(m, text), text != ""
	}
	return journal.Typed(q.Text)
}

func (a *App) day(date string) Day {
	out := Day{Date: date, Lines: []Line{}}
	ls, err := a.j.Day(date)
	if err != nil {
		return out
	}
	var in []int // where the lines that this one could be under start, and which they are
	var who []int
	for _, f := range a.j.Lines(date) {
		l := f.Line
		at := len(strings.ReplaceAll(l.Pre, "\t", "    "))
		for len(in) > 0 && in[len(in)-1] >= at {
			in, who = in[:len(in)-1], who[:len(who)-1]
		}
		for _, w := range who {
			out.Lines[w].Kids++
		}
		out.Lines = append(out.Lines, Line{Ref: *from(f.Ref), Depth: len(in), Mark: markName(l.Mark), Text: journal.Clean(l.Text)})
		if l.Mark != journal.Plain {
			in, who = append(in, at), append(who, len(out.Lines)-1)
		}
	}
	for _, l := range ls {
		if l.Mark == journal.Task {
			out.Left++
		}
	}
	return out
}

// text is a line and what's under it as a Markdown list, for other apps to read.
func (a *App) text(r journal.Ref) (*Answer, error) {
	d := a.day(strings.TrimSuffix(r.File, ".txt"))
	i := slices.IndexFunc(d.Lines, func(l Line) bool { return l.Ref.At == r.Index && l.Ref.Raw == r.Raw })
	if i < 0 {
		return nil, journal.ErrChanged
	}
	var b strings.Builder
	for _, l := range d.Lines[i : i+1+d.Lines[i].Kids] {
		b.WriteString(strings.Repeat("  ", l.Depth-d.Lines[i].Depth))
		switch l.Mark {
		case "task":
			b.WriteString("- [ ] " + l.Text)
		case "done":
			b.WriteString("- [x] " + l.Text)
		case "waiting":
			b.WriteString("- " + l.Text + " (waiting)")
		default:
			b.WriteString("- " + l.Text)
		}
		b.WriteByte('\n')
	}
	return &Answer{Text: b.String()}, nil
}

// merge joins the shared folder's files with the ones on this phone. The phone's are written here; the ones the shared
// folder should get come back in the answer.
//
// The terminal app takes a page's file away when its last line goes. So a page that was in the shared folder before and
// isn't now was cleared there, but only when just one or two are missing: a folder that has lost more than that is one
// that hasn't arrived yet. A copy of what was cleared stays beside the base.
func (a *App) merge(shared map[string]string, coming []string) (*Answer, error) {
	unlock, err := a.dir.Lock()
	if err != nil {
		return nil, err
	}
	defer unlock()
	names := []string{".kept", ".letgo", ".every"}
	mine, err := a.dir.List()
	if err != nil {
		return nil, err
	}
	names = append(names, mine...)
	for n := range shared {
		if !slices.Contains(names, n) {
			names = append(names, n)
		}
	}
	slices.Sort(names)
	names = slices.Compact(names)
	missing := 0
	for _, n := range names {
		if _, there := shared[n]; !there && !slices.Contains(coming, n) {
			if b, _ := a.base.Read(n); len(b) > 0 {
				missing++
			}
		}
	}
	out := &Answer{Files: map[string]string{}}
	three := map[string]*copies{}
	for _, n := range names {
		if !journal.Ours(n) || slices.Contains(coming, n) {
			continue
		}
		m, err := a.dir.Read(n)
		if err != nil {
			return out, err
		}
		base, err := a.base.Read(n)
		if err != nil {
			return out, err
		}
		t, there := shared[n]
		if !there && len(base) > 0 && missing <= 2 && len(shared) > 0 && strings.HasSuffix(n, ".txt") {
			if err := a.base.Write("cleared-"+n, base); err != nil {
				return out, err
			}
			there = true
		}
		now := m
		if there {
			if now = journal.Merge(n, base, m, []byte(t)); len(now) == 0 {
				now = nil
			}
		}
		if there || n == ".letgo" {
			three[n] = &copies{string(base), string(m), t}
		}
		if string(now) != string(m) {
			if err := a.dir.Write(n, now); err != nil {
				return out, err
			}
		}
		if string(now) != t {
			out.Files[n] = string(now) // one with nothing left on it goes back empty
		} else if err := a.keep(n, now); err != nil {
			return out, err
		}
	}
	return out, a.settle(three, coming, out.Files)
}

// take joins copies that iCloud set aside, when two devices saved a file at the same moment, into the ones on this phone.
func (a *App) take(files map[string]string) error {
	unlock, err := a.dir.Lock()
	if err != nil {
		return err
	}
	defer unlock()
	for n, s := range files {
		if !journal.Ours(n) {
			continue
		}
		m, err := a.dir.Read(n)
		if err != nil {
			return err
		}
		base, err := a.base.Read(n)
		if err != nil {
			return err
		}
		if err := a.dir.Write(n, journal.Merge(n, base, m, []byte(s))); err != nil {
			return err
		}
	}
	return nil
}

// merged says these files now stand in the shared folder like this.
func (a *App) merged(files map[string]string) error {
	for n, s := range files {
		if err := a.keep(n, []byte(s)); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) keep(name string, data []byte) error {
	if !journal.Ours(name) {
		return fmt.Errorf("%q isn't a page", name)
	}
	unlock, err := a.base.Lock()
	if err != nil {
		return err
	}
	defer unlock()
	return a.base.Write(name, data)
}
