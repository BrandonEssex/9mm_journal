package ui

import (
	"fmt"
	"strings"

	"github.com/mattn/go-runewidth"

	"github.com/BrandonEssex/9mm_journal/journal"
)

const accent = yellow

// sight is the mark in the corner: a crosshair with a small crystal where the lines meet.
func sight() [3]string {
	return [3]string{
		"  " + paint(dim, "│") + "  ",
		paint(dim, "──") + paint(cyan, "◆") + paint(dim, "──"),
		"  " + paint(dim, "│") + "  ",
	}
}

// corner puts the sight at the bottom right of the page, if nothing is written there.
func corner(ls []string, w int) {
	if w < 30 || len(ls) < 9 {
		return
	}
	at := ls[len(ls)-3:]
	for _, l := range at {
		if seen(l) > w-9 {
			return
		}
	}
	for i, s := range sight() {
		at[i] += strings.Repeat(" ", w-7-seen(at[i])) + s
	}
}

// seen is how many cells a painted line fills.
func seen(s string) int {
	n, esc := 0, false
	for _, r := range s {
		switch {
		case esc:
			esc = r != 'm'
		case r == 0x1b:
			esc = true
		default:
			n += runewidth.RuneWidth(r)
		}
	}
	return n
}

// View draws the screen, H lines of at most W cells.
func (m *Model) View() string {
	w, h := max(m.W, 10), max(m.H, 4)
	if m.help {
		return pad(m.helpPage(w), w, h)
	}
	out := []string{m.head(w), ""}
	foot := m.foot(w)
	if h < 9 {
		out, foot = out[:1], foot[:1]
	}
	body := h - len(out) - len(foot)
	if m.tab == scrap {
		out = append(out, pad2(m.sheetView(w, body), body)...)
	} else {
		out = append(out, pad2(m.list(w, body), body)...)
	}
	corner(out[len(out)-max(body, 0):], w)
	return pad(append(out, foot...), w, h)
}

func pad2(ls []string, h int) []string {
	for len(ls) < h {
		ls = append(ls, "")
	}
	return ls[:max(h, 0)]
}

func pad(ls []string, w, h int) string {
	ls = pad2(ls, h)
	for i := range ls {
		ls[i] = clip(ls[i], w)
	}
	return strings.Join(ls, "\n")
}

func (m *Model) head(w int) string {
	tabs := m.tabs()
	at := -1
	for i, t := range tabs {
		if t == m.tab {
			at = i
		}
	}
	gauge, gw := m.gauge()
	if gw > 0 && w-gw < 40 {
		gauge, gw = "", 0
	}
	room := w - 2
	if gw > 0 {
		room -= gw + 2 // two clear cells before the gauge
	}
	// Start far enough along that the open tab shows.
	from := 0
	size := func(a, b int) int {
		n := 0
		for _, t := range tabs[a : b+1] {
			n += width(t) + 3
		}
		return n - 3
	}
	for from < at && size(from, at) > room {
		from++
	}
	s, used := " ", 0
	for i := from; i < len(tabs); i++ {
		t := fit(tabs[i], max(room, 4))
		if i > from {
			t = "   " + t
		}
		if used+width(t) > room {
			break
		}
		if i == at {
			s += paint(bold+";"+accent, t)
		} else {
			s += paint(dim, t)
		}
		used += width(t)
	}
	if gw > 0 {
		s += strings.Repeat(" ", max(w-1-used-gw-1, 0)) + gauge
	}
	return s
}

// gauge is the day as a magazine: a round for each task, brass once it's spent.
func (m *Model) gauge() (string, int) {
	if m.tab != today {
		return "", 0
	}
	left, spent := 0, 0
	for _, it := range m.items {
		switch it.line.Mark {
		case journal.Task:
			left++
		case journal.Done:
			spent++
		}
	}
	if left+spent == 0 {
		return "", 0
	}
	if left+spent > 15 {
		s := fmt.Sprintf("%d of %d left", left, left+spent)
		return paint(yellow, s), width(s)
	}
	return paint(yellow, strings.Repeat("▮", left)) + paint(dim, strings.Repeat("▯", spent)), left + spent
}

// mark draws what starts a line, two cells wide. A task is a round; done, the brass is left.
func mark(r rune) string {
	switch r {
	case journal.Plain:
		return "  "
	case journal.Task:
		return paint(yellow, "▬") + "▸"
	case journal.Done:
		return paint(dim, "▬ ")
	case journal.Event:
		return paint(cyan, "○ ")
	case journal.Note:
		return paint(dim, "– ")
	}
	return paint(dim, string(r)+" ")
}

