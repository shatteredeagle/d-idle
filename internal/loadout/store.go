package loadout

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Store is one hero's loadout file in the state dir, beside the hero's other files.
type Store struct {
	Path string
}

// StoreFor returns the store of hero in stateDir: loadout-<hero>.json. A hero name that is not a plain file name is
// an error.
func StoreFor(stateDir, hero string) (*Store, error) {
	if hero == "" || hero != filepath.Base(hero) || strings.HasPrefix(hero, ".") {
		return nil, fmt.Errorf("loadout: hero name %q is not a plain file name", hero)
	}
	return &Store{Path: filepath.Join(stateDir, "loadout-"+hero+".json")}, nil
}

// Load reads the file. A missing file is the class example (today's behaviour) and saved reports false. A file that
// does not parse is an error that names the file: the caller logs it once and plays the example (design 7).
func (s *Store) Load(class string) (f *File, saved bool, err error) {
	b, err := os.ReadFile(s.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return Example(class), false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("loadout: %s: %w", s.Path, err)
	}
	f, err = Decode(b)
	if err != nil {
		return nil, false, fmt.Errorf("%s: %w", s.Path, err)
	}
	return f, true, nil
}

// Save writes the file atomically and keeps the previous one as <path>.bak (one-step undo).
func (s *Store) Save(f *File) error {
	b, err := f.Encode()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o755); err != nil {
		return err
	}
	if old, err := os.ReadFile(s.Path); err == nil {
		if err := writeAtomic(s.Path+".bak", old); err != nil {
			return err
		}
	}
	return writeAtomic(s.Path, b)
}

// Undo restores the .bak file; the current file becomes the new .bak.
func (s *Store) Undo() error {
	old, err := os.ReadFile(s.Path + ".bak")
	if err != nil {
		return fmt.Errorf("loadout: nothing to undo: %w", err)
	}
	if _, err := Decode(old); err != nil {
		return fmt.Errorf("loadout: %s.bak: %w", s.Path, err)
	}
	cur, err := os.ReadFile(s.Path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := writeAtomic(s.Path, old); err != nil {
		return err
	}
	if cur != nil {
		return writeAtomic(s.Path+".bak", cur)
	}
	return nil
}

func writeAtomic(path string, b []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp*")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), path)
}
