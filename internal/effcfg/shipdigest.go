package effcfg

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// The shipped-closure digest (docs/process/ship-digest.md) is a SECOND identity, deliberately not a field of Config:
// the config hash stays what release evidence is bound to, and this digest reports any change in shipped code or data.

// ShipRoots are the programs whose `go list -deps` closure is shipped in the d.idle bundle.
var ShipRoots = []string{"./cmd/d2bot", "./cmd/didlebundle", "./cmd/d2dview"}

// shipExtra are shipped data paths outside any package's embed set (files or directories, repo relative).
var shipExtra = []string{"data/overlay/didle-v1", "release/features.json", "release/fork-pins.json"}

// shipGOOS: the package set is the union over these, so a Windows-only or macOS-only file is covered.
var shipGOOS = []string{"linux", "windows", "darwin"}

// ShipFile is one shipped file. Kind is "code" or "data"; Pkg is the import path relative to the module ("" for extras).
type ShipFile struct {
	Path string `json:"path"` // slash separated, relative to the repo root
	Pkg  string `json:"pkg"`
	Kind string `json:"kind"`
	Hash string `json:"sha256"`
}

// ShipDigest is the digest of a manifest: Code and Data over their files, Ship over both (the value gates.json records).
type ShipDigest struct {
	Ship     string         `json:"ship"`
	Code     string         `json:"code"`
	Data     string         `json:"data"`
	Packages map[string]Pkg `json:"packages"`
	Files    []ShipFile     `json:"files"`
}

// Pkg is the per-package breakdown, so a changed digest names the package.
type Pkg struct {
	Code string `json:"code,omitempty"`
	Data string `json:"data,omitempty"`
}

type listedPkg struct {
	ImportPath string
	Dir        string
	Standard   bool
	Module     *struct{ Main bool }
	EmbedFiles []string
}

