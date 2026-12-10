# Stand-alone bundle: adversarial security review (2026-12-03)

> status: current. Review of `origin/main` at `4df5b675a`. Read-only: no product code was changed, no game was run. Card: fablerev1.

Scope: (1) self-update and signing (`internal/didleupdate`, the update path of `cmd/didlebundle`, `.github/workflows/didle-release.yml`, `release/`), (2) the orphan sweep and process supervision of `cmd/didlebundle`, (3) dashboard token handling, status output, state files, notifications and `didle autostart`.

Tags. CONFIRMED: reproduced by a run, or the code path is unconditional and quoted. PLAUSIBLE: the code allows it but a precondition (platform, timing, configuration) was not exercised. Evidence marks: V (read in the repo or run here), S (read elsewhere), U (not checked). Severity is `important` or `nit`.

How the reproductions were run: throwaway `_test.go` files in the worktree, `go test -p 1 -count=1 -run TestZZReview -v` on the two packages, then deleted (nothing of them is committed). The live check used only the public release feed and public release assets.

## Ranked findings

| # | Area | Sev | Tag | One line |
|---|---|---|---|---|
| 1 | update | important | CONFIRMED | No client can update to the one published release: the feed check fails on the rc channel and finds nothing on stable |
| 2 | update | important | CONFIRMED | The published archives have a `didle-<version>/` top folder that the extractor refuses, so staging fails even once #1 is fixed |
| 3 | update | important | CONFIRMED | A release candidate can never move to the next rc or to its own stable release (same version, "not newer") |
| 4 | status | important | CONFIRMED | A stale `state.json` whose pid was reused makes `--background`, a Windows double-click and autostart say "already running" and start nothing |
| 5 | update | important | CONFIRMED (code), U on Windows | Windows: with a custom data folder the swap helper locks, backs up and records in `<bundle>/data`; a staged update then blocks every start |
| 6 | supervision | important | CONFIRMED (constants), consequence PLAUSIBLE | The launcher's stop grace (45 s) is below the bot's own worst case (50 s) and the bot supervisor's wait (100 s); the kill reaches only the supervisor |
| 7 | orphans | important | CONFIRMED (code) | The sweep's identity is program base name plus `DIDLE_DATA`, a variable the user may export; an unrelated `d2d` in that shell is ended |
| 8 | release | important | PLAUSIBLE | The sign job runs tag-controlled code with the shared signing key; the summary "the approver signed off on" is produced after approval |
| 9 | token | important on shared machines, else nit | CONFIRMED (code) | The permanent dashboard token is passed in the argv of `xdg-open` / `rundll32` and copied to `.upd/data-backup-*` outside the protected data folder |
| 10 | update | nit | CONFIRMED (code) | No freshness: `issued` is never compared, so a holder of the release feed can freeze clients or replay an older signed release that a newer one revokes |
| 11 | update | nit | CONFIRMED (code) | 10 minute total HTTP timeout and no resume: the 230 MB Linux archive needs about 3.1 Mbit/s sustained or the update can never complete |
| 12 | update | nit | PLAUSIBLE | Staging has no lock and `wipeStage` removes `new` before `READY.json`; two stagers or a start during `--update` can leave READY over a partial tree |
| 13 | supervision | nit | CONFIRMED (code) | SIGHUP (closing the terminal) is not handled: the launcher dies at once, the stop goes through Pdeathsig, the tap and the run folder stay, the next start reports a crash |
| 14 | supervision | nit | PLAUSIBLE | A bot that exits non-zero ends the launcher without ending `d2d`; the hero keeps standing in a real-time game until the next start sweeps |
| 15 | orphans | nit | CONFIRMED (code) | `DIDLE_DATA` is compared as a string; two spellings of one folder (symlink) hide the orphans and allow a second engine on the same save |
| 16 | orphans | nit | CONFIRMED (code) | `didle stop` and `didle status` decide "no launcher" from `state.json`, not from the lock; a live launcher without a state file gets its children ended |
| 17 | runtime dir | nit (important on shared Linux) | CONFIRMED (code) | Without `XDG_RUNTIME_DIR` the sockets go to `/tmp/didle-<uid>/...` with no ownership or symlink check |
| 18 | autostart | nit | CONFIRMED (code) | Desktop entry: `TryExec` is written raw and a newline in the path is not escaped; Windows Run value: a quoted argument ending in a backslash is mis-parsed; `autostart off` relies on English `reg.exe` text |
| 19 | token | nit | CONFIRMED (code) | Redaction covers only `?t=` / `&t=`; `?token=` (also accepted by the gate) and bearer headers are not covered; the probe uses the default HTTP client (proxy from the environment) in lan mode |
| 20 | update | nit | CONFIRMED (code) | One key for both update lines with no domain separation in the signature; safety rests on the two strict parsers staying disjoint |

