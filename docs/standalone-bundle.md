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
didle --game "/path/to/Diablo II" --name Zapp --class Sorceress    first start (a new hero needs a class name; a d2d class number also works)
didle                                                      later starts: game, name, class, goals come from data/didle.json
didle --check                                              bundle + game folder verdict, starts nothing
didle --dry-run                                            the resolved commands, tokens masked, starts nothing
didle --open                                               also open the dashboard in the default browser (xdg-open)
didle --background                                         start with no console window and no browser (what autostart runs); --open adds the browser
didle --console                                            stay attached to this console (no hidden start, also on a Windows double-click)
didle open | autostart on|off|status | notify [list|on|off KIND|all|test]   see "Background start, autostart, notifications" below
didle --version                                            "didle <bundle version> (bot commit <hash>)"; the same string is `version` in --dry-run --json
```

Versioning (V unit tests in `cmd/didlebundle/version_test.go`, `cmd/didlepack`): build didle with `-ldflags "-X main.bundleVersion=V -X main.botCommit=HASH"` (a plain build says `dev` and the commit Go stamped in). `didlepack --version V` (default: `git describe`, else `dev`) writes the same V into SOURCE.txt and VERSION; build with the same value. `data/didle.json` carries `"schema": 1`: a file without it loads as 1, a higher number is refused (exit 64, names the file, says to use the matching didle). On the first start `data/VERSION` records the version line of the bundle that created the data; it is write-once and nothing reads it. Not done (user decisions pending): `--check-update`, any network, self-update, tag naming, release workflow.

Exit codes: 0 ok, 64 the setup is wrong (one sentence says what to do), 1 a run failed (logs under `data/logs/`).

## Parts and what proves them

| Part | Behaviour | Proof |
|---|---|---|
| Layout (`layout.go`) | each of `bin/d2bot`, `bin/d2dview`, `d2d/d2d` exists, is a file and executable; `licenses/` and `SOURCE.txt` exist; one sentence per fault | V `TestFindLayout` over an in-memory fs |
| Game check (`gamecheck.go`) | the verdicts and rules of `cmd/d2dsetup/check.go` over an `fs.FS` (read-only by construction): four required MPQs case-insensitive, MPQ magic, size floor, D2R and "no LoD" refused, `Patch_D2.mpq` SHA-256 against the one pinned 1.14d hash; a zip unpacked one level down is found | V `TestCheckGame*`; `TestTablesMatchSetup` keeps `gamefiles.json` equal to `cmd/d2dsetup/tables.json` |
| Version policy | `ok` and `unconfirmed` start (a warning prints the fingerprint); `wrong_version` stops unless `--ignore-version` | V `TestRunRefusals` |
| Settings (`settings.go`) | remembered in `data/didle.json`, atomic write; hero name rule; `HasSave` looks in `data/save`, where d2d keeps heroes because the plan sets `D2D_USER_DIR=<bundle>/data` on every OS (a saved hero is loaded with class -1, never re-created; a hero only in an old place makes the launcher exit 64 with a move-it message); access is `loopback` (default), `lan` or `tailscale` (section Dashboard access) | V `TestSettings`, `TestHasSave`, `TestBuildPlanRefusals` |
| Plan (`plan.go`) | four free loopback ports; every listen address is loopback; socket path kept under the `sun_path` limit; d2bot and tap argv and environment as in the container's tester profile; tokens masked in `--dry-run` | V `TestBuildPlan*`, `TestLoopback`, `TestPickPortsDistinct`, `TestRunDir` |
| Supervisor (`supervise.go`) | tap first, then bot; stop order is the bot alone (it saves and quits d2d through the tap), then the tap; kill (the child's whole process group) after the grace (default 110 s, see "Stop chain"); a bot killed after the grace makes `Run` fail, so no clean exit is recorded and the run folder stays; a dying bot or tap stops the other | V `TestRunStopOrder`, `TestRunKillsAfterGrace` (fake clock), `TestRunBotExits`, `TestRunTapDies`, `TestRunStartFailure` |
| Single instance (`lock_unix.go`) | `flock` on `data/didle.lock`, released by the kernel on death | V `TestLock` |
| Real processes (`execrun.go`) | children log to `data/logs/<name>.log` (0600), not the terminal, with any `?t=<token>` link replaced by `?t=<token>` placeholder text (`redact.go`); on Linux the BOT gets SIGTERM if the launcher dies (`Pdeathsig`), the tap does not | V start/signal/wait with `/bin/sh` (`TestExecRunner`); V `TestPdeathsigKill9` (real kill -9 of a parent), `TestRedactWriter` |
| End to end | temp bundle + a tiny fake game folder (path with a space and a non-ASCII letter) + fake runner: settings saved, second start needs no arguments, game folder untouched, state file removed on a clean stop | V `TestRunEndToEnd`, `TestRunDryRun` |

Commands: `go vet ./cmd/didlebundle && go test -short -count=1 -p 1 ./cmd/didlebundle`; cross-vet: `GOOS=windows go vet ./cmd/didlebundle`, `GOOS=darwin ...` (they build; the launcher refuses to run there, see below).

## Decisions this slice follows

- D1: bundle with the engine as a child process (through d2bot `--managed`), no embedding. D2: Linux first; `lock_other.go` refuses other systems and `proc_other.go` has no orphan control yet. D4: no download of any kind; a `wrong_version` folder is only explained. D5: the dashboard is the existing local web page; no window shell. D6: `D2BOT_WATCH_ADDR`, the answer route and the tap bind `127.0.0.1` only; superseded by the access setting below: loopback stays the default, `lan` and `tailscale` are opt in behind the token. D7: no signing.
- The dashboard URL is `http://127.0.0.1:<port>/watch?t=<token>` once d2bot has created `data/watch.token` (the form `d2bot play` prints, S `cmd/d2bot/play.go`); the token is printed to the terminal only, never to a log or `state.json`.
- Ports are picked free at each start (not 8891/8892) and written to `data/state.json` for a tray or viewer; removed on a clean stop (schema 2 below).
- Build flexibility: no class literal anywhere. The class is `--class N`, the d2d index of the user's choice, remembered; names and the picker belong to the wizard (`cmd/d2dsetup` tables, `internal/plandata`). Goals default to the tester profile's `campaign:normal_act1` (S entrypoint.sh) and are a setting.

