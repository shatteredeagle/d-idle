# Stand-alone portable folder, slice 1 (Linux launcher)

> status: current (card bundle1, TASK-1407, 2026-11-30). Offline part of slice 1 of [research/standalone-app-2026-11-30.md](research/standalone-app-2026-11-30.md) (user decisions D1 to D10, section 8 phase 1). Code: `cmd/didlebundle`. Tags: V = verified by the unit tests named here, S = secondary (a repo doc, named), U = unverified, needs the game or a clean machine.

## What it is

One Go launcher, `didle`, in a folder the user can move or unpack anywhere:

```
didle                 the launcher (go build -o didle ./cmd/didlebundle)
bin/d2bot             the bot
bin/d2dview           the tap: video and the one control socket d2d allows
d2d/d2d               the fork's engine (GPL; built from a public tag, never in this repo)
licenses/  SOURCE.txt the notices and where each binary's source is (the launcher refuses a folder without them)
data/                 created on first run: settings, saves, logs, watch token (--data or DIDLE_DATA moves it)
```

The user supplies a classic Diablo II 1.14d folder with `--game`; it is read in place, never written, never copied. The launcher does what the bot mode of `deploy/d2d-container/entrypoint.sh` does, without a shell and without a container: start `d2dview`, then `d2bot --backend d2d --managed` (which starts d2d headless as its child, saves and quits it), and serve the dashboard on loopback only.

```
didle --game "/path/to/Diablo II" --name Zapp --class 4    first start (a new hero needs the d2d class index)
didle                                                      later starts: game, name, class, goals come from data/didle.json
didle --check                                              bundle + game folder verdict, starts nothing
didle --dry-run                                            the resolved commands, tokens masked, starts nothing
didle --open                                               also open the dashboard in the default browser (xdg-open)
```

Exit codes: 0 ok, 64 the setup is wrong (one sentence says what to do), 1 a run failed (logs under `data/logs/`).

## Parts and what proves them

| Part | Behaviour | Proof |
|---|---|---|
| Layout (`layout.go`) | each of `bin/d2bot`, `bin/d2dview`, `d2d/d2d` exists, is a file and executable; `licenses/` and `SOURCE.txt` exist; one sentence per fault | V `TestFindLayout` over an in-memory fs |
| Game check (`gamecheck.go`) | the verdicts and rules of `cmd/d2dsetup/check.go` over an `fs.FS` (read-only by construction): four required MPQs case-insensitive, MPQ magic, size floor, D2R and "no LoD" refused, `Patch_D2.mpq` SHA-256 against the one pinned 1.14d hash; a zip unpacked one level down is found | V `TestCheckGame*`; `TestTablesMatchSetup` keeps `gamefiles.json` equal to `cmd/d2dsetup/tables.json` |
| Version policy | `ok` and `unconfirmed` start (a warning prints the fingerprint); `wrong_version` stops unless `--ignore-version` | V `TestRunRefusals` |
| Settings (`settings.go`) | remembered in `data/didle.json`, atomic write; hero name rule; `HasSave` looks in both save places the entrypoint checks (a saved hero is loaded with class -1, never re-created); access `lan` is refused with a sentence | V `TestSettings`, `TestHasSave`, `TestBuildPlanRefusals` |
| Plan (`plan.go`) | four free loopback ports; every listen address is loopback; socket path kept under the `sun_path` limit; d2bot and tap argv and environment as in the container's tester profile; tokens masked in `--dry-run` | V `TestBuildPlan*`, `TestLoopback`, `TestPickPortsDistinct`, `TestRunDir` |
| Supervisor (`supervise.go`) | tap first, then bot; stop order is the bot alone (it saves and quits d2d through the tap), then the tap; kill after the grace (default 45 s); a dying bot or tap stops the other | V `TestRunStopOrder`, `TestRunKillsAfterGrace` (fake clock), `TestRunBotExits`, `TestRunTapDies`, `TestRunStartFailure` |
| Single instance (`lock_unix.go`) | `flock` on `data/didle.lock`, released by the kernel on death | V `TestLock` |
| Real processes (`execrun.go`) | children log to `data/logs/<name>.log` (0600), not the terminal; on Linux they get SIGTERM if the launcher dies (`Pdeathsig`) | V start/signal/wait with `/bin/sh` (`TestExecRunner`); U the Pdeathsig path with a killed launcher |
| End to end | temp bundle + a tiny fake game folder (path with a space and a non-ASCII letter) + fake runner: settings saved, second start needs no arguments, game folder untouched, state file removed on a clean stop | V `TestRunEndToEnd`, `TestRunDryRun` |