What held up under attack is listed at the end.

---

## 1. Self-update and signing

### F1. The published release is rejected by every client (important, CONFIRMED live)

- The only release in the public feed is `didle-v0.1.3`, marked prerelease, with a manifest `channel: "rc"` (V: release list and `MANIFEST.json` fetched 2026-12-03 03:13 UTC).
- `internal/didleupdate/fetch.go:311-320` (`matchesTag`) demands that an rc manifest sits on a tag with an `-rcN` suffix. `.github/workflows/didle-release.yml:51-54` accepts only `didle-vX.Y.Z` and takes the channel from `release/release.json`, so the workflow cannot produce a tag the client accepts for an rc.
- Reproduction (V): `(&Client{}).Check(ctx, "", "rc")` against the real feed returns `manifest channel "rc" does not match release tag didle-v0.1.3`; with channel `stable` it returns `no matching release found` (`pick`, fetch.go:219-238, skips prereleases). The signature itself verifies: the error comes after `Verify`.
- Failure scenario: a 0.1.2 tester sets `update_channel: rc` and runs `didle --update`: "update check failed". A stable user is told 0.1.2 "is the newest you can have". A security fix shipped through this line reaches nobody.
- Also: `Check` looks only at the single newest eligible tag (fetch.go:282). One bad newest release hides every older good one.
- Recommend: decide one rule and test it end to end. Either the workflow accepts `didle-vX.Y.Z-rcN` tags (and `release.json` carries the rc number), or `matchesTag` takes the channel from the signed manifest and the prerelease flag only. Add a CI step that runs the built `didle --update --check` logic against the draft's own assets (a local httptest feed built from `didle-out/`). On a failed newest release, fall back to the next eligible tag.

### F2. The extractor refuses the real archive layout (important, CONFIRMED)

- `cmd/didlepack/main.go:70` packs under `didle-<version>/`; the published tar starts with `didle-0.1.3/SOURCE.txt`, `didle-0.1.3/VERSION`, `didle-0.1.3/bin/` (V: first 400 kB of the release asset listed with tar).
- `internal/didleupdate/extract.go:95-101` allows only `didle`, `didle.exe`, `bin`, `d2d`, `licenses`, `SOURCE.txt`, `VERSION` as the first path segment. Reproduction (V): `cleanName("didle-0.1.3/SOURCE.txt", DefaultLimits)` returns `archive refused: ... top-level name not in the program item list`.
- Failure scenario: after F1 is fixed the 230 MB download completes, hash and size pass, and staging fails with "archive refused". The unit tests build wrapper-less archives, so they pass.
- Recommend: strip exactly one leading segment when it equals `didle-<manifest version>` (and refuse any other wrapper), or have the workflow publish wrapper-less update archives. Add a test that feeds `didlepack` output to `Stage`.

### F3. rc to rc and rc to stable are "not newer" (important, CONFIRMED)

