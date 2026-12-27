// Package ui is what 9mm looks like and what its keys do. It knows nothing of the terminal it runs in: keys come in,
// a screen of text comes out.
package ui

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/BrandonEssex/9mm_journal/journal"
)

// Key is one key press. Text is set for anything typed or pasted; Name for the rest ("up", "enter", "ctrl+z").
type Key struct {
	Name  string
	Text  string
	Paste bool
}

const (
	today = "today"
	scrap = "scrap"
	week  = "week"
	find  = "find" // not a page you can turn to
)

type item struct {
	head string // a heading, when set
	now  bool   // the heading is today's
	x    int    // where it is on the scrap sheet
	ref  journal.Ref
	line journal.Line
}

type place struct{ tab, date string }

// spot is a line that was just changed: where it was, and the page it may have gone to.
type spot struct {
	file  string
	index int
	to    string // a page
	text  string
}

type Model struct {
	J    *journal.Journal
	Now  func() time.Time
	W, H int
	Quit bool

	tab      string // today, scrap, week, find or a +project
	projects []string
	day      string // today's date, as last seen
	date     string // the day on the today tab, or one in the week on the week tab
	was      place  // what was open before find
	items    []item
	sel      int // -1 when nothing is picked
	top      int
	ask      *item // a task that has moved too often
	asked    int   // how many times

	follow *spot // where the picked line went

	input []rune
	cur   int
	edit  *item

	msg  string
	help bool
	undo []journal.Undo
	redo []journal.Undo

	sheet    *journal.Sheet
	sheetWas string
	cx, cy   int
	ox, oy   int
	left     int // where Enter goes back to
	held     journal.Piece
	run      string // what kind of typing is going on, so one undo takes back a run of it
}

func New(j *journal.Journal, now func() time.Time) *Model {
	m := &Model{J: j, Now: now, W: 80, H: 24, tab: today, sel: -1}
	m.newDay()
	m.refresh()
	return m
}

func (m *Model) fail(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, journal.ErrChanged) {
		m.msg = "That changed somewhere else, so nothing was done."
	} else {
		m.msg = "Not saved: " + journal.Clean(err.Error())
	}
	return true
}

func (m *Model) unread(err error) bool {
	if err != nil {
		m.msg = "Can't read this page: " + journal.Clean(err.Error())
	}
	return err != nil
}

func (m *Model) did(u journal.Undo, err error) bool {
	if len(u) > 0 {
		m.redo = nil
		if c := m.carry(); len(c) > 0 {
			u = journal.Join(u, c)
		}
		m.undo = append(m.undo, u)
		if len(m.undo) > 200 {
			m.undo = m.undo[1:]
		}
	}
	return !m.fail(err)
}

// carry brings a task that's now open on an older page to today, where it won't be missed.
func (m *Model) carry() journal.Undo {
	c, err := m.J.Carry(m.day)
	if !m.fail(err) && len(c) > 0 {
		m.msg = "That's on today's page now."
	}
	return c
}

// gone says a line was taken off its page, and how to get it back.
func (m *Model) gone(how string, l journal.Line) {
	m.msg = how + " ^z brings back “" + journal.Clean(l.Text) + "”."
}

func (m *Model) newDay() {
	d := journal.Date(m.Now())
	if d == m.day {
		return
	}
	if m.date == m.day {
		m.date, m.sel = d, -1
	}
	m.day = d
	_, err := m.J.Roll(d)
	m.fail(err)
}

// Tick looks for a new day and for changes made elsewhere.
func (m *Model) Tick() {
	if len(m.input) == 0 && m.edit == nil {
		m.newDay()
	}
	m.refresh()
}

