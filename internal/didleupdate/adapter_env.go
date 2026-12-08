package didleupdate

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"d2lod-bot/internal/selfupdate"
)

// Env names read by FromEnv. The launcher sets EnvBundleDir for the bot it starts; without it the bot is not a
// portable install and the container updater path applies unchanged.
const (
	EnvBundleDir = "DIDLE_BUNDLE_DIR"
	EnvData      = "DIDLE_DATA"
	EnvOff       = "DIDLE_UPDATE" // "off": no outbound update call at all
)

// settingsFile is the part of data/didle.json and data/update/state.json the bot reads (never writes; the launcher
// owns both files, cmd/didlebundle/settings.go and update.go).
type settingsFile struct {
	Schema        int    `json:"schema"`
	UpdateCheck   bool   `json:"update_check"`
	UpdateChannel string `json:"update_channel"`
}

type stateFile struct {
	Seq     int64  `json:"seq"`
	Version string `json:"version"`
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("%s is damaged: %v", path, err)
	}
	return nil
}

// FromEnv builds the Adapter of a portable install, or returns nil when EnvBundleDir is unset. startupCheck is
// the opt-in update_check setting: the caller may make ONE Check at start (it downloads nothing). fallbackVersion
// is the running build's version when the bundle has no VERSION file. An install that cannot update (no embedded
// key, development version, DIDLE_UPDATE=off) still gets an Adapter, in its disabled form, so the dashboard says why.
func FromEnv(getenv func(string) string, fallbackVersion, goos, goarch string, validate func(dir string) error) (a *Adapter, startupCheck bool, err error) {
	bundle := getenv(EnvBundleDir)
	if bundle == "" {
		return nil, false, nil
	}
	data := getenv(EnvData)
	if data == "" {
		data = filepath.Join(bundle, "data")
	}
	var set settingsFile
	if err := readJSON(filepath.Join(data, "didle.json"), &set); err != nil {
		return nil, false, err
	}
	running := fallbackVersion
	if b, err := os.ReadFile(filepath.Join(bundle, "VERSION")); err == nil {
		if v := ParseVersionFile(b); v != "" {
			running = v
		}
	}
	if goarch == "amd64" {
		goarch = "x86_64" // the manifest's name for it
	}
	off := strings.EqualFold(getenv(EnvOff), "off")
	client := &Client{Offline: off, UserAgent: "didle-updater/" + running}
	_, berr := ApplyBase(client, getenv)
	if berr != nil {
		return nil, false, berr
	}
	cfg := AdapterConfig{
		Bundle: bundle, DataDir: data, CheckOnStart: set.UpdateCheck, Running: running, GOOS: goos, Arch: goarch, Validate: validate,
		Install: Install{Version: running, DataSchema: max(set.Schema, 1), Channel: set.UpdateChannel},
		Fetcher: client,
		Floor: func() (Floor, error) {
			var st stateFile
			err := readJSON(filepath.Join(data, "update", "state.json"), &st)
			return Floor{Seq: st.Seq, Version: st.Version}, err
		},
	}
	if keys, kerr := TrustedKeys(); kerr != nil || len(keys) == 0 {
		cfg.Disabled = CopyNotEnabled
	} else if _, perr := selfupdate.ParseVersion(running); perr != nil {
		cfg.Disabled = "this is a development build; only a released bundle can update itself"
	} else if off {
		cfg.Disabled = "updates are switched off (" + EnvOff + "=off)"
	}
	// The start check is the opt-in setting, at most once a day (the launcher's start line shares the stamp).
	check := set.UpdateCheck && cfg.Disabled == "" && AutoCheckTake(data, time.Now())
	return NewAdapter(cfg), check, nil
}
