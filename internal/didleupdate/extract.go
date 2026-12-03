package didleupdate

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ErrArchive wraps every refusal of a hostile or malformed archive.
var ErrArchive = errors.New("archive refused")

// Limits caps what an extractor accepts. The zero value is not usable; start
// from DefaultLimits.
type Limits struct {
	MaxEntries int
	MaxFile    int64
	MaxTotal   int64 // real bytes written, not the sizes the headers claim
	MaxPath    int   // longest relative path (the launcher's 255 rule minus room for the bundle path)
	// Wrapper, when set, is the one top-level folder every entry must sit in
	// (didlepack writes didle-<version>/). It is stripped before the program
	// item allow-list applies; an entry outside it refuses the archive.
	Wrapper string
}

// DefaultLimits are U until a real bundle exists (design 14): generous for the
// current bundle, far below a bomb.
var DefaultLimits = Limits{MaxEntries: 20000, MaxFile: 1 << 30, MaxTotal: 4 << 30, MaxPath: 200}

// programItems is the allow-list of top-level names an archive may carry
// (design 5). Everything else, data/ and .upd/ included, refuses the archive.
var programItems = map[string]bool{
	"didle": true, "didle.exe": true, "bin": true, "d2d": true,
	"licenses": true, "SOURCE.txt": true, "VERSION": true,
}

// reserved are Windows device names; refused on every OS because the same
// archive layout ships to Windows.
var reserved = map[string]bool{"con": true, "prn": true, "aux": true, "nul": true}

func isReserved(seg string) bool {
	base := strings.ToLower(seg)
	if i := strings.IndexByte(base, '.'); i >= 0 {
		base = base[:i]
	}
	base = strings.TrimRight(base, " ")
	if reserved[base] {
		return true
	}
	return len(base) == 4 && (strings.HasPrefix(base, "com") || strings.HasPrefix(base, "lpt")) && base[3] >= '1' && base[3] <= '9'
}

func refuse(name, why string) error {
	return fmt.Errorf("%w: %q: %s", ErrArchive, name, why)
}

// cleanName validates one entry name and returns it as a slash-separated
// relative path without a trailing slash.
func cleanName(name string, lim Limits) (string, error) {
	if name == "" {
		return "", refuse(name, "empty name")
	}
	if strings.ContainsAny(name, "\\:\x00") {
		return "", refuse(name, "backslash, colon or NUL in name")
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f {
			return "", refuse(name, "control character in name")
		}
	}
	if strings.HasPrefix(name, "/") {
		return "", refuse(name, "absolute path")
	}
	name = strings.TrimPrefix(name, "./")
	name = strings.TrimSuffix(name, "/")
	if name == "" || name == "." {
		return "", refuse(name, "empty name")
	}
	if len(name) > lim.MaxPath {
		return "", refuse(name, "path too long")
	}
	for _, seg := range strings.Split(name, "/") {
		switch {
		case seg == "" || seg == "." || seg == "..":
			return "", refuse(name, "empty, dot or dot-dot segment")
		case strings.HasSuffix(seg, ".") || strings.HasSuffix(seg, " "):
			return "", refuse(name, "segment ends in a dot or space")
		case strings.ContainsAny(seg, "<>\"|?*"):
			return "", refuse(name, "character not allowed on Windows")
		case isReserved(seg):
			return "", refuse(name, "reserved device name")
		}
	}
	if lim.Wrapper != "" {
		if name == lim.Wrapper {
			return "", nil // the wrapper folder itself; callers accept only a directory entry here
		}
		rest, ok := strings.CutPrefix(name, lim.Wrapper+"/")
		if !ok {
			return "", refuse(name, "entry outside the "+lim.Wrapper+" folder")
		}
		name = rest
	}
	top, _, _ := strings.Cut(name, "/")
	if !programItems[top] {
		if strings.EqualFold(top, "data") {
			return "", refuse(name, "user data must never be in an archive")
		}
		return "", refuse(name, "top-level name not in the program item list")
	}
	return name, nil
}

// tree is the shared bookkeeping of both extractors: counts, caps, duplicate
// and case-collision detection, and the writes themselves.
type tree struct {
	dst     string
	lim     Limits
	seen    map[string]bool // lower-cased path -> is a directory
	entries int
	total   int64
}

func newTree(dst string, lim Limits) (*tree, error) {
	if lim.MaxEntries <= 0 || lim.MaxFile <= 0 || lim.MaxTotal <= 0 || lim.MaxPath <= 0 {
		return nil, errors.New("extract: zero limits")
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return nil, err
	}
	ents, err := os.ReadDir(dst)
	if err != nil {
		return nil, err
	}
	if len(ents) != 0 {
		return nil, fmt.Errorf("extract: destination %s is not empty", dst)
	}
	return &tree{dst: dst, lim: lim, seen: map[string]bool{}}, nil
}

