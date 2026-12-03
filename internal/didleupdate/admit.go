package didleupdate

import (
	"errors"
	"fmt"

	"d2lod-bot/internal/selfupdate"
)

// Refusals of Admit. Callers show the wrapped text; tests match with errors.Is.
var (
	ErrNotNewer   = errors.New("not newer than the installed version")
	ErrDowngrade  = errors.New("downgrade: below the recorded seq or version floor")
	ErrRevoked    = errors.New("version is revoked")
	ErrChannel    = errors.New("release channel not enabled")
	ErrTooOld     = errors.New("installed version is too old to update directly")
	ErrDataSchema = errors.New("data files are newer than this release understands")
)

// Floor is the per-install anti-rollback state (data/update/state.json): the
// highest seq and version ever accepted.
type Floor struct {
	Seq     int64
	Version string
}

// Install is what the updater knows about the running installation.
type Install struct {
	Version    string // current x.y.z
	DataSchema int    // schema of data/didle.json on disk
	Channel    string // update_channel setting; empty means stable
}

// Admit decides whether a verified manifest may be offered. The order puts
// the security refusals (floor, revoked) before the convenience ones.
func (m Manifest) Admit(in Install, f Floor) error {
	if m.Seq < f.Seq || (f.Version != "" && selfupdate.CompareVersions(m.Version, f.Version) < 0) {
		return fmt.Errorf("%w (seq %d, version %s; floor seq %d, version %s)", ErrDowngrade, m.Seq, m.Version, f.Seq, f.Version)
	}
	if m.Revoke.Bans(m.Version) {
		return fmt.Errorf("%w: %s", ErrRevoked, m.Version)
	}
	if m.Channel == ChannelRC && in.Channel != ChannelRC {
		return fmt.Errorf("%w: %s is a %s release", ErrChannel, m.Version, m.Channel)
	}
	if c := selfupdate.CompareVersions(m.Version, in.Version); c < 0 || (c == 0 && !m.sameVersionNewer(in, f)) {
		return fmt.Errorf("%w: %s, installed %s", ErrNotNewer, m.Version, in.Version)
	}
	if selfupdate.CompareVersions(in.Version, m.MinUpdatableFrom) < 0 {
		return fmt.Errorf("%w: installed %s, need %s or newer", ErrTooOld, in.Version, m.MinUpdatableFrom)
	}
	if in.DataSchema > m.DataSchema {
		return fmt.Errorf("%w: data schema %d, release writes %d", ErrDataSchema, in.DataSchema, m.DataSchema)
	}
	return nil
}

// sameVersionNewer orders releases of one version (rc1 to rc2, rc to its own
// stable release): they share x.y.z, so the signed seq decides. It needs a
// recorded floor for exactly the installed version, because a manual install
// leaves no seq to compare; without one the offer is "not newer", and a seq at
// or below the floor (the same release again, or an older one) never passes.
func (m Manifest) sameVersionNewer(in Install, f Floor) bool {
	return f.Version == in.Version && m.Seq > f.Seq
}

// InstalledRevoked reports whether an accepted manifest revokes the version
// that is running now (the caller prints a warning naming m.Version).
func (m Manifest) InstalledRevoked(current string) bool {
	return m.Revoke.Bans(current)
}

// Advance returns the floor after m was accepted: never lower than before.
func (f Floor) Advance(m Manifest) Floor {
	if m.Seq > f.Seq {
		f.Seq = m.Seq
	}
	if f.Version == "" || selfupdate.CompareVersions(m.Version, f.Version) > 0 {
		f.Version = m.Version
	}
	return f
}
