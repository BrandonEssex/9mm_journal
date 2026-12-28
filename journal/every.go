package journal

import (
	"strconv"
	"strings"
	"time"
)

const (
	// EveryFile has the chores that come back, one a line: "mon take out the trash".
	EveryFile = "every.txt"
	everyDone = ".every" // the last day they were written down
	// missed is how many days back a chore is still brought along, after time away.
	missed = 31
)

// Chore is a line of every.txt.
type Chore struct {
	When, Words string
	on          func(time.Time) bool
}

// On says whether a chore falls on a date.
func (c Chore) On(date string) bool {
	t, err := time.Parse(dayForm, date)
	return err == nil && c.on(t)
}

// ParseChore reads "mon,thu water the plants", "1 pay rent", "4/15 file taxes", "weekday stretch" or "day journal".
func ParseChore(s string) (Chore, bool) {
	when, words, _ := strings.Cut(strings.TrimSpace(Clean(s)), " ")
	c := Chore{When: when, Words: strings.TrimSpace(words)}
	if _, ok := Typed(c.Words); !ok {
		return c, false
	}
	when = strings.ToLower(when)
	if m := slashRE.FindStringSubmatch(when); m != nil && m[3] == "" {
		mon, _ := strconv.Atoi(m[1])
		day, _ := strconv.Atoi(m[2])
		c.on = func(t time.Time) bool { return int(t.Month()) == mon && t.Day() == day }
		return c, mon >= 1 && mon <= 12 && day >= 1 && day <= 31
	}
	if m := dayRE.FindStringSubmatch(when); m != nil {
		n, _ := strconv.Atoi(m[1])
		c.on = func(t time.Time) bool {
			last := t.AddDate(0, 0, 1).Month() != t.Month()
			return t.Day() == n || last && t.Day() < n // a short month has it on its last day
		}
		return c, n >= 1 && n <= 31
	}
	on := map[time.Weekday]bool{}
	for _, w := range strings.Split(when, ",") {
		d, ok := weekday(strings.TrimSuffix(w, "s"))
		switch {
		case w == "day":
			for d := time.Sunday; d <= time.Saturday; d++ {
				on[d] = true
			}
		case w == "weekday":
			for d := time.Monday; d <= time.Friday; d++ {
				on[d] = true
			}
		case ok:
			on[d] = true
		default:
			return c, false
		}
	}
	c.on = func(t time.Time) bool { return on[t.Weekday()] }
	return c, true
}

// Chores reads every.txt. A line it can't make out is left alone.
func (j *Journal) Chores() ([]Chore, error) {
	b, err := j.Store.Read(EveryFile)
	if err != nil {
		return nil, err
	}
	var out []Chore
	for _, l := range strings.Split(strings.TrimPrefix(string(b), bom), "\n") {
		if c, ok := ParseChore(l); ok {
			out = append(out, c)
		}
	}
	return out, nil
}

// AddChore writes a line at the end of every.txt, and on today's page too when today is its day.
func (j *Journal) AddChore(c Chore, today string) (Undo, error) {
	return j.do(func(t *tx) error {
		b, err := t.read(EveryFile)
		if err != nil {
			return err
		}
		s := string(b)
		if s != "" && !strings.HasSuffix(s, "\n") {
			s += "\n"
		}
		if err := t.put(EveryFile, []byte(s+c.When+" "+c.Words+"\n")); err != nil {
			return err
		}
		if err := t.put(everyDone, []byte(today+"\n")); err != nil || !c.On(today) {
			return err
		}
		ls, err := t.lines(dayFile(today))
		if err != nil {
			return err
		}
		l, _ := Typed(c.Words)
		return t.putLines(dayFile(today), append(ls, l))
	})
}

// DropChore takes a chore out of every.txt. What it has written on the pages stays there.
func (j *Journal) DropChore(c Chore) (Undo, error) {
	return j.do(func(t *tx) error {
		b, err := t.read(EveryFile)
		if err != nil {
			return err
		}
		rows := strings.SplitAfter(string(b), "\n")
		for i, l := range rows {
			if x, ok := ParseChore(strings.TrimPrefix(l, bom)); ok && x.When == c.When && x.Words == c.Words {
				return t.put(EveryFile, []byte(strings.Join(append(rows[:i:i], rows[i+1:]...), "")))
			}
		}
		return ErrChanged
	})
}

// Said is when a chore comes back, in words: "every Monday and Thursday".
func (c Chore) Said() string {
	when := strings.ToLower(c.When)
	if m := slashRE.FindStringSubmatch(when); m != nil {
		mon, _ := strconv.Atoi(m[1])
		return "every " + time.Month(mon).String() + " " + strings.TrimLeft(m[2], "0")
	}
	if m := dayRE.FindStringSubmatch(when); m != nil {
		n, _ := strconv.Atoi(m[1])
		if n == 31 {
			return "the last day of every month"
		}
		end := "th"
		if n < 10 || n > 20 {
			end = map[int]string{1: "st", 2: "nd", 3: "rd"}[n%10]
			if end == "" {
				end = "th"
			}
		}
		return "the " + strconv.Itoa(n) + end + " of every month"
	}
	var days []string
	for i := 0; i < 7; i++ {
		t := time.Date(2024, 1, 1+i, 0, 0, 0, 0, time.UTC) // a Monday
		if c.on(t) {
			days = append(days, t.Weekday().String())
		}
	}
	switch s := strings.Join(days, " "); {
	case len(days) == 7:
		return "every day"
	case s == "Monday Tuesday Wednesday Thursday Friday":
		return "every weekday"
	case len(days) > 1:
		return "every " + strings.Join(days[:len(days)-1], ", ") + " and " + days[len(days)-1]
	default:
		return "every " + strings.Join(days, "")
	}
}

// dealt says a chore from an earlier day was written down there after all, by hand or by another program.
func (j *Journal) dealt(text, from, today string) bool {
	if j.jotted(letGoFile)[text] >= from {
		return true
	}
	for d := from; d < today; d = AddDays(d, 1) {
		for _, l := range j.old(d) {
			if l.Text == text && l.Mark != Plain {
				return true
			}
		}
	}
	return false
}

// due are the chores to write down today: today's, and tasks from days nobody opened the journal, each once.
func (j *Journal) due(last, today string) []Line {
	cs, err := j.Chores()
	if err != nil {
		j.Skipped = err
	}
	from := today
	if last = strings.TrimSpace(last); IsDate(last) {
		from = max(AddDays(last, 1), AddDays(today, -missed))
	}
	var out []Line
	for _, c := range cs {
		l, _ := Typed(c.Words)
		for d := today; d >= from; d = AddDays(d, -1) {
			if c.On(d) && (d == today || l.Open()) {
				if d == today || !j.dealt(l.Text, d, today) {
					out = append(out, l)
				}
				break
			}
		}
	}
	return out
}
