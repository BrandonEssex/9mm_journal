//go:build !unix && !windows

package journal

func lockFile(string) (func(), error) { return func() {}, nil }
