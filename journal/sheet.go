package journal

import (
	"sort"
	"strings"
)

// Sheet is the scrap sheet: characters on a grid. Nothing on it moves unless it's moved, so the file is the picture.
//
// Words with two or more spaces between them are separate scraps. Typing inside a scrap uses up the space after it and
// leaves the next one where it is.
type Sheet struct{ Rows [][]rune }

type chunk struct{ from, to int } // to is one past the end

func ParseSheet(s string) *Sheet {
	sh := &Sheet{}
	s = strings.TrimPrefix(s, bom)
	if s == "" {
		return sh
	}
	for _, l := range strings.Split(strings.TrimRight(strings.ReplaceAll(s, "\r\n", "\n"), "\n"), "\n") {
		var row []rune
		for _, r := range decode(l) {
			if r == '\t' {
				row = append(row, ' ')
				for len(row)%4 != 0 {
					row = append(row, ' ')
				}
				continue
			}
			row = append(row, []rune(Clean(string(r)))...)
		}
		sh.Rows = append(sh.Rows, row)
	}
	return sh
}

func (s *Sheet) String() string {
	var b strings.Builder
	for _, r := range s.Rows {
		b.WriteString(strings.TrimRight(string(r), " "))
		b.WriteByte('\n')
	}
	out := strings.TrimRight(b.String(), "\n")
	if out == "" {
		return ""
	}
	return out + "\n"
}

// bytes is the sheet as its file has it; an empty one has no file.
func (s *Sheet) bytes() []byte {
	if out := s.String(); out != "" {
		return []byte(out)
	}
	return nil
}

// At is the character at a spot, a space where nothing is written.
func (s *Sheet) At(x, y int) rune {
	if y < 0 || y >= len(s.Rows) || x < 0 || x >= len(s.Rows[y]) {
		return ' '
	}
	return s.Rows[y][x]
}

func (s *Sheet) set(x, y int, r rune) {
	for len(s.Rows) <= y {
		s.Rows = append(s.Rows, nil)
	}
	for len(s.Rows[y]) <= x {
		s.Rows[y] = append(s.Rows[y], ' ')
	}
	s.Rows[y][x] = r
}

// End is one past the last written character of a row.
func (s *Sheet) End(y int) int {
	if y < 0 || y >= len(s.Rows) {
		return 0
	}
	return len([]rune(strings.TrimRight(string(s.Rows[y]), " ")))
}

func chunks(row []rune) []chunk {
	var out []chunk
	for i := 0; i < len(row); {
		if row[i] == ' ' {
			i++
			continue
		}
		c := chunk{i, i + 1}
		for k := i + 1; k < len(row); k++ {
			if row[k] != ' ' {
				c.to = k + 1
			} else if k+1 < len(row) && row[k+1] == ' ' {
				break
			}
		}
		out = append(out, c)
		i = c.to
	}
	return out
}

func (s *Sheet) chunkAt(x, y int) (chunk, bool) {
	if y >= 0 && y < len(s.Rows) {
		for _, c := range chunks(s.Rows[y]) {
			if x >= c.from && x < c.to {
				return c, true
			}
		}
	}
	return chunk{}, false
}

// Type writes one character. On empty paper it fills the spot; inside words, or between two, it makes room.
func (s *Sheet) Type(x, y int, r rune) {
	c, ok := s.chunkAt(x, y)
	if !ok {
		if r != ' ' {
			s.set(x, y, r)
		}
		return
	}
	row := s.Rows[y]
	rest := append([]rune{}, row[c.to:]...)
	if len(rest) > 1 && rest[0] == ' ' && rest[1] == ' ' {
		rest = rest[1:] // use up the gap, so what's to the right stays put
	}
	in := append([]rune{r}, row[x:c.to]...)
	s.Rows[y] = append(append(append([]rune{}, row[:x]...), in...), rest...)
}

