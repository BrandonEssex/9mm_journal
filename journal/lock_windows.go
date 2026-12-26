package journal

import (
	"errors"
	"os"
	"time"

	"golang.org/x/sys/windows"
)

func lockFile(path string) (func(), error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	// Some network folders can't lock. Writing without the lock is better there than not writing.
	_ = windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK, 0, 1, 0, new(windows.Overlapped))
	return func() { f.Close() }, nil
}

// again tries for up to a second. Windows won't rename over a file while another program has it open, and a virus
// scanner or a sync program often does, for a moment.
func again(f func() error) error {
	for wait := 5 * time.Millisecond; ; wait *= 2 {
		err := f()
		if err == nil || wait > 500*time.Millisecond ||
			!errors.Is(err, windows.ERROR_SHARING_VIOLATION) && !errors.Is(err, windows.ERROR_ACCESS_DENIED) {
			return err
		}
		time.Sleep(wait)
	}
}
