package journal

import (
	"errors"
	"slices"
	"strings"
)

// step is how much further in a line goes than the one it's under.
const step = "  "

// in is how far in a line starts.
func (l Line) in() int { return len(strings.ReplaceAll(l.Pre, "\t", "    ")) }

func (l Line) blank() bool { return l.Mark == Plain && l.Text == "" }

// from is the line with another start.
func (l Line) from(pre string) Line {
	l.Raw = pre + strings.TrimLeft(decode(l.Raw), " \t")
	l.Pre = pre
	return l
}

// parent is the line that line i is under, or -1.
func parent(ls []Line, i int) int {
	in := ls[i].in()
	for k := i - 1; k >= 0 && in > 0; k-- {
		if ls[k].Mark != Plain && ls[k].in() < in {
			return k
		}
	}
	return -1
}

// end is just past line i and what's under it. Nothing is under a line with no mark.
func end(ls []Line, i int) int {
	to := i + 1
	if ls[i].Mark == Plain {
		return to
	}
	for k := to; k < len(ls); k++ {
		if ls[k].blank() {
			continue
		}
		if ls[k].in() <= ls[i].in() {
			break
		}
		to = k + 1
	}
	return to
}

// inside is where a line under line i starts: level with the ones there, or a step in.
func inside(ls []Line, i int) string {
	for k := i + 1; k < end(ls, i); k++ {
		if !ls[k].blank() && parent(ls, k) == i {
			return ls[k].Pre
		}
	}
	return ls[i].Pre + step
}

// place is where a new line goes, up levels out from being under line i.
func place(ls []Line, i, up int) (at int, pre string) {
	p := i
	for ; up > 0; up-- {
		q := parent(ls, p)
		if q < 0 {
			return end(ls, p), ls[p].Pre
		}
		p = q
	}
	return end(ls, p), inside(ls, p)
}

// Place says where Under would put a line, and how it would start. Depth is how many lines r itself is under.
func (j *Journal) Place(r Ref, up int) (at int, pre string, depth int, err error) {
	b, err := j.Store.Read(r.File)
	if err != nil {
		return 0, "", 0, err
	}
	ls := parse(b)
	i, err := find(ls, r)
	if err != nil {
		return 0, "", 0, err
	}
	for k := parent(ls, i); k >= 0; k = parent(ls, k) {
		depth++
	}
	at, pre = place(ls, i, up)
	return at, pre, depth, nil
}

// Below counts what's under a line.
func (j *Journal) Below(r Ref) int {
	b, _ := j.Store.Read(r.File)
	ls, n := parse(b), 0
	if i, err := find(ls, r); err == nil {
		for _, l := range ls[i+1 : end(ls, i)] {
			if !l.blank() {
				n++
			}
		}
	}
	return n
}

// Outline reads a list, each row with Typed or Copied, and keeps what's under what.
func Outline(rows []string, read func(string) (Line, bool)) []Line {
	var out []Line
	var in []int // where each line above that this one could be under starts
	for _, s := range rows {
		l, ok := read(s)
		if !ok {
			continue
		}
		at := ParseLine(s).in()
		for len(in) > 0 && in[len(in)-1] >= at {
			in = in[:len(in)-1]
		}
		out = append(out, l.from(strings.Repeat(step, len(in))))
		in = append(in, at)
	}
	return out
}

// Deep is how many of the lines in an outline its last one is under.
func Deep(ls []Line) int {
	n := 0
	if len(ls) > 0 {
		for i := parent(ls, len(ls)-1); i >= 0; i = parent(ls, i) {
			n++
		}
	}
	return n
}

// Under writes lines under another one, after what's there already. With up at 1 they go beside it instead, with 2
// beside the one it's under, and so on. It answers with the last line written.
func (j *Journal) Under(r Ref, up int, add ...Line) (u Undo, last Ref, err error) {
	u, err = j.edit(r, func(ls []Line, i int) ([]Line, error) {
		at, pre := place(ls, i, up)
		put := make([]Line, len(add))
		for k, l := range add {
			put[k] = l.from(pre + l.Pre)
			last = Ref{r.File, at + k, put[k].Raw}
		}
		return slices.Concat(ls[:at], put, ls[at:]), nil
	})
	return u, last, err
}

// edit changes the page that a line is on. i is where the line is now.
func (j *Journal) edit(r Ref, f func(ls []Line, i int) ([]Line, error)) (Undo, error) {
	return j.do(func(t *tx) error {
		ls, err := t.lines(r.File)
		if err != nil {
			return err
		}
		i, err := find(ls, r)
		if err != nil {
			return err
		}
		if ls, err = f(ls, i); err != nil {
			return err
		}
		return t.putLines(r.File, ls)
	})
}

