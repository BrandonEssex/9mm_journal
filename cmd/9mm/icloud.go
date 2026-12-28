package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/BrandonEssex/9mm_journal/journal"
)

// icloud makes dir the folder that the iPhone app keeps in iCloud Drive, so both have the same pages. What was in dir is
// joined with what's there, and the old folder stays beside it under another name.
func icloud(dir string, out io.Writer) error {
	h, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	found, _ := filepath.Glob(filepath.Join(h, "Library", "Mobile Documents", "iCloud~*ninemm", "Documents"))
	if len(found) == 0 {
		return errors.New("the iPhone's pages aren't on this Mac yet. Open 9mm on the iPhone once, with iCloud Drive on and the same Apple account on both, and give it a minute")
	}
	to := found[0]
	here, err := filepath.EvalSymlinks(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if real, err := filepath.EvalSymlinks(to); err == nil && real == here {
		fmt.Fprintln(out, "This Mac and the iPhone already have the same pages.")
		return nil
	}
	old := ""
	if here != "" {
		n, err := joined(journal.NewDir(dir), journal.NewDir(to), dir)
		if err != nil {
			return fmt.Errorf("nothing was moved: %w", err)
		}
		old = dir + "-before-icloud"
		for i := 2; ; i++ {
			if _, err := os.Lstat(old); errors.Is(err, fs.ErrNotExist) {
				break
			}
			old = fmt.Sprintf("%s-before-icloud-%d", dir, i)
		}
		if err := os.Rename(dir, old); err != nil {
			return err
		}
		fmt.Fprintf(out, "%d files joined with the iPhone's. The ones from before are still in %s.\n", n, old)
	}
	if err := os.Symlink(to, dir); err != nil {
		if old != "" {
			os.Rename(old, dir)
		}
		return err
	}
	fmt.Fprintln(out, "This Mac and the iPhone have the same pages now.")
	return nil
}

// joined writes from's files into to, without losing a line of either.
func joined(from, to journal.Store, dir string) (int, error) {
	unlock, err := to.Lock()
	if err != nil {
		return 0, err
	}
	defer unlock()
	names, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, e := range names {
		if e.IsDir() || !journal.Ours(e.Name()) {
			continue
		}
		mine, err := from.Read(e.Name())
		if err != nil {
			return n, err
		}
		theirs, err := to.Read(e.Name())
		if err != nil {
			return n, err
		}
		if err := to.Write(e.Name(), journal.Merge(e.Name(), nil, mine, theirs)); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}
