# Bundle drill, 2026-11-30 (card bundledrill, TASK-1420)

> status: PREP DONE, RUN ARMED (waiter starts it at 23:00 EST). Tags: V = seen in this drill (how), S = secondary, U = unverified. Continues [../standalone-bundle.md](../standalone-bundle.md) and [../standalone-bundle2.md](../standalone-bundle2.md). Scratch dir (outside the repo): `~/d2d-lab/bundledrill/`.

## Prep (done, V)

- d2d built from the fork branch `didle/line-ci` tip `aa6aeed0cbd278a3c095bf49507ef168ed109201` (no earlier build of that hash existed): `~/d2d-lab/bundledrill/build-d2d.sh` (Release, tests and tools off, ccache, nice 19, -j4, host g++ 16.2.1 on the worker host, not the portable build container: glibc/libstdc++ floor of this binary is therefore the host's, U for older distros). Binary 20.2 MB.
- Bot binaries built from main tip `188dbeb0f` (`go build ./cmd/didlebundle ./cmd/d2bot ./cmd/d2dview ./cmd/didlepack`).
- `didlepack` assembled `didle-0.1.0` (92 MB, tarball too) with `pack.sh`: `d2d/lib` = libSDL3, libopenal, libz, libbz2 (the `ldd` list of the new binary minus libc, libm, libstdc++, libgcc_s; V `ldd` equals the list of the 20261129 build). Licence texts found: fork LICENSE (GPL-3.0), SDL3 (zlib), zlib, bzip2 from the host package licences, LGPL-2.0-or-later text for OpenAL (the host package ships no file; the text is the SPDX one, U that this is the version OpenAL 1.25 declares). `SOURCE.txt` carries the real commits (owner has not reviewed the wording).
- V `readelf -d`: d2d has an empty RPATH (`:::::::::::`), so it finds its libraries only through the loader path: the launcher's `LD_LIBRARY_PATH=d2d/lib` is what makes `d2d/lib` effective; the system also has all four so it is not proven they are needed (see answers).
- Game files: a plain copy (no hard links, 1.4 GB, 9 files) of the lab data folder `~/d2d-lab/data` into `bundledrill/game`, files read-only, folder writable so a stray new file would show. Manifest before: `game.before.lst`, `game.before.sha`. No Wine prefix of a running instance was used.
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

No cheats and no memory writes at any point (`writes after start: 0`, nothing in the cheat ledger is used). Output: `~/d2d-lab/bundledrill/run/out/` (`drill.log`, `*.samples`, `game.diff`, logs).

## Answers

To be filled from the run (see the resume checklist). Static facts so far: d2d needs 4 non-system libraries (V `ldd`); RPATH is empty (V `readelf`).

## Resume checklist

1. `cat ~/d2d-lab/bundledrill/waiter.log ~/d2d-lab/bundledrill/run/out/drill.log`; `tools/agentreap.sh --list | grep bundledrill`.
2. Read `run/out/*.samples` (RSS in kB), `tree1.txt` (process tree), `game.diff` (must be empty), `hero-run*-end.json` (same name and level after restart), `killed.pid` and the "after kill" line of `drill.log`.
3. Fill the Answers, tick the card, `tools/agentreap.sh bundledrill`.
4. If the waiter died: `tools/agentrun.sh bundledrill --ttl 7200 -- ~/d2d-lab/bundledrill/waiter.sh` (starts immediately after 23:00).
