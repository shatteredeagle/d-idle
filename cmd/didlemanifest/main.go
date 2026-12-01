// Command didlemanifest builds and summarises the schema-2 MANIFEST.json of
// the stand-alone update line (internal/didleupdate). It never signs and
// never touches a key: sign the output with `d2sign sign`.
//
//	didlemanifest build -version 0.2.0 -seq 5 -min-from 0.1.0 -data-schema 1 \
//	    -bot didle-v0.2.0 -d2d didle-v0.2.0 \
//	    -asset linux/x86_64=PATH,UNPACKED_BYTES -asset windows/x86_64=PATH,UNPACKED_BYTES -out MANIFEST.json
//	didlemanifest summary -in MANIFEST.json
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"d2lod-bot/internal/didleupdate"
	"d2lod-bot/internal/selfupdate"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "didlemanifest:", err)
		os.Exit(1)
	}
}

type multi []string

func (m *multi) String() string     { return strings.Join(*m, " ") }
func (m *multi) Set(v string) error { *m = append(*m, v); return nil }

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: didlemanifest build|summary ...")
	}
	switch args[0] {
	case "build":
		return build(args[1:], out)
	case "summary":
		return summary(args[1:], out)
	}
	return fmt.Errorf("unknown mode %q (want build or summary)", args[0])
}

func build(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	var m didleupdate.Manifest
	var assets, revoked multi
	issued := fs.String("issued", "", "RFC 3339 time; default now (set it for reproducible bytes)")
	outPath := fs.String("out", "", "output file (default stdout)")
	fs.StringVar(&m.Version, "version", "", "release version x.y.z")
	fs.Int64Var(&m.Seq, "seq", 0, "monotonic release sequence")
	fs.StringVar(&m.Channel, "channel", didleupdate.ChannelStable, "stable or rc")
	fs.StringVar(&m.Notes, "notes", "", "short plain-text notes")
	fs.StringVar(&m.MinUpdatableFrom, "min-from", "", "oldest version that may update to this one")
	fs.IntVar(&m.DataSchema, "data-schema", 0, "data/didle.json schema this release writes")
	fs.StringVar(&m.Source.Bot, "bot", "", "bot source tag")
	fs.StringVar(&m.Source.Engine, "d2d", "", "d2d source tag")
	fs.StringVar(&m.Source.Offer, "offer", "SOURCE.txt", "source offer file")
	fs.StringVar(&m.Revoke.MinVersion, "revoke-below", "", "revoke every version below this")
	fs.Var(&assets, "asset", "os/arch=PATH,UNPACKED_BYTES (repeatable)")
	fs.Var(&revoked, "revoke", "revoke one version (repeatable)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	m.Schema, m.Kind, m.Revoke.Versions = didleupdate.SchemaVersion, didleupdate.Kind, revoked
	m.Issued = *issued
	if m.Issued == "" {
		m.Issued = time.Now().UTC().Format(time.RFC3339)
	}
	for _, spec := range assets {
		a, err := readAsset(spec)
		if err != nil {
			return err
		}
		m.Assets = append(m.Assets, a)
	}
	b, err := m.Marshal()
	if err != nil {
		return err
	}
	if *outPath == "" {
		_, err = out.Write(b)
		return err
	}
	return os.WriteFile(*outPath, b, 0o644)
}

func readAsset(spec string) (didleupdate.Asset, error) {
	var a didleupdate.Asset
	plat, rest, ok := strings.Cut(spec, "=")
	path, unp, ok2 := strings.Cut(rest, ",")
	osName, arch, ok3 := strings.Cut(plat, "/")
	if !ok || !ok2 || !ok3 {
		return a, fmt.Errorf("asset %q: want os/arch=PATH,UNPACKED_BYTES", spec)
	}
	n, err := strconv.ParseInt(unp, 10, 64)
	if err != nil {
		return a, fmt.Errorf("asset %q: unpacked size: %w", spec, err)
	}
	f, err := os.Open(path)
	if err != nil {
		return a, err
	}
	defer f.Close()
	sum, size, err := selfupdate.HashReader(f)
	if err != nil {
		return a, err
	}
	return didleupdate.Asset{OS: osName, Arch: arch, Name: filepath.Base(path), SHA256: sum, Size: size, UnpackedSize: n}, nil
}

func summary(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("summary", flag.ContinueOnError)
	in := fs.String("in", "", "MANIFEST.json")
	if err := fs.Parse(args); err != nil {
		return err
	}
	b, err := os.ReadFile(*in)
	if err != nil {
		return err
	}
	m, err := didleupdate.Parse(b)
	if err != nil {
		return err
	}
	_, err = io.WriteString(out, m.Summary())
	return err
}
