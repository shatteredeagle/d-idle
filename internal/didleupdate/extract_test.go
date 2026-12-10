package didleupdate

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
)

type ent struct {
	name string
	body string
	typ  byte // 0 = regular
	mode int64
	link string
}

func mkTar(t *testing.T, es []ent) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	for _, e := range es {
		typ := e.typ
		if typ == 0 {
			typ = tar.TypeReg
		}
		mode := e.mode
		if mode == 0 {
			mode = 0o644
		}
		h := &tar.Header{Name: e.name, Typeflag: typ, Mode: mode, Linkname: e.link}
		if typ == tar.TypeReg {
			h.Size = int64(len(e.body))
		}
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if typ == tar.TypeReg {
			tw.Write([]byte(e.body))
		}
	}
	tw.Close()
	zw.Close()
	return buf.Bytes()
}

func mkZip(t *testing.T, es []ent) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range es {
		h := &zip.FileHeader{Name: e.name, Method: zip.Deflate}
		switch e.typ {
		case tar.TypeSymlink:
			h.SetMode(os.ModeSymlink | 0o777)
		case tar.TypeDir:
			h.SetMode(os.ModeDir | 0o755)
		default:
			m := os.FileMode(e.mode)
			if e.mode == 0 {
				m = 0o644
			}
			if e.mode&0o4000 != 0 {
				m = os.FileMode(e.mode&0o777) | os.ModeSetuid
			}
			h.SetMode(m)
		}
		w, err := zw.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(w, e.body)
	}
	zw.Close()
	return buf.Bytes()
}

// both runs one case against the tar.gz and the zip extractor.
func both(t *testing.T, es []ent, lim Limits, check func(t *testing.T, dst string, err error)) {
	t.Helper()
	t.Run("tar", func(t *testing.T) {
		dst := filepath.Join(t.TempDir(), "new")
		err := ExtractTarGz(bytes.NewReader(mkTar(t, es)), dst, lim)
		check(t, dst, err)
	})
	t.Run("zip", func(t *testing.T) {
		dst := filepath.Join(t.TempDir(), "new")
		b := mkZip(t, es)
		err := ExtractZip(bytes.NewReader(b), int64(len(b)), dst, lim)
		check(t, dst, err)
	})
}

func wantRefused(t *testing.T, dst string, err error) {
	t.Helper()
	if !errors.Is(err, ErrArchive) {
		t.Fatalf("err = %v, want ErrArchive", err)
	}
	if _, serr := os.Stat(dst); !os.IsNotExist(serr) {
		t.Errorf("dst left behind after refusal")
	}
}

func TestExtractGood(t *testing.T) {
	es := []ent{
		{name: "bin/", typ: tar.TypeDir}, {name: "bin/d2bot", body: "x", mode: 0o755},
		{name: "VERSION", body: "0.2.0\n"}, {name: "licenses/", typ: tar.TypeDir},
		{name: "licenses/a.txt", body: "lic"}, {name: "didle.exe", body: "MZ", mode: 0o700},
	}
	both(t, es, DefaultLimits, func(t *testing.T, dst string, err error) {
		if err != nil {
			t.Fatal(err)
		}
		st, err := os.Stat(filepath.Join(dst, "bin", "d2bot"))
		if err != nil || (runtime.GOOS != "windows" && st.Mode().Perm() != 0o755) { // Windows has no mode bits
			t.Fatalf("exec bit lost: %v %v", st, err)
		}
		st, _ = os.Stat(filepath.Join(dst, "VERSION"))
		if runtime.GOOS != "windows" && st.Mode().Perm() != 0o644 {
			t.Errorf("VERSION mode %v", st.Mode())
		}
		if b, _ := os.ReadFile(filepath.Join(dst, "licenses", "a.txt")); string(b) != "lic" {
			t.Errorf("content %q", b)
		}
	})
}

func TestExtractHostileNames(t *testing.T) {
	long := "bin/" + strings.Repeat("a", 300)
	for name, n := range map[string]string{
		"dotdot":       "bin/../../evil",
		"dotdot-start": "../evil",
		"absolute":     "/etc/passwd",
		"backslash":    "bin\\evil.exe",
		"drive":        "C:evil",
		"stream":       "bin/a:stream",
		"data":         "data/save/hero.d2s",
		"Data-case":    "Data/didle.json",
		"upd":          ".upd/READY.json",
		"unknown-top":  "evil",
		"empty-seg":    "bin//x",
		"dot-seg":      "bin/./x",
		"nul-device":   "bin/NUL",
		"nul-ext":      "bin/nul.txt",
		"com1":         "bin/COM1.exe",
		"trail-dot":    "bin/x.",
		"trail-space":  "bin/x ",
		"wild":         "bin/a*b",
		"control":      "bin/a\x01b",
		"long":         long,
	} {
		t.Run(name, func(t *testing.T) {
			both(t, []ent{{name: n, body: "x"}}, DefaultLimits, wantRefused)
		})
	}
}

