package phone

import (
	"errors"
	"math"
	"regexp"
	"slices"
	"strings"

	"github.com/BrandonEssex/9mm_journal/journal"
)

// Box is some words on a photo of a page, and where they are. Y goes down, and both ways are in the same unit.
type Box struct {
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	W    float64 `json:"w"`
	H    float64 `json:"h"`
	Text string  `json:"text"`
}

func (b Box) right() float64 { return b.X + b.W }
func (b Box) mid() float64   { return b.Y + b.H/2 }

// penned are the marks people make with a pen, and what a phone tends to read them as.
var penned = []struct {
	re   *regexp.Regexp
	mark rune
}{
	{regexp.MustCompile(`^(?:\[ ?[xX✓] ?\]|[☑☒✓✔✗✘×✕]|[xX] )\s*(\S.*)$`), journal.Done},
	{regexp.MustCompile(`^(?:\[ ?\]|[☐□])\s*(\S.*)$`), journal.Task},
	{regexp.MustCompile(`^[>»›→<«‹]\s*(\S.*)$`), journal.Moved},
	{regexp.MustCompile(`^(?:[○◦©°]\s*|[oO0] )\s*(\S.*)$`), journal.Event},
	{regexp.MustCompile(`^(?:[~≈]\s*)(\S.*)$`), journal.Waiting},
	{regexp.MustCompile(`^(?:[-–—_]\s+|[-–—]\s*)(\p{L}.*|\S*\D.*)$`), journal.Note},
	{regexp.MustCompile(`^(?:[•●·∙・*]\s*|[.,'] ?)(\p{L}.*|\d.*)$`), journal.Task},
}

var (
	ringRE = regexp.MustCompile(`(?i)^(?:o rings?|x rays?)\b`)
	// headRE is the date someone writes over a page.
	headRE = regexp.MustCompile(`(?i)^(?:(?:mon|tues?|wed(?:nes)?|thu(?:rs)?|fri|sat(?:ur)?|sun)(?:day)?[ ,.]*)?` +
		`(?:(?:(?:jan|feb|mar|apr|may|june?|july?|aug|sept?|oct|nov|dec)[a-z]*\.? ?\d{0,2}(?:st|nd|rd|th)?|\d{1,2}[/.-]\d{1,2}(?:[/.-]\d{2,4})?)[ ,.]*(?:\d{4})?)?$`)
	inkRE = regexp.MustCompile(`[\p{L}\p{N}]`)
)

// paper makes lines of the words on a photo: each with its mark, and under the one it was written under. A date over the
// page and tasks that had already moved on come back as "plain", for someone to decide about.
func paper(boxes []Box) []Line {
	type row struct {
		Box
		mark   rune // 0 when there wasn't one
		text   string
		out    bool
		marked bool
	}
	boxes = slices.Clone(boxes)
	boxes = slices.DeleteFunc(boxes, func(b Box) bool { return strings.TrimSpace(b.Text) == "" || b.H <= 0 })
	if len(boxes) == 0 {
		return nil
	}
	hs := make([]float64, len(boxes))
	for i, b := range boxes {
		hs[i] = b.H
	}
	slices.Sort(hs)
	h := hs[len(hs)/2]

	// words on the same line of the page
	slices.SortStableFunc(boxes, func(a, b Box) int { return cmpf(a.X, b.X) })
	var on []Box
	for _, b := range boxes {
		best := -1
		for i, r := range on {
			gap := b.X - r.right()
			if math.Abs(b.mid()-r.mid()) < h*0.5 && gap > -h*0.5 && gap < h*4 && (best < 0 || math.Abs(b.mid()-r.mid()) < math.Abs(b.mid()-on[best].mid())) {
				best = i
			}
		}
		if best < 0 {
			on = append(on, b)
			continue
		}
		r := on[best]
		top, low := min(r.Y, b.Y), max(r.Y+r.H, b.Y+b.H)
		on[best] = Box{r.X, top, max(r.right(), b.right()) - r.X, low - top, strings.TrimSpace(r.Text) + " " + strings.TrimSpace(b.Text)}
	}
	slices.SortStableFunc(on, func(a, b Box) int { return cmpf(a.mid(), b.mid()) })

	var rows []row
	far, marks := 0.0, 0
	for _, b := range on {
		r := row{Box: b, text: strings.Join(strings.Fields(journal.Clean(b.Text)), " ")}
		if !ringRE.MatchString(r.text) {
			for _, p := range penned {
				if m := p.re.FindStringSubmatch(r.text); m != nil {
					r.mark, r.text, r.marked = p.mark, m[1], true
					marks++
					break
				}
			}
		}
		if !inkRE.MatchString(r.text) {
			continue // a smudge, or a line drawn across
		}
		far = max(far, b.right())
		rows = append(rows, r)
	}

	// a line that went on below: the one above reached the edge, and this one has no mark of its own
	var whole []row
	for _, r := range rows {
		if n := len(whole); n > 0 && !r.marked && marks*2 > len(rows) {
			up := &whole[n-1]
			if up.marked && up.W > h*12 && up.right() > far-h*3 && r.X > up.X+h*0.4 && r.Y-(up.Y+up.H) < h {
				up.text += " " + r.text
				up.Y, up.H = r.Y, r.H
				up.W = r.right() - up.X
				continue
			}
		}
		whole = append(whole, r)
	}

	left, edge := math.Inf(1), math.Inf(1)
	for _, r := range whole {
		if r.marked {
			edge = min(edge, r.X)
		}
	}
	for i, r := range whole {
		if i == 0 && !r.marked && headRE.MatchString(r.text) {
			whole[i].out = true
			continue
		}
		if !r.marked && r.X > edge+h*0.4 {
			whole[i].X = max(edge, r.X-h) // where its mark would have been
		}
		left = min(left, whole[i].X)
	}
	var out []Line
	var in []float64 // where the ones that this one could be under start
	for _, r := range whole {
		l := Line{Mark: "plain", Text: r.text}
		if !r.out {
			x := r.X
			if len(in) == 0 {
				x = left
			}
			for len(in) > 0 && x < in[len(in)-1]+h*0.8 {
				in = in[:len(in)-1]
			}
			l.Depth = len(in)
			if l.Depth == 0 {
				x = min(x, left+h*0.5)
			}
			in = append(in, x)
			switch {
			case r.mark == journal.Moved:
			case r.marked:
				l.Mark = markName(r.mark)
			default:
				if t, ok := journal.Typed(r.text); ok {
					l.Mark, l.Text = markName(t.Mark), t.Text
				}
			}
		}
		out = append(out, l)
	}
	return out
}

func cmpf(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// enter writes lines at the end of a day, as they are, in one go that one undo takes back.
func (a *App) enter(q Ask) (*Answer, error) {
	if !journal.IsDate(q.Date) {
		return nil, errors.New("which day?")
	}
	var ls []journal.Line
	var rows []string
	for _, l := range q.Lines {
		text := strings.TrimSpace(journal.Clean(strings.Join(strings.Fields(l.Text), " ")))
		m, ok := marks[l.Mark]
		if !ok {
			m = journal.Task
		}
		if text != "" {
			ls = append(ls, journal.NewLine(m, text))
			rows = append(rows, strings.Repeat("  ", max(0, l.Depth))+"x")
		}
	}
	if len(ls) == 0 {
		return nil, nil
	}
	n := -1
	add := journal.Outline(rows, func(string) (journal.Line, bool) { n++; return ls[n], true })
	u, err := a.j.Add(q.Date, add...)
	if err != nil {
		return nil, err
	}
	a.did(u)
	return &Answer{Count: len(add)}, nil
}
