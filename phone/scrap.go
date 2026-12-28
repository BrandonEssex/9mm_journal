package phone

import (
	"errors"
	"slices"
	"sort"
	"strings"

	"github.com/BrandonEssex/9mm_journal/journal"
)

// Scrap is some words on the scrap sheet, and where they start. A cell is as wide as one character.
type Scrap struct {
	X    int    `json:"x"`
	Y    int    `json:"y"`
	Text string `json:"text"` // a row to a line, each with the space it has in front
}

func scraps(s *journal.Sheet) []Scrap {
	out := []Scrap{}
	seen := map[[2]int]bool{}
	for y := range s.Rows {
		for x := 0; x < len(s.Rows[y]); x++ {
			if s.At(x, y) == ' ' || seen[[2]int{x, y}] {
				continue
			}
			p := s.PieceAt(x, y)
			left := x
			for r := range s.Rows {
				for c := range s.Rows[r] {
					if p.Covers(c, r) {
						seen[[2]int{c, r}] = true
						left = min(left, c)
					}
				}
			}
			out = append(out, Scrap{left, y, strings.Join(s.Lines(p), "\n")})
		}
	}
	return out
}

// find is the scrap the app is talking about, if it still says that and is still there.
func find(s *journal.Sheet, q Scrap) (journal.Piece, error) {
	for x := q.X; x < s.End(q.Y); x++ {
		if s.At(x, q.Y) == ' ' {
			continue
		}
		p := s.PieceAt(x, q.Y)
		if strings.Join(s.Lines(p), "\n") == q.Text {
			return p, nil
		}
	}
	return nil, journal.ErrChanged
}

// fits says there's room for the rows with a corner at x, y: two clear cells either side, and nothing right above or
// below, where two scraps would become one.
func fits(s *journal.Sheet, rows []string, x, y int) bool {
	if x < 0 || y < 0 {
		return false
	}
	for i, r := range rows {
		rs := []rune(r)
		from := len(rs) - len([]rune(strings.TrimLeft(r, " ")))
		for c := x + from - 2; c < x+len(rs)+2; c++ {
			for d := -1; d <= 1; d++ {
				// a space inside someone else's words counts as theirs
				if (d == 0 || c >= x+from && c < x+len(rs)) && s.Text(c, y+i+d) != "" {
					return false
				}
			}
		}
	}
	return true
}

// near is the closest place with room.
func near(s *journal.Sheet, rows []string, x, y int) (int, int) {
	x, y = max(x, 0), max(y, 0)
	type at struct{ x, y, far int }
	var try []at
	for dy := -6; dy <= 6; dy++ {
		for dx := -12; dx <= 12; dx++ {
			try = append(try, at{x + dx, y + dy, dx*dx + 4*dy*dy}) // a row is about two characters high
		}
	}
	sort.SliceStable(try, func(a, b int) bool { return try[a].far < try[b].far })
	for _, t := range try {
		if fits(s, rows, t.x, t.y) {
			return t.x, t.y
		}
	}
	for y = max(y, len(s.Rows)+1); !fits(s, rows, x, y); y++ {
	}
	return x, y
}

// rowsOf is what someone typed as rows on the sheet. Two spaces in a row would make two scraps of it, and an empty row
// would cut it in half.
func rowsOf(text string) []string {
	var out []string
	for _, l := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		words := strings.TrimLeft(strings.ReplaceAll(l, "\t", "  "), " ")
		in := len(strings.ReplaceAll(l, "\t", "  ")) - len(words)
		if words = strings.Join(strings.Fields(journal.Clean(words)), " "); words == "" {
			continue
		}
		out = append(out, strings.Repeat(" ", in)+words)
	}
	in := func(r string) int { return len(r) - len(strings.TrimLeft(r, " ")) }
	for i := 1; i < len(out); i++ {
		// a row that doesn't reach under the one above would be a scrap of its own, so it's slid until it does
		from, to := in(out[i-1]), len([]rune(out[i-1]))
		if over := in(out[i]) - (to - 1); over > 0 {
			out[i] = out[i][over:]
		}
		if short := from + 1 - len([]rune(out[i])); short > 0 {
			out[i] = strings.Repeat(" ", short) + out[i]
		}
	}
	least := 1 << 30
	for _, r := range out {
		least = min(least, in(r))
	}
	for i := range out {
		out[i] = out[i][least:]
	}
	return out
}