func TestExtractDataAnywhereRefusesWholeArchive(t *testing.T) {
	both(t, []ent{{name: "VERSION", body: "1\n"}, {name: "data/", typ: tar.TypeDir}}, DefaultLimits, wantRefused)
}

func TestExtractLinksAndDevices(t *testing.T) {
	both(t, []ent{{name: "bin/l", typ: tar.TypeSymlink, link: "/etc/passwd"}}, DefaultLimits, wantRefused)
	// tar-only types.
	for name, typ := range map[string]byte{"hard": tar.TypeLink, "char": tar.TypeChar, "block": tar.TypeBlock, "fifo": tar.TypeFifo} {
		t.Run(name, func(t *testing.T) {
			dst := filepath.Join(t.TempDir(), "new")
			err := ExtractTarGz(bytes.NewReader(mkTar(t, []ent{{name: "bin/x", typ: typ, link: "VERSION"}})), dst, DefaultLimits)
			wantRefused(t, dst, err)
		})
	}
}

func TestExtractSetuid(t *testing.T) {
	both(t, []ent{{name: "bin/su", body: "x", mode: 0o4755}}, DefaultLimits, wantRefused)
}

func TestExtractDuplicatesAndCaseCollision(t *testing.T) {
	both(t, []ent{{name: "VERSION", body: "1"}, {name: "VERSION", body: "2"}}, DefaultLimits, wantRefused)
	both(t, []ent{{name: "bin/Tool.exe", body: "1"}, {name: "bin/tool.EXE", body: "2"}}, DefaultLimits, wantRefused)
	both(t, []ent{{name: "bin", body: "f"}, {name: "bin/x", body: "2"}}, DefaultLimits, wantRefused)
}

func TestExtractCaps(t *testing.T) {
	lim := Limits{MaxEntries: 3, MaxFile: 10, MaxTotal: 15, MaxPath: 50}
	both(t, []ent{{name: "bin/a", body: "1"}, {name: "bin/b", body: "1"}, {name: "bin/c", body: "1"}, {name: "bin/d", body: "1"}}, lim, wantRefused)
	both(t, []ent{{name: "bin/a", body: strings.Repeat("x", 11)}}, lim, wantRefused)
	both(t, []ent{{name: "bin/a", body: strings.Repeat("x", 9)}, {name: "bin/b", body: strings.Repeat("x", 9)}}, lim, wantRefused)
}

func TestExtractZipLyingSize(t *testing.T) {
	// A bomb whose central directory under-reports the size: real bytes
	// exceed the declared size and must be refused.
	b := mkZip(t, []ent{{name: "bin/a", body: strings.Repeat("A", 100000)}})
	// patch the uncompressed size (central dir and local header) to 10.
	patched := bytes.ReplaceAll(b, []byte{0xa0, 0x86, 0x01, 0x00}, []byte{10, 0, 0, 0})
	if bytes.Equal(patched, b) {
		t.Fatal("patch did not apply")
	}
	dst := filepath.Join(t.TempDir(), "new")
	err := ExtractZip(bytes.NewReader(patched), int64(len(patched)), dst, DefaultLimits)
	if err == nil {
		t.Fatal("lying size accepted")
	}
	if _, serr := os.Stat(dst); !os.IsNotExist(serr) {
		t.Error("dst left behind")
	}
}

func TestExtractGzipBombTotalCap(t *testing.T) {
	lim := Limits{MaxEntries: 10, MaxFile: 1 << 30, MaxTotal: 1 << 20, MaxPath: 50}
	es := []ent{{name: "bin/a", body: strings.Repeat("\x00", 800<<10)}, {name: "bin/b", body: strings.Repeat("\x00", 800<<10)}}
	both(t, es, lim, wantRefused)
}

