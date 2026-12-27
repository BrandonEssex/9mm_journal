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
		{"--week now", "", "on its own"},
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