// Rub takes out the character before x and closes the words up. It reports false if there was nothing there.
func (s *Sheet) Rub(x, y int) bool {
	if x < 1 || y >= len(s.Rows) || x > len(s.Rows[y]) {
		return false
	}
	c, ok := s.chunkAt(x-1, y)
	if !ok {
		return false
	}
	row := s.Rows[y]
	out := append([]rune{}, row[:x-1]...)
	out = append(out, row[x:c.to]...)
	out = append(out, ' ')
	s.Rows[y] = append(out, row[c.to:]...)
	return true
}

// Piece is a scrap: words that touch, one under the other.
type Piece map[int][]chunk

// PieceAt finds the scrap at a spot.
func (s *Sheet) PieceAt(x, y int) Piece {
	c, ok := s.chunkAt(x, y)
	if !ok {
		return nil
	}
	p := Piece{y: {c}}
	type at struct {
		y int
		c chunk
	}
	for todo := []at{{y, c}}; len(todo) > 0; {
		a := todo[0]
		todo = todo[1:]
		for _, ny := range []int{a.y - 1, a.y + 1} {
			if ny < 0 || ny >= len(s.Rows) {
				continue
			}
			for _, n := range chunks(s.Rows[ny]) {
				if n.from < a.c.to && a.c.from < n.to && !p.has(ny, n) {
					p[ny] = append(p[ny], n)
					todo = append(todo, at{ny, n})
				}
			}
		}
	}
	return p
}

func (p Piece) has(y int, c chunk) bool {
	for _, k := range p[y] {
		if k == c {
			return true
		}
	}
	return false
}

// Covers says whether a spot is part of the scrap.
func (p Piece) Covers(x, y int) bool {
	for _, c := range p[y] {
		if x >= c.from && x < c.to {
			return true
		}
	}
	return false
}

// Lines are a scrap's words, a row at a time from the top, each with the space it has in front inside the scrap.
func (s *Sheet) Lines(p Piece) []string {
	var ys []int
	for y := range p {
		ys = append(ys, y)
	}
	sort.Ints(ys)
	var out []string
	left := -1
	for _, y := range ys {
		for _, c := range p[y] {
			if left < 0 || c.from < left {
				left = c.from
			}
		}
	}
	for _, y := range ys {
		cs := append([]chunk{}, p[y]...)
		sort.Slice(cs, func(a, b int) bool { return cs[a].from < cs[b].from })
		for _, c := range cs {
			out = append(out, strings.Repeat(" ", c.from-left)+string(s.Rows[y][c.from:c.to]))
		}
	}
	return out
}

// Text is the words at a spot.
func (s *Sheet) Text(x, y int) string {
	c, ok := s.chunkAt(x, y)
	if !ok {
		return ""
	}
	return string(s.Rows[y][c.from:c.to])
}

// Remove takes a scrap off the sheet.
func (s *Sheet) Remove(p Piece) {
	for y, cs := range p {
		for _, c := range cs {
			for x := c.from; x < c.to; x++ {
				s.Rows[y][x] = ' '
			}
		}
	}
}

// Move slides a scrap and gives back where it is now. If something is in the way it reports false and changes nothing.
func (s *Sheet) Move(p Piece, dx, dy int) (Piece, bool) {
	type spot struct{ x, y int }
	put := map[spot]rune{}
	for y, cs := range p {
		for _, c := range cs {
			if c.from+dx < 0 || y+dy < 0 {
				return p, false
			}
			for x := c.from; x < c.to; x++ {
				put[spot{x + dx, y + dy}] = s.At(x, y)
			}
		}
	}
	for at := range put {
		// Two clear spaces either side, or two scraps would run together.
		for x := at.x - 2; x <= at.x+2; x++ {
			if !p.Covers(x, at.y) && s.At(x, at.y) != ' ' {
				return p, false
			}
		}
	}
	s.Remove(p)
	for at, r := range put {
		s.set(at.x, at.y, r)
	}
	to := Piece{}
	for y, cs := range p {
		for _, c := range cs {
			to[y+dy] = append(to[y+dy], chunk{c.from + dx, c.to + dx})
		}
	}
	return to, true
}
