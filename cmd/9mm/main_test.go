package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCommands(t *testing.T) {
	dir := t.TempDir()
	today := time.Now().Format("2006-01-02")
	if err := os.WriteFile(filepath.Join(dir, "2020-02-03.txt"), []byte("x an old tap\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ args, want, fail string }{
		{"fix the tap +kitchen", "• fix the tap +kitchen\n", ""},
		{"- it drips", "– it drips\n", ""},
		{"--find TAP", today + time.Now().Format(" Monday") + "\n  • fix the tap +kitchen\n\n2020-02-03 Monday\n  x an old tap\n", ""},
		{"--week", today + time.Now().Format(" Monday") + "\n  • fix the tap +kitchen\n  – it drips\n", ""},
		{"+kitchen", today + time.Now().Format(" Monday") + "\n  • fix the tap +kitchen\n", ""},
		{"--done tap", "x fix the tap +kitchen\n", ""},
		{"--done tap", "", "no open task today says tap"},
		{"buy milk", "• buy milk\n", ""},
		{"buy milk and eggs", "• buy milk and eggs\n", ""},
		{"--done milk", today + time.Now().Format(" Monday") + "\n  • buy milk\n  • buy milk and eggs\n", "2 tasks say milk, so none is ticked"},
		{"--done Buy Milk", "x buy milk\n", ""},
		{"--done egg", "x buy milk and eggs\n", ""},
		{"--done", "", "needs a word"},
		{"x ray the weld", "• x ray the weld\n", ""},
		{"--done weld", "x x ray the weld\n", ""},
		{"--find zebra", "", "nothing says zebra"},
		{"--find", "", "needs a word"},
		{"--week now", "", "--week takes"},
		{"--wek", "", "no such option"},
	} {
		var out strings.Builder
		err := run(append([]string{"--dir", dir}, strings.Split(c.args, " ")...), strings.NewReader(""), &out)
		if out.String() != c.want {
			t.Errorf("%s\n got %q\nwant %q", c.args, out.String(), c.want)
		}
		if (err != nil) != (c.fail != "") || err != nil && !strings.Contains(err.Error(), c.fail) {
			t.Errorf("%s: %v", c.args, err)
		}
	}
}

func TestDaysAndChores(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	at := func(n int) string { return now.AddDate(0, 0, n).Format("2006-01-02") }
	head := func(n int) string { return now.AddDate(0, 0, n).Format("2006-01-02 Monday\n") }
	put := func(name, s string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	put(at(-9)+".txt", "x old +a\nx other\n")
	put(at(-3)+".txt", "x three\n")
	home, _ := os.UserHomeDir()
	for _, c := range []struct{ args, want, fail string }{
		{"--left", "", ""},
		{"--on +21 o 2:00 dentist", head(21) + "○ 2:00 dentist\n", ""},
		{"--on +21", head(21) + "○ 2:00 dentist\n", ""},
		{"--on tomorrow", head(1), ""},
		{"--on today milk", "• milk\n", ""},
		{"--on -9", head(-9) + "x old +a\nx other\n", ""},
		{"--on -9 forgot this", head(-9) + "• forgot this\n", ""},
		{"--today", "• forgot this\n• milk\n", ""},
		{"--on +5 +a", head(5), ""},
		{"--on -9 +a", head(-9) + "x old +a\n", ""},
		{"--on", "", "needs a day"},
		{"--on someday x", "", "needs a day"},
		{"--yesterday", head(-3) + "x three\n", ""},
		{"~ Sam: keys +a", "~ Sam: keys +a\n", ""},
		{home + " Lee: ladder", "~ Lee: ladder\n", ""},
		{"--done ladder", "x Lee: ladder\n", ""},
		{"--today +a", "~ Sam: keys +a\n", ""},
		{"--left", "▮▮▯\n", ""},
		{"--week last now", "", "--week takes"},
		{"--left now", "", "on its own"},
		{"--every day stretch", "day stretch\n", ""},
		{"--every", "day stretch\n", ""},
		{"--every someday stretch", "", "needs a day"},
		{"--every mon", "", "needs a day"},
		{"--left", "▮▮▮▯\n", ""},
	} {
		var out strings.Builder
		err := run(append([]string{"--dir", dir}, strings.Split(c.args, " ")...), strings.NewReader(""), &out)
		if out.String() != c.want {
			t.Errorf("%s\n got %q\nwant %q", c.args, out.String(), c.want)
		}
		if (err != nil) != (c.fail != "") || err != nil && !strings.Contains(err.Error(), c.fail) {
			t.Errorf("%s: %v", c.args, err)
		}
	}
}

// Counting what's left writes nothing, on a day that hasn't been opened yet either.
func TestLeftOnlyLooks(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, time.Now().AddDate(0, 0, -1).Format("2006-01-02")+".txt"), []byte("• a\n• b\nx c\n"), 0o600)
	os.WriteFile(filepath.Join(dir, "every.txt"), []byte("day d\n"), 0o600)
	var out strings.Builder
	if err := run([]string{"--dir", dir, "--left"}, strings.NewReader(""), &out); err != nil || out.String() != "▮▮▮\n" {
		t.Error(out.String(), err)
	}
	if fs, _ := os.ReadDir(dir); len(fs) != 2 {
		t.Error(fs)
	}
}

func TestSomeWeek(t *testing.T) {
	for s, w := range map[string]string{"last": "2026-12-20", "next": "2027-01-03", "-2": "2026-12-13", "1/14": "2027-01-14", "2": "2027-01-02", "now": ""} {
		if d, _ := someWeek(s, "2026-12-27"); d != w {
			t.Errorf("%s: %s, not %s", s, d, w)
		}
	}
}

func TestFinishWaiting(t *testing.T) {
	dir := t.TempDir()
	at := func(n int) string { return time.Now().AddDate(0, 0, n).Format("2006-01-02") }
	os.WriteFile(filepath.Join(dir, at(0)+".txt"), []byte("~ Lee: the invoice\n"), 0o600)
	if err := run([]string{"--dir", dir, "--done", "invoice"}, strings.NewReader(""), &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, ".kept")); string(b) != at(0)+" Lee: the invoice\n" {
		t.Errorf("%q", b)
	}
}
