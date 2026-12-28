package journal

import (
	"bytes"
	"errors"
	"maps"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

const (
	ScrapFile = "scrap.txt"
	keptFile  = ".kept"
	letGoFile = ".letgo"
	dayForm   = "2006-01-02"
	// AskAfter is how many moves a task gets before 9mm asks about it.
	AskAfter = 3
)

// ErrChanged means the page changed underneath, so nothing was written.
var ErrChanged = errors.New("that line changed somewhere else")

type Journal struct {
	Store Store
	// Skipped is a page that couldn't be read when the pages were last gone through, and why. The rest still works.
	Skipped error
	pages   map[string]page
}

// Ref points at one line. Raw is what it said when it was read, so a line that moved is found again and one that
// changed is left alone.
type Ref struct {
	File  string
	Index int
	Raw   string
}

type Change struct {
	name          string
	before, after []byte
}

// Undo holds what one act changed.
type Undo []Change

var dateRE = regexp.MustCompile(`^\d{4}-\d\d-\d\d$`)

func IsDate(s string) bool {
	if !dateRE.MatchString(s) {
		return false
	}
	_, err := time.Parse(dayForm, s)
	return err == nil
}

func Date(t time.Time) string { return t.Format(dayForm) }

// AddDays steps a date, by the calendar and not by 24 hours.
func AddDays(date string, n int) string {
	t, err := time.Parse(dayForm, date)
	if err != nil {
		return date
	}
	return t.AddDate(0, 0, n).Format(dayForm)
}

func dayFile(date string) string { return date + ".txt" }

// tx reads and changes pages under the lock and writes them in the order they were first put, so what a line moves to
// is saved before where it came from.
type tx struct {
	s     Store
	order []string
	now   map[string][]byte
	was   map[string][]byte
}

func (t *tx) read(name string) ([]byte, error) {
	if b, ok := t.now[name]; ok {
		return b, nil
	}
	return t.s.Read(name)
}

func (t *tx) put(name string, data []byte) error {
	if _, ok := t.now[name]; !ok {
		was, err := t.s.Read(name)
		if err != nil {
			return err
		}
		t.was[name] = was
		t.order = append(t.order, name)
	}
	t.now[name] = data
	return nil
}

func (t *tx) lines(name string) ([]Line, error) {
	b, err := t.read(name)
	return parse(b), err
}

func (t *tx) putLines(name string, ls []Line) error {
	blank := true
	var b strings.Builder
	for _, l := range ls {
		blank = blank && strings.TrimSpace(l.Raw) == ""
		b.WriteString(l.Raw)
		b.WriteByte('\n')
	}
	if blank {
		return t.put(name, nil)
	}
	return t.put(name, []byte(b.String()))
}

// bom is what some Windows programs put at the start of a text file.
const bom = "\ufeff"

func parse(b []byte) []Line {
	if len(b) == 0 {
		return nil
	}
	s := strings.ReplaceAll(strings.TrimPrefix(string(b), bom), "\r\n", "\n")
	var out []Line
	for _, raw := range strings.Split(strings.TrimSuffix(s, "\n"), "\n") {
		out = append(out, ParseLine(raw))
	}
	return out
}

func (j *Journal) do(f func(*tx) error) (Undo, error) {
	unlock, err := j.Store.Lock()
	if err != nil {
		return nil, err
	}
	defer unlock()
	t := &tx{s: j.Store, now: map[string][]byte{}, was: map[string][]byte{}}
	if err := f(t); err != nil {
		return nil, err
	}
	var u Undo
	for _, n := range t.order {
		if bytes.Equal(t.now[n], t.was[n]) {
			continue
		}
		if err := t.s.Write(n, t.now[n]); err != nil {
			return u, err
		}
		u = append(u, Change{n, t.was[n], t.now[n]})
	}
	return u, nil
}

// Undo puts the pages back, and returns what undoes that. Lines someone else changed since stay changed, but if it was
// the same lines, nothing is done.
func (j *Journal) Undo(u Undo) (Undo, error) {
	return j.do(func(t *tx) error {
		for i := len(u) - 1; i >= 0; i-- {
			c := u[i]
			now, err := t.read(c.name)
			if err != nil {
				return err
			}
			back := c.before
			if !bytes.Equal(now, c.after) {
				var ok bool
				if back, ok = unmix(string(c.before), string(c.after), string(now)); !ok || c.name == ScrapFile {
					return ErrChanged
				}
			}
			if err := t.put(c.name, back); err != nil {
				return err
			}
		}
		return nil
	})
}

// unmix takes the step from before to after back out of a page that has changed again since.
func unmix(before, after, now string) ([]byte, bool) {
	b, a, n := rows(before), rows(after), rows(now)
	top := 0
	for top < len(a) && top < len(b) && a[top] == b[top] {
		top++
	}
	end := 0
	for end < len(a)-top && end < len(b)-top && a[len(a)-1-end] == b[len(b)-1-end] {
		end++
	}
	put, take := b[top:len(b)-end], a[top:len(a)-end]
	at := -1
	better := func(i int) bool { return at < 0 || abs(i-top) < abs(at-top) }
	if len(take) > 0 { // the lines it wrote are still together somewhere
		for i := 0; i+len(take) <= len(n); i++ {
			if slices.Equal(n[i:i+len(take)], take) && better(i) {
				at = i
			}
		}
	} else { // it only took lines away, so they go back beside a neighbour
		for i, l := range n {
			if top > 0 && l == a[top-1] && better(i+1) {
				at = i + 1
			}
		}
		for i, l := range n {
			if at < 0 && top < len(a) && l == a[top] {
				at = i
			}
		}
		if at < 0 {
			at = min(top, len(n))
		}
	}
	if at < 0 {
		return nil, false
	}
	out := slices.Concat(n[:at], put, n[at+len(take):])
	if len(out) == 0 {
		return nil, true
	}
	return []byte(strings.Join(out, "\n") + "\n"), true
}

func rows(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}

// Day reads a page.
func (j *Journal) Day(date string) ([]Line, error) {
	b, err := j.Store.Read(dayFile(date))
	return parse(b), err
}

// old reads a page while going through all of them. One that can't be read is left out, and said.
func (j *Journal) old(date string) []Line { return j.page(date).lines }

// page is a day's lines and the projects they name, kept until the file changes. They're only for looking at.
type page struct {
	data      []byte
	lines     []Line
	all, open []string
}

func (j *Journal) page(date string) page {
	b, err := j.Store.Read(dayFile(date))
	if err != nil {
		j.Skipped = err
		return page{}
	}
	if p, ok := j.pages[date]; ok && bytes.Equal(p.data, b) {
		return p
	}
	p := page{data: bytes.Clone(b), lines: parse(b)}
	for _, l := range p.lines {
		if ps := Projects(l.Text); !l.Gone() {
			p.all = append(p.all, ps...)
			if l.Open() {
				p.open = append(p.open, ps...)
			}
		}
	}
	if j.pages == nil {
		j.pages = map[string]page{}
	}
	j.pages[date] = p
	return p
}

// Days are the dates that have a page, oldest first.
func (j *Journal) Days() ([]string, error) {
	names, err := j.Store.List()
	if err != nil {
		return nil, err
	}
	var out []string
	for _, n := range names {
		if d, ok := strings.CutSuffix(n, ".txt"); ok && IsDate(d) {
			out = append(out, d)
		}
	}
	sort.Strings(out)
	return out, nil
}

// Add puts lines at the end of a day.
func (j *Journal) Add(date string, add ...Line) (Undo, error) {
	return j.do(func(t *tx) error {
		ls, err := t.lines(dayFile(date))
		if err != nil {
			return err
		}
		return t.putLines(dayFile(date), append(ls, add...))
	})
}

func find(ls []Line, r Ref) (int, error) {
	if r.Index >= 0 && r.Index < len(ls) && ls[r.Index].Raw == r.Raw {
		return r.Index, nil
	}
	best := -1
	for i, l := range ls {
		if l.Raw == r.Raw && (best < 0 || abs(i-r.Index) < abs(best-r.Index)) {
			best = i
		}
	}
	if best < 0 {
		return 0, ErrChanged
	}
	return best, nil
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// Change rewrites one line of a day; a nil answer takes the line off the page.
func (j *Journal) Change(r Ref, f func(Line) *Line) (Undo, error) {
	return j.do(func(t *tx) error {
		ls, err := t.lines(r.File)
		if err != nil {
			return err
		}
		i, err := find(ls, r)
		if err != nil {
			return err
		}
		if l := f(ls[i]); l != nil {
			ls[i] = *l
		} else {
			ls = append(ls[:i], ls[i+1:]...)
		}
		return t.putLines(r.File, ls)
	})
}

// Toggle ticks a task, or opens it again. Something that was waiting is open from now.
func (j *Journal) Toggle(r Ref) (Undo, error) {
	return j.turn(r, map[rune]rune{Task: Done, Done: Task, Waiting: Task})
}

// Finish ticks a task, also one that was waiting.
func (j *Journal) Finish(r Ref) (Undo, error) {
	return j.turn(r, map[rune]rune{Task: Done, Waiting: Done})
}

// Wait parks a task until someone else has done their part, or takes it up again.
func (j *Journal) Wait(r Ref) (Undo, error) {
	return j.turn(r, map[rune]rune{Task: Waiting, Waiting: Task})
}

// turn gives a line its next mark. The days something waited aren't held against it: its count starts again.
func (j *Journal) turn(r Ref, next map[rune]rune) (Undo, error) {
	return j.do(func(t *tx) error {
		ls, err := t.lines(r.File)
		if err != nil {
			return err
		}
		i, err := find(ls, r)
		if err != nil {
			return err
		}
		l := ls[i]
		to, ok := next[l.Mark]
		if !ok {
			return nil
		}
		ls[i] = l.Set(to, l.Text)
		if err := t.putLines(r.File, ls); err != nil || l.Mark != Waiting {
			return err
		}
		return t.jot(keptFile, strings.TrimSuffix(r.File, ".txt"), l.Text)
	})
}

// MoveTo sends a line to another day, with what's still going on under it, and leaves a > behind.
func (j *Journal) MoveTo(r Ref, date string) (Undo, error) {
	return j.do(func(t *tx) error {
		if r.File == dayFile(date) {
			return nil
		}
		ls, err := t.lines(r.File)
		if err != nil {
			return err
		}
		i, err := find(ls, r)
		if err != nil {
			return err
		}
		if !ls[i].goes() {
			return errors.New("only an open task, an event or a note can move")
		}
		to, err := t.lines(dayFile(date))
		if err != nil {
			return err
		}
		if err := t.putLines(dayFile(date), append(to, leave(ls, i)...)); err != nil {
			return err
		}
		return t.putLines(r.File, ls)
	})
}

// Roll brings every open task from the days before onto today's page. It's safe to run any number of times.
func (j *Journal) Roll(today string) (int, error) {
	n, _, err := j.roll(today)
	return n, err
}

// Carry is Roll for the middle of the day, when something on an older page has just changed. It can be undone.
func (j *Journal) Carry(today string) (Undo, error) {
	_, u, err := j.roll(today)
	return u, err
}

func (j *Journal) roll(today string) (int, Undo, error) {
	days, err := j.Days()
	if err != nil {
		return 0, nil, err
	}
	open := false
	for _, d := range days {
		if d >= today {
			break
		}
		for _, l := range j.old(d) {
			open = open || l.Open()
		}
	}
	last, err := j.Store.Read(everyDone)
	if err != nil {
		j.Skipped = err
	}
	chores := len(j.due(string(last), today)) > 0 && !(strings.TrimSpace(string(last)) >= today)
	if !open && !chores {
		return 0, nil, nil
	}
	n := 0
	u, err := j.do(func(t *tx) error {
		now, err := t.lines(dayFile(today))
		if err != nil {
			return err
		}
		// A task already open on today's page isn't written twice. If the last run stopped halfway, this is what
		// keeps it to one copy.
		have := map[string]int{}
		for _, l := range now {
			if l.Open() {
				have[string(l.Mark)+l.Text]++
			}
		}
		var come []Line
		type page struct {
			file  string
			lines []Line
		}
		var from []page
		for _, d := range days {
			if d >= today {
				break
			}
			ls, err := t.lines(dayFile(d))
			if err != nil {
				j.Skipped = err
				continue
			}
			hit := false
			pre := map[int]string{} // where the ones that came start on the new page
			for i, l := range ls {
				if l.Mark == Note { // one about a task goes where the task goes
					if _, ok := pre[parent(ls, i)]; ok {
						pre[i] = under(ls, pre, i)
						come = append(come, l.Set(l.Mark, l.Text).from(pre[i]))
						ls[i] = l.Set(Moved, l.Text)
					}
					continue
				}
				if !l.Open() {
					continue
				}
				hit = true
				if have[string(l.Mark)+l.Text] > 0 {
					have[string(l.Mark)+l.Text]--
				} else {
					pre[i] = under(ls, pre, i)
					come = append(come, l.Set(l.Mark, l.Text).from(pre[i]))
				}
				ls[i] = l.Set(Moved, l.Text)
				n++
			}
			if hit {
				from = append(from, page{dayFile(d), ls})
			}
		}
		last, err := t.read(everyDone)
		if err != nil {
			return err
		}
		chores = chores && !(strings.TrimSpace(string(last)) >= today) // another copy may just have done it
		if chores {
			there := map[string]bool{}
			for _, l := range append(append([]Line{}, come...), now...) {
				there[l.Text] = there[l.Text] || !l.Gone()
			}
			for _, l := range j.due(string(last), today) {
				if !there[l.Text] {
					come = append(come, l)
				}
			}
		}
		if err := t.putLines(dayFile(today), append(come, now...)); err != nil {
			return err
		}
		if chores {
			if err := t.put(everyDone, []byte(today+"\n")); err != nil {
				return err
			}
		}
		for _, p := range from {
			if err := t.putLines(p.file, p.lines); err != nil {
				return err
			}
		}
		return nil
	})
	return n, u, err
}

// Moves counts how many days in a row a task has been moved on to reach this date, since it was last kept.
func (j *Journal) Moves(date, text string) (int, error) {
	days, err := j.Days()
	if err != nil {
		return 0, err
	}
	kept := j.jotted(keptFile)[text]
	n := 0
	for i := len(days) - 1; i >= 0; i-- {
		if days[i] >= date {
			continue
		}
		if days[i] < kept {
			break
		}
		hit := false
		for _, l := range j.old(days[i]) {
			hit = hit || l.Gone() && l.Text == text
		}
		if !hit {
			break
		}
		n++
	}
	return n, nil
}

// Keep answers "keep it": the count starts again from this date.
func (j *Journal) Keep(date, text string) (Undo, error) {
	return j.do(func(t *tx) error { return t.jot(keptFile, date, text) })
}

// Week is the seven days around a date, Monday first.
func Week(date string) []string {
	t, err := time.Parse(dayForm, date)
	if err != nil {
		return nil
	}
	out := make([]string, 7)
	for i := range out {
		out[i] = AddDays(date, i-(int(t.Weekday())+6)%7)
	}
	return out
}

// LetGo takes a line off its page, with what's under it. The words of what came from an earlier page go in .letgo, so
// they can still be found there.
func (j *Journal) LetGo(r Ref) (Undo, error) { return j.letGo(r, false) }

// Delete is LetGo for any line: the words go in .letgo wherever they came from, so Deleted can bring them back.
func (j *Journal) Delete(r Ref) (Undo, error) { return j.letGo(r, true) }

func (j *Journal) letGo(r Ref, all bool) (Undo, error) {
	days, err := j.Days()
	if err != nil {
		return nil, err
	}
	return j.do(func(t *tx) error {
		ls, err := t.lines(r.File)
		if err != nil {
			return err
		}
		i, err := find(ls, r)
		if err != nil {
			return err
		}
		off := ls[i:end(ls, i)]
		if err := t.putLines(r.File, slices.Concat(ls[:i], ls[i+len(off):])); err != nil {
			return err
		}
		for _, l := range off {
			if all && l.Text != "" || l.Mark == Task && j.cameFrom(days, r.File, l.Text) {
				if err := t.jot(letGoFile, strings.TrimSuffix(r.File, ".txt"), l.Text); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// cameFrom says a page before this one has these words marked as moved.
func (j *Journal) cameFrom(days []string, file, text string) bool {
	for _, d := range days {
		if dayFile(d) >= file {
			break
		}
		for _, x := range j.old(d) {
			if x.Gone() && x.Text == text {
				return true
			}
		}
	}
	return false
}

// jot adds a date and some words to one of the small files 9mm keeps for itself.
func (t *tx) jot(file, date, text string) error {
	b, err := t.read(file)
	if err != nil {
		return err
	}
	return t.put(file, append(append([]byte{}, b...), []byte(date+" "+text+"\n")...))
}

// jotted reads one of those files: the last date for each of the words.
func (j *Journal) jotted(file string) map[string]string {
	out := map[string]string{}
	b, err := j.Store.Read(file)
	if err != nil {
		j.Skipped = err
	}
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		if d, text, ok := strings.Cut(l, " "); ok && d > out[text] {
			out[text] = d
		}
	}
	return out
}

// Found is one line gathered from the pages.
type Found struct {
	Date string // empty for the scrap sheet
	Ref  Ref
	Line Line
	X    int // where it starts, on the scrap sheet
}

// Lines are what's on a day: no blank lines, and no tasks that have moved on.
func (j *Journal) Lines(date string) []Found {
	var out []Found
	for _, f := range j.written(date) {
		if !f.Line.Gone() {
			out = append(out, f)
		}
	}
	return out
}

// Written are the lines on a day's page, with the tasks that have moved on.
func (j *Journal) Written(date string) []Found { return j.written(date) }

func (j *Journal) written(date string) []Found {
	var out []Found
	for i, l := range j.old(date) {
		if l.Mark != Plain || l.Text != "" {
			out = append(out, Found{Date: date, Ref: Ref{dayFile(date), i, l.Raw}, Line: l})
		}
	}
	return out
}

// gather picks lines from every page, newest day first and the scrap sheet last. A task that moved on shows once,
// where it is now. One that was let go is on no page now, so it shows, if asked for, where it was last seen.
func (j *Journal) gather(letGo bool, want func(text string) bool) ([]Found, error) {
	days, err := j.Days()
	if err != nil {
		return nil, err
	}
	var out []Found
	later := map[string]bool{} // the words found on the days after
	var dropped map[string]string
	if letGo {
		dropped = j.jotted(letGoFile)
	}
	for i := len(days) - 1; i >= 0; i-- {
		ls := j.written(days[i])
		for _, f := range ls {
			if want(f.Line.Text) && (!f.Line.Gone() || dropped[f.Line.Text] != "" && !later[strings.ToLower(f.Line.Text)]) {
				out = append(out, f)
			}
		}
		for _, f := range ls {
			later[strings.ToLower(f.Line.Text)] = true
		}
	}
	s, err := j.Scrap()
	if err != nil {
		return nil, err
	}
	for y, row := range s.Rows {
		for _, c := range chunks(row) {
			if text := string(row[c.from:c.to]); want(text) {
				out = append(out, Found{Ref: Ref{ScrapFile, y, string(row)}, Line: Line{Raw: string(row), Text: text}, X: c.from})
			}
		}
	}
	return out, nil
}

// Project gathers a project's lines.
func (j *Journal) Project(name string) ([]Found, error) {
	return j.gather(false, func(text string) bool { return In(text, name) })
}

// Find gathers the lines that have these words, with the tasks that were let go.
func (j *Journal) Find(words string) ([]Found, error) {
	if strings.TrimSpace(Clean(words)) == "" {
		return nil, nil
	}
	return j.gather(true, func(text string) bool { return Has(text, words) })
}

// Has says whether a line has every one of these words, or parts of words, in any order and any case.
func Has(text, words string) bool {
	text = strings.ToLower(text)
	for _, w := range strings.Fields(strings.ToLower(Clean(words))) {
		if !strings.Contains(text, w) {
			return false
		}
	}
	return true
}

// ProjectNames lists every project, the most recently written about first.
func (j *Journal) ProjectNames() ([]string, error) {
	all, _, err := j.ProjectsNow("")
	return all, err
}

// fresh is how many days a project with nothing open on it stays in sight.
const fresh = 14

// ProjectsNow lists every project, and by name the ones in use: with an open task, a place on the scrap sheet, or a
// line from the last two weeks or later.
func (j *Journal) ProjectsNow(today string) (all, live []string, err error) {
	days, err := j.Days()
	if err != nil {
		return nil, nil, err
	}
	seen, now := map[string]bool{}, map[string]bool{}
	add := func(ps []string, use bool) {
		for _, p := range ps {
			if !seen[p] {
				seen[p] = true
				all = append(all, p)
			}
			if use && !now[p] {
				now[p] = true
				live = append(live, p)
			}
		}
	}
	since := AddDays(today, -fresh)
	for i := len(days) - 1; i >= 0; i-- {
		p := j.page(days[i])
		add(p.all, days[i] >= since)
		add(p.open, true)
	}
	b, err := j.Store.Read(ScrapFile)
	if err != nil {
		return nil, nil, err
	}
	for _, l := range strings.Split(string(b), "\n") {
		add(Projects(l), true)
	}
	sort.Strings(live)
	return all, live, nil
}

// Ahead is what the pages from this date on will have when their day comes, with the tasks that will have come along by
// then, without writing anything.
func (j *Journal) Ahead(date string, days int) [][]Line {
	peek := &Journal{Store: &over{Store: j.Store, now: map[string][]byte{}}, pages: maps.Clone(j.pages)}
	var out [][]Line
	for n := range days {
		d := AddDays(date, n)
		peek.Roll(d) // one that can't be rolled shows what it has
		out = append(out, slices.Clone(peek.old(d)))
	}
	return out
}

// Left counts today's tasks, the ones on their way from earlier days too, without writing anything.
func (j *Journal) Left(today string) (left, done int) {
	peek := &Journal{Store: &over{Store: j.Store, now: map[string][]byte{}}}
	if _, err := peek.Roll(today); err != nil {
		peek = j
	}
	for _, l := range peek.old(today) {
		switch l.Mark {
		case Task:
			left++
		case Done:
			done++
		}
	}
	return left, done
}

// Scrap reads the scrap sheet.
func (j *Journal) Scrap() (*Sheet, error) {
	b, err := j.Store.Read(ScrapFile)
	return ParseSheet(string(b)), err
}

// SaveScrap writes the sheet if the file still says what it said when it was read.
func (j *Journal) SaveScrap(was string, s *Sheet) (Undo, error) {
	return j.do(func(t *tx) error {
		b, err := t.read(ScrapFile)
		if err != nil {
			return err
		}
		if string(b) != was {
			return ErrChanged
		}
		return t.put(ScrapFile, s.bytes())
	})
}

// Lift puts lines on a day and saves the sheet they were taken off, as one act.
func (j *Journal) Lift(date string, add []Line, was string, s *Sheet) (Undo, error) {
	return j.do(func(t *tx) error {
		b, err := t.read(ScrapFile)
		if err != nil {
			return err
		}
		if string(b) != was {
			return ErrChanged
		}
		ls, err := t.lines(dayFile(date))
		if err != nil {
			return err
		}
		if err := t.putLines(dayFile(date), append(ls, add...)); err != nil {
			return err
		}
		return t.put(ScrapFile, s.bytes())
	})
}

// Join makes two acts, one after the other, undo as one.
func Join(a, b Undo) Undo {
	out := append(Undo{}, a...)
next:
	for _, c := range b {
		for i := range out {
			if out[i].name == c.name {
				out[i].after = c.after
				continue next
			}
		}
		out = append(out, c)
	}
	return out
}