- An rc manifest carries the base version (fetch.go:183-185 comment; `checkVersionFile` in stage.go:126 forces `VERSION` to equal it). `admit.go:46` refuses `m.Version <= installed`.
- Reproduction (V): installed 1.2.0 (from rc1), offered stable 1.2.0 seq 9: `not newer than the installed version: 1.2.0, installed 1.2.0`. Same for rc2.
- Failure scenario: every rc tester stays on rc1 until 1.2.1 exists, with a build that calls itself 1.2.0. If rc1 had the bug the stable fixed, they are told they are up to date.
- Recommend: order by `(version, seq)`: admit an equal version when `m.Seq` is above the installed seq (record the installed seq in `data/update/state.json` at apply, which already happens) and the channel moves rc to rc or rc to stable.

### F5. Windows with a custom data folder: the helper works on the wrong folder and a staged update blocks every start (important, CONFIRMED by code, U on Windows)

- On Windows the swap is always delegated (`swap_fs.go:43`, `Caps.RenameRunning` false). `cmd/didlebundle/update.go:436` passes only `--swap-from <bundle>`; `helperMain` (update.go:463) sets `data := <bundle>/data` and ignores `--data` and `DIDLE_DATA`.
- Consequences when the data folder is elsewhere: the lock is taken on `<bundle>\data\didle.lock`; if that folder does not exist `CreateFile` fails 40 times and the helper gives up after 20 s (update.go:467-476). `READY.json` stays, so the next start delegates again and returns `exitOK` after printing "start didle again in a few seconds" (update.go:299-300). didle cannot start until `didle --clean-update`.
- When `<bundle>\data` does exist: the anti-rollback floor is written to the wrong `update/state.json` and never advances for the real data folder.
- Independent of the OS: `backupData` (`internal/didleupdate/swap.go:390-411`) copies from `<bundle>/data`. With a custom data folder the "data safety copy first" is silently empty on Linux too.
- Related: after a delegated swap nothing restarts the launcher (Linux restarts itself, update.go:305-310). A login autostart (`--background`) that finds a staged update ends with nothing running and the message in `logs/didle.log`.
- Recommend: pass the resolved data folder to the helper and to `didleupdate.Apply` (an `Options.Data` field); let the helper start the new launcher with the original arguments when it was asked to; if delegation happened twice for the same READY, drop READY and start the old version.

### F8. Release workflow: the key is exposed to tag-controlled code (important, PLAUSIBLE)

- The `sign` job checks out `refs/tags/<tag>` and runs `go run ./release/didlesign sign` from that checkout with `D2SIGN_PRIVATE_KEY` in the environment (`.github/workflows/didle-release.yml:256-279`). Whoever can push a `didle-v*` tag chooses the code that sees the key. The only gate is the reviewer of environment `app-release`; the workflow header itself warns that a missing environment is created without reviewers.
- Nothing checks that the tag commit is on `main`. The tag is resolved again in `sign` (line 258) after `build` resolved it (line 60): a tag moved between the two jobs changes the signing code after the build summary was read.
- The step named "Review summary (what the approver signed off on)" (lines 268-272) runs inside the gated job, so it is printed after the approval. Before approving, the reviewer sees only `SHA256SUMS` in the build job's summary (line 232-237); seq, channel, min_updatable_from and the revoke block are in the build log only.
- The key is the container updater's key (`internal/didleupdate/keys.go:19-21`), so a leak breaks both lines.
- The workflow passes no `-revoke` / `-revoke-below` (lines 209-214); `cmd/didlemanifest` has the flags, `release/release.json` has no field. A revocation cannot be issued through CI today.
- Recommend: in `build`, fail unless `git merge-base --is-ancestor <tag commit> origin/main`; pass the resolved commit SHA as a job output and check out that SHA in `sign`; build `didlesign` in `build` from `main` or run it from a pinned commit; move the manifest summary into the build job's step summary; restrict the environment to protected `didle-v*` tags; add `revoke` fields to `release.json`.

