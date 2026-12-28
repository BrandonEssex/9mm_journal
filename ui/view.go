package ui

import (
	"fmt"
	"strings"

	"github.com/mattn/go-runewidth"

	"github.com/BrandonEssex/9mm_journal/journal"
)

// Version is shown with the keys.
var Version string

// Sight is the small crosshair at the end of the top row.
var Sight = "⊕"

const accent = yellow

// View draws the screen, H lines of at most W cells.
func (m *Model) View() string {
	w, h := max(m.W, 10), max(m.H, 4)
	if m.help {
		return pad(m.helpPage(w, h), w, h)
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
	all := size(0, len(tabs)-1)
	cut := all > room
	if all+4 <= room && w >= 50 { // the first thing to go when it's narrow
		if gw > 0 {
			gauge, gw = gauge+"  ", gw+2
		}
		gauge, gw = gauge+paint(cyan, Sight), gw+1
	}
	if cut {
		room -= 2 // for the … at the end
	}
	for from < at && size(from, at) > room {
		from++
	}
	s, used := " ", 0
	if from > 0 {
		s = paint(dim, "…")
	}
	for i := from; i < len(tabs); i++ {
		t := fit(tabs[i], max(room, 4))
		if i > from {
			t = "   " + t
		}
		if used+width(t) > room {
			s += paint(dim, " …")
			used += 2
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
	s := Rounds(left, spent)
	full := strings.TrimRight(s, "▯")
	return paint(yellow, full) + paint(dim, s[len(full):]), width(s)
}

// Rounds is the magazine: what's left today, and what's spent. With too many to draw, it's a count.
func Rounds(left, spent int) string {
	if left+spent > 15 {
		return fmt.Sprintf("%d of %d left", left, left+spent)
	}
	return strings.Repeat("▮", left) + strings.Repeat("▯", spent)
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
	case journal.Waiting:
		return paint(cyan, "~ ")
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
		if h > 11 && m.date == m.day {
			ex := func(typed, is string) string {
				return "    " + typed + strings.Repeat(" ", 18-width(typed)) + paint(dim, is)
			}
			say := "  This is today's page. Type a line and press Enter."
			if width(say) > w {
				say = "  Type a line and press Enter."
			}
			out = append(out, "", say, "", ex("fix the tap", "something to do"),
				ex("2:00 dentist", "something at a time"), ex("- it drips", "a note"), "",
				paint(dim, "  What you don't finish is on tomorrow's page too."), paint(dim, "  It's all saved as you go."))
		} else if m.tab == today && m.date == m.day {
			out = append(out, paint(dim, "   Type a line and press Enter."))
		} else {
			out = append(out, paint(dim, "   Nothing here."))
		}
		return out
	}
	var rows []string
	first, last := 0, 0
	now := 0 // the row today starts on, in a week
	heads := map[int]bool{}
	// The line being typed shows where it will be.
	nested := func(i int) {
		if m.nest == nil || m.nest.row != i {
			return
		}
		mk := journal.Task
		if l, ok := journal.Typed(string(m.input)); ok {
			mk = l.Mark
		}
		in := indent(m.nest.pre, w)
		first, last = len(rows), len(rows)+1
		rows = append(rows, " "+paint(yellow, "▌")+" "+strings.Repeat(" ", in)+mark(mk)+" "+m.box(w-7-in, true))
	}
	for i, it := range m.items {
		nested(i)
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
		in := indent(it.line.Pre, w)
		on := i == m.sel && m.nest == nil
		base := ""
		switch it.line.Mark {
		case journal.Done, journal.Moved, journal.Scheduled, journal.Waiting:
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
	nested(len(m.items))
	// Keep the picked line in sight, or the end of the page when nothing is picked.
	if m.sel < 0 && m.nest == nil {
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

// indent is how far in a line is drawn.
func indent(pre string, w int) int {
	return min(width(strings.ReplaceAll(pre, "\t", "    ")), w/3)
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
	if m.going {
		say := "Like thu, +21, 1/14 or last fri."
		if d, ok := m.dayTyped(); ok {
			say = m.dayName(d)
		} else if len(m.input) > 0 {
			say = "That isn't a day yet. " + say
			if m.sending() != nil {
				say = "That isn't a day from today on. Like thu, +21 or 1/14."
			}
		}
		keys := "enter turn to that day   esc back"
		if it := m.sending(); it != nil {
			keys = "enter send it there   esc back   “" + journal.Clean(it.line.Text) + "”"
		}
		return []string{m.prompt(w), " " + paint(yellow, fit(say, w-2)), " " + paint(dim, fit(keys, w-2))}
	}
	if m.tab == scrap {
		keys := "esc today   ^t send words there   shift+arrows move   shift+tab page   ? keys"
		return []string{note, " " + paint(dim, fit(keys, w-2))}
	}
	keys := "- note   o event   tab child   shift+tab page   ↑ pick   ? all keys   ^c quit"
	if width(keys) > w-2 {
		keys = "? keys   - note   o event   tab child   shift+tab page   ↑ pick"
	}
	switch {
	case m.tab == find:
		keys = "↑ ↓ pick a line   enter open its page   esc back"
	case m.edit != nil:
		keys = "enter save   esc leave it as it was"
	case m.nest != nil:
		keys = "enter save   tab in   shift+tab back out   esc cancel"
	case m.sel >= 0:
		keys = "space done  > tomorrow  ^g day  tab child  shift+↑ move  enter edit  ^d delete"
		if width(keys) > w-2 || strings.HasPrefix(m.tab, "+") { // lines keep the order of their days on a project's page
			keys = "space done  tab child  > tomorrow  enter edit  ^d delete"
		}
	case m.date != m.day:
		keys = "esc back to today   " + keys
	case m.tab == today && len(m.items) == 0:
		keys = "enter write it down   ? all keys   shift+tab next page   ctrl+c close 9mm"
	}
	if m.nest != nil {
		return []string{"", note, " " + paint(dim, fit(keys, w-2))}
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
	if m.going {
		lead = paint(accent, " day ›") + " "
		room = max(w-9, 3)
	}
	return lead + m.box(room, m.sel < 0 || m.going || len(m.input) > 0)
}

// box is what's being typed, as much as fits, with the cursor in it.
func (m *Model) box(room int, cursor bool) string {
	room = max(room, 3)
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
	if m.cur == len(m.input) && cursor {
		s += paint(invert, " ")
	}
	return s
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

func (m *Model) helpPage(w, h int) []string {
	var rows []string
	part := func(name string, keys ...string) {
		rows = append(rows, " "+paint(accent, name))
		for i := 0; i < len(keys); i += 2 {
			rows = append(rows, "   "+keys[i]+strings.Repeat(" ", max(18-width(keys[i]), 1))+paint(dim, fit(keys[i+1], w-22)))
		}
	}
	write := []string{"fix the tap", "a task", "2:00 dentist", "an event or a meeting (or o lunch, with no time)", "- it drips", "a note",
		"~ Sam: the keys", "a task that waits on someone", "+kitchen", "on any line, puts it on the kitchen page too"}
	if m.tab == scrap {
		part("On today's page (esc), type and press Enter", write...)
		part("This is the scrap sheet, so type anywhere", "shift+arrows", "move the words you're on", "^t  ^d", "send them to today, or delete them")
		part("Anywhere", "shift+tab", "next page, and ^p goes back", "^g  ^f", "turn to a day, find a line", "^z  ^y", "undo, redo", "^c", "close 9mm (^ is the ctrl key)")
	} else {
		part("Type and press Enter", append(write, "tab", "a child of the line you're on; shift+tab out")...)
		part("On a line, picked with ↑ ↓", "space", "done, or not done", "shift+arrows", "move it up, down, in or out",
			">  ^g", "send it to tomorrow, or another day", "enter  ^d", "change it, or delete it")
		part("Anywhere", "shift+tab", "next page, and ^p goes back", "← →", "the day, or week, before or after", "^g  ^f", "turn to a day, find a line",
			"^z  ^y", "undo, redo", "^c", "close 9mm (^ is the ctrl key)")
	}
	if len(rows)+2 > h { // a small window: the keys say enough without the headings
		all := rows
		rows = nil
		for _, r := range all {
			if strings.HasPrefix(r, "   ") {
				rows = append(rows, r)
			}
		}
	}
	top := " " + paint(bold, strings.TrimSpace("9mm "+Version)) + "  a bullet journal on scrap paper" + paint(dim, "   any key closes this")
	if len(rows)+2 > h {
		return append([]string{top}, rows...)
	}
	return append([]string{top, ""}, rows...)
}
