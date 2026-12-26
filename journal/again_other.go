//go:build !windows

package journal

func again(f func() error) error { return f() }