### F10. No freshness; replay of an older signed release (nit, CONFIRMED by code)

- `manifest.go:155` checks only that `issued` parses. Nothing compares it with the clock or with the last seen manifest.
- What a stolen release feed (repository write, or the CDN) can do without the key: (a) freeze: delete or hide newer releases, clients say "up to date" for ever; (b) replay: re-publish an older genuine release N under its own tag. `matchesTag` and the hash pass because manifest, tag and archive are the originals. A client below N installs N even if N+1 revoked it, because the revoke list lives only inside the newer manifest the attacker withholds. It cannot go below the installed version (`admit.go:46`) or the recorded floor (`admit.go:37`).
- What it cannot do: run new code, change an archive (size and SHA-256 are in the signed manifest, `fetch.go:363-397`), or cross to another host (`permitted`, fetch.go:87-95, also applied to redirects).
- Recommend: accept as a documented limit, or add `expires` to the manifest and warn when the newest verified manifest is past it; persist the highest seq ever SEEN (not only applied) in `state.json` so a later replay of a lower seq is refused.

### F11. Total timeout, no resume (nit, CONFIRMED by code)

`fetch.go:100`: `http.Client{Timeout: 10 * time.Minute}` covers the whole body. The Linux asset is 230,839,967 bytes (V, release asset list): below about 3.1 Mbit/s the download is cut, the `.part` file is deleted (fetch.go:383-386) and the next try starts at zero. `MaxAssetSize` (600 MB) would need 8 Mbit/s. Recommend a header timeout plus an idle (no bytes for N seconds) timeout, and keep the `.part` for a `Range` resume checked by the final hash.

### F12. Staging is not locked (nit, PLAUSIBLE)

- `Stage` is called without the data lock by `didle --update` (update.go:171-184) and by the dashboard adapter (`adapter.go:211-238`). `wipeStage` (stage.go:168-182) removes `.upd/new` first and `READY.json` second.
- Scenarios: (a) a kill between the two removals leaves READY without `new`; every start then prints "the update to ... failed and was rolled back" (Apply fails before the journal, update.go:273) until the next `--update`. (b) `didle --update` is extracting while a normal start runs `WipeIncomplete` (update.go:260): the tree under the extractor is deleted; files extracted after that point are recreated, and if `VERSION` and the three programs come later in the archive the stage validates and READY is written over a partial tree. The self-test checks the same few files (`layout.go:47-65`), so the swap commits a bundle with missing libraries. `didle --rollback` recovers.
- Nothing re-checks the staged tree at apply time; `READY.manifest_sha256` is written (and computed from re-marshalled bytes, not the signed bytes, update.go:176-181) but never read.
- Recommend: an `.upd/stage.lock` held by any stager and by `applyLocked`; remove READY first; write a file list with hashes into READY at stage time and check it in `Apply`.

### F20. One key, no domain separation (nit, CONFIRMED by code)

`selfupdate.Sign` signs the raw document bytes (`internal/selfupdate/manifest.go:400-402`). A container manifest (schema 1), a container revocation list and a portable manifest are all signed by the same key. Today no document of one kind parses as another (strict decoders, `schema`/`kind` checks, manifest.go:143-148). Recommend keeping a test that feeds each signed document type to the other parsers, so a future optional field cannot open a cross-protocol replay.

### Smaller notes (update)

- `fetch.go:259`: `per_page=30` and one page. The repository hosts other release lines; once 30 newer non-`didle-v` releases exist the client reports "no release found" (PLAUSIBLE, one release exists today).
- `update.go:432-440`: the Windows helper is copied to a predictable `%TEMP%\didle-swap-<pid>.exe` and never deleted.
- `update.go:316-328`: after an applied update the old launcher waits in `c.Run()` and ignores SIGTERM (it is caught by `NotifyContext` and nobody reads the context): `kill <old pid>` or a service manager's stop does nothing; the new launcher is not in its own process group and has no Pdeathsig.
- `extract.go:40-52`: `CONIN$`, `CONOUT$` and `COM0`/`LPT0` are not in the reserved list. Archives are hash-bound to a signed manifest, so this is hardening only.