// admit registers an entry and returns its absolute destination.
func (t *tree) admit(name string, isDir bool) (string, error) {
	t.entries++
	if t.entries > t.lim.MaxEntries {
		return "", refuse(name, "too many entries")
	}
	key := strings.ToLower(name)
	if _, dup := t.seen[key]; dup {
		return "", refuse(name, "duplicate name (case-insensitive)")
	}
	// A file may not also be a directory prefix of another entry.
	for p := key; ; {
		i := strings.LastIndexByte(p, '/')
		if i < 0 {
			break
		}
		p = p[:i]
		if isDirParent, ok := t.seen[p]; ok && !isDirParent {
			return "", refuse(name, "parent path is a file")
		}
	}
	t.seen[key] = isDir
	return filepath.Join(t.dst, filepath.FromSlash(name)), nil
}

func (t *tree) mkdir(name string) error {
	p, err := t.admit(name, true)
	if err != nil {
		return err
	}
	return os.MkdirAll(p, 0o755)
}

// createFile is a seam so tests can inject ENOSPC.
var createFile = func(path string, mode os.FileMode) (io.WriteCloser, error) {
	return os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
}

// fileMode keeps only the executable bit; setuid, setgid and sticky refuse.
func fileMode(name string, m os.FileMode) (os.FileMode, error) {
	if m&(os.ModeSetuid|os.ModeSetgid|os.ModeSticky) != 0 {
		return 0, refuse(name, "setuid, setgid or sticky bit")
	}
	if m&0o111 != 0 {
		return 0o755, nil
	}
	return 0o644, nil
}

func (t *tree) writeFile(name string, declared int64, mode os.FileMode, r io.Reader) error {
	if declared < 0 || declared > t.lim.MaxFile {
		return refuse(name, "file size over the cap")
	}
	mode, err := fileMode(name, mode)
	if err != nil {
		return err
	}
	p, err := t.admit(name, false)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	f, err := createFile(p, mode)
	if err != nil {
		return err
	}
	// One byte past the declared size detects a header that under-reports.
	n, err := io.Copy(f, io.LimitReader(r, declared+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if n != declared {
		return refuse(name, "size differs from the header")
	}
	t.total += n
	if t.total > t.lim.MaxTotal {
		return refuse(name, "total size over the cap")
	}
	return nil
}

// ExtractTarGz unpacks a gzip tar into the empty or new directory dst.
// Regular files and directories only; on any error dst is removed.
func ExtractTarGz(r io.Reader, dst string, lim Limits) (err error) {
	t, err := newTree(dst, lim)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(dst)
		}
	}()
	zr, err := gzip.NewReader(r)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrArchive, err)
	}
	defer zr.Close()
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("%w: %v", ErrArchive, err)
		}
		name, err := cleanName(h.Name, lim)
		if err != nil {
			return err
		}
		if name == "" {
			if h.Typeflag != tar.TypeDir {
				return refuse(h.Name, "the wrapper folder must be a directory")
			}
			continue
		}
		switch h.Typeflag {
		case tar.TypeDir:
			err = t.mkdir(name)
		case tar.TypeReg:
			err = t.writeFile(name, h.Size, os.FileMode(h.Mode&0o777)|setBits(h.Mode), tr)
		default:
			err = refuse(name, fmt.Sprintf("entry type %q (links, devices, fifos and extensions are not allowed)", h.Typeflag))
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// setBits maps the tar mode's setuid, setgid and sticky bits (04000, 02000,
// 01000) onto os.FileMode flags so fileMode can refuse them.
func setBits(m int64) os.FileMode {
	var f os.FileMode
	if m&0o4000 != 0 {
		f |= os.ModeSetuid
	}
	if m&0o2000 != 0 {
		f |= os.ModeSetgid
	}
	if m&0o1000 != 0 {
		f |= os.ModeSticky
	}
	return f
}

// ExtractZip unpacks a zip into the empty or new directory dst under the same
// rules as ExtractTarGz. A zip has no mode on Windows-made archives; those
// files land 0644, and the launcher items are started by name, not by mode.
func ExtractZip(ra io.ReaderAt, size int64, dst string, lim Limits) (err error) {
	t, err := newTree(dst, lim)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(dst)
		}
	}()
	zr, err := zip.NewReader(ra, size)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrArchive, err)
	}
	if len(zr.File) > lim.MaxEntries {
		return refuse("", "too many entries")
	}
	for _, f := range zr.File {
		name, err := cleanName(f.Name, lim)
		if err != nil {
			return err
		}
		if name == "" {
			if !f.Mode().IsDir() {
				return refuse(f.Name, "the wrapper folder must be a directory")
			}
			continue
		}
		m := f.Mode()
		switch {
		case m&(os.ModeSymlink|os.ModeDevice|os.ModeCharDevice|os.ModeNamedPipe|os.ModeSocket|os.ModeIrregular) != 0:
			err = refuse(name, "link, device or other special entry")
		case m.IsDir():
			err = t.mkdir(name)
		default:
			var rc io.ReadCloser
			if rc, err = f.Open(); err == nil {
				err = t.writeFile(name, int64(f.UncompressedSize64), m, rc)
				rc.Close()
			}
		}
		if err != nil {
			return err
		}
	}
	return nil
}
