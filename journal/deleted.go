package journal

import (
	"slices"
	"strings"
)

// Gone is a line that was let go or deleted, and the day of the page it was on.
type Gone struct{ Date, Text string }

// Deleted finds lines that were let go or deleted and aren't on a page any more, the last one first.
func (j *Journal) Deleted(words string) ([]Gone, error) {
	b, err := j.Store.Read(letGoFile)
	if err != nil {
		return nil, err
	}
	var out []Gone
	seen := map[string]bool{}
	rows := strings.Split(string(b), "\n")
	for _, l := range slices.Backward(rows) {
		date, text, _ := strings.Cut(strings.TrimRight(l, "\r"), " ")
		if !IsDate(date) || text == "" || seen[text] || !Has(text, words) {
			continue
		}
		seen[text] = true
		if !j.since(date, text) {
			out = append(out, Gone{date, text})
		}
	}
	return out, nil
}

// since says these words are on a page from this date on.
func (j *Journal) since(date, text string) bool {
	days, err := j.Days()
	if err != nil {
		return false
	}
	for _, d := range days {
		if d < date {
			continue
		}
		for _, l := range j.old(d) {
			if l.Text == text && !l.Gone() {
				return true
			}
		}
	}
	return false
}