// Slide moves a line up or down past the one beside it. What's under a line goes with it, and lines that shown says no
// to don't count. At the first or the last place, nothing moves.
func (j *Journal) Slide(r Ref, by int, shown func(Line) bool) (Undo, Ref, error) {
	to := r
	u, err := j.edit(r, func(ls []Line, i int) ([]Line, error) {
		k := i
		for k += by; k >= 0 && k < len(ls); k += by {
			if !ls[k].blank() && shown(ls[k]) && parent(ls, k) == parent(ls, i) {
				break
			}
		}
		if k < 0 || k >= len(ls) {
			return ls, nil
		}
		a, b := min(i, k), max(i, k)
		ae, be := end(ls, a), end(ls, b)
		to.Index = a
		if by > 0 {
			to.Index = a + be - ae
		}
		return slices.Concat(ls[:a], ls[b:be], ls[ae:b], ls[a:ae], ls[be:]), nil
	})
	return u, to, err
}

// Nest puts a line, and what's under it, under the line before it (by 1) or back out beside the one it's under (by -1).
func (j *Journal) Nest(r Ref, by int) (Undo, Ref, error) {
	to := r
	u, err := j.edit(r, func(ls []Line, i int) ([]Line, error) {
		e := end(ls, i)
		at, pre := e, ""
		p := parent(ls, i)
		if by > 0 {
			k := i - 1
			for k >= 0 && (ls[k].Mark == Plain || parent(ls, k) != p) {
				if k == p {
					return ls, nil
				}
				k--
			}
			if k < 0 {
				return ls, nil
			}
			pre = inside(ls, k)
		} else {
			if p < 0 {
				return ls, nil
			}
			at, pre = end(ls, p), ls[p].Pre
		}
		was := ls[i].Pre
		var put []Line
		for _, l := range ls[i:e] {
			if !l.blank() {
				l = l.from(pre + strings.TrimPrefix(l.Pre, was))
			}
			put = append(put, l)
		}
		to = Ref{r.File, at - len(put), put[0].Raw}
		return slices.Concat(ls[:i], ls[e:at], put, ls[at:]), nil
	})
	return u, to, err
}

// goes says a line can go to another day.
func (l Line) goes() bool { return l.Open() || l.Mark == Event || l.Mark == Note }

// under is where line i starts on another page, when pre has the start there of each line that went before it. It's under
// the nearest one that went, or under nothing.
func under(ls []Line, pre map[int]string, i int) string {
	p := parent(ls, i)
	if p < 0 {
		return ""
	}
	in := strings.TrimPrefix(ls[i].Pre, ls[p].Pre)
	for ; p >= 0; p, in = parent(ls, p), step {
		if at, ok := pre[p]; ok {
			return at + in
		}
	}
	return ""
}

// leave marks line i as moved, with what's still going on under it, and answers with the lines for the other page.
func leave(ls []Line, i int) []Line {
	pre := map[int]string{i: ""}
	var out []Line
	for k := i; k < end(ls, i); k++ {
		if !ls[k].goes() {
			continue
		}
		if k > i {
			pre[k] = under(ls, pre, k)
		}
		out = append(out, ls[k].Set(ls[k].Mark, ls[k].Text).from(pre[k]))
	}
	for k := range pre {
		ls[k] = ls[k].Set(Moved, ls[k].Text)
	}
	return out
}

// First puts a line at the top of its page, with what's under it, and starts its count again: it's what someone chose to
// do. One that's under another line stays there.
func (j *Journal) First(r Ref) (Undo, Ref, error) {
	to := r
	u, err := j.do(func(t *tx) error {
		ls, err := t.lines(r.File)
		if err != nil {
			return err
		}
		i, err := find(ls, r)
		if err != nil {
			return err
		}
		if err := t.jot(keptFile, strings.TrimSuffix(r.File, ".txt"), ls[i].Text); err != nil {
			return err
		}
		to.Index = i
		if parent(ls, i) >= 0 {
			return nil
		}
		k := slices.IndexFunc(ls, func(l Line) bool { return l.Mark != Plain })
		to.Index = k
		return t.putLines(r.File, slices.Concat(ls[:k], ls[i:end(ls, i)], ls[k:i], ls[end(ls, i):]))
	})
	return u, to, err
}

// Shelve takes a line off the days, with what's still going on under it, and puts the words on the scrap sheet, where put
// finds the room. The page keeps a >, and the count starts again if it ever comes back.
func (j *Journal) Shelve(r Ref, put func(s *Sheet, rows []string)) (Undo, error) {
	return j.do(func(t *tx) error {
		ls, err := t.lines(r.File)
		if err != nil {
			return err
		}
		i, err := find(ls, r)
		if err != nil {
			return err
		}
		if !ls[i].goes() {
			return errors.New("only an open task, an event or a note can be shelved")
		}
		b, err := t.read(ScrapFile)
		if err != nil {
			return err
		}
		text, s := ls[i].Text, ParseSheet(string(b))
		var rows []string
		for _, l := range leave(ls, i) {
			words := l.Text // when that's enough for Lift to read it back as what it was
			if t, ok := Typed(words); !ok || t.Mark != l.Mark || t.Text != l.Text {
				words = l.Editable()
			}
			rows = append(rows, l.Pre+words)
		}
		put(s, rows)
		if err := t.put(ScrapFile, s.bytes()); err != nil {
			return err
		}
		if err := t.jot(keptFile, strings.TrimSuffix(r.File, ".txt"), text); err != nil {
			return err
		}
		return t.putLines(r.File, ls)
	})
}