func (m *Model) refresh() {
	m.J.Skipped = nil
	var picked *item
	if m.sel >= 0 && m.sel < len(m.items) {
		picked = &m.items[m.sel]
	}
	if m.tab != find { // it reads every page already
		ps, err := m.J.ProjectNames()
		if !m.unread(err) {
			m.projects = ps
		}
	}
	if p, ok := strings.CutPrefix(m.tab, "+"); ok && !has(m.projects, p) {
		m.tab, m.sel, picked = today, -1, nil
	}
	m.items, m.ask = nil, nil
	switch m.tab {
	case today:
		ls, err := m.J.Day(m.date)
		m.unread(err)
		for i, l := range ls {
			if l.Mark == journal.Plain && l.Text == "" {
				continue
			}
			it := item{ref: journal.Ref{File: m.date + ".txt", Index: i, Raw: l.Raw}, line: l}
			m.items = append(m.items, it)
			if m.ask == nil && m.date == m.day && l.Mark == journal.Task {
				if n, err := m.J.Moves(m.date, l.Text); err == nil && n >= journal.AskAfter {
					m.ask, m.asked = &it, n
				}
			}
		}
	case scrap:
		b, err := m.J.Store.Read(journal.ScrapFile)
		m.unread(err)
		if m.sheet == nil || string(b) != m.sheetWas {
			m.sheet, m.sheetWas, m.held, m.run = journal.ParseSheet(string(b)), string(b), nil, ""
		}
	case week:
		for _, d := range journal.Week(m.date) {
			m.items = append(m.items, item{head: m.dayName(d), now: d == m.day})
			for _, f := range m.J.Lines(d) {
				m.items = append(m.items, item{ref: f.Ref, line: f.Line})
			}
		}
	case find:
		m.gathered(m.J.Find(string(m.input)))
	default:
		m.gathered(m.J.Project(m.tab[1:]))
	}
	if m.follow != nil {
		m.sel, picked, m.follow = m.find(*m.follow), nil, nil
	}
	// Keep the same line picked, wherever it is now.
	if m.sel >= len(m.items) {
		m.sel = len(m.items) - 1
	}
	if picked != nil && m.sel >= 0 && m.items[m.sel].ref != picked.ref {
		for i, it := range m.items {
			if it.head == "" && it.ref == picked.ref {
				m.sel = i
			}
		}
	}
	if m.sel >= 0 && m.items[m.sel].head != "" {
		m.step(-1)
		if m.items[m.sel].head != "" {
			m.sel = -1
		}
	}
	if m.tab == find && m.sel < 0 && len(m.items) > 0 {
		m.sel = 1 // the first line, under its heading
	}
}

// find is where a line that was changed is on the screen now, or -1.
func (m *Model) find(s spot) int {
	at := -1
	for i, it := range m.items {
		switch {
		case it.head != "":
		case it.ref.File == s.file && it.ref.Index == s.index:
			return i
		case it.ref.File == s.to+".txt" && it.line.Text == s.text:
			at = i
		}
	}
	return at
}

// gathered lists lines under the day they're on.
func (m *Model) gathered(found []journal.Found, err error) {
	m.unread(err)
	last := "-"
	for _, f := range found {
		if f.Date != last {
			head := "Scrap sheet"
			if f.Date != "" {
				head = m.dayName(f.Date)
			}
			m.items = append(m.items, item{head: head})
			last = f.Date
		}
		m.items = append(m.items, item{ref: f.Ref, line: f.Line, x: f.X})
	}
}

func has(ss []string, s string) bool {
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}

func (m *Model) step(by int) {
	i := m.sel
	if i < 0 {
		if by > 0 {
			return
		}
		i = len(m.items)
	}
	for i += by; i >= 0 && i < len(m.items); i += by {
		if m.items[i].head == "" {
			m.sel = i
			return
		}
	}
	if by > 0 {
		m.sel = -1 // past the last line is the place to type
	}
}

func (m *Model) tabs() []string {
	t := []string{today, scrap, week}
	for _, p := range m.projects {
		t = append(t, "+"+p)
	}
	return t
}

func (m *Model) turn(by int) {
	t := m.tabs()
	for i, x := range t {
		if x == m.tab {
			m.goTo(t[(i+by+len(t))%len(t)])
			return
		}
	}
}

func (m *Model) goTo(tab string) {
	m.tab, m.sel, m.top, m.held, m.run = tab, -1, 0, nil, ""
	m.date = m.day
	m.items = nil
}

// Press does what a key does.
func (m *Model) Press(k Key) {
	m.msg = ""
	if k.Name == "ctrl+c" || k.Name == "ctrl+q" {
		m.Quit = true
		return
	}
	if m.help {
		m.help = false
		return
	}
	if len(m.input) == 0 && m.edit == nil {
		m.newDay()
	}
	m.refresh()
	if m.msg != "" && m.tab == scrap {
		return // the sheet couldn't be read, so don't write on it
	}
	switch {
	case m.tab == find:
		m.pressFind(k)
	case k.Name == "ctrl+f" && m.edit == nil && len(m.input) == 0:
		was := place{m.tab, m.date}
		m.goTo(find)
		m.was = was
	case k.Name == "tab" && m.edit == nil:
		m.turn(1)
	case k.Name == "shift+tab" && m.edit == nil:
		m.turn(-1)
	case k.Name == "ctrl+z":
		m.back(&m.undo, &m.redo, "Nothing to undo.")
	case k.Name == "ctrl+y":
		m.back(&m.redo, &m.undo, "Nothing to redo.")
	case m.tab == scrap:
		m.pressSheet(k)
	default:
		m.pressList(k)
	}
	m.refresh()
}

