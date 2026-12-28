package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestICloud(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("there's no iCloud folder like this one")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("JOURNAL_9MM", "")
	mine, phone := filepath.Join(home, "9mm_journal"), filepath.Join(home, "Library/Mobile Documents/iCloud~com~example~ninemm/Documents")
	put := func(path, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	read := func(path string) string {
		b, _ := os.ReadFile(path)
		return string(b)
	}
	do := func() (string, error) {
		var out strings.Builder
		err := run([]string{"--icloud"}, strings.NewReader(""), &out)
		return out.String(), err
	}
	put(filepath.Join(mine, "2027-01-05.txt"), "• both\n• from the Mac\n")
	put(filepath.Join(mine, "mine.md"), "something else\n")
	if _, err := do(); err == nil || read(filepath.Join(mine, "2027-01-05.txt")) == "" {
		t.Fatal("no folder from the iPhone", err)
	}
	put(filepath.Join(phone, "2027-01-05.txt"), "• both\n• from the iPhone\n")
	put(filepath.Join(phone, "2027-01-06.txt"), "• later\n")
	if out, err := do(); err != nil || !strings.Contains(out, "same pages now") {
		t.Fatal(out, err)
	}
	got := read(filepath.Join(mine, "2027-01-05.txt"))
	for _, s := range []string{"• both\n", "• from the Mac\n", "• from the iPhone\n"} {
		if strings.Count(got, s) != 1 {
			t.Errorf("%q in %q", s, got)
		}
	}
	if got != read(filepath.Join(phone, "2027-01-05.txt")) || read(filepath.Join(mine, "2027-01-06.txt")) != "• later\n" {
		t.Error("not the same folder")
	}
	if read(filepath.Join(home, "9mm_journal-before-icloud", "2027-01-05.txt")) != "• both\n• from the Mac\n" ||
		read(filepath.Join(home, "9mm_journal-before-icloud", "mine.md")) == "" {
		t.Error("the old folder isn't as it was")
	}
	if out, err := do(); err != nil || !strings.Contains(out, "already") {
		t.Error(out, err)
	}
}

func TestICloudWithNoPagesYet(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("there's no iCloud folder like this one")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("JOURNAL_9MM", "")
	phone := filepath.Join(home, "Library/Mobile Documents/iCloud~ninemm/Documents")
	if err := os.MkdirAll(phone, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"--icloud"}, {"call", "mom"}} {
		if err := run(args, strings.NewReader(""), &strings.Builder{}); err != nil {
			t.Fatal(err)
		}
	}
	if fs, _ := filepath.Glob(filepath.Join(phone, "*.txt")); len(fs) != 1 {
		t.Error(fs)
	}
}
