package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"d2lod-bot/internal/ops"
	"d2lod-bot/internal/vault"
)

// errVaultBusy is the typed refusal of `ops vault clear` while a bot may hold the vault.
var errVaultBusy = errors.New("vault is in use")

// procRoot is /proc; a variable so the tests can point it at a fake tree.
var procRoot = "/proc"

// vaultHolder says why the vault under dir must not be moved now ("" when nothing holds it). Three signs, any one is
// enough: D2BOT_RUN is set (a measured run, never touched); a process other than this one has a file of the vault
// directory open (the store keeps log.jsonl open for its whole life; V: internal/vault/store.go Open); a live operator
// socket answers in <data>/instances/*/state (the vault dir is <data>/vaults/<hero>/vault; a stale socket file with
// nobody behind it does not answer and does not count).
func vaultHolder(dir string) string {
	if r := os.Getenv("D2BOT_RUN"); r != "" {
		return "D2BOT_RUN=" + r + " is set (a measured run)"
	}
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	self := strconv.Itoa(os.Getpid())
	procs, _ := filepath.Glob(filepath.Join(procRoot, "[0-9]*"))
	for _, p := range procs {
		if filepath.Base(p) == self {
			continue
		}
		fds, _ := filepath.Glob(filepath.Join(p, "fd", "*"))
		for _, fd := range fds {
			if to, err := os.Readlink(fd); err == nil && strings.HasPrefix(to, dir+string(filepath.Separator)) {
				return "pid " + filepath.Base(p) + " has " + to + " open"
			}
		}
	}
	data := filepath.Dir(filepath.Dir(filepath.Dir(dir)))
	socks, _ := filepath.Glob(filepath.Join(data, "instances", "*", "state", ops.SockName))
	for _, s := range socks {
		if c, err := net.DialTimeout("unix", s, 2*time.Second); err == nil {
			c.Close()
			return "the operator socket " + s + " answers"
		}
	}
	return ""
}

// clearLine is the one log line a clear writes (stdout and <hero>/vault-clear.log).
type clearLine struct {
	At      string `json:"at"`
	Event   string `json:"event"`
	Reason  string `json:"reason"`
	Dir     string `json:"dir"`
	Archive string `json:"archive"`
	Files   int    `json:"files"`
	Records int    `json:"records"`
	Items   int    `json:"items"`
}

// opsVaultClear is `d2bot ops vault clear --dir DIR --reason R --confirm`: the vault of one hero is MOVED, whole, to the
// sibling DIR.cleared-<UTC ts>, and an empty DIR is left for the store to fill on the next start. Nothing is deleted.
// Exit 0 cleared or nothing to clear, 1 refused (busy) or failed, 2 usage or no --confirm.
func opsVaultClear(args []string, out io.Writer) (int, error) {
	fs := flag.NewFlagSet("ops vault clear", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dir := fs.String("dir", "", "the hero's vault directory")
	reason := fs.String("reason", "", "why (required)")
	confirm := fs.Bool("confirm", false, "do it (without it nothing is touched)")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 || *dir == "" || strings.TrimSpace(*reason) == "" {
		return 2, fmt.Errorf("usage: d2bot ops vault clear --dir DIR --reason R --confirm (%v)", err)
	}
	dirClean := filepath.Clean(*dir)
	if filepath.Base(dirClean) != "vault" {
		return 2, fmt.Errorf("--dir %q is not a vault directory (<data>/vaults/<hero>/vault)", *dir)
	}
	if !*confirm {
		return 2, errors.New("refusing without --confirm: this moves the whole vault of the hero out of the way")
	}
	ents, err := os.ReadDir(dirClean)
	if errors.Is(err, os.ErrNotExist) || (err == nil && len(ents) == 0) {
		fmt.Fprintf(out, "vault clear: nothing to clear in %s\n", dirClean)
		return 0, nil
	}
	if err != nil {
		return 1, err
	}
	if h := vaultHolder(dirClean); h != "" {
		return 1, fmt.Errorf("%w: %s; stop the bot first", errVaultBusy, h)
	}
	var recs, items int
	if r, _, _, err := vault.Inspect(dirClean); err == nil {
		recs = len(r)
		for _, x := range r {
			if x.State.Live() {
				items++
			}
		}
	} // an unreadable log is still archived whole: the counts are then 0
	now := time.Now().UTC()
	arch := dirClean + ".cleared-" + now.Format("20060102T150405Z")
	if _, err := os.Stat(arch); err == nil {
		return 1, fmt.Errorf("archive %s already exists", arch)
	}
	if err := os.Rename(dirClean, arch); err != nil {
		return 1, err
	}
	if err := os.Mkdir(dirClean, 0o755); err != nil {
		os.Rename(arch, dirClean) // put it back: never leave the hero without its vault dir
		return 1, err
	}
	line, _ := json.Marshal(clearLine{At: now.Format(time.RFC3339), Event: "vault-clear", Reason: *reason, Dir: dirClean,
		Archive: arch, Files: len(ents), Records: recs, Items: items})
	fmt.Fprintln(out, string(line))
	if f, err := os.OpenFile(filepath.Join(filepath.Dir(dirClean), "vault-clear.log"), os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644); err == nil {
		fmt.Fprintln(f, string(line))
		f.Close()
	}
	return 0, nil
}