// ShipManifest lists the shipped files of the module at repo, sorted by path. It needs the go tool (go list), reads no
// environment other than what go itself reads, and records only repo-relative paths.
func ShipManifest(repo string) ([]ShipFile, error) {
	abs, err := filepath.Abs(repo)
	if err != nil {
		return nil, err
	}
	pkgs := map[string]listedPkg{}
	for _, goos := range shipGOOS {
		args := append([]string{"list", "-deps", "-e", "-json=ImportPath,Dir,Standard,Module,EmbedFiles"}, ShipRoots...)
		cmd := exec.Command("go", args...)
		cmd.Dir = abs
		cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH=amd64", "CGO_ENABLED=0")
		out, err := cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("go list (GOOS=%s): %v", goos, err)
		}
		dec := json.NewDecoder(strings.NewReader(string(out)))
		for dec.More() {
			var p listedPkg
			if err := dec.Decode(&p); err != nil {
				return nil, err
			}
			if p.Standard || p.Module == nil || !p.Module.Main {
				continue
			}
			if old, ok := pkgs[strings.TrimPrefix(p.ImportPath, "d2lod-bot/")]; ok {
				p.EmbedFiles = union(old.EmbedFiles, p.EmbedFiles)
			}
			p.ImportPath = strings.TrimPrefix(p.ImportPath, "d2lod-bot/")
			pkgs[p.ImportPath] = p
		}
	}
	files := map[string]ShipFile{}
	add := func(rel, pkg, kind string) error {
		b, err := os.ReadFile(filepath.Join(abs, filepath.FromSlash(rel)))
		if err != nil {
			return err
		}
		s := sha256.Sum256(b)
		files[rel] = ShipFile{Path: rel, Pkg: pkg, Kind: kind, Hash: hex.EncodeToString(s[:])}
		return nil
	}
	for _, p := range pkgs {
		dir, err := filepath.Rel(abs, p.Dir)
		if err != nil {
			return nil, err
		}
		dir = filepath.ToSlash(dir)
		// every non-test .go file of the directory, whatever its build tags: a tag set we did not list must not hide a change
		ents, err := os.ReadDir(p.Dir)
		if err != nil {
			return nil, err
		}
		for _, e := range ents {
			n := e.Name()
			if e.IsDir() || !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
				continue
			}
			if err := add(joinSlash(dir, n), p.ImportPath, "code"); err != nil {
				return nil, err
			}
		}
		for _, n := range p.EmbedFiles {
			if err := add(joinSlash(dir, filepath.ToSlash(n)), p.ImportPath, "data"); err != nil {
				return nil, err
			}
		}
	}
	for _, x := range []string{"go.mod", "go.sum"} {
		if _, err := os.Stat(filepath.Join(abs, x)); err == nil {
			if err := add(x, "", "code"); err != nil {
				return nil, err
			}
		}
	}
	for _, x := range shipExtra {
		root := filepath.Join(abs, filepath.FromSlash(x))
		err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel, _ := filepath.Rel(abs, p)
			return add(filepath.ToSlash(rel), "", "data")
		})
		if err != nil {
			return nil, err
		}
	}
	out := make([]ShipFile, 0, len(files))
	for _, f := range files {
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

// DigestOf folds a manifest into digests (12 hex characters each, like the config hash).
func DigestOf(files []ShipFile) ShipDigest {
	d := ShipDigest{Packages: map[string]Pkg{}, Files: files}
	fold := func(sel func(ShipFile) bool) string {
		h := sha256.New()
		for _, f := range files {
			if sel(f) {
				fmt.Fprintf(h, "%s %s\n", f.Path, f.Hash)
			}
		}
		return hex.EncodeToString(h.Sum(nil))[:12]
	}
	kind := func(k string) func(ShipFile) bool { return func(f ShipFile) bool { return f.Kind == k } }
	d.Code, d.Data = fold(kind("code")), fold(kind("data"))
	d.Ship = hex.EncodeToString(sha256Sum("code " + d.Code + "\ndata " + d.Data + "\n"))[:12]
	byPkg := map[string][]ShipFile{}
	for _, f := range files {
		k := f.Pkg
		if k == "" {
			k = "(extra)"
		}
		byPkg[k] = append(byPkg[k], f)
	}
	for k, fs := range byPkg {
		var p Pkg
		for _, kd := range []string{"code", "data"} {
			h := sha256.New()
			n := 0
			for _, f := range fs {
				if f.Kind == kd {
					fmt.Fprintf(h, "%s %s\n", f.Path, f.Hash)
					n++
				}
			}
			if n == 0 {
				continue
			}
			s := hex.EncodeToString(h.Sum(nil))[:12]
			if kd == "code" {
				p.Code = s
			} else {
				p.Data = s
			}
		}
		d.Packages[k] = p
	}
	return d
}

// ShipDiff lists the shipped paths that differ between two manifests, each tagged added, removed or changed.
func ShipDiff(a, b []ShipFile) []string {
	am := map[string]ShipFile{}
	for _, f := range a {
		am[f.Path] = f
	}
	var out []string
	seen := map[string]bool{}
	for _, f := range b {
		seen[f.Path] = true
		switch o, ok := am[f.Path]; {
		case !ok:
			out = append(out, "added    "+f.Path)
		case o.Hash != f.Hash:
			out = append(out, "changed  "+f.Path)
		}
	}
	for _, f := range a {
		if !seen[f.Path] {
			out = append(out, "removed  "+f.Path)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i][9:] < out[j][9:] })
	return out
}

func sha256Sum(s string) []byte { h := sha256.Sum256([]byte(s)); return h[:] }

func joinSlash(dir, n string) string {
	if dir == "." {
		return n
	}
	return dir + "/" + n
}

func union(a, b []string) []string {
	m := map[string]bool{}
	for _, x := range a {
		m[x] = true
	}
	for _, x := range b {
		m[x] = true
	}
	var out []string
	for x := range m {
		out = append(out, x)
	}
	sort.Strings(out)
	return out
}