func TestExtractNonEmptyDst(t *testing.T) {
	dst := t.TempDir()
	os.WriteFile(filepath.Join(dst, "keep"), nil, 0o644)
	if err := ExtractTarGz(bytes.NewReader(mkTar(t, nil)), dst, DefaultLimits); err == nil {
		t.Fatal("non-empty dst accepted")
	}
	if _, err := os.Stat(filepath.Join(dst, "keep")); err != nil {
		t.Error("existing file removed")
	}
}

func TestExtractGarbage(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "new")
	wantRefused(t, dst, ExtractTarGz(strings.NewReader("not gzip"), dst, DefaultLimits))
	dst = filepath.Join(t.TempDir(), "new")
	wantRefused(t, dst, ExtractZip(strings.NewReader("not zip"), 7, dst, DefaultLimits))
}

type enospc struct{}

func (enospc) Write([]byte) (int, error) { return 0, syscall.ENOSPC }
func (enospc) Close() error              { return nil }

func TestExtractENOSPCCleansUp(t *testing.T) {
	old := createFile
	createFile = func(string, os.FileMode) (io.WriteCloser, error) { return enospc{}, nil }
	defer func() { createFile = old }()
	dst := filepath.Join(t.TempDir(), "new")
	err := ExtractTarGz(bytes.NewReader(mkTar(t, []ent{{name: "VERSION", body: "1"}})), dst, DefaultLimits)
	if !errors.Is(err, syscall.ENOSPC) {
		t.Fatalf("err = %v", err)
	}
	if _, serr := os.Stat(dst); !os.IsNotExist(serr) {
		t.Error("dst left behind")
	}
}

func TestExtractWrapper(t *testing.T) {
	lim := DefaultLimits
	lim.Wrapper = "didle-0.2.0"
	good := []ent{
		{name: "didle-0.2.0/", typ: tar.TypeDir},
		{name: "didle-0.2.0/VERSION", body: "0.2.0\n"},
		{name: "didle-0.2.0/bin/", typ: tar.TypeDir},
		{name: "didle-0.2.0/bin/d2bot", body: "x", mode: 0o755},
	}
	for kind, extract := range map[string]func([]ent, string) error{
		"tar": func(es []ent, dst string) error {
			return ExtractTarGz(bytes.NewReader(mkTar(t, es)), dst, lim)
		},
		"zip": func(es []ent, dst string) error {
			b := mkZip(t, es)
			return ExtractZip(bytes.NewReader(b), int64(len(b)), dst, lim)
		},
	} {
		dst := filepath.Join(t.TempDir(), "new")
		if err := extract(good, dst); err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		if _, err := os.Stat(filepath.Join(dst, "bin", "d2bot")); err != nil {
			t.Errorf("%s: wrapper not stripped: %v", kind, err)
		}
		if _, err := os.Stat(filepath.Join(dst, "didle-0.2.0")); err == nil {
			t.Errorf("%s: wrapper folder was created", kind)
		}
		bad := map[string][]ent{
			"no wrapper":          {{name: "VERSION", body: "x"}},
			"other wrapper":       {{name: "didle-0.9.9/VERSION", body: "x"}},
			"wrapper prefix only": {{name: "didle-0.2.0x/VERSION", body: "x"}},
			"wrapper is a file":   {{name: "didle-0.2.0", body: "x"}},
			"traversal":           {{name: "didle-0.2.0/../evil", body: "x"}},
			"traversal inside":    {{name: "didle-0.2.0/bin/../../evil", body: "x"}},
			"absolute":            {{name: "/didle-0.2.0/VERSION", body: "x"}},
			"double wrapper":      {{name: "didle-0.2.0/didle-0.2.0/VERSION", body: "x"}},
			"data folder":         {{name: "didle-0.2.0/data/didle.json", body: "x"}},
			"non-program item":    {{name: "didle-0.2.0/evil.sh", body: "x"}},
			"symlink":             {{name: "didle-0.2.0/bin", typ: tar.TypeSymlink, link: "/etc"}},
			"symlink wrapper":     {{name: "didle-0.2.0", typ: tar.TypeSymlink, link: "/etc"}},
			"mixed sibling":       {{name: "didle-0.2.0/VERSION", body: "x"}, {name: "SOURCE.txt", body: "x"}},
		}
		for name, es := range bad {
			dst := filepath.Join(t.TempDir(), "new")
			err := extract(es, dst)
			if !errors.Is(err, ErrArchive) {
				t.Errorf("%s %s: err = %v, want ErrArchive", kind, name, err)
			}
			if _, serr := os.Stat(dst); serr == nil {
				t.Errorf("%s %s: destination left behind", kind, name)
			}
		}
	}
}
