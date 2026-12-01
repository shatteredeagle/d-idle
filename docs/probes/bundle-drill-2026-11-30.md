# Bundle drill, 2026-11-30 (card bundledrill, TASK-1420)

> status: RUN DONE (first drill), second drill added at the end (bundledrill3). Tags: V = seen in this drill (how), S = secondary, U = unverified. Continues [../standalone-bundle.md](../standalone-bundle.md) and [../standalone-bundle2.md](../standalone-bundle2.md). Scratch dir (outside the repo): `bundledrill/` in the lab folder.

## Prep (done, V)

- d2d built from the fork branch `didle/line-ci` tip `aa6aeed0cbd278a3c095bf49507ef168ed109201` (no earlier build of that hash existed): `bundledrill/build-d2d.sh` (Release, tests and tools off, ccache, nice 19, -j4, host g++ 16.2.1 on the worker host, not the portable build container: glibc/libstdc++ floor of this binary is therefore the host's, U for older distros). Binary 20.2 MB.
- Bot binaries built from main tip `188dbeb0f` (`go build ./cmd/didlebundle ./cmd/d2bot ./cmd/d2dview ./cmd/didlepack`).
- `didlepack` assembled `didle-0.1.0` (92 MB, tarball too) with `pack.sh`: `d2d/lib` = libSDL3, libopenal, libz, libbz2 (the `ldd` list of the new binary minus libc, libm, libstdc++, libgcc_s; V `ldd` equals the list of the 20261129 build). Licence texts found: fork LICENSE (GPL-3.0), SDL3 (zlib), zlib, bzip2 from the host package licences, LGPL-2.0-or-later text for OpenAL (the host package ships no file; the text is the SPDX one, U that this is the version OpenAL 1.25 declares). `SOURCE.txt` carries the real commits (owner has not reviewed the wording).
- V `readelf -d`: d2d has an empty RPATH (`:::::::::::`), so it finds its libraries only through the loader path: the launcher's `LD_LIBRARY_PATH=d2d/lib` is what makes `d2d/lib` effective; the system also has all four so it is not proven they are needed (see answers).
- Game files: a plain copy (no hard links, 1.4 GB, 9 files) of the lab data folder the lab data folder into `bundledrill/game`, files read-only, folder writable so a stray new file would show. Manifest before: `game.before.lst`, `game.before.sha`. No Wine prefix of a running instance was used.
- V `didle --check` and `--dry-run` on the copy: `game folder: ok (All required game files are present (1.14d).)`; the plan matches the container entrypoint (tap, `d2bot --backend d2d --managed`, `SDL_VIDEODRIVER=dummy SDL_AUDIODRIVER=dummy`, `D2D_BIN` inside the bundle, loopback ports).
- V the wizard scripted through stdin (`printf ... | didle --data DIR --setup --check`): game folder accepted, hero `Drillo`, class Sorceress (d2d index 4) written to `data/didle.json`; empty answers keep loopback access. The run starts with NO arguments to prove the remembered settings.

## Bugs found so far (follow-up cards, not fixed here)

1. `didle --check` (and `--dry-run`) with no hero remembered starts the wizard when stdin is a terminal and then fails with "the input ended" when the answers do not come; a verdict command must never prompt (main.go: the wizard condition ignores `*check` and `*dry`).
2. `--dry-run` prints the whole inherited environment (the desktop session variables, tokens masked only for ours); it should print only the variables the launcher sets.
3. `classes.json` default is Paladin ("(default)" in the wizard list), which is the `cmd/d2dsetup` default; fine, but the d2d class index and the wizard number differ (Sorceress is 1 in the list and 4 for d2d), easy to confuse in scripts.

## Run plan (armed)

`waiter.sh` (registered with `tools/agentrun.sh bundledrill --ttl 28800`) waits for 23:00 America/New_York, then `drill.sh BUNDLE DATA OUT 20` under nice 19:

1. Run 1: `didle` with no arguments (stdin null, SDL dummy drivers), poll `/api/hero` until the area is Rogue Encampment, sample d2d RSS and the hero every 30 s for 20 minutes, SIGTERM the launcher (stop time, left-over engine), list saves.
2. Run 2: start again with no arguments (settings and save restored), wait for town, SIGKILL d2d by hand, wait up to 180 s for `d2bot --managed` to start a new one, then clean stop.
3. Diff the game folder copy against the manifest.

No cheats and no memory writes at any point (`writes after start: 0`, nothing in the cheat ledger is used). Output: `bundledrill/run/out/` (`drill.log`, `*.samples`, `game.diff`, logs).

## Answers

Evidence is in the scratch dir `bundledrill/run/out/` (outside the repo). Run under `tools/agentrun.sh bundledrill`; `waiter.log`: start 23:00:11 EST, `drill rc=0` 23:33:32. No cheats, no memory writes.

| Question | Verdict | Evidence | Tag |
|---|---|---|---|
| Whole drill from the bundle, no arguments | PASS | `drill.log`: run 1 "in town after 590s", 20 min play (Drillo, Sorceress, level 1 to 4, `hero-run1-end.json`), "didle stopped rc=0 in 5s", "no engine left" | VERIFIED LIVE |
| Does d2d need `d2d/lib` | UNKNOWN | The run used the launcher's `LD_LIBRARY_PATH=d2d/lib`, but the host also has all four libs, and nothing hid them. RPATH is empty (V `readelf`) | UNVERIFIED |
| Does it write into the game folder | PASS | `game.diff` is 0 bytes; `drill.log` "game folder unchanged"; `game.after.sha` (9 files) equals `game.before.sha` (sorted diff empty; `sha256sum -c` all OK incl. `Patch_D2.mpq`). Saves go to `run/data/instances/main/d2d/config/d2d/save/Drillo.d2s` (`saves-after-run1.lst`) | VERIFIED LIVE |
| Dummy SDL drivers work headless | PASS | d2d ran about 33 min under `SDL_VIDEODRIVER=dummy SDL_AUDIODRIVER=dummy`; hero played and levelled (`d2bot.log` minute lines). U for a host with no display server at all | VERIFIED LIVE (on a desktop host) |
| `d2bot --managed` restarts a killed d2d | PASS | `drill.log`: "killing d2d pid 1736467 by hand", "after kill: new engine pid 1746314 after 5s", "in town after 0s"; `run2.samples` shows the new pid with the same hero (level 4, gold 460, stash 3448) | VERIFIED LIVE |
| Save restored after stop and start | PASS | `hero-run2-start.json`: Drillo level 4 in the Rogue Encampment after the restart | VERIFIED LIVE |
| Sensible RSS limit | PASS (number) | `run1.samples`, 98 samples: d2d RSS about 577 MB at start, mean 615 MB, max 684,780 kB (669 MB), slowly rising (577 to 620 MB over the run). Suggest 1.5 GB (2x headroom). One Sorceress, Act 1, 20 min only | VERIFIED LIVE (numbers), U (long-run trend) |
| Dashboard loopback only | PASS | `didle-run1.out`: "dashboard (this computer only): http://127.0.0.1:36531"; `d2dview.log`: "listening on 127.0.0.1:41723 (token true)"; d2bot `--addr 127.0.0.1:37829` (`tree1.txt`). No socket table was sampled, so a stray listener is not excluded | VERIFIED LIVE (configured addresses), U (socket list) |
| LAN access needs a token | UNKNOWN | No run used LAN access. Only the loopback case shows "token true" and a created `watch.token` | UNVERIFIED |
| Real 1.14d patch download | NOT RUN | The drill used a copy of the existing game folder (`Patch_D2.mpq` already present); no download was exercised | UNVERIFIED |

## Follow-ups for the fork or the bundle

1. Prove `d2d/lib` with the host libs hidden (container without SDL3/OpenAL, or `ldd` under `LD_LIBRARY_PATH=d2d/lib` alone) and add the patch download step in the same run.
2. Add a memory limit for d2d (suggest 1.5 GB, restart on breach) and sample RSS for longer than 20 minutes.
3. Add a LAN-with-token run (a request without the token must fail).
4. Bot log shows "the vault is inert: this d2d build lacks the vault verbs"; the container entrypoint passes `--vault-verbs` and the bundle plan was not checked for it, so check that this is intended (U).

## Resume checklist

1. `cat waiter.log run/out/drill.log`; `tools/agentreap.sh --list | grep bundledrill`.
2. Read `run/out/*.samples` (RSS in kB), `tree1.txt` (process tree), `game.diff` (must be empty), `hero-run*-end.json` (same name and level after restart), `killed.pid` and the "after kill" line of `drill.log`.
3. Fill the Answers, tick the card, `tools/agentreap.sh bundledrill`.
4. If the waiter died: `tools/agentrun.sh bundledrill --ttl 7200 -- waiter.sh` (starts immediately after 23:00).

## Second drill (card bundledrill3, TASK-1440, 2026-11-30 23:53 to 00:05 EST)

Same bundle `didle-0.1.0` as above (d2d from `didle/line-ci` `aa6aeed0c`). Scripts and raw output are in the scratch dir (`bundledrill/drill2/`: `drill2.sh`, `libs.sh`, `out/`), run under `tools/agentrun.sh bundledrill3` at nice 19, SDL dummy drivers, no game window, no cheats, no memory writes (`writes after start: 0`). Throwaway heroes `Drilla` and `Lanna` (fresh, level 1).

| Item | Verdict | Evidence | Tag |
|---|---|---|---|
| 1. Does d2d need `d2d/lib` | PASS: yes, all four | `bwrap` with the real host files of libSDL3, libopenal, libz and libbz2 (`/usr/lib/lib*.so.N.x.y`) bound to `/dev/null`. A: `ldd d2d` without `LD_LIBRARY_PATH` prints `libSDL3.so.0`, `libopenal.so.1`, `libz.so.1`, `libbz2.so.1.0` all "not found" (libstdc++, libm, libgcc_s, libc still come from the host, as designed). B: with `LD_LIBRARY_PATH=<bundle>/d2d/lib` all four resolve to the bundle's `d2d/lib`. C: `LD_DEBUG=libs d2d --help` exits 0 and "calling init" names only the four bundle paths. Unhidden control: the same `ldd` resolves them to `/usr/lib` | VERIFIED LIVE (`out/libs.txt`) |
| 2a. Patch hash and landing | PASS | Older folder = hard-linked copy of the 8 big MPQs plus a `Patch_D2.mpq` with one byte changed (stand-in for an older patch level; U that a real 1.13 file behaves the same; `--check` says `wrong_version`). `didle --setup --offer-patch`, typed `download`: "Saved .../data/patch/LODPatch_114d.exe after checking its fingerprint" from the vendor host. File is 6,343,200 bytes and `sha256sum` gives `5ee5b6f09c338324db14ea3ec03a4b8a9b36e4eea249bb12f1fb592558d6434d`, equal to the pinned value (independent check, not the launcher's) | VERIFIED LIVE (`out/wizard.txt`, `out/patch.sha`) |
| 2b. d2d accepts it | PASS | `--dry-run` lists `D2_PATCH_INSTALLER=<data>/patch/LODPatch_114d.exe`; the running d2d (`/proc/PID/environ`) carries it and holds the file open (two fds on `LODPatch_114d.exe`) while the folder's `Patch_D2.mpq` is NOT open; the hero reached the Rogue Encampment (level 1, 40 life) in 10 s with `--ignore-version` (the cache from the first drill was warm, so this says nothing about cold start) | VERIFIED LIVE (`out/patch-proc.txt`, `out/hero-old.json`) |
| 2c. Game folder unmodified | PASS | SHA-256 of all 9 files before and after equal (`old.diff` empty); the patch went only to `data/patch/`. The only listing difference is the link count of the parent directory, not the folder | VERIFIED LIVE |
| 3a. `access=lan` starts, token required | PASS | `didle --access lan` bound the host's own LAN address (not 0.0.0.0) and made `watch.token` itself: 32 characters, mode 600. Requests: no token `/api/hero` 401 and `/` 401; wrong token 401; right token 200; the same port on 127.0.0.1 refused (listener only on the LAN address, `ss`). Launcher prints "this is plain http" | VERIFIED LIVE (`out/lan.txt`) |
| 3b. `access=lan` without a valid token refuses | PASS (with a note) | The launcher never starts LAN without a token: a missing or empty token file is replaced by a generated 32-character one (3a). A stored token that is too short (11 characters) refuses: "the access token in watch.token is too short for an exposed dashboard (11 characters, need 32)", exit 64, nothing started. The plan with an empty token is refused by `TestBuildPlanExposed` (`go test -run 'TestBuildPlanExposed\|TestEnsureToken' ./cmd/didlebundle` PASS) | VERIFIED LIVE (short token), V unit test (empty token) |
| 5. Socket table, default mode | PASS | `ss -ltnp` while the hero stood in town, rows of the launcher's own process tree: four TCP listeners, all `127.0.0.1` (d2bot x3: dashboard and two helper ports; d2dview x1), no UDP listener, no `0.0.0.0` or `[::]` row in the tree (`out/ss-ours.txt`). d2d itself listens on a Unix socket only. The full table (80 rows of other programs on the shared host) is not copied | VERIFIED LIVE |

### Item 4: "the vault is inert" message

- Cause (V, d2d `--help` of the bundled binary and `cmd/didlebundle/plan.go`): the bundle's d2d is the `didle/line-ci` build and has `--item-verbs`, `--vault-verbs` and `--vault-pay`, all off by default and described as SPIKE. The bundle plan starts `d2bot --managed` with no `--d2d-args` except `--lockstep` in the non-realtime case, so d2d runs without vault verbs and the bot says so once and keeps looting as before. The sandboxes pass `--item-verbs --vault-verbs --vault-pay` and never `--lab-verbs` (`docs/research/standalone-app-2026-11-30.md`, `docs/process/sandbox-devp10.md`). The fork checkout is not a git work tree on this host, so the fork branch `didle/vault-verbs` was not read; the flag text comes from the binary.
- Should the bundle's d2d have them: yes, if the product promises the Vault pages (the research doc lists vault verbs as a needed fork feature, F10 to F12). The binary already supports it; the fix is one plan line: `--d2d-args "--item-verbs --vault-verbs --vault-pay"` (one string, as the sandboxes do), never `--lab-verbs`. The `--vault-pay` flag (gold credit) is a decision for the owner. Without it the bundle plays but the Vault page is empty. Not changed here (owner of `cmd/didlebundle` decides); follow-up card suggested.
- Not verified: that the bundle still reaches town and stays stable with the three flags on (UNVERIFIED, needs one short run).

### Notes for follow-ups

1. `didle --check` without `--name`/`--class` exits 64 "missing" even for a good folder (bug 1 above, the same family); with both it gives the verdict.
2. A `Patch_D2.mpq` of an older real patch level was not available; the stand-in is a corrupted 1.14d file. The download path itself and d2d's use of the installer are what this drill shows.
3. Everything of mine is stopped: no `d2d`, `d2bot`, `d2dview` or `didle` of the bundle left (`drill2.log` "no engine left"), `tools/agentreap.sh --list` empty for `bundledrill3`.