## 2. Orphan sweep and supervision

### F6. Stop grace chain is inverted (important; constants CONFIRMED, consequence PLAUSIBLE)

- `cmd/didlebundle/supervise.go:25`: `DefaultGrace = 45 s`. `internal/bot/shutdown.go:9-16`: `ShutdownWorstCase` = 10+2+30+2+2+4 = 50 s. With `D2BOT_SUPERVISE=1` (`plan.go:177`) the launcher's child is the d2bot supervisor, which gives its worker 100 s (`cmd/d2bot/supervise.go:242`). `internal/fleet/bot.go:77` states the rule the bundle breaks: every outer grace is above `bot.ShutdownWorstCase`.
- At 45 s `stop` calls `Kill` on the supervisor pid only (`supervise.go:107`; the child has its own process group, `proc_linux.go:18`, but the kill is not sent to the group). The worker lives on, then the tap is killed at once (`HardStop`), and the save-and-quit goes THROUGH the tap. `Run` returns nil, `finish(exitOK, ...)` removes the run folder with the sockets (`main.go:443-445`, comment "every child is gone by now") and records a clean exit.
- Failure scenario: slow disk or a hero far from town, `didle stop`. After 45 s the launcher reports "stopped" while the worker d2bot and d2d still run without a tap and without sockets; `didle status` then says "crashed: ... its processes still run". The save in flight may or may not have completed.
- Recommend: default grace above the supervisor's wait (or derive it: `bot.ShutdownWorstCase` plus margin, and make the supervisor's wait a shared constant); on timeout signal the process group (`kill(-pgid)`); stop the tap only after the bot's whole group is gone; keep the run folder when anything was killed.

### F7. Sweep can end a process that is not ours (important, CONFIRMED by code)

- Identity (`orphans_linux.go:27-58`): base name of `/proc/<pid>/exe` is `d2bot`, `d2dview` or `d2d`, and the environment holds `DIDLE_DATA=<data folder>`. The full exe path is not compared with the bundle.
- `DIDLE_DATA` is also the user-facing setting (`main.go:138`). A user who exports it in a shell profile gives it to every process of the session. The engine is an open-source program people run by hand; the lab's own tools are named `d2bot` and `d2d` too.
- Failure scenario: `export DIDLE_DATA=$HOME/didle-data` in the profile; the user plays the engine by hand (`d2d`) or runs another checkout's `d2bot`. Starting didle (`main.go:379`) or `didle stop` (`status.go:291-300`) sends that process SIGTERM and after 5 s SIGKILL (`orphans.go:65`). `TestRealScanAndSweep` shows the rule: a renamed unrelated binary with the variable set is matched.
- Pid reuse: the start time is re-checked before SIGKILL (`orphans.go:102-105`) and the scan is repeated before every signal, which is sound. The remaining window (three separate reads of `/proc/<pid>`, then `kill` by number) is microseconds; `pidfd_open` plus `pidfd_send_signal` would close it.
- Symlinked or wrapped programs: `/proc/<pid>/exe` is the resolved file, so a renamed engine binary or a wrapper script is a false negative, not a false positive.
- Recommend: mark children with a variable the user never sets (for example `DIDLE_RUN=<random id>` written to `state.json`, or `DIDLE_LAUNCHER_PID`), and require the exe path to be inside the bundle folder or its `.upd/prev-*` (the launcher knows `l.Root`).

### F13. SIGHUP is a crash (nit, CONFIRMED by code)

