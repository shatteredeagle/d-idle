package didleupdate

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
)

// Caps says what the platform filesystem can do (design 7.4).
type Caps struct {
	// RenameRunning is true when the running launcher file can be renamed.
	// U on Windows until the drill (design 14); false selects the helper path.
	RenameRunning bool
}

// FS is every filesystem step the swap takes, so tests can fail or kill at any
// of them. Rename, RemoveAll, MkdirAll, WriteFileSync and CopyTree change the
// disk; the rest only read.
type FS interface {
	Rename(oldp, newp string) error
	RemoveAll(p string) error
	MkdirAll(p string) error
	// WriteFileSync writes the whole file and fsyncs it.
	WriteFileSync(p string, b []byte) error
	ReadFile(p string) ([]byte, error)
	Exists(p string) (bool, error)
	// ReadDir returns the entry names, sorted. A missing dir is an empty list.
	ReadDir(p string) ([]string, error)
	// CopyTree copies a file or directory of regular files; links are skipped.
	CopyTree(src, dst string) error
	Caps() Caps
}

// OSFS is the real filesystem.
type OSFS struct{}

func (OSFS) Rename(o, n string) error               { return os.Rename(o, n) }
func (OSFS) RemoveAll(p string) error               { return os.RemoveAll(p) }
func (OSFS) MkdirAll(p string) error                { return os.MkdirAll(p, 0o755) }
func (OSFS) ReadFile(p string) ([]byte, error)      { return os.ReadFile(p) }
func (OSFS) WriteFileSync(p string, b []byte) error { return writeSynced(p, b) }
func (OSFS) Caps() Caps                             { return Caps{RenameRunning: runtime.GOOS != "windows"} }

func (OSFS) Exists(p string) (bool, error) {
	_, err := os.Lstat(p)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

func (OSFS) ReadDir(p string) ([]string, error) {
	es, err := os.ReadDir(p)
	if os.IsNotExist(err) {
		return nil, nil
	}
	var out []string
	for _, e := range es {
		out = append(out, e.Name())
	}
	return out, err
}

func (OSFS) CopyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		to := filepath.Join(dst, rel)
		switch {
		case d.IsDir():
			return os.MkdirAll(to, 0o755)
		case !d.Type().IsRegular():
			return nil
		}
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, in); err != nil {
			out.Close()
			return err
		}
		if err := out.Sync(); err != nil {
			out.Close()
			return err
		}
		return out.Close()
	})
}
