package didleupdate

import (
	"crypto/ed25519"
	"embed"
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"
	"sync"

	"d2lod-bot/internal/selfupdate"
)

// MaxKeys is current plus next, for rotation (design 4).
const MaxKeys = 2

// pubkeys holds the embedded public key files. It is EMPTY until the user
// generates the release key pair and commits only the .pub (design 4,
// "Private key custody"); no real key ships with this slice.
//
//go:embed all:pubkeys
var pubkeys embed.FS

var (
	keyMu    sync.Mutex
	override []ed25519.PublicKey
	hasOver  bool
)

// ErrNoKeys means no trusted key is embedded: nothing can verify, so every
// update is refused.
var ErrNoKeys = errors.New("no release public key is embedded in this build")

// EmbeddedKeys parses the .pub files of the embedded pubkeys directory.
func EmbeddedKeys() ([]ed25519.PublicKey, error) { return loadKeys(pubkeys) }

func loadKeys(fsys embed.FS) ([]ed25519.PublicKey, error) {
	ents, err := fsys.ReadDir("pubkeys")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range ents {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".pub") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	if len(names) > MaxKeys {
		return nil, fmt.Errorf("pubkeys: %d key files, at most %d allowed", len(names), MaxKeys)
	}
	var keys []ed25519.PublicKey
	for _, n := range names {
		b, err := fsys.ReadFile(path.Join("pubkeys", n))
		if err != nil {
			return nil, err
		}
		k, err := selfupdate.DecodePublicKey(b)
		if err != nil {
			return nil, fmt.Errorf("pubkeys/%s: %w", n, err)
		}
		keys = append(keys, k)
	}
	return keys, nil
}

// TrustedKeys is what Verify trusts: the test override when set, else the
// embedded set.
func TrustedKeys() ([]ed25519.PublicKey, error) {
	keyMu.Lock()
	defer keyMu.Unlock()
	if hasOver {
		return append([]ed25519.PublicKey(nil), override...), nil
	}
	return EmbeddedKeys()
}

// ReplaceKeys swaps the trusted set (tests) and returns the restore func.
// More than MaxKeys is refused by panic: it is a programming error.
func ReplaceKeys(keys ...ed25519.PublicKey) (restore func()) {
	if len(keys) > MaxKeys {
		panic("didleupdate.ReplaceKeys: too many keys")
	}
	keyMu.Lock()
	defer keyMu.Unlock()
	prevK, prevH := override, hasOver
	override, hasOver = append([]ed25519.PublicKey(nil), keys...), true
	return func() {
		keyMu.Lock()
		defer keyMu.Unlock()
		override, hasOver = prevK, prevH
	}
}

// Verify checks sig over the exact bytes of raw against the trusted keys
// first, and only then parses: no field of an unsigned manifest is believed.
func Verify(raw, sig []byte) (Manifest, error) {
	if len(raw) > MaxManifestBytes {
		return Manifest{}, errors.New("manifest: too large")
	}
	keys, err := TrustedKeys()
	if err != nil {
		return Manifest{}, err
	}
	if len(keys) == 0 {
		return Manifest{}, ErrNoKeys
	}
	if err := selfupdate.Verify(keys, raw, sig); err != nil {
		return Manifest{}, fmt.Errorf("not signed by the d.idle release key: %w", err)
	}
	return Parse(raw)
}