`main.go:127` handles SIGINT and SIGTERM only. Closing the terminal or an SSH drop kills the launcher by default action. The bot is told by Pdeathsig and saves through the tap (good), but the tap, `state.json` and the run folder stay, the next start sends "d.idle stopped unexpectedly" and sweeps the tap. Recommend adding SIGHUP to the handled set.

### F14. A dead bot leaves d2d running (nit, PLAUSIBLE)

`supervise.go:86-91`: when the bot's process ends, the tap is stopped and `Run` returns; nothing ends `d2d`. The engine is started by the worker without Pdeathsig (`internal/d2dinput/lifecycle.go:134`), so a worker killed hard (out of memory) leaves it; if the supervisor then gives up, the launcher exits with the engine still running in real time with nobody at the controls. It is found only at the next start, stop or status. Recommend: run the sweep (bot already gone, so engine then tap) in `finish` when the exit was not clean, and set Pdeathsig on the engine in the bundle's managed mode.

### F15. Path spelling (nit, CONFIRMED by code)

`main.go:203` makes `--data` absolute but does not resolve symlinks; the scan compares strings (`orphans_linux.go:27`). A crashed launcher started through a symlinked path leaves orphans that a start through the real path does not see, while the lock (same inode) is free: two engines on one save, the case the sweep exists for. Recommend `filepath.EvalSymlinks` on the data folder once, before it is used for the lock, the environment and the scan.

### F16. Orphan decisions do not use the lock (nit, CONFIRMED by code)

`status.go:181-199` scans whenever `state.json` says "not running". The file is written best effort (`state.go:125`, errors dropped): on a full disk, or after someone deleted it, a live launcher has children and no state file, and `didle stop` runs the orphan sweep on them (bot first with grace, then SIGKILL of the engine after 5 s) while the launcher is alive. Recommend: try the data lock; if it is held, a launcher runs and nothing is an orphan.

### Killing d2d and data loss (U)

- Sweep order is right: bot first with the full grace, engine second, tap last (`orphans.go:40`).
- A lone engine gets SIGTERM and 5 s. The engine fork sets a quit flag on the first SIGTERM and calls `_exit` on the second (S: `apps/d2d/main.cpp` in a lab checkout of the fork, not pinned to the shipped tag). Whether the quit path writes the hero, and whether the save file is replaced atomically, was not checked (U). If the quit path saves, 5 s can be short on a slow disk; if it does not, everything since the last autosave is lost by design.
- Recommend: for a lone engine with a live tap, ask for save-and-quit through the tap's control socket first; raise the engine's wait to the bot's `LeaveTimeout`; record in the fork doc whether SIGTERM saves.

### Windows (U, read only)

- Job object, kill on close (`proc_windows.go:49-67`): launcher death ends bot, tap and engine at once with no save. That is the documented trade.
- `afterStart` (`proc_windows.go:71-85`) assigns after the child runs: a launcher killed between start and assign leaves a child outside the job, and Windows has no scan (`orphans_other.go`), so the next start can run a second engine on the save. A failed assign is logged in the child's log only.
- `terminateProc` (`proc_windows.go:90-98`) falls back to an immediate kill when CTRL_BREAK cannot be sent; whether a `CREATE_NO_WINDOW` launcher can send it is marked U in `background_windows.go`. If it cannot, every `didle stop` of a hidden launcher skips the save.

### F17. Run folder in /tmp (nit; important on a shared Linux box; CONFIRMED by code)

`plan.go:66-76` and `main.go:369`: without `XDG_RUNTIME_DIR` the folder is `/tmp/didle-<uid>/didle-<hash>`, created with `MkdirAll` and never checked. Another local user can create `/tmp/didle-<uid>` first (or make it a symlink) and then owns the parent of the engine's control sockets and the screenshots: they can replace `d2d.sock.ctl` with their own listener (the bot then talks to them) or read the frames. Recommend `Lstat` both levels after creation: a real directory, owned by the user, mode 0700, else refuse.

## 3. Token, status, logs, notifications, autostart