// back takes the last act off one pile, turns it around and puts it on the other.
func (m *Model) back(from, to *[]journal.Undo, none string) {
	m.held, m.run = nil, ""
	if len(*from) == 0 {
		m.msg = none
		return
	}
	u := (*from)[len(*from)-1]
	*from = (*from)[:len(*from)-1]
	if m.fail(m.J.Undo(u)) {
		return
	}
	*to = append(*to, u.Flip())
	m.carry()
}

func (m *Model) picked() *item {
	if m.sel < 0 || m.sel >= len(m.items) || m.items[m.sel].head != "" {
		return nil
	}
	it := m.items[m.sel]
	return &it
}

func (m *Model) pressFind(k Key) {
	switch k.Name {
	case "up":
		m.step(-1)
	case "down":
		if i := m.sel; i >= 0 {
			if m.step(1); m.sel < 0 {
				m.sel = i
			}
		}
	case "enter":
		if it := m.picked(); it != nil {
			m.input, m.cur = nil, 0
			m.open(*it)
		}
	case "esc", "tab", "shift+tab", "ctrl+f":
		m.input, m.cur = nil, 0
		m.goTo(m.was.tab)
		m.date = m.was.date
	case "":
		m.put(strings.NewReplacer("\r", "", "\n", " ").Replace(k.Text))
		m.sel, m.top = -1, 0
	default:
		m.typing(k)
		m.sel, m.top = -1, 0
	}
}

// open turns to the page a line is on, with the line picked.
func (m *Model) open(it item) {
	d := strings.TrimSuffix(it.ref.File, ".txt")
	if it.ref.File == journal.ScrapFile {
		m.goTo(scrap)
		m.cx, m.cy, m.left = it.x, it.ref.Index, it.x
		return
	}
	m.goTo(today)
	m.date = d
	m.refresh()
	for i, x := range m.items {
		if x.ref == it.ref {
			m.sel = i
		}
	}
}

func (m *Model) pressList(k Key) {
	if len(m.input) > 0 || m.edit != nil {
		m.typing(k)
		return
	}
	it := m.picked()
	switch k.Name {
	case "up":
		m.step(-1)
	case "down":
		m.step(1)
	case "left", "right":
		if m.tab == today || m.tab == week {
			by := 1
			if m.tab == week {
				by = 7
			}
			if k.Name == "left" {
				by = -by
			}
			m.date, m.sel, m.top = journal.AddDays(m.date, by), -1, 0
		}
	case "esc":
		if m.sel < 0 {
			m.date = m.day
		}
		m.sel = -1
	case "enter":
		if it != nil && it.ref.File != journal.ScrapFile && !it.line.Gone() {
			m.edit = it
			m.input = []rune(it.line.Editable())
			m.cur = len(m.input)
		}
	case "ctrl+d", "delete":
		if it != nil && it.ref.File != journal.ScrapFile {
			if m.did(m.J.LetGo(it.ref)) {
				m.gone("Deleted.", it.line)
			}
		}
	case "ctrl+k":
		if m.ask != nil {
			m.did(m.J.Keep(m.day, m.ask.line.Text))
		}
	case "ctrl+l":
		if m.ask != nil {
			if m.did(m.J.LetGo(m.ask.ref)) {
				m.gone("Let go.", m.ask.line)
			}
		}
	case "":
		switch {
		case k.Paste:
			m.typing(k)
		case k.Text == " ":
			if it != nil && (it.line.Mark == journal.Task || it.line.Mark == journal.Done) {
				m.did(m.J.Toggle(it.ref))
				m.follow = it.spot(m.day, it.line.Text)
			}
		case k.Text == "?":
			m.help = true
		case k.Text == ">" && it != nil:
			if it.line.Mark == journal.Task {
				to := journal.AddDays(strings.TrimSuffix(it.ref.File, ".txt"), 1)
				m.did(m.J.MoveTo(it.ref, to))
				m.follow = it.spot(to, it.line.Text)
			}
		default:
			m.typing(k)
		}
	}
}

func (it item) spot(to, text string) *spot {
	return &spot{it.ref.File, it.ref.Index, to, text}
}

func (m *Model) put(s string) {
	in := []rune(journal.Clean(s))
	m.input = append(m.input[:m.cur:m.cur], append(in, m.input[m.cur:]...)...)
	m.cur += len(in)
}