func write(s *journal.Sheet, rows []string, x, y int) {
	for i, r := range rows {
		for len(s.Rows) <= y+i {
			s.Rows = append(s.Rows, nil)
		}
		for c, ch := range []rune(r) {
			if ch == ' ' {
				continue
			}
			for len(s.Rows[y+i]) <= x+c {
				s.Rows[y+i] = append(s.Rows[y+i], ' ')
			}
			s.Rows[y+i][x+c] = ch
		}
	}
}

// scrap reads the sheet, or changes one scrap on it.
func (a *App) scrap(q Ask) (*Answer, error) {
	b, err := a.dir.Read(journal.ScrapFile)
	if err != nil {
		return nil, err
	}
	was, s := string(b), journal.ParseSheet(string(b))
	if q.Do == "scrap" {
		return &Answer{Scraps: scraps(s)}, nil
	}
	var p journal.Piece
	if q.Scrap != nil {
		if p, err = find(s, *q.Scrap); err != nil {
			return nil, err
		}
	}
	var u journal.Undo
	at := Scrap{}
	switch q.Do {
	case "scrapwrite": // new words at x, y, or other words for the scrap; none takes it away
		rows := rowsOf(q.Text)
		if p != nil {
			s.Remove(p)
		}
		if len(rows) > 0 {
			x, y := near(s, rows, q.X, q.Y)
			write(s, rows, x, y)
			at = Scrap{x, y, strings.Join(rows, "\n")}
		} else if p == nil {
			return nil, nil
		}
		u, err = a.j.SaveScrap(was, s)
	case "scrapmove":
		if p == nil {
			return nil, errors.New("which scrap?")
		}
		rows := s.Lines(p)
		s.Remove(p)
		x, y := near(s, rows, q.X, q.Y)
		write(s, rows, x, y)
		at = Scrap{x, y, q.Scrap.Text}
		u, err = a.j.SaveScrap(was, s)
	case "scraplift": // onto a day's page
		if p == nil || !journal.IsDate(q.Date) {
			return nil, errors.New("which scrap, and which day?")
		}
		add := journal.Outline(s.Lines(p), journal.Typed)
		s.Remove(p)
		u, err = a.j.Lift(q.Date, add, was, s)
	default:
		return nil, errors.New("no such thing as " + q.Do)
	}
	if err != nil {
		return nil, err
	}
	a.did(u)
	return &Answer{Scraps: []Scrap{at}}, nil
}

// search finds words on every page, newest day first, or gathers a +project. With nothing to look for it lists the
// projects.
func (a *App) search(text, today string) (*Answer, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		all, live, err := a.j.ProjectsNow(today)
		for _, p := range all { // the ones in use come first
			if !slices.Contains(live, p) {
				live = append(live, p)
			}
		}
		return &Answer{Projects: live}, err
	}
	look := a.j.Find
	if ps := journal.Projects(text); len(ps) == 1 && strings.EqualFold(text, "+"+ps[0]) {
		look = func(string) ([]journal.Found, error) { return a.j.Project(ps[0]) }
	}
	found, err := look(text)
	if err != nil {
		return nil, err
	}
	out := &Answer{Days: []Day{}}
	for _, f := range found {
		if f.Line.Gone() { // what was let go comes after the pages
			continue
		}
		if n := len(out.Days); n == 0 || out.Days[n-1].Date != f.Date {
			out.Days = append(out.Days, Day{Date: f.Date}) // the scrap sheet is the last one, with no date
		}
		if out.Count++; out.Count > 200 { // more than anyone reads through; another word narrows it down
			break
		}
		d := &out.Days[len(out.Days)-1]
		d.Lines = append(d.Lines, Line{Ref: *from(f.Ref), Mark: markName(f.Line.Mark), Text: journal.Clean(f.Line.Text)})
	}
	if gone, err := a.j.Deleted(text); err == nil {
		for _, g := range gone[:min(len(gone), 50)] {
			out.Gone = append(out.Gone, Line{Ref: Ref{Date: g.Date, At: -1, Raw: g.Text}, Mark: "task", Text: journal.Clean(g.Text)})
		}
	}
	return out, nil
}