### F4. Reused pid in a stale state.json blocks background starts (important, CONFIRMED)

- `status.go:83-101`: a live pid with an old heartbeat is `unresponsive`, which counts as running (`status.go:122`). `pidAlive` is true for any process, including other users' (`pidalive_unix.go`, EPERM). The comment "a reused pid is caught by the heartbeat age" is not what the code does.
- `background.go:54-59`: `startBackground` returns "already running" for it and spawns nothing.
- Reproduction (V): `state.json` with pid 1 and a heartbeat two days old; `startBackground` prints `didle: already running (pid 1)`, exit 0, spawner not called; `status` says `not answering (no heartbeat for 172800s)`; the data lock is free.
- Failure scenario: power loss. After the reboot the old pid belongs to some system process (likely on Windows, where pids are small and reused). The login autostart, a double-click and `didle --background` all say "already running"; a double-click then opens the browser on a dead address; `didle stop` waits grace plus 15 s and fails. Only `didle --console` starts it.
- Recommend: the lock is the truth. In `loadStatus`, try the data lock (non-blocking, release at once): free means no launcher, whatever the pid says. Or store the process start time next to the pid.

### F9. Where the token can leak (important on shared machines, CONFIRMED by code)

- The token is long-lived: d2bot creates it once and reuses the file; in lan mode `EnsureToken` does the same (`access.go:140-164`). Nothing rotates it.
- `didle open` and `--open` pass `http://host:port/watch?t=<token>` as an argument to `xdg-open`, `open` or `rundll32` (`platform.go:36-44`, `background.go:110`, `main.go:590`). On Linux the command line of a process is readable by every local user by default, for as long as the opener (and a browser it starts) lives. Any local user can then use the dashboard on loopback; in lan mode anyone on the network who got it can.
- The server side is right: the gate sets a cookie and redirects so the token leaves the address bar, with `Referrer-Policy: no-referrer` (`internal/watch/serve.go:213-262`). The redirect source may still be kept in the browser's history database (U).
- `internal/didleupdate/swap.go:31` copies `watch.token` (and the saves) into `<bundle>/.upd/data-backup-<version>/` at every update. Files are 0600, folders 0755 (`swap_fs.go:70-103`). On Windows the mode means nothing and only the data folder gets the owner-only ACL (`main.go:213`), so with the bundle outside the profile the copy inherits the folder's ACL (PLAUSIBLE, U on Windows). A bundle folder zipped for a bug report carries the token and the saves.
- Logs: child output goes through `redactWriter`; the only places that print the token are `cmd/d2bot/ladder.go:516` and `play.go:92`, both in the `?t=` form the pattern catches (V by grep). The launcher hides the link when stdout is not a terminal (`main.go:584-588`). `state.json`, `last-exit.json`, `status --json` and the dry-run plan carry no token (V by reading `state.go`, `status.go`, `plan.go:222-252`).
- Private paths: `status --json` (`log_dir`, `last_exit.logs`), `state.json` (`data`) and the crash notification body (`main.go:404`, `main.go:439`) contain absolute paths with the user name. They stay on the machine; they travel when pasted into a report.
- Recommend: `didle open` writes a single-use, short-lived login code that the dashboard exchanges for the cookie (the token never leaves the data folder); drop `watch.token` from `dataKeep` (it is not data worth restoring) and apply `securePath` to `.upd/data-backup-*`; add `didle token rotate`.

### F18. Autostart quoting (nit, CONFIRMED by code)

