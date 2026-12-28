package phone

import (
	"slices"
	"strings"

	"github.com/BrandonEssex/9mm_journal/journal"
)

// copies are the three that a file was joined from: when both sides last matched, this phone's, and the shared folder's.
type copies struct{ base, mine, theirs string }

func lines(s string) []journal.Line {
	var out []journal.Line
	for _, r := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		out = append(out, journal.ParseLine(r))
	}
	return out
}

// still says a task with these words is still to do.
func still(ls []journal.Line, text string) bool {
	return slices.ContainsFunc(ls, func(l journal.Line) bool { return l.Open() && l.Text == text })
}

func count(ls []journal.Line, is func(journal.Line) bool) int {
	n := 0
	for _, l := range ls {
		if is(l) {
			n++
		}
	}
	return n
}

func has(ls []journal.Line, text string) bool {
	return slices.ContainsFunc(ls, func(l journal.Line) bool { return l.Text == text })
}

// settle looks at what one side did to a task while the other, not knowing, had already brought it along to another day.
// Line by line both are right, and together they'd bring back a task that was finished, let go or put in other words. So
// the copy that came along goes too.
func (a *App) settle(three map[string]*copies, coming []string, files map[string]string) error {
	names := make([]string, 0, len(three))
	for n := range three {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		c := three[n]
		if !strings.HasSuffix(n, ".txt") || n == journal.ScrapFile {
			continue
		}
		if c.theirs == "" {
			continue // cleared in the shared folder; better to show a task too many than one too few
		}
		base, mine, theirs := lines(c.base), lines(c.mine), lines(c.theirs)
		seen := map[string]bool{}
		for _, l := range base {
			if !l.Open() || seen[l.Text] {
				continue
			}
			seen[l.Text] = true
			for _, side := range [][2][]journal.Line{{mine, theirs}, {theirs, mine}} {
				gone := count(side[0], func(x journal.Line) bool { return x.Text == l.Text && x.Gone() })
				stays := count(side[1], func(x journal.Line) bool { return x.Text == l.Text && x.Mark != journal.Done })
				for ; gone > stays; gone-- {
					if err := a.recall(strings.TrimSuffix(n, ".txt"), l.Text, coming, files); err != nil {
						return err
					}
				}
			}
		}
	}
	// Let go on one side, on the page that both had brought it to.
	c := three[".letgo"]
	if c == nil {
		return nil
	}
	for _, side := range [][2]string{{c.mine, c.theirs}, {c.theirs, c.mine}} {
		for _, row := range strings.Split(side[0], "\n") {
			date, text, ok := strings.Cut(row, " ")
			p := three[date+".txt"]
			if !ok || p == nil || slices.Contains(strings.Split(c.base+"\n"+side[1], "\n"), row) || has(lines(p.base), text) {
				continue
			}
			from, to := p.mine, p.theirs
			if side[0] != c.mine {
				from, to = to, from
			}
			if !has(lines(from), text) && still(lines(to), text) {
				if err := a.off(date, text, coming, files); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// recall follows a task that moved on from this date to where it's still open, and takes it off there.
func (a *App) recall(date, text string, coming []string, files map[string]string) error {
	days, err := a.j.Days()
	if err != nil {
		return err
	}
	for _, d := range days {
		if d <= date {
			continue
		}
		b, err := a.dir.Read(d + ".txt")
		if err != nil {
			return err
		}
		ls := lines(string(b))
		if still(ls, text) {
			return a.off(d, text, coming, files)
		}
		if slices.ContainsFunc(ls, func(l journal.Line) bool { return l.Text == text && !l.Gone() }) {
			return nil // it was finished there as well
		}
	}
	return nil
}

// off takes an open task off a page. One that has lines under it stays, ticked, so they keep their place.
func (a *App) off(date, text string, coming []string, files map[string]string) error {
	n := date + ".txt"
	b, err := a.dir.Read(n)
	if err != nil {
		return err
	}
	rows := strings.Split(string(b), "\n")
	ls := lines(string(b))
	i := slices.IndexFunc(ls, func(l journal.Line) bool { return l.Open() && l.Text == text })
	if i < 0 {
		return nil
	}
	in := func(l journal.Line) int { return len(strings.ReplaceAll(l.Pre, "\t", "    ")) }
	if i+1 < len(ls) && ls[i+1].Text != "" && in(ls[i+1]) > in(ls[i]) {
		rows[i] = ls[i].Set(journal.Done, text).Raw
	} else {
		rows = slices.Delete(rows, i, i+1)
	}
	now := strings.Join(rows, "\n")
	data := []byte(now)
	if strings.TrimSpace(now) == "" {
		now, data = "", nil
	}
	if err := a.dir.Write(n, data); err != nil {
		return err
	}
	if !slices.Contains(coming, n) {
		files[n] = now
	}
	return nil
}