func (m *Model) list(w, h int) []string {
	var out []string
	if m.tab == today {
		name := m.dayName(m.date)
		switch m.date {
		case m.day:
		case journal.AddDays(m.day, -1):
			name += "  (yesterday)"
		case journal.AddDays(m.day, 1):
			name += "  (tomorrow)"
		}
		out = append(out, " "+paint(bold, fit(name, w-2)))
		h--
	}
	if m.tab == week {
		name := m.weekName(m.date)
		ds := journal.Week(m.day)
		switch {
		case has(journal.Week(m.date), m.day):
		case m.date < ds[0] && m.date >= journal.AddDays(ds[0], -7):
			name += "  (last week)"
		case m.date > ds[6] && m.date <= journal.AddDays(ds[6], 7):
			name += "  (next week)"
		}
		out = append(out, " "+paint(bold, fit(name, w-2)))
		h--
	}
	if m.tab == find && len(m.items) == 0 {
		say := "Type a word that's in the line."
		if len(m.input) > 0 {
			say = "Nothing says that."
		}
		return append(out, paint(dim, "   "+say))
	}
	if len(m.items) == 0 {
		if h > 10 && m.date == m.day {
			out = append(out, "", "  Type something and press Enter.")
		} else {
			out = append(out, paint(dim, "   Nothing here."))
		}
		return out
	}
	var rows []string
	first, last := 0, 0
	now := 0 // the row today starts on, in a week
	heads := map[int]bool{}
	for i, it := range m.items {
		start := len(rows)
		if it.head != "" {
			if i > 0 && (m.tab != week || m.items[i-1].head == "") {
				rows = append(rows, "") // days with nothing on them sit close together
			}
			color := dim
			if it.now {
				color, now = accent, len(rows)
			}
			heads[len(rows)] = true
			rows = append(rows, " "+paint(color, fit(it.head, w-2)))
			continue
		}
		in := min(width(strings.ReplaceAll(it.line.Pre, "\t", "    ")), w/3)
		on := i == m.sel
		base := ""
		switch it.line.Mark {
		case journal.Done, journal.Moved, journal.Scheduled:
			base = dim
		}
		if on && base == "" {
			base = bold
		}
		for k, s := range wrap(journal.Clean(it.line.Text), w-7-in) {
			lead, mk := "   ", "  "
			if on {
				lead = " " + paint(yellow, "▌") + " "
			}
			if k == 0 {
				mk = mark(it.line.Mark)
			}
			rows = append(rows, lead+strings.Repeat(" ", in)+mk+" "+words(s, base, accent))
		}
		if on {
			first, last = start, len(rows)
		}
	}
	// Keep the picked line in sight, or the end of the page when nothing is picked.
	if m.sel < 0 {
		first, last = len(rows)-1, len(rows)
		if m.tab != today {
			first, last = 0, 1
		}
		if m.tab == week && now > 0 {
			first = now // as much of the week as fits, and today for sure
			last = now + 1
			for last < len(rows) && last < now+h && rows[last] != "" {
				last++
			}
		}
	}
	m.top = min(max(m.top, last-h), max(first, 0))
	m.top = max(min(m.top, len(rows)-h), 0)
	for m.tab == week && m.sel < 0 && m.top < now && !heads[m.top] {
		m.top++ // open on a day's name, not on lines whose day is out of sight
	}
	return append(out, rows[m.top:min(m.top+h, len(rows))]...)
}

func (m *Model) foot(w int) []string {
	var note string
	switch {
	case m.msg != "":
		note = " " + paint(yellow, fit(m.msg, w-2))
	case m.J.Skipped != nil && !m.Asking():
		note = " " + paint(yellow, fit("Left a page out: "+journal.Clean(m.J.Skipped.Error()), w-2))
	case m.Asking():
		tail := fmt.Sprintf(" has moved %d times.  ^k keep  ^l let go", m.asked)
		if w < 64 {
			note = fmt.Sprintf(" ^k keep or ^l let go, %d moves: %s", m.asked, journal.Clean(m.ask.line.Text))
			note = paint(yellow, fit(note, w-1))
		} else {
			note = " " + paint(yellow, fit("“"+journal.Clean(m.ask.line.Text)+"”", w-2-width(tail))+tail)
		}
	}
	if m.tab == scrap {
		keys := "shift+arrows move words   ^t to today   ^f find   tab next   ? keys"
		return []string{note, " " + paint(dim, fit(keys, w-2))}
	}
	keys := "- note   o event   +word project   ↑ pick   ^f find   tab next   ? keys"
	switch {
	case m.tab == find:
		keys = "↑ ↓ pick a line   enter open its page   esc back"
	case m.edit != nil:
		keys = "enter save   esc leave it as it was"
	case m.sel >= 0:
		keys = "space done   > tomorrow   enter edit   ^d delete   ^z undo   esc back"
	}
	return []string{m.prompt(w), note, " " + paint(dim, fit(keys, w-2))}
}

