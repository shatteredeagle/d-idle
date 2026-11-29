package cuberecipes

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
)

// FileVersion is the version of the per-hero file.
const FileVersion = 1

type file struct {
	Version    int      `json:"version"`
	Discovered []string `json:"discovered"`
}

// Store keeps each hero's discovered set in <hero's vault dir>/recipes.json, written atomically (temp file, fsync,
// rename). The set is only ever added to.
type Store struct {
	Path func(hero string) string // the file of a hero; "" refuses

	mu    sync.Mutex
	cache map[string]map[string]bool
}

// ErrNoPath is returned when the hero has no file.
var ErrNoPath = errors.New("cuberecipes: no place to keep this hero's recipes")

func (s *Store) load(hero string) (map[string]bool, string, error) {
	p := ""
	if s.Path != nil {
		p = s.Path(hero)
	}
	if p == "" {
		return nil, "", ErrNoPath
	}
	if m, ok := s.cache[hero]; ok {
		return m, p, nil
	}
	m := map[string]bool{}
	b, err := os.ReadFile(p)
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return nil, p, err
	default:
		var f file
		if err := json.Unmarshal(b, &f); err != nil {
			return nil, p, fmt.Errorf("cuberecipes: %s: %w", p, err) // never overwritten: the set is the hero's
		}
		if f.Version > FileVersion {
			return nil, p, fmt.Errorf("cuberecipes: %s is version %d, newer than %d", p, f.Version, FileVersion)
		}
		for _, id := range f.Discovered {
			m[id] = true
		}
	}
	if s.cache == nil {
		s.cache = map[string]map[string]bool{}
	}
	s.cache[hero] = m
	return m, p, nil
}

// Set returns a copy of the hero's discovered set.
func (s *Store) Set(hero string) (map[string]bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, _, err := s.load(hero)
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(m))
	for k := range m {
		out[k] = true
	}
	return out, nil
}

// Discovered records a recipe as worked out by the hero and says whether it was new. Calling it again is harmless.
func (s *Store) Discovered(hero, id string) (bool, error) {
	if id == "" {
		return false, errors.New("cuberecipes: empty recipe id")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	m, p, err := s.load(hero)
	if err != nil {
		return false, err
	}
	if m[id] {
		return false, nil
	}
	ids := make([]string, 0, len(m)+1)
	for k := range m {
		ids = append(ids, k)
	}
	ids = append(ids, id)
	slices.Sort(ids)
	if err := writeAtomic(p, file{Version: FileVersion, Discovered: ids}); err != nil {
		return false, err
	}
	m[id] = true
	return true, nil
}

func writeAtomic(path string, f file) error {
	b, err := json.MarshalIndent(f, "", " ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".recipes-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(append(b, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
