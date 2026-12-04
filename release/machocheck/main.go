// Command machocheck is the macOS counterpart of the Linux ABI step of .github/workflows/didle-release.yml.
// It reads every Mach-O file under the given paths with the standard library (no otool, so it also runs on Linux) and
// fails when one is not arm64 only, needs a newer macOS than -max-minos, or links something that is neither a system
// library nor shipped inside the bundle (a Homebrew path would work on the build runner and fail on a clean Mac).
//
//	machocheck [-max-minos 15.0] PATH...
package main

import (
	"debug/macho"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// allowed install-name prefixes: system libraries and the bundle's own d2d/lib.
var allowed = []string{"/usr/lib/", "/System/Library/", "@executable_path/lib/", "@loader_path/"}

const (
	lcVersionMinMacOSX = 0x24
	lcBuildVersion     = 0x32
)

func main() {
	max := flag.String("max-minos", "15.0", "highest minimum macOS version a file may require")
	flag.Parse()
	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "usage: machocheck [-max-minos 15.0] PATH...")
		os.Exit(64)
	}
	n, problems, err := check(flag.Args(), *max, os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "machocheck:", err)
		os.Exit(1)
	}
	for _, p := range problems {
		fmt.Fprintln(os.Stderr, "machocheck:", p)
	}
	if n == 0 {
		fmt.Fprintln(os.Stderr, "machocheck: no Mach-O file found")
		os.Exit(1)
	}
	if len(problems) > 0 {
		os.Exit(1)
	}
}

// check walks the roots and returns the number of Mach-O files seen and one line per violation.
func check(roots []string, maxMinos string, log io.Writer) (int, []string, error) {
	limit, err := parseVersion(maxMinos)
	if err != nil {
		return 0, nil, err
	}
	var n int
	var problems []string
	for _, root := range roots {
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || !d.Type().IsRegular() { // symlinks name files that are walked on their own
				return err
			}
			ps, ok, err := checkFile(p, limit)
			if err != nil {
				return err
			}
			if ok {
				n++
				fmt.Fprintf(log, "ok-checked %s\n", p)
			}
			problems = append(problems, ps...)
			return nil
		})
		if err != nil {
			return n, problems, err
		}
	}
	return n, problems, nil
}

func checkFile(p string, limit uint32) (problems []string, isMacho bool, err error) {
	f, err := macho.Open(p)
	if err != nil {
		var fe *macho.FormatError
		if errors.As(err, &fe) {
			if ff, ferr := macho.OpenFat(p); ferr == nil {
				ff.Close()
				return []string{p + ": universal binary (arm64 only expected)"}, true, nil
			}
			return nil, false, nil // not a Mach-O file (licence text, VERSION, ...)
		}
		return nil, false, err
	}
	defer f.Close()
	if f.Cpu != macho.CpuArm64 {
		problems = append(problems, fmt.Sprintf("%s: cpu %v, want arm64", p, f.Cpu))
	}
	libs, err := f.ImportedLibraries()
	if err != nil {
		return nil, true, err
	}
	for _, l := range libs {
		ok := false
		for _, pre := range allowed {
			ok = ok || strings.HasPrefix(l, pre)
		}
		if !ok {
			problems = append(problems, fmt.Sprintf("%s: links %s (not a system library, not inside the bundle)", p, l))
		}
	}
	if v, found := minos(f); !found {
		problems = append(problems, p+": no minimum macOS version in the load commands")
	} else if v > limit {
		problems = append(problems, fmt.Sprintf("%s: needs macOS %s, newer than %s", p, fmtVersion(v), fmtVersion(limit)))
	}
	return problems, true, nil
}

// minos reads the minimum macOS version (packed x<<16|y<<8|z) from LC_BUILD_VERSION or the older LC_VERSION_MIN_MACOSX.
func minos(f *macho.File) (uint32, bool) {
	for _, l := range f.Loads {
		raw, ok := l.(macho.LoadBytes)
		if !ok || len(raw) < 16 {
			continue
		}
		switch f.ByteOrder.Uint32(raw) {
		case lcBuildVersion:
			if f.ByteOrder.Uint32(raw[8:]) == 1 { // platform 1 = macOS
				return f.ByteOrder.Uint32(raw[12:]), true
			}
		case lcVersionMinMacOSX:
			return f.ByteOrder.Uint32(raw[8:]), true
		}
	}
	return 0, false
}

func parseVersion(s string) (uint32, error) {
	var v [3]uint32
	parts := strings.Split(s, ".")
	if len(parts) > 3 {
		return 0, fmt.Errorf("bad version %q", s)
	}
	for i, p := range parts {
		n, err := strconv.ParseUint(p, 10, 8)
		if err != nil {
			return 0, fmt.Errorf("bad version %q", s)
		}
		v[i] = uint32(n)
	}
	return v[0]<<16 | v[1]<<8 | v[2], nil
}

func fmtVersion(v uint32) string { return fmt.Sprintf("%d.%d.%d", v>>16, v>>8&0xff, v&0xff) }
