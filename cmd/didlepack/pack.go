package main

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Inputs are the things somebody already built or wrote. Nothing here is read from the repository except by path.
type Inputs struct {
	Out, Version               string
	Didle, D2Bot, D2DView, D2D string
	Libs                       []string
	Licenses                   string
	D2DRepo, D2DCommit, D2DTag string
	BotRepo, BotCommit, BotTag string
}

var (
	commitRE  = regexp.MustCompile(`^[0-9a-f]{40}$`)
	versionRE = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z._-]*$`)
)

// Layout of the folder, the same names cmd/didlebundle/layout.go looks for.
const (
	relDidle = "didle"
	relBot   = "bin/d2bot"
	relTap   = "bin/d2dview"
	relD2D   = "d2d/d2d"
	relLibs  = "d2d/lib"
	relLic   = "licenses"
)

func (in Inputs) validate() error {
	if in.Out == "" {
		return errors.New("--out is required")
	}
	if !versionRE.MatchString(in.Version) {
		return fmt.Errorf("--version %q must be letters, digits, dot, dash or underscore", in.Version)
	}
	for _, c := range []struct{ flag, v string }{{"--didle", in.Didle}, {"--d2bot", in.D2Bot}, {"--d2dview", in.D2DView}, {"--d2d", in.D2D}} {
		fi, err := os.Stat(c.v)
		if c.v == "" || err != nil || !fi.Mode().IsRegular() {
			return fmt.Errorf("%s %q is not a file", c.flag, c.v)
		}
	}
	for _, l := range in.Libs {
		if fi, err := os.Stat(l); err != nil || !fi.Mode().IsRegular() {
			return fmt.Errorf("--lib %q is not a file", l)
		}
	}
	if fi, err := os.Stat(filepath.Join(in.Licenses, "GPL-3.0.txt")); err != nil || !fi.Mode().IsRegular() {
		return fmt.Errorf("--licenses %q must hold GPL-3.0.txt (the bundle ships GPL programs)", in.Licenses)
	}
	for _, c := range []struct{ name, repo, commit string }{{"d2d", in.D2DRepo, in.D2DCommit}, {"bot", in.BotRepo, in.BotCommit}} {
		if !strings.HasPrefix(c.repo, "https://") {
			return fmt.Errorf("--%s-repo must be a public https URL, got %q", c.name, c.repo)
		}
		if !commitRE.MatchString(c.commit) {
			return fmt.Errorf("--%s-commit must be a full 40 digit lowercase hex hash, got %q", c.name, c.commit)
		}
	}
	return nil
}

// Assemble creates in.Out. It refuses an existing folder (never merges into one) and removes a half-built one on
// failure.
func Assemble(in Inputs) (err error) {
	if err := in.validate(); err != nil {
		return err
	}
	if _, err := os.Lstat(in.Out); err == nil {
		return fmt.Errorf("%s already exists; pick a new folder", in.Out)
	}
	if err := os.MkdirAll(in.Out, 0o755); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(in.Out)
		}
	}()
	put := func(src, rel string, mode os.FileMode) error { return copyFile(src, filepath.Join(in.Out, rel), mode) }
	for _, p := range []struct{ src, rel string }{{in.Didle, relDidle}, {in.D2Bot, relBot}, {in.D2DView, relTap}, {in.D2D, relD2D}} {
		if err = put(p.src, p.rel, 0o755); err != nil {
			return err
		}
	}
	seen := map[string]bool{}
	for _, l := range in.Libs {
		b := filepath.Base(l)
		if seen[b] {
			return fmt.Errorf("two --lib files are named %s", b)
		}
		seen[b] = true
		if err = put(l, filepath.Join(relLibs, b), 0o644); err != nil {
			return err
		}
	}
	ents, err := os.ReadDir(in.Licenses)
	if err != nil {
		return err
	}
	for _, e := range ents {
		if e.Type().IsRegular() { // symlinks and folders in the licence dir are not followed
			if err = put(filepath.Join(in.Licenses, e.Name()), filepath.Join(relLic, e.Name()), 0o644); err != nil {
				return err
			}
		}
	}
	if err = os.WriteFile(filepath.Join(in.Out, "SOURCE.txt"), []byte(SourceText(in)), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(in.Out, "VERSION"), []byte(VersionText(in)), 0o644)
}

func ref(repo, tag, commit string) string {
	s := "Source: " + repo
	if tag != "" {
		s += ", tag " + tag
	}
	return s + ", commit " + commit + "."
}

// SourceText is the GPLv3 section 6 source offer (docs/research/standalone-licence-checklist-2026-11-30.md section 3,
// U: wording to be confirmed by the owner before the first public release).
func SourceText(in Inputs) string {
	return fmt.Sprintf(`d.idle bundle %s

This bundle contains these programs.
  - didle, bin/d2bot and bin/d2dview (the launcher and the bot), GPL-3.0-or-later.
    %s
  - d2d/d2d (the game engine), GPL-3.0-or-later, our modified version of d2decomped by psi29a.
    %s
    The build recipe is in that commit.
Third-party libraries and their licences are in licenses/. The libraries in d2d/lib are loaded by d2d at run time
and can be replaced by a build of your own.
You can get the source of everything in this bundle at the addresses above. We keep these addresses available for as
long as we offer this bundle and for at least three years after we last distribute it.
`, in.Version, ref(in.BotRepo, in.BotTag, in.BotCommit), ref(in.D2DRepo, in.D2DTag, in.D2DCommit))
}

func VersionText(in Inputs) string {
	return fmt.Sprintf("bundle %s\nd2d-commit %s\nbot-commit %s\n", in.Version, in.D2DCommit, in.BotCommit)
}

func copyFile(src, dst string, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Chmod(dst, mode) // umask must not decide the mode
}

// WriteTarGz packs dir under top/ with sorted names, fixed times and owners, so the same inputs give the same bytes.
func WriteTarGz(dir, top, dest string) error {
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewWriterLevel(f, gzip.BestCompression)
	if err != nil {
		return err
	}
	tw := tar.NewWriter(gz)
	var names []string
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p != dir {
			names = append(names, p)
		}
		return nil
	})
	if err != nil {
		return err
	}
	sort.Strings(names)
	epoch := time.Unix(0, 0)
	for _, p := range names {
		fi, err := os.Lstat(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		h := &tar.Header{Name: top + "/" + filepath.ToSlash(rel), ModTime: epoch, Format: tar.FormatPAX}
		switch {
		case fi.IsDir():
			h.Typeflag, h.Name, h.Mode = tar.TypeDir, h.Name+"/", 0o755
		case fi.Mode().IsRegular():
			h.Typeflag, h.Size, h.Mode = tar.TypeReg, fi.Size(), int64(fi.Mode().Perm())
		default:
			return fmt.Errorf("%s is not a plain file or folder", p)
		}
		if err := tw.WriteHeader(h); err != nil {
			return err
		}
		if h.Typeflag == tar.TypeReg {
			src, err := os.Open(p)
			if err != nil {
				return err
			}
			_, err = io.Copy(tw, src)
			src.Close()
			if err != nil {
				return err
			}
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}
	return f.Close()
}