Commands: `go vet ./cmd/didlebundle && go test -short -count=1 -p 1 ./cmd/didlebundle`; cross-vet: `GOOS=windows go vet ./cmd/didlebundle`, `GOOS=darwin ...` (they build; the launcher refuses to run there, see below).

## Decisions this slice follows

- D1: bundle with the engine as a child process (through d2bot `--managed`), no embedding. D2: Linux first; `lock_other.go` refuses other systems and `proc_other.go` has no orphan control yet. D4: no download of any kind; a `wrong_version` folder is only explained. D5: the dashboard is the existing local web page; no window shell. D6: `D2BOT_WATCH_ADDR`, the answer route and the tap bind `127.0.0.1` only; the `lan` setting exists as a value and is refused (needs the auth gate of a later slice). D7: no signing.
- The dashboard URL is `http://127.0.0.1:<port>/watch?t=<token>` once d2bot has created `data/watch.token` (the form `d2bot play` prints, S `cmd/d2bot/play.go`); the token is printed to the terminal only, never to a log or `state.json`.
- Ports are picked free at each start (not 8891/8892) and written to `data/state.json` (pid, dashboard, ports) for a tray or viewer; removed on a clean stop.
- Build flexibility: no class literal anywhere. The class is `--class N`, the d2d index of the user's choice, remembered; names and the picker belong to the wizard (`cmd/d2dsetup` tables, `internal/plandata`). Goals default to the tester profile's `campaign:normal_act1` (S entrypoint.sh) and are a setting.

## Not proven (U) and open

- U: nothing here ran the real `d2bot`, `d2dview` or `d2d`; the argv and environment are copied from `entrypoint.sh` and the flag definitions (`cmd/d2bot/d2dbackend.go`, `cmd/d2dview/main.go`, read, not run). The first real run is the slice 2 drill.
- U: `SDL_VIDEODRIVER=dummy SDL_AUDIODRIVER=dummy` is set for the headless engine; the container gets a display some other way and which of the two works for the fork's d2d is not known.
- U: whether d2d writes anything into `--data` (the user's game folder). If it does, the "read only, never written" promise needs a copy or overlay, which would change the layout.
- U: `Patch_D2.mpq` hash list has one entry; other languages or sources may be `wrong_version` (hence `--ignore-version`). `Game.exe` version (`internal/launch/pe.go`, 1.14.3.71) is not used yet as the second proof.
- U: `Pdeathsig` kills nothing if the launcher is SIGKILLed while d2bot is mid-save; d2d's own child of d2bot is covered only through d2bot's SIGTERM handling.
- The socket directory (`$XDG_RUNTIME_DIR` or the temp dir, 0700) is created by the launcher; ownership of a pre-existing directory is not checked (U, a shared `/tmp` risk).

## What slice 2 needs

1. A clean-machine run: unpack on two distro images with no Docker, `--check`, then start with a real game folder, hero in town, 20 minute health run, stop saves (the card's research proof). Needs the fork's d2d binary built for Linux, the four libraries it links, `licenses/` and `SOURCE.txt` (a bundle assembly script and a release tarball, not written yet).
2. The first-run wizard in the launcher (reuse `cmd/d2dsetup` pages and `wizard.env`; today the hero is a flag), install detection, "change game folder later".
3. An RSS watchdog for d2d (no cgroup ceiling without a container) and the clean-shutdown hook for logout and sleep.
4. Decide whether d2bot should stay a separate binary or the launcher should link its start path (the research doc's "one start path, not two"; the container entrypoint would then call `didle`).
5. Windows (Job Object, `LockFileEx`) and macOS later; the opt-in patch download (D4) when `wrong_version` is common.
