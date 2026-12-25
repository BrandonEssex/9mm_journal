//go:build !unix

package journal

func lockFile(string) (func(), error) { return func() {}, nil }