func (m *Model) typing(k Key) {
	switch k.Name {
	case "":
		lines := strings.Split(strings.ReplaceAll(strings.ReplaceAll(k.Text, "\r\n", "\n"), "\r", "\n"), "\n")
		if len(lines) == 1 || m.edit != nil {
			m.put(strings.Join(lines, " "))
			return
		}
		// A pasted block is a line each. The last one stays in the box if it has no line end.
		lines[0] = string(m.input[:m.cur]) + lines[0]
		tail := string(m.input[m.cur:])
		var add []journal.Line
		for _, s := range lines[:len(lines)-1] {
			if l, ok := journal.Copied(s); ok {
				add = append(add, m.mine(l))
			}
		}
		if len(add) > 0 && !m.did(m.J.Add(m.target(), add...)) {
			return
		}
		m.input, m.cur = nil, 0
		m.put(lines[len(lines)-1] + tail)
	case "enter":
		m.commit()
	case "esc":
		m.input, m.cur, m.edit = nil, 0, nil
	case "left":
		m.cur = max(m.cur-1, 0)
	case "right":
		m.cur = min(m.cur+1, len(m.input))
	case "home", "ctrl+a", "up":
		m.cur = 0
	case "end", "ctrl+e", "down":
		m.cur = len(m.input)
	case "backspace":
		if m.cur > 0 {
			m.input = append(m.input[:m.cur-1], m.input[m.cur:]...)
			m.cur--
		}
	case "delete", "ctrl+d":
		if m.cur < len(m.input) {
			m.input = append(m.input[:m.cur], m.input[m.cur+1:]...)
		}
	case "ctrl+u":
		m.input, m.cur = append([]rune{}, m.input[m.cur:]...), 0
	case "ctrl+w", "alt+backspace":
		i := m.cur
		for i > 0 && unicode.IsSpace(m.input[i-1]) {
			i--
		}
		for i > 0 && !unicode.IsSpace(m.input[i-1]) {
			i--
		}
		m.input = append(m.input[:i], m.input[m.cur:]...)
		m.cur = i
	}
}

// target is the day a new line goes on.
func (m *Model) target() string {
	if m.tab == today {
		return m.date
	}
	return m.day
}

// mine puts a line typed on a project's page in that project.
func (m *Model) mine(l journal.Line) journal.Line {
	if p, ok := strings.CutPrefix(m.tab, "+"); ok && !journal.In(l.Text, p) {
		return l.Set(l.Mark, l.Text+" +"+p)
	}
	return l
}

func (m *Model) commit() {
	l, ok := journal.Typed(string(m.input))
	switch {
	case m.edit != nil && string(m.input) == m.edit.line.Editable():
		// nothing was changed, so the page isn't either
	case m.edit != nil && !ok:
		if !m.did(m.J.LetGo(m.edit.ref)) {
			return
		}
		m.gone("Deleted.", m.edit.line)
	case m.edit != nil:
		if !m.did(m.J.Change(m.edit.ref, func(old journal.Line) *journal.Line {
			mark := l.Mark
			if mark == journal.Task && (old.Mark == journal.Done || old.Mark == journal.Plain) {
				mark = old.Mark
			}
			old = old.Set(mark, l.Text)
			return &old
		})) {
			return // what was typed stays in the box
		}
		m.follow = m.edit.spot(m.day, l.Text)
	case ok:
		if !m.did(m.J.Add(m.target(), m.mine(l))) {
			return
		}
		m.sel = -1
		if m.tab == week && !has(journal.Week(m.date), m.day) {
			m.msg = "On today's page: " + l.Text
		}
	}
	m.input, m.cur, m.edit = nil, 0, nil
}

// on is the scrap under the cursor, or the one it has just typed the end of.
func (m *Model) on() journal.Piece {
	if p := m.sheet.PieceAt(m.cx, m.cy); p != nil {
		return p
	}
	return m.sheet.PieceAt(m.cx-1, m.cy)
}

