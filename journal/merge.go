package journal

import (
	"slices"
	"strings"
)

// Merge joins two copies of a file that both came from base. What only one of them changed is taken as it is. Where
// both changed the same line, both lines stay, so no words are lost.
func Merge(name string, base, mine, theirs []byte) []byte {
	b, m, t := string(base), string(mine), string(theirs)
	switch {
	case m == t || t == b:
		return mine
	case m == b:
		return theirs
	case name == everyDone:
		return []byte(max(m, t))
	}
	clean := func(s string) []string {
		return rows(strings.ReplaceAll(strings.TrimPrefix(s, bom), "\r\n", "\n"))
	}
	join := mergeLines
	if name == ScrapFile {
		join = mergeSheet
	}
	out := join(clean(b), clean(m), clean(t))
	if len(out) == 0 {
		return nil
	}
	return []byte(strings.Join(out, "\n") + "\n")
}

// kept pairs the lines of a with the ones in b that are the same, in order. It answers with the line of b for each line
// of a, or -1.
func kept(a, b []string) []int {
	out := make([]int, len(a))
	for i := range out {
		out[i] = -1
	}
	top := 0
	for top < len(a) && top < len(b) && a[top] == b[top] {
		out[top] = top
		top++
	}
	ae, be := len(a), len(b)
	for ae > top && be > top && a[ae-1] == b[be-1] {
		ae, be = ae-1, be-1
		out[ae] = be
	}
	x, y := a[top:ae], b[top:be]
	if len(x) == 0 || len(y) == 0 {
		return out
	}
	w := len(y) + 1
	long := make([]int32, (len(x)+1)*w)
	for i := len(x) - 1; i >= 0; i-- {
		for k := len(y) - 1; k >= 0; k-- {
			if x[i] == y[k] {
				long[i*w+k] = long[(i+1)*w+k+1] + 1
			} else {
				long[i*w+k] = max(long[(i+1)*w+k], long[i*w+k+1])
			}
		}
	}
	for i, k := 0, 0; i < len(x) && k < len(y); {
		switch {
		case x[i] == y[k]:
			out[top+i] = top + k
			i, k = i+1, k+1
		case long[(i+1)*w+k] >= long[i*w+k+1]:
			i++
		default:
			k++
		}
	}
	return out
}

// stand says where each line of base is in b now, or what's there in its place. It's -1 when nothing comes before it.
func stand(base, b []string, to []int) []int {
	out := slices.Clone(to)
	for i := 0; i < len(base); {
		if to[i] >= 0 {
			i++
			continue
		}
		e := i // base[i:e] is what b no longer has, and b[from:till] is what it has there
		for e < len(base) && to[e] < 0 {
			e++
		}
		from, till := 0, len(b)
		if i > 0 {
			from = to[i-1] + 1
		}
		if e < len(base) {
			till = to[e]
		}
		for k := i; k < e; k++ {
			out[k] = min(from+k-i, till-1)
			for x := from; x < till; x++ {
				if ParseLine(b[x]).Text == ParseLine(base[k]).Text {
					out[k] = x
				}
			}
		}
		i = e
	}
	return out
}

// rank says which mark wins when the same words got a different one in each copy.
var rank = map[rune]int{Done: 5, Moved: 4, Scheduled: 4, Waiting: 3, Task: 2}

func mergeLines(base, mine, theirs []string) []string {
	bm, bt := kept(base, mine), kept(base, theirs)
	mineNew, theirsNew := make([]bool, len(mine)), make([]bool, len(theirs))
	for i := range mineNew {
		mineNew[i] = true
	}
	for i := range theirsNew {
		theirsNew[i] = true
	}
	// Their copy is where it starts, without the lines that were taken off or changed in mine.
	at := make([]int, len(mine)) // which of their lines each of mine is, or -1
	for i := range at {
		at[i] = -1
	}
	gone := make([]bool, len(theirs))
	near := stand(base, theirs, bt)
	for i := range base {
		if bm[i] >= 0 {
			mineNew[bm[i]] = false
			at[bm[i]] = near[i]
		}
		if bt[i] >= 0 {
			theirsNew[bt[i]] = false
			gone[bt[i]] = bm[i] < 0
		}
	}
	// A line that's new in both is written once.
	used := make([]bool, len(theirs))
	put := slices.Clone(theirs)
	pair := func(i int, same func(t string) bool) bool {
		for k, t := range theirs {
			if theirsNew[k] && !used[k] && same(t) {
				used[k], at[i] = true, k
				return true
			}
		}
		return false
	}
	var left []int
	for i, l := range mine {
		if mineNew[i] && !pair(i, func(t string) bool { return t == l }) {
			left = append(left, i)
		}
	}
	add := map[int][]string{} // my lines that go after each of theirs
	extra := map[int]bool{}
	for _, i := range left {
		a := ParseLine(mine[i])
		if a.Text != "" && rank[a.Mark] > 0 && pair(i, func(t string) bool {
			b := ParseLine(t)
			return b.Text == a.Text && rank[b.Mark] > 0
		}) {
			if k := at[i]; rank[a.Mark] > rank[ParseLine(theirs[k]).Mark] {
				put[k] = mine[i]
			}
			continue
		}
		extra[i] = true
	}
	last := -1
	for i, l := range mine {
		if extra[i] {
			add[last] = append(add[last], l)
		} else if at[i] >= 0 {
			last = at[i]
		}
	}
	out := slices.Clone(add[-1])
	for k, l := range put {
		if !gone[k] {
			out = append(out, l)
		}
		out = append(out, add[k]...)
	}
	return out
}

// mergeSheet joins two copies of the scrap sheet row by row, because words there stay where they were put. When both
// copies changed the same spot, my row goes under everything else.
func mergeSheet(base, mine, theirs []string) []string {
	n := max(len(base), len(mine), len(theirs))
	row := func(s []string, i int) string {
		if i < len(s) {
			return strings.TrimRight(s[i], " ")
		}
		return ""
	}
	var out, under []string
	for i := range n {
		b, m, t := row(base, i), row(mine, i), row(theirs, i)
		switch {
		case m == t || m == b:
			out = append(out, t)
		case t == b:
			out = append(out, m)
		default:
			r, ok := overlay([]rune(b), []rune(m), []rune(t))
			out = append(out, r)
			if !ok && m != "" {
				under = append(under, m)
			}
		}
	}
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	if len(under) > 0 {
		out = append(append(out, ""), under...)
	}
	return out
}

// overlay puts what each copy did to a row in one row, when that was in different places.
func overlay(b, m, t []rune) (string, bool) {
	w := max(len(b), len(m), len(t))
	cell := func(r []rune, i int) rune {
		if i < len(r) {
			return r[i]
		}
		return ' '
	}
	span := func(r []rune) (from, to int) {
		from = w
		for i := range w {
			if cell(r, i) != cell(b, i) {
				from, to = min(from, i), i+1
			}
		}
		return from, to
	}
	mf, mt := span(m)
	tf, tt := span(t)
	if mf < tt+2 && tf < mt+2 {
		return string(t), false
	}
	out := make([]rune, w)
	for i := range out {
		out[i] = cell(t, i)
		if i >= mf && i < mt {
			out[i] = cell(m, i)
		}
	}
	// a word that one side wrote right up against the other's is not a place of its own
	return strings.TrimRight(string(out), " "), true
}

// Ours says a file is one that 9mm keeps.
func Ours(name string) bool {
	d, ok := strings.CutSuffix(name, ".txt")
	return ok && (d == "scrap" || d == "every" || IsDate(d)) || name == ".kept" || name == ".letgo" || name == everyDone
}