- No shell is involved on either OS: `reg.exe` is run with an argument vector (`regexe.go:21-29`), the Run value is a command line parsed by `CreateProcess` rules, and the desktop entry's `Exec` is parsed by the desktop, not by `sh`. Spaces are handled on both. I found no injection through a path with spaces.
- Linux: `autostart.go:85` writes `TryExec=<exe>` raw, and `desktopQuote` (`autostart.go:59-77`) does not handle a newline. A bundle folder whose name contains a newline followed by `Exec=...` puts a second `Exec` key into `~/.config/autostart/didle.desktop` (the last key wins in GLib). The attacker must name the folder the user unpacks into; low. A backslash in the path makes `TryExec` wrong (string escapes apply) and the entry is silently skipped. `\"`, `` \` `` and `\$` are written with one backslash where the specification asks for two; GLib and KDE keep the unknown escape, so it works (S, not run).
- Windows: `autostart.go:92-94` quotes with `\"` but does not double backslashes before the closing quote. `--data "\\server\share name\"` (a volume root keeps its trailing backslash after `filepath.Abs`) yields `"...\share name\"`, where `\"` is read as a literal quote and the argument swallows the rest. Use the same rule as `syscall.EscapeArg`.
- `regexe.go:61` treats `reg delete` of a missing value as success only when the text contains "unable to find": on a non-English Windows `didle autostart off` (already off) reports a failure. Query first, or ignore exit code 1.
- `powershell.exe`, `reg.exe`, `rundll32`, `icacls`, `xdg-open` and `notify-send` are found through `PATH`. Go refuses the current directory, so only a poisoned `PATH` matters; absolute `%SystemRoot%\System32` paths on Windows would remove the question.
- Notifications: text goes as arguments after `--` (Linux) or as environment variables read by a constant script (Windows), `notify.go:158-171`: no command injection. The body is markup for some Linux notification daemons; hero place names and paths with `<` or `&` can garble or hide a notice. Escape `&`, `<`, `>`.

### F19. Redaction and the probe (nit, CONFIRMED by code)

- `redact.go:12` matches `?t=` and `&t=` only. The gate also accepts `?token=` and a bearer header (`internal/watch/serve.go:222-227`); a future log line in either form passes unredacted. A line longer than 64 kB is forwarded in pieces (`redact.go:38-42`), so a token across the cut is not caught.
- `monitor.go:61` uses `http.DefaultClient`, which reads the proxy from the environment. Loopback is never proxied; in lan or tailscale mode the dashboard address is a private IP, and with `HTTP_PROXY` set the bearer token goes to the proxy in clear text every 15 s (PLAUSIBLE: needs a proxy variable without a matching `NO_PROXY`). Use a client with `Proxy: nil`.
- `execrun.go:26`: the per-child logs are append-only with no size limit.

## What held up

- Signature before parse; unknown fields refused; size caps on list, manifest, signature and archive; SHA-256 and exact size bound to the signed manifest; https and host allow-list applied to every redirect (V, `keys.go:98-114`, `fetch.go:87-113`, `fetch.go:343-401`).
- Archive extraction: absolute paths, `..`, backslash, colon (alternate data streams), control characters, trailing dot or space, reserved device names, links, devices, setuid bits, duplicates and case collisions, file-under-file, per-file and total size, entry count: all refused; `data/` and `.upd/` cannot be in an archive; the destination must be empty (V, `extract.go:60-216`). I found no traversal.
- Version and seq floor: no downgrade below the installed version or the recorded floor; a damaged floor file is an error, not zero (V, `admit.go:36-55`, `update.go:517-531`).
- Swap journal: every rename is decided from both sides, so a kill at any step rolls back or finishes; a corrupt journal rolls back (V by reading `swap.go`; the fault-injection tests exist).
- Token gate, cookie, redirect and referrer policy on the dashboard; constant-time compare.
- Dry-run output masks token variables and lists no inherited environment.

## Suggested order of work

1. F1, F2, F3 together (one card: "the rc line updates end to end", with a CI test that drives the client against the workflow's own output).
2. F4 and F16 (one change: the lock decides liveness).
3. F6 (grace constants and group kill) and F7 (private marker plus exe path).
4. F5 (helper data folder, restart after a delegated swap) before the Windows drill.
5. F8 before the next signed release.
6. The nits as they are touched.
