package journal

import (
	"os"
	"path/filepath"
	"testing"
)

// The sample pages in testdata go with FORMAT.md. testdata/after is the same folder once January 6 has been opened.
func TestFormatSamples(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("../testdata/pages")); err != nil {
		t.Fatal(err)
	}
	j := &Journal{Store: NewDir(dir)}

	day, err := j.Day("2027-01-05")
	if err != nil {
		t.Fatal(err)
	}
	marks := []rune{Task, Note, Event, Plain, Plain, Task, Note, Done}
	if len(day) != len(marks) {
		t.Fatalf("%d lines", len(day))
	}
	for i, m := range marks {
		if day[i].Mark != m {
			t.Errorf("line %d: %q", i+1, day[i].Mark)
		}
	}
	found, err := j.Project("kitchen")
	if err != nil || len(found) != 4 {
		t.Errorf("%d lines for kitchen: %v", len(found), err)
	}

	if n, err := j.Roll("2027-01-06"); n != 2 || err != nil {
		t.Fatal(n, err)
	}
	if n, _ := j.Moves("2027-01-06", "call the plumber +kitchen"); n != 2 {
		t.Errorf("the plumber has moved %d times", n)
	}
	want, err := filepath.Glob("../testdata/after/*")
	if err != nil || len(want) != 4 {
		t.Fatal(want, err)
	}
	for _, w := range want {
		a, _ := os.ReadFile(w)
		b, _ := os.ReadFile(filepath.Join(dir, filepath.Base(w)))
		if string(a) != string(b) {
			t.Errorf("%s\n got %q\nwant %q", filepath.Base(w), b, a)
		}
	}
}
