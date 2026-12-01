// Command didlesign signs and verifies the schema-2 MANIFEST.json of the
// stand-alone line. cmd/d2sign only accepts the container's schema-1
// manifest, so the release workflow uses this instead (same key files, same
// Ed25519 signature format: internal/selfupdate.Sign and Verify).
//
//	didlesign sign   -key-env NAME | -key FILE  -in MANIFEST.json [-out FILE]
//	didlesign verify -pub A.pub[,B.pub] -in MANIFEST.json [-sig FILE]
//
// The key is never printed. sign refuses anything that is not a valid
// schema-2 manifest.
package main

import (
	"crypto/ed25519"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"d2lod-bot/internal/didleupdate"
	"d2lod-bot/internal/selfupdate"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "didlesign:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: didlesign sign|verify ...")
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	key := fs.String("key", "", "private key file (mode 0600)")
	keyEnv := fs.String("key-env", "", "environment variable holding the private key file body")
	pub := fs.String("pub", "", "public key file(s), comma separated")
	in := fs.String("in", "", "MANIFEST.json")
	sig := fs.String("sig", "", "signature file (default <in>.sig)")
	if len(args) > 1 {
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
	}
	if *in == "" {
		return errors.New("-in is required")
	}
	if *sig == "" {
		*sig = *in + ".sig"
	}
	doc, err := os.ReadFile(*in)
	if err != nil {
		return err
	}
	switch args[0] {
	case "sign":
		return sign(doc, *key, *keyEnv, *sig, out)
	case "verify":
		return verify(doc, *pub, *sig, out)
	}
	return fmt.Errorf("unknown mode %q (want sign or verify)", args[0])
}

func sign(doc []byte, keyFile, keyEnv, sigPath string, out io.Writer) error {
	if (keyFile == "") == (keyEnv == "") {
		return errors.New("sign: exactly one of -key, -key-env is required")
	}
	if _, err := didleupdate.Parse(doc); err != nil {
		return fmt.Errorf("sign: not a valid schema-2 manifest: %w", err)
	}
	var raw []byte
	if keyEnv != "" {
		if raw = []byte(os.Getenv(keyEnv)); len(raw) == 0 {
			return fmt.Errorf("sign: environment variable %s is empty", keyEnv)
		}
	} else {
		st, err := os.Stat(keyFile)
		if err != nil {
			return err
		}
		if st.Mode().Perm()&0o077 != 0 {
			return fmt.Errorf("sign: %s is readable by group or others; chmod 600", keyFile)
		}
		if raw, err = os.ReadFile(keyFile); err != nil {
			return err
		}
	}
	priv, err := selfupdate.DecodePrivateKey(raw)
	if err != nil {
		return err
	}
	if err := os.WriteFile(sigPath, selfupdate.Sign(priv, doc), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(out, "signed with key %s -> %s\n", selfupdate.Fingerprint(priv.Public().(ed25519.PublicKey)), sigPath)
	return nil
}

func verify(doc []byte, pubs, sigPath string, out io.Writer) error {
	if pubs == "" {
		return errors.New("verify: -pub is required")
	}
	var keys []ed25519.PublicKey
	for _, p := range strings.Split(pubs, ",") {
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		k, err := selfupdate.DecodePublicKey(b)
		if err != nil {
			return err
		}
		keys = append(keys, k)
	}
	sb, err := os.ReadFile(sigPath)
	if err != nil {
		return err
	}
	if err := selfupdate.Verify(keys, doc, sb); err != nil {
		return err
	}
	if _, err := didleupdate.Parse(doc); err != nil {
		return err
	}
	fmt.Fprintln(out, "ok: signature and schema-2 manifest")
	return nil
}