## Engine flags

User decision 2026-12-01: the launcher starts d2d (through `d2bot --d2d-args`, one word) with `--item-verbs --vault-verbs`, so the vault is not inert. Never `--vault-pay` (the sandbox profile keeps it, the bundle does not) and never `--lab-verbs`. `--lockstep` is added in front only for the lab clock. `didle --dry-run --json` shows them in `bot.args`. `TestEntrypointDriftFlags` states the difference from the sandbox explicitly. U: not run live with these flags.

`didle --check` validates the bundle and the game folder only: it needs no `--name` and no `--class` (V `TestRun`, the run test with `--game` alone).

## Not proven (U) and open

- U: nothing here ran the real `d2bot`, `d2dview` or `d2d`; the argv and environment are copied from `entrypoint.sh` and the flag definitions (`cmd/d2bot/d2dbackend.go`, `cmd/d2dview/main.go`, read, not run). The first real run is the slice 2 drill.
- U: `SDL_VIDEODRIVER=dummy SDL_AUDIODRIVER=dummy` is set for the headless engine; the container gets a display some other way and which of the two works for the fork's d2d is not known.
- U: whether d2d writes anything into `--data` (the user's game folder). If it does, the "read only, never written" promise needs a copy or overlay, which would change the layout.
- U: `Patch_D2.mpq` hash list has one entry; other languages or sources may be `wrong_version` (hence `--ignore-version`). `Game.exe` version (`internal/launch/pe.go`) is not used yet as the second proof.
- Orphans (card orphanfix, bug of drill mondrill BUG-1): see "Orphans after a crashed launcher" below. U: a d2d that has to be SIGKILLed by the sweep may lose the moments since its last autosave.
- The socket directory (`$XDG_RUNTIME_DIR` or the temp dir, 0700) is created by the launcher; ownership of a pre-existing directory is not checked (U, a shared `/tmp` risk).

## What slice 2 needs

1. A clean-machine run: unpack on two distro images with no Docker, `--check`, then start with a real game folder, hero in town, 20 minute health run, stop saves (the card's research proof). Needs the fork's d2d binary built for Linux, the four libraries it links, `licenses/` and `SOURCE.txt` (a bundle assembly script and a release tarball, not written yet).
2. The first-run wizard in the launcher (reuse `cmd/d2dsetup` pages and `wizard.env`; today the hero is a flag), install detection, "change game folder later".
3. An RSS watchdog for d2d (no cgroup ceiling without a container) and the clean-shutdown hook for logout and sleep.
4. Decide whether d2bot should stay a separate binary or the launcher should link its start path (the research doc's "one start path, not two"; the container entrypoint would then call `didle`).
5. Windows (Job Object, `LockFileEx`) and macOS later; the opt-in patch download (D4) when `wrong_version` is common.

## Dashboard access (card bundleaccess, decision D6)

Setting `access` in `data/didle.json`: `loopback` (default, also when the key is missing), `lan` or `tailscale`. Set with `--access` (and `--iface NAME` for lan when several private interfaces exist) or the last wizard question; remembered like the other settings. The wizard keeps the current choice on an empty or unknown answer and on a closed input, so it never widens access by accident.

- Only the dashboard (`D2BOT_WATCH_ADDR`) and its answer route move. The tap, the control API and the sockets stay on `127.0.0.1` in every mode (V `TestBuildPlanExposed`).
- `tailscale`: binds the first up interface address in 100.64.0.0/10 (S, Tailscale's documented range; U: no Tailscale was installed to look at). None found: the start stops with a sentence that names Tailscale.
- `lan`: binds the one private IPv4 address (10.x, 172.16 to 31.x, 192.168.x) of an up interface; container and VM bridges (docker, br-, veth, virbr, ...) are skipped unless `--iface` names one. Several candidates: the start stops and lists them. Never `0.0.0.0`, `::`, a public or a link-local address (V `TestResolveBind`, `TestBuildPlanExposed`).
- Auth gate: an exposed start needs a token of at least 32 characters in `data/watch.token`; the launcher creates one (24 random bytes, mode 0600) when missing and refuses a shorter stored one. d2bot reads the same file and compares in constant time (S `internal/watch/serve.go`, `cmd/d2bot/ladder.go` also refuses a non-loopback viewer without a token). The token URL is printed once on the terminal, the masked plan and the logs never hold it (V `TestRunExposed`). A fresh or missing config is loopback and the plan test checks every `*_ADDR` is loopback (V `TestFreshConfigIsLoopback`).
- U: the failure rate limit; the viewer uses `internal/access` limiter code in places but whether the dashboard route applies it was not checked. U: the answer route on the same non-loopback host works from a second device (not run). U: a real start with a tailscale or lan address (no network exposure in tests).

Threat notes. Exposed means anyone who can reach that address and port can try tokens. The page is plain HTTP: on a LAN the token and every request are readable by anyone on the same network segment (shared Wi-Fi, a compromised device), and a link with the token in it that is shared or kept in browser history gives full access, including the bot's controls. `lan` is therefore for a home network you trust; `tailscale` encrypts the path between your own devices and is the advised way to reach the dashboard from a phone. Do not forward the port through a router. To revoke a leaked link, stop the app, delete `data/watch.token`, start again (a new token is made). A reverse proxy with HTTPS is out of scope for this slice.

## Orphans after a crashed launcher (Linux)

`kill -9` of the launcher (or a power loss) leaves its children. Windows has none: the job object (`jobobject.go`, `proc_windows.go`) kills the whole tree when the launcher goes (V drill W6). On Linux:

- The bot gets `Pdeathsig` SIGTERM, so it saves the hero and quits d2d like a normal stop (V a real parent killed with -9, `TestPdeathsigKill9`). SIGKILL would skip the save, so it is not used. The tap gets NO Pdeathsig on purpose: the bot saves and quits d2d through it, and the stop order is bot first (see Supervisor above). The tap and any d2d the bot could not stop are left behind.
- `orphans.go` finds them: a process is ours only when its program is `d2bot`, `d2dview` or `d2d` AND its environment holds `DIDLE_DATA=<this data folder>` (the launcher sets it for every child, d2d inherits it from the bot) AND, before every signal, the scan is repeated and the pid still has the same kernel start time (a reused pid is never signalled). No pid file is needed: the scan identifies the processes by what they are, which also covers d2d (the bot's child, which no launcher record could name). Nothing else is ever touched; macOS has no scan.
- `didle status` with no live launcher but live programs of the data folder says `crashed: ... its processes still run (d2bot 12, d2d 13); didle stop ends them`, exit 5, and `--json` lists them under `orphans` (never signals).
- `didle stop` ends them in the stop order: SIGTERM to the bot (waits `--grace`), then d2d, then the tap (5 s each), SIGKILL for what is left; exit 0, or 1 naming the pids that survive.
- A start takes the data-folder lock first (so no launcher lives), then does the same sweep before anything is spawned; if a process survives the start is refused with its pid. Two bots on one save cannot happen.

Logs and the token: the login link is printed to a terminal only. When the launcher's stdout is a file (the `--background` log `data/logs/didle.log`, autostart) it prints `open: run didle open for the login link` instead; the child logs go through a line filter that turns `?t=<token>` into a placeholder (d2bot prints the link once when it makes the token file). `state.json`, `last-exit.json` and `status --json` never held it (tests grep all of them). The per-run socket folder (`$XDG_RUNTIME_DIR/didle-<hash>` or the temp dir) is removed at a clean exit; after a crash it stays, the next run reuses it.

## Status and stop (card didlestatus, slice 1 of docs/research/tray-monitoring-plan-2026-12-02.md)

No tray (a later, optional slice). Two subcommands read the data folder only; neither needs the dashboard token and neither prints it (a test greps the output of both for the token).

- `didle status [--json]` (`--data DIR` is accepted before or after the word, also for `stop` and `open`). One line: `didle: running (pid 123, 0.2.0, up 1h2m0s)`, plus the dashboard address without token and, after a crash, the reason and the log folder. Exit codes: 0 running (also needs-attention, update-ready, game), 3 starting, stopping or not answering, 4 not running, 5 crashed (stale `state.json` with a dead pid, or `last-exit.json` with code other than 0), 64 wrong usage. It never creates the data folder.
- `didle stop` asks the running launcher for the normal ordered stop (the bot saves and quits d2d through the tap, then the tap ends; kill after `--grace`) and waits for the launcher to go, up to the grace plus 15 s. 0 stopped, 4 nothing was running (a stale file counts as not running), 1 it did not stop in time or the launcher is a schema 1 one (press Ctrl+C there). Mechanism: it writes `data/stop.request` (0600, in the owner-only data folder; on Windows the data folder is owner-only by ACL); the launcher checks for it every second, removes it and cancels its run context, which is the same path as Ctrl+C. A request file left from before a start is deleted at start. This works on Windows without a console, which is the point. Deviation from the plan, which proposed a control socket: a file needs no new listener or server code and is read by the same loop that writes the heartbeat; the socket can still come later for `restart`.

`data/state.json` schema 2 (additive; schema 1 had `pid`, `dashboard`, `ports`, `started`, which keep their names; a file without `schema` is read as 1):

| Key | Meaning |
|---|---|
| `schema` | 2 |
| `state` | `starting` (until d2bot has created `watch.token`; existence only, the file is never read), `running`, `stopping` (a stop request arrived; never goes back) |
| `pid`, `dashboard`, `ports`, `started` | as before; `dashboard` has no token |
| `updated` | heartbeat, RFC 3339 UTC, rewritten every 5 s and on each state change |
| `version`, `data`, `game` | bundle version, absolute data folder, game folder verdict (`ok`, ...) |
| `hero`, `attention`, `update` | filled by the launcher's dashboard probe (slice didlebg, below): `hero` is `death` or `recovery` (the other values stay reserved), `attention` the number of open needs-you rows, `update` is `ready` while a verified update is staged; omitted when empty |

Reader rule: a state file whose pid is dead is a crash (a clean stop removes the file); a live pid with `updated` older than 30 s is `unresponsive`; a schema 1 file has no heartbeat and counts as running while its pid lives. Levels in `status --json` (`level`): `stopped`, `starting`, `running`, `game`, `needs-attention`, `update-ready`, `unresponsive`, `stopping`, `crashed`; other keys: `schema` (1), `running`, `summary`, `pid`, `version`, `dashboard`, `ports`, `started`, `uptime_sec`, `heartbeat_age_sec`, `game`, `reason`, `last_exit`, `log_dir`, `state_schema`.

`data/last-exit.json` (schema 1, 0600): `{schema, time, code, reason, pid, version, logs}`, written on every exit that got past the lock, before `state.json` is removed; deleted at the next start. `reason` is the sentence the launcher prints, or `stopped by didle stop`, `stopped by Ctrl+C or a termination signal`, `the bot exited cleanly`. A kill -9 or a power cut leaves no `last-exit.json`; status then reports the stale state file.

Proof: V `status_test.go` (classify table over every level, schema 1 and future schema readers, round trip, token never in output, stop order bot then tap, crash reason, stale file, schema 1 stop refusal, stop timeout, heartbeat with a fake clock, second start refused and the first one's files untouched, 8 racers for the lock), run with `-race`; `GOOS=windows go vet` and `GOOS=darwin go vet` build. U on a real machine: pid liveness on Windows (`OpenProcess`, never run), `stop` through a launcher started without a console, `kill -9` then `status` on a real Linux box (drill checklist in the card result).

## Background start, autostart, notifications (card didlebg, slice 2 of the same plan)

User decisions 2026-12-02: a double-click on `didle.exe` runs with no console window and opens the dashboard; autostart is opt-in and per user (no admin, no service); crash and update-ready notifications are on by default, every other alert is an option.

- **Hidden start.** `didle.exe` stays a console-subsystem program (the plan's section 3.1: a `windowsgui` build would lose the console the clean stop needs, so option D was rejected). `didle --background`, and a double-click, make the launcher run itself again as a hidden child with `--console`: Windows `CREATE_NO_WINDOW | CREATE_NEW_PROCESS_GROUP` (a console without a window, so the CTRL_BREAK stop of the children still has a console; U until the drill, fallback `conhost.exe --headless`, V in drill 2), Linux a new session with the output in `data/logs/didle.log`. The starting process waits up to 20 s for the child's `state.json`, prints one line and exits; the child is the launcher from then on. A double-click is recognised as "the only process on its console" (`GetConsoleProcessList` = 1; started from a shell it is 2 or more). It hides only when the game folder and hero are remembered (the first-run questions need the console), never with `--console`, `--check` or `--dry-run`; `--background` without a remembered hero is refused. A second double-click while one runs only opens the dashboard. `didle stop` and `stop.request` need no console, Ctrl+C in a `--console` start works as before.
- **`didle open`** opens the dashboard in the default browser with the token in the address (as `--open` does; it is in the browser history). It prints no token; `didle status` never does.
- **`didle autostart on|off|status`.** Windows: one value `didle` in `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` through `reg.exe`, command `"<exe>" --background`, refused when longer than 260 characters; `StartupApproved\Run` is only read, so a user who switched the entry off in Task Manager is reported as such and never overridden. Linux: `$XDG_CONFIG_HOME` (default `~/.config`) `/autostart/didle.desktop` with `Exec`, `TryExec`, `Terminal=false`; `Hidden=true` reads as switched off; `status` says when the entry starts another copy of didle. A custom `--data` is kept in the command. macOS is refused (exit 64). A login start never opens a browser. No systemd unit in this slice.
- **Notifications** (`notify.go`): Linux runs `notify-send` when it is on the PATH and skips silently otherwise; Windows starts a hidden `powershell.exe` that shows a balloon tip from a notification-area icon (text in environment variables, never in the script). The process is started and reaped in the background, so nothing waits for it. The same kind and key is shown once per 6 h, at most 5 per 10 minutes. Kinds (`didle notify list`): `crash`, `update-ready`, `hero-died` and `needs-attention` on by default (user decision 2026-12-03); `game-files` off. `vault-full` was dropped the same day (nothing could send it; an old `didle.json` that names it is accepted and ignored). They are set with `didle notify on|off KIND|all` (writes the `notify` object of `data/didle.json`: `{"off": false, "events": {"hero-died": true}}`; additive to schema 1; applied at the next start) or by hand. A new kind is one row in `NoticeKinds`. `didle notify test` sends one.
- **Event sources.** `crash`: the launcher's own non-zero exit (the `last-exit.json` reason) and, at the next start, a stale `state.json` whose pid is dead (a kill, a power loss). `update-ready`: a verified staged update (`didleupdate.ReadReady`), polled. `game-files`: the folder check at start (missing files or not 1.14d). `hero-died` and `needs-attention`: a poller of the launcher reads `GET /api/glance` on its own dashboard every 15 s with the token as a Bearer header (V by reading `internal/watch/glance.go`: `sentence.word` is `Dead` or `Recovering`, `needs[]` lists the questions and tasks). A dashboard that does not answer yet is silent.
- **Gaps (no change outside this card).** `vault-full` and boss-ready: the dashboard API exposes no stash-full or boss-ready event, so neither is offered. A second death while still dead and a death count are not visible in `/api/glance`. A setup failure of a hidden start (no `last-exit.json`, the lock refused) shows only in `data/logs/didle.log`, except the `game-files` notice.
- **Proof.** V offline: `notify_test.go`, `autostart_test.go` (a temp HOME and a fake `runKey` registry; `reg.exe` argument lists and output parsing), `background_test.go` (argv of the hidden copy, selection rules through `run`), `monitor_test.go` (a fake dashboard), `GOOS=windows` and `darwin` vet. U until a desktop drill: the Windows hidden console and its clean stop, the balloon, the real Run key and Task Manager's Startup tab, `GetConsoleProcessList` on a real double-click, `notify-send` on KDE and GNOME.


## Stop chain, liveness and the sweep (card supfix, security review F4, F6, F7)

- **Stop chain (F6).** Innermost first: the bot's own shutdown worst case `bot.ShutdownWorstCase` (50 s, V `internal/bot/shutdown.go`) < the d2bot supervisor's wait for its worker `SupervisorWait` (100 s, V `cmd/d2bot/supervise.go`; `TestStopChain` reads that literal and fails when the two drift) < the launcher grace `DefaultGrace` (110 s = `SupervisorWait` + 10 s) < what `didle stop` waits (`DefaultGrace` + 15 s). Earlier the launcher gave up at 45 s, killed the supervisor alone and reported a clean stop while the worker and d2d still ran. Now a kill after the grace takes the child's whole process group (Linux; V `TestKillTreeEndsGroup`), `Run` returns `errNotStopped`, the launcher records a failed exit and keeps the run folder, and `didle stop` says "stopped" only when the launcher is gone AND the orphan scan finds none of its programs (V `TestStopDoesNotClaimStoppedWithSurvivors`). U: Windows kills the tree through the job object, not exercised here; a worker that started its own session (setsid) escapes the group kill and is then found by the sweep.
- **Liveness (F4).** The single-instance lock decides whether a launcher exists, the pid only then (`lockprobe.go`: a non-blocking try of `data/didle.lock`, never creating it; a lock that cannot be probed counts as held). A `state.json` whose pid was reused by another program, with a free lock, reads as crashed ("no launcher holds the data lock") and no longer blocks `--background`, autostart or a double-click (V `TestStartBackgroundReusedPidStartsAnyway`). U: the Windows probe (share mode 0 open) was not run on Windows.
- **Sweep identity (F7).** Besides the program name and `DIDLE_DATA=<data>`, the process's resolved `/proc/<pid>/exe` must lie inside the bundle folder (the folder of the launcher, resolved through symlinks, so `.upd/prev-*` still counts). A same-named program elsewhere, or a bundle entry that is a symlink to a foreign file, is left alone (V `TestRealScanAndSweep`, `TestInsideRoot`). The proposal to mark children with a variable the user never sets is not done (card list).

## Notifications by default, browser notices, tray icon, hidden Windows start (card notiftray, 2026-12-03)

User decisions 2026-12-03 (ux review I8, I13, R5).

- **Launcher notices.** `hero-died` and `needs-attention` are on by default next to `crash` and `update-ready`; `didle notify off hero-died` or `didle notify off all` silences them.
- **Browser notices from the open dashboard tab** (`internal/watch/web/notify-tab.js`, started by `nav.js` on every page): "the hero died" and "the hero needs you" (a new question or task in `/api/glance`), shown only while the tab is hidden and only once the browser has granted permission. Dashboard Settings > Alerts has two switches ("Tell me when the hero dies", "...needs me"; on unless stored `0` under `d2lod.notify.died` / `d2lod.notify.needs`, per device) next to the permission button. A browser asks for permission only from a click, so after the first hour the dashboard has been open (first visit stamped under `d2lod.notify.first`) one question is shown once: "Tell me when the hero needs you?" Yes asks the browser, No is remembered. There is no background push; the tab must stay open. The launcher's notices (above) work without any tab.
- **Tray icon (Windows).** `didle tray run` is a hidden helper of the same exe that the launcher starts when it runs on Windows (`tray.go`, `tray_windows.go`): one notification-area icon through `Shell_NotifyIconW` with the standard library only (stock system icons: running, needs you / unresponsive, crashed, idle), a tooltip with the status line, a menu (headline, Open the dashboard, Open the logs folder, Stop d.idle (saves first), Hide this icon). It only reads the status files and writes the stop request, so a fault in it cannot reach the bot, and it ends by itself two polls after the launcher is gone. Opt out: `didle tray off` (`"tray": false` in `didle.json`) or `DIDLE_NO_TRAY=1`; `didle tray status` says which. Windows may keep a new icon under the `^` overflow arrow until the user drags it out. Limits: **Linux has no tray** (its StatusNotifierItem protocol needs D-Bus, which the standard library does not speak; a D-Bus library would need a `go.mod` change); there the notices, `didle status` and the dashboard are the controls. macOS is not covered. U: the Windows code is cross-compiled and its menu and state logic is unit-tested, but it was never run on Windows.
- **Hidden start after the first run (Windows, I8).** Once a game folder and hero are remembered, a start from any console (not only a double-click) re-runs itself hidden and opens the dashboard; closing the console window no longer touches the bot. The first run in a console answers the questions, saves them, then carries on hidden. `--console` stays attached (for debugging); `didle stop`, `status` and `open` are unchanged. Linux terminal starts stay attached.
- **Windows checks on a real PC (not done):** (1) first run in cmd.exe: answer the questions, the console returns, the browser opens, `didle status` says running; (2) second `didle.exe` from a new cmd.exe: no window stays, close that console, `didle status` still running; (3) the tray icon shows (check under `^`), tooltip reads the status, right-click shows the menu, Open dashboard opens the browser, Open the logs folder opens Explorer, Stop d.idle saves the hero and the icon disappears within about 4 s, Hide this icon removes only the icon; (4) kill `didle.exe` in Task Manager: the icon goes away within about 4 s; (5) `didle tray off`, restart: no icon; (6) a death in game raises a Windows notice with no browser tab open; (7) with the dashboard open in a hidden tab and permission granted, a death and a new question raise browser notices; after an hour the one-time question appears once; (8) `didle --console` stays attached and Ctrl+C stops it.