// pressSheet works on the scrap sheet.
func (m *Model) pressSheet(k Key) {
	was := m.held
	m.held = nil
	kind := ""
	defer func() { m.run = kind }()
	save := func(run string) {
		u, err := m.J.SaveScrap(m.sheetWas, m.sheet)
		if err != nil {
			m.fail(err)
			m.sheet = nil
			return
		}
		if len(u) == 0 {
			return
		}
		kind = run
		if run != "" && run == m.run && len(m.undo) > 0 {
			m.undo[len(m.undo)-1] = journal.Join(m.undo[len(m.undo)-1], u)
		} else {
			m.did(u, nil)
		}
		b, _ := m.J.Store.Read(journal.ScrapFile)
		m.sheetWas = string(b)
	}
	switch k.Name {
	case "up":
		m.cy = max(m.cy-1, 0)
		m.left = m.cx
	case "down":
		m.cy++
		m.left = m.cx
	case "left":
		m.cx = max(m.cx-1, 0)
		m.left = m.cx
	case "right":
		m.cx++
		m.left = m.cx
	case "home", "ctrl+a":
		m.cx, m.left = 0, 0
	case "end", "ctrl+e":
		m.cx = m.sheet.End(m.cy)
	case "enter":
		m.cx, m.cy = m.left, m.cy+1 // and the next line is undone on its own
	case "backspace":
		if m.cx > 0 {
			m.sheet.Rub(m.cx, m.cy)
			m.cx--
			save("rub")
			kind = "rub"
		}
	case "delete":
		if m.sheet.At(m.cx, m.cy) != ' ' && m.sheet.Rub(m.cx+1, m.cy) {
			save("rub")
		}
	case "shift+up", "shift+down", "shift+left", "shift+right":
		d := map[string][2]int{"shift+up": {0, -1}, "shift+down": {0, 1}, "shift+left": {-1, 0}, "shift+right": {1, 0}}[k.Name]
		p := was
		if p == nil {
			p = m.on()
		}
		if p == nil {
			m.msg = "Put the cursor on some words to move them."
			return
		}
		to, ok := m.sheet.Move(p, d[0], d[1])
		if ok {
			m.cx, m.cy = m.cx+d[0], m.cy+d[1]
			m.left = m.cx
			save("move")
		} else {
			kind = m.run
		}
		m.held = to
	case "ctrl+d":
		if p := m.on(); p != nil {
			line := journal.Line{Text: strings.Join(m.sheet.Lines(p), " ")}
			m.sheet.Remove(p)
			if save(""); m.msg == "" {
				m.gone("Deleted.", line)
			}
		}
	case "ctrl+t":
		p := m.on()
		if p == nil {
			m.msg = "Put the cursor on some words to send them to today."
			return
		}
		var add []journal.Line
		for _, s := range m.sheet.Lines(p) {
			if l, ok := journal.Typed(s); ok {
				add = append(add, l)
			}
		}
		m.sheet.Remove(p)
		if !m.did(m.J.Lift(m.day, add, m.sheetWas, m.sheet)) {
			m.sheet = nil
			return
		}
		m.msg = "On today's page now. ^z puts it back."
		if len(add) > 1 {
			m.msg = fmt.Sprintf("%d lines are on today's page now. ^z puts them back.", len(add))
		}
	case "esc":
	case "":
		if k.Text == "?" && m.sheet.At(m.cx, m.cy) == ' ' && m.sheet.At(m.cx-1, m.cy) == ' ' {
			m.help = true
			return
		}
		for i, s := range strings.Split(strings.ReplaceAll(strings.ReplaceAll(k.Text, "\r\n", "\n"), "\r", "\n"), "\n") {
			if i > 0 {
				m.cx, m.cy = m.left, m.cy+1
			}
			for _, r := range journal.Clean(s) {
				m.sheet.Type(m.cx, m.cy, r)
				m.cx++
			}
		}
		save("type")
		kind = "type"
	}
}

func (m *Model) dayName(d string) string {
	t, err := time.Parse("2006-01-02", d)
	if err != nil {
		return d
	}
	if t.Year() != m.Now().Year() {
		return t.Format("Monday, January 2, 2006")
	}
	return t.Format("Monday, January 2")
}

// weekName is the week a date is in, like "January 4 to 10".
func (m *Model) weekName(date string) string {
	ds := journal.Week(date)
	if len(ds) == 0 {
		return date
	}
	a, err := time.Parse("2006-01-02", ds[0])
	b, err2 := time.Parse("2006-01-02", ds[6])
	if err != nil || err2 != nil {
		return date
	}
	s := a.Format("January 2")
	if a.Year() != b.Year() {
		s = a.Format("January 2, 2006")
	}
	s += " to "
	if a.Month() == b.Month() {
		s += b.Format("2")
	} else {
		s += b.Format("January 2")
	}
	if a.Year() != b.Year() || b.Year() != m.Now().Year() {
		s += b.Format(", 2006")
	}
	return s
}

// Tab is the page that's open: today, scrap, week, find or a +project.
func (m *Model) Tab() string { return m.tab }

// Asking says whether a task is waiting on "keep or let go".
func (m *Model) Asking() bool { return m.ask != nil && m.edit == nil && len(m.input) == 0 }
