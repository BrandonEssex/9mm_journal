package journal

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Store is where the pages are kept. A page that isn't there reads as nil; writing nil takes it away.
type Store interface {
	Read(name string) ([]byte, error)
	Write(name string, data []byte) error
	List() ([]string, error)
	Lock() (unlock func(), err error)
}

// Dir is a Store in a folder.
type Dir struct {
	Path string
	seen map[string]seen
}

type seen struct {
	mod  time.Time
	size int64
	data []byte
}

func NewDir(path string) *Dir { return &Dir{Path: path, seen: map[string]seen{}} }

func (d *Dir) file(name string) string { return filepath.Join(d.Path, name) }

func (d *Dir) Read(name string) ([]byte, error) {
	st, err := os.Stat(d.file(name))
	if errors.Is(err, fs.ErrNotExist) {
		delete(d.seen, name)
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	// A file changed in the last moments is read again: a quick second change can carry the same time.
	if s, ok := d.seen[name]; ok && s.mod.Equal(st.ModTime()) && s.size == st.Size() && time.Since(s.mod) > 2*time.Second {
		return s.data, nil
	}
	var data []byte
	err = again(func() (err error) { data, err = os.ReadFile(d.file(name)); return })
	if err != nil {
		return nil, err
	}
	if data == nil {
		data = []byte{}
	}
	d.seen[name] = seen{st.ModTime(), st.Size(), data}
	return data, nil
}

// Write replaces the whole file in one step, so a crash leaves the old page or the new one, never half of each.
func (d *Dir) Write(name string, data []byte) error {
	delete(d.seen, name)
	path := d.file(name)
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	if data == nil {
		if err := again(func() error { return os.Remove(path) }); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	mode := fs.FileMode(0o600)
	if st, err := os.Stat(path); err == nil {
		mode = st.Mode().Perm()
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".9mm-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Chmod(mode)
	}
	if err == nil {
		err = tmp.Sync()
	}
	if e := tmp.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return again(func() error { return os.Rename(tmp.Name(), path) })
}

func (d *Dir) List() ([]string, error) {
	es, err := os.ReadDir(d.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	var out []string
	for _, e := range es {
		if !e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			out = append(out, e.Name())
		}
	}
	return out, err
}

// Lock keeps two copies of 9mm from writing at the same moment.
func (d *Dir) Lock() (func(), error) {
	if err := os.MkdirAll(d.Path, 0o700); err != nil {
		return nil, err
	}
	return lockFile(d.file(".lock"))
}

// over is a Store on top of another one. What's written stays here.
type over struct {
	Store
	now map[string][]byte
}

func (o *over) Read(name string) ([]byte, error) {
	if b, ok := o.now[name]; ok {
		return b, nil
	}
	return o.Store.Read(name)
}
func (o *over) Write(name string, data []byte) error { o.now[name] = data; return nil }
func (o *over) Lock() (func(), error)                { return func() {}, nil }

// Mem is a Store in memory, for tests and the try-it page.
type Mem struct {
	mu    sync.Mutex
	Files map[string][]byte
}

func NewMem() *Mem { return &Mem{Files: map[string][]byte{}} }

func (m *Mem) Read(name string) ([]byte, error) { return m.Files[name], nil }
func (m *Mem) Write(name string, data []byte) error {
	if data == nil {
		delete(m.Files, name)
	} else {
		m.Files[name] = append([]byte{}, data...)
	}
	return nil
}
func (m *Mem) List() ([]string, error) {
	var out []string
	for n := range m.Files {
		if !strings.HasPrefix(n, ".") {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out, nil
}
func (m *Mem) Lock() (func(), error) { m.mu.Lock(); return m.mu.Unlock, nil }