// clip shortens a painted line. It only counts what shows.
func clip(s string, w int) string {
	n, esc := 0, false
	for i, r := range s {
		switch {
		case esc:
			esc = r != 'm'
		case r == 0x1b:
			esc = true
		default:
			n += runewidth.RuneWidth(r)
			if n > w {
				return s[:i] + "\x1b[0m"
			}
		}
	}
	return s
}

func (m *Model) prompt(w int) string {
	lead := " " + paint(accent, "›") + " "
	room := max(w-5, 3)
	if m.tab == find {
		lead = paint(accent, " find ›") + " "
		room = max(w-10, 3)
	}
	from := 0
	for from < m.cur && width(string(m.input[from:m.cur])) >= room {
		from++
	}
	s, used := "", 0
	for i := from; i < len(m.input); i++ {
		rw := runewidth.RuneWidth(m.input[i])
		if used+rw > room {
			break
		}
		if i == m.cur {
			s += paint(invert, string(m.input[i]))
		} else {
			s += string(m.input[i])
		}
		used += rw
	}
	if m.cur == len(m.input) && m.sel < 0 || m.cur == len(m.input) && len(m.input) > 0 {
		s += paint(invert, " ")
	}
	return lead + s
}

func (m *Model) sheetView(w, h int) []string {
	if m.sheet == nil || h < 1 {
		return nil
	}
	w -= 2
	m.ox = max(min(m.ox, m.cx), m.cx-w+1)
	// Some characters are two cells wide, so count cells back from the cursor.
	for x, used := m.cx, 0; x >= m.ox; x-- {
		if used += max(runewidth.RuneWidth(m.sheet.At(x, m.cy)), 1); used > w {
			m.ox = x + 1
		}
	}
	m.oy = max(min(m.oy, m.cy), m.cy-h+1)
	p := m.held
	if p == nil {
		p = m.on()
	}
	blank := m.sheet.String() == ""
	var out []string
	for y := m.oy; y < m.oy+h; y++ {
		line := " "
		// The words around a +project share its color.
		hot := map[int]bool{}
		if y < len(m.sheet.Rows) {
			row := m.sheet.Rows[y]
			for i := 0; i < len(row); i++ {
				if row[i] == '+' && (i == 0 || row[i-1] == ' ') {
					k := i
					for k < len(row) && row[k] != ' ' {
						k++
					}
					if len(journal.Projects(string(row[i:k]))) > 0 {
						for x := i; x < k; x++ {
							hot[x] = true
						}
					}
				}
			}
		}
		used := 0
		for x := m.ox; used < w; x++ {
			r := m.sheet.At(x, y)
			rw := max(runewidth.RuneWidth(r), 1)
			if used+rw > w {
				break
			}
			used += rw
			cell := string(r)
			switch {
			case x == m.cx && y == m.cy:
				cell = paint(invert, cell)
			case hot[x]:
				cell = paint(accent, cell)
			case p.Covers(x, y):
				cell = paint(bold, cell)
			}
			line += cell
		}
		if blank && y == m.oy+min(6, h-1) {
			line = paint(dim, "   Type anywhere. Arrows move the cursor.")
			line = clip(line, w)
		}
		out = append(out, strings.TrimRight(line, " "))
	}
	return out
}

func (m *Model) helpPage(w int) []string {
	rows := []string{" " + paint(bold, "9mm") + "  a bullet journal on scrap paper" + paint(dim, "   any key closes this"), ""}
	part := func(name string, keys ...string) {
		rows = append(rows, " "+paint(accent, name))
		for i := 0; i < len(keys); i += 2 {
			rows = append(rows, "   "+keys[i]+strings.Repeat(" ", max(16-width(keys[i]), 1))+paint(dim, fit(keys[i+1], w-20)))
		}
	}
	if m.tab == scrap {
		part("Scrap sheet", "arrows", "go anywhere and type", "shift+arrows", "move the words you're on", "^t", "copy them to today", "^d", "delete them")
	} else {
		part("Write", "words", "a task (* words, if they start with a mark)", "- words", "a note", "o words", "an event", "+word", "put the line in a project")
		part("Pick a line with ↑ ↓", "space", "done, or not done", ">", "move it to tomorrow", "enter", "change it", "^d", "delete it")
	}
	part("Anywhere", "tab", "next page", "^f", "find a line", "← →", "the day, or week, before or after", "^z  ^y", "undo, redo", "^c", "quit")
	return rows
}
