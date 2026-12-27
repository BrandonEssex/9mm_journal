package journal

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	stepRE  = regexp.MustCompile(`^([+-])(\d{1,4})([dw]?)$`)
	slashRE = regexp.MustCompile(`^(\d{1,2})/(\d{1,2})(?:/(\d{4}))?$`)
	monthRE = regexp.MustCompile(`^(?:(\pL{3,9})\.? (\d{1,2})|(\d{1,2}) (\pL{3,9})\.?)(?:,? (\d{4}))?$`)
	dayRE   = regexp.MustCompile(`^(\d{1,2})(?:st|nd|rd|th)?$`)
)

func weekday(s string) (time.Weekday, bool) {
	for d := time.Sunday; len(s) >= 3 && d <= time.Saturday; d++ {
		if strings.HasPrefix(strings.ToLower(d.String()), s) {
			return d, true
		}
	}
	return 0, false
}

func month(s string) time.Month {
	for m := time.January; len(s) >= 3 && m <= time.December; m++ {
		if strings.HasPrefix(strings.ToLower(m.String()), s) {
			return m
		}
	}
	return 0
}

// ParseDay reads a day the way someone says it: tomorrow, thu, last fri, +21, +3w, 1/14, jan 14, 2027-01-14. A
// weekday is the next one, not today. A date with no year is the next one, or with near the one closest to today.
func ParseDay(s, today string, near bool) (string, bool) {
	s = strings.ToLower(strings.Join(strings.Fields(Clean(s)), " "))
	t, err := time.Parse(dayForm, today)
	if err != nil {
		return "", false
	}
	switch s {
	case "today":
		return today, true
	case "tomorrow":
		return AddDays(today, 1), true
	case "yesterday":
		return AddDays(today, -1), true
	}
	if IsDate(s) {
		return s, true
	}
	if m := stepRE.FindStringSubmatch(s); m != nil {
		n, _ := strconv.Atoi(m[1] + m[2])
		if m[3] == "w" {
			n *= 7
		}
		return AddDays(today, n), true
	}
	which, name, two := strings.Cut(s, " ")
	if !two {
		which, name = "", s
	}
	if d, ok := weekday(name); ok {
		ahead := (int(d-t.Weekday())+6)%7 + 1
		switch which {
		case "":
			return AddDays(today, ahead), true
		case "last":
			return AddDays(today, ahead-7-7*(ahead/7)), true
		case "next": // the one in the week after this one, Monday first
			return AddDays(Week(today)[0], 7+(int(d)+6)%7), true
		}
	}
	if m := dayRE.FindStringSubmatch(s); m != nil {
		n, _ := strconv.Atoi(m[1])
		for i := 1; i < 63; i++ {
			if d := t.AddDate(0, 0, i); d.Day() == n {
				return Date(d), true
			}
		}
		return "", false
	}
	var mon time.Month
	var day, year string
	if m := slashRE.FindStringSubmatch(s); m != nil {
		n, _ := strconv.Atoi(m[1])
		mon, day, year = time.Month(n), m[2], m[3]
	} else if m := monthRE.FindStringSubmatch(s); m != nil {
		mon, day, year = month(m[1]+m[4]), m[2]+m[3], m[5]
	} else {
		return "", false
	}
	n, _ := strconv.Atoi(day)
	on := func(y int) (string, bool) {
		d := time.Date(y, mon, n, 0, 0, 0, 0, time.UTC)
		return Date(d), d.Month() == mon && d.Day() == n && y > 0
	}
	if year != "" {
		y, _ := strconv.Atoi(year)
		return on(y)
	}
	best, found := "", false
	for y := t.Year() - 1; y <= t.Year()+8; y++ { // eight, for February 29
		d, ok := on(y)
		if !ok {
			continue
		}
		if near {
			if !found || days(d, today) < days(best, today) {
				best, found = d, true
			}
		} else if d >= today {
			return d, true
		}
	}
	return best, found
}

// days is how far apart two dates are.
func days(a, b string) int {
	x, _ := time.Parse(dayForm, a)
	y, _ := time.Parse(dayForm, b)
	return abs(int(x.Sub(y).Hours() / 24))
}
