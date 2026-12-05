# Mac lab fleet: soaks, Proving Ground slots and builds on the two Mac minis (2026-12-04)

> status: current (card macfleet, TASK-1624). Tags: V = measured or read in this run (how is named), S = secondary or estimate, U = unverified. Nothing here changed a pin, a tag or a release. The soaks on both minis were not touched (their folders, processes and settings are as found). Host values are roles: "M4" is the Apple M4 mini (labrun host `M4-host`), "M1" the Apple M1 mini (labrun host `M1-host`), "the worker host" the worker host.

## 1. Answer in six lines

1. V: the Proving Ground runs on macOS arm64. One accelerated lockstep slot (Paladin T18 Andariel row, seed 101) ran on the M4 with the lab engine built natively on the M4: Andariel killed, 0 deaths, 20 game minutes in 37 wall seconds (about 32 game minutes per wall minute), `writes after start: 0` by construction (section 5).
2. V: the lab engine commit builds for macOS arm64 without Homebrew: 114 s on the M4 (nice 19, -j4, soak running beside it), toolchain installed user-level. The CI job on the private fork line `didle/mac-lab` is pushed; its result is in section 3.
3. V: the minis are Go build hosts for all three OS bundles: Go 1.27.3 user-level on both, `go build ./...` clean except the two Linux-only packages, 7 bundle binaries cross-compile for linux/amd64 and windows/amd64 in 8 s (M4) and 12 s (M1).
4. V: what blocks is small and known (section 2): `flock`, `setsid` and `/proc` in the shell tools, bash 3.2, one env var (`D2D_USER_DIR`), unix socket path length, `/proc/loadavg`. Shims for the first three exist and work (tools/macshims).
5. S: capacity is memory first, not cores: the M4 has 24 GB but is already 85 percent into its swap with the soak and the owner's apps; the M1 has 8 GB (not 16). Plan on 2 slots on the M4 now, 4 to 5 after the owner frees memory; none on the M1 (section 6).
6. Plan: P0 Go build host (done), P1 lab engine for macOS (done locally, CI pending), P2 one supervised slot (about 2 agent days of code), P3 nightly and agent lab runs on the M4, P4 the worker host keeps only interactive, GPU and the Windows/Linux-only soaks (section 8).

## 2. Feasibility a: what in the Proving Ground is Linux-only (V unless marked)

Run: tools/provingground/run.sh builds `d2scenario`, `d2bot`, then `d2scenario run -slot tools/d2dslot.sh`; each run holds a slot (flock) and starts the lab `d2d --lockstep --lab-verbs --devctl SOCK` plus `d2bot` (cmd/d2scenario/run.go). No Wine, no Xvfb, no ptrace: the lab path talks to d2d over its unix socket. That is why it ports.

| Linux assumption | Where | Mac result | Fix or shim |
|---|---|---|---|
| `flock(1)` | tools/d2dslot.sh, featuresoak-row.sh | macOS has no `flock` binary | V: `tools/macshims/flock` (Go, `syscall.Flock`), tested: busy lock gives the `-E` code, free lock runs the command |
| `setsid(1)` | tools/agentrun.sh | absent | V: `tools/macshims/setsid` (Setsid then exec, pid == pgid == sid) |
| `/proc/PID/stat` start time | agentrun.sh, agentreap.sh (pid reuse guard) | no procfs | V: `tools/macshims/agentrun-mac.sh` uses `ps -o lstart=`; ttl, group kill and registry tested (ttl 3 s gave exit 124 and no leftover). agentreap.sh needs the same one-line change (not done: not owned) |
| `/proc/meminfo`, `/proc/stat`, `/proc/pressure`, `/proc/loadavg` | run.sh (memory guard), d2dslot.sh admit() (slots >= 4), tools/capacity.sh, cmd/d2scenario/prov.go | missing; run.sh exits 75 (0 MB "available") | V: run with `PG_MIN_MB=0` and slots 0..3 (admission-free); proposed `capacity-mac.sh` (patch in section 9); prov.go falls back silently to load 0 (S: the err is ignored) |
| bash 3.2 (macOS `/bin/bash`) | d2dslot.sh line 120 (`case` inside `$( )`) | V: syntax error, script does not start | V: `tools/macshims/d2dslot-bash32.patch.txt` (3 lines); `exec {fd}>` in featuresoak-row.sh is bash 4: that row script needs a rewrite or a user-level bash (U) |
| `taskset`, `sha256sum`, `nproc`, GNU `seq -w` | featuresoak-row.sh, run.sh (only when the tree has no .git), admit() | not on macOS | S: skip taskset on Mac; `sha256sum` shim = `shasum -a 256`; `nproc` = `sysctl -n hw.ncpu` |
| XDG dirs for d2d's saves | d2denv/proc.go sets `XDG_CONFIG_HOME=<home>/config`; d2scenario reads `<home>/config/d2d/save` | V (fork userdir.hpp, read): macOS d2d ignores XDG and uses `~/Library/Preferences/d2d` unless `D2D_USER_DIR` is set. Without it the hero is staged where d2d does not look | V: a 3-line wrapper binary sets `D2D_USER_DIR=$XDG_CONFIG_HOME/d2d` (used in the trial). Proper fix: d2denv/proc.go adds `D2D_USER_DIR=<home>/config/d2d` (identical path on Linux, harmless) |
| unix socket path limit 104 | Go tests, didleboot, slot sockets | V: `listen unix ... bind: invalid argument` and the didlebundle socket guard (105 > 96 characters) from the long default `$TMPDIR`; `TMPDIR=/tmp` fixed d2dview (the bundle tests still fail for other reasons: the `DIDLE_PARENT_WATCH` drift check and process-watch tests). A slot socket path was 42 characters | set `TMPDIR=/tmp` in the labrun host env; keep slot dirs short |
| `Pdeathsig` | d2denv/procattr_linux.go | macOS: `procattr_darwin.go` (Setpgid, exists from card macgo) | S: a SIGKILLed d2bot can leave its d2d; agentrun's group kill covers every normal path |
| `nice 19` | scripts and d2denv `Nice: 10` | works (V: ran), but macOS schedules by QoS: nice lowers priority yet an E-core/P-core split is the kernel's choice | S: `taskpolicy -b` (background QoS) for the soaks' neighbours; U whether needed |
| `d2dreplay.TakeAny` (lab lock) | internal/d2dreplay/lock_linux.go | V test: "the lab lock needs Linux" (the pool reader only; the bash wrapper does the real locking) | a `lock_darwin.go` with the same `Flock` (3 lines, S) |
| game process tests (`launch`, `memfd`, `metrics`, `mem`: Wine, `/proc/PID/fd`) | Go tests | V: they fail on macOS by design (Wine/Xvfb lifecycle "not supported on darwin") | stay the worker host-only; they are not on the Proving Ground path |
| Linux-only Go packages | cmd/inputcal, internal/sentinel, cmd/d2sentinel | V: do not build on darwin | tag them `//go:build linux` or leave them out of the Mac gate (list of 17 packages below) |

Go test, M4, `go test -short -p 2 ./...` (load 8 to 15 from the soak): 167 packages ok, 17 failed, 263 s wall. After `TMPDIR=/tmp` 4 of the 17 pass (d2dview, faultproxy, invdesk, ops); 13 are left: 3 do not build (inputcal, sentinel, d2sentinel) and 10 are Linux-only by design (the table: /proc, flock lock files, Wine) plus two real findings to look at (U which way): `TestScrubAdversarialCorpus` (lower-case dashed keys survive the scrubber on macOS) and `TestCorpseResetAfterFailedTries` (4 field tries instead of 3, may be load timing).

## 3. Feasibility b: the lab engine for macOS arm64

Recipe of the lab binary (V, ~/d2d-lab ops script `build-fork.sh` read): `git archive` of the fork commit (no `.git`, so no version stamp), CMake Release, `D2D_WERROR=OFF`, `D2D_BUNDLED_STORMLIB=OFF`, `d2d` target only, tests and tools off. The lab patch set (lockstep, `--lab-verbs`, devctl) is in the code, switched on by runtime flags, not by a build flag.

Which commit: the Proving Ground's `rebase-20261130-d7e6d776` is the commit `d7e6d7769` (V: `git log`, ancestor of `didle/rebase-20261130`). The macOS CI artifact of 12-03 (`didle/mac-artifact`, pin line `cbd04ef7b`) is that commit plus 12 commits that are CI files, MSVC-safe framefeed, test fixes and 3 lines in `devctl` headers (V: `git diff --stat d7e6d776 cbd04ef7b`: 21 files, nearly all CI and tests). Its `--help` lists `--lockstep` and `--lab-verbs` (V, the 12-03 run log). So the same job already builds a lab-capable engine; the new branch builds the exact lab commit.

Done (V):
- Fork branch `didle/mac-lab` = `d7e6d7769` + the workflow and bundler of `didle/mac-artifact` (workflow trigger branch `didle/line-ci-mac-lab`, artifact `d2d-lab-macOS-arm64-<runner>`). Pushed to the private remote the same day; public mirror branch `didle/line-ci-mac-lab` for CI only. No tag, no release, no pin change, nothing posted.
- CI run 47373170680: failed before it started ("The job was not acquired by Runner of type hosted even after multiple attempts", GitHub macOS arm64 capacity; annotation of the check run, 15 min queue). Retried with a second leg (`macos-latest`) as run 47376068223: both legs were still building at report time (about 11:52 EST, build step started about 11:40; 37 to 50 minutes cold in the 12-03 runs). Check `gh run view 47376068223 -R shatteredeagle/d2d-didle`; the doc is not updated with the outcome (U).
- Native build on the M4, user-level, no Homebrew (the bundled-tool route is a better answer for a build server than CI queues): cmake 4.5.1 (sha256 checked against the vendor file), ninja 1.13.2, SDL3 3.4.20 and OpenAL Soft 1.25.2 built from source into `~/lab-trial/prefix`, then the engine with `-DD2D_GAME_ONLY=ON` (no Qt, no launcher). Engine build 114 s, 16 MB arm64 binary, `--help` shows `--lockstep --lab-verbs --headless --devctl`. Scripts: tools/macshims/mac-engine-deps.sh and mac-engine-build.sh. Two gotchas found: `cmake/FindOpenAL.cmake` prefers a Homebrew prefix (an installed Homebrew on the M4 was picked first and baked a `/opt/homebrew` path into the binary; `HOMEBREW_PREFIX=<our prefix>` fixes it), and OpenAL Soft 1.25.2 has `-Werror=function-effects`, which Xcode 27's clang trips on (the build script strips it).
- The d2d reads the 1.14d MPQs from `~/Games/Diablo II` (read-only, case-insensitive APFS was fine, V: the slot ran).

## 4. Feasibility c: Go on the minis (V)

| Item | M4 (10 cores, 24 GB) | M1 (8 cores, 8 GB) |
|---|---|---|
| Go 1.27.3 darwin/arm64, tarball sha256 `dd3908cf...` checked, in `~/.local/go` | installed | installed |
| `go build ./...` | 13 s wall (warm cache, soak running); fails only `cmd/inputcal`, `internal/sentinel` | 19 s |
| cross build of 7 binaries (didlebundle, didleboot, didlemanifest, didlepack, d2bot, d2dview, d2scenario) `-trimpath`, linux/amd64 | 8 s | 12 s |
| same, windows/amd64 | 8 s | 12 s |
| `go test -short -count=1 -p 2` of 4 small package groups | 3 s | 5 s |
| `go test -short -p 2 ./...` | 263 s, 167 ok / 17 fail (section 2) | not run (8 GB, soak) |

the worker host and the the builder builder were not compared: the worker host's root disk is 100 percent full (13 GB free), load 53 on 16 cores, and a cross build there failed with a corrupt Go build cache ("could not import ... no such file") in this run (V); the the builder gate numbers belong to its own docs. U for a like-for-like time.

Bundles for all three OS can be built on a mini: Go cross builds are native (above); the macOS C++ engine builds natively (section 3). Cross-signing is not needed (ad hoc on macOS; the Windows and Linux archives are plain files).

## 5. Feasibility e: one slot on the M4 (V, labelled experiment)

- Setup: `~/lab-trial` only (own HOME for the run, own slot dir, own procs registry), no touch of `~/didle-0.1.4`, `nice -n 19`, TTL 200 s via the Mac agentrun, engine = the native build above (via a 3-line `D2D_USER_DIR` wrapper), row `loadout.pallheld-t18` seed 101 (SETUP-EQUIPPED: clone `pal-canary-clvl20` + T18 kit written before the start; the kit writes are the 19 lines before `runstart` in the cheats file), `-parallel 1`. Script: tools/macshims/mac-pg-slot-trial.sh.
- Result: `runstart` 11:36:27, `boss run Andariel killed=true loot 17 phases stage,locate,attack,hazard:adds,attack,loot`, split `andariel` at 11:37:04: game minute 20, clvl 20, kills 217, deaths 0, potions used 10, `Entered Lut Gholein` once. 37 wall seconds for 20 game minutes.
- Writes after start: the cheats file holds 20 lines and the last one is `runstart` (V, `tail`); the row asserts `no_writes`; I did not run `d2cheat ledger --since-run` (U, same hero staging as the worker host).
- the worker host, same row, seed 101, official run of 12-03 (docs/probes/andariel-heldout-paladin-2026-12-03.md): killed, 95 wall seconds, game minute 24, kills 239, deaths 0, three slots in parallel at nice 19 on a loaded host. Speed: M4 about 32 game minutes per wall minute (one slot, soak beside it); the worker host about 15 (S: three slots, different load). Outcome class the same (kill, 0 deaths); the numbers differ (217 vs 239 kills, minute 20 vs 24) because the bot commit, the d2d build and the CPU architecture all differ. This is not a parity result: bit-identical behaviour across arm64 and x86_64 is U.
- Resource sample during the run (`ps`, one sample, V): d2d 62 percent CPU, 869 MB RSS; d2bot 85 percent CPU, 133 MB. So about 1.5 cores and 1 GB per active slot; the worker host's measured slots sat at 45 to 55 percent CPU, 0.57 to 0.83 GB (V, `ps` on the worker host). The run ended by my TTL (exit 124, `NOT GREEN` from the runner, expected: the hero keeps playing after the boss); nothing was left running (registry empty, `ps` clean).
- Not done: a second concurrent slot (the brief asked for one; the M4 swap was at 85 percent).

## 6. Feasibility d: what the minis cannot build, and OrbStack

- Cannot (V by architecture, S for tools): native Linux x86_64 and Windows x86_64 C++ engine builds. A Windows engine needs MSVC or MinGW; a Linux x86_64 engine needs a Linux x86_64 toolchain (cross-compiling with a user-level zig or clang sysroot is possible in principle: U, not tried).
- OrbStack 2.1.3 is installed on the M4 and was stopped. I did NOT start it: swap was 6.0 of 7.0 GB used and a Linux VM would compete with the running soak (decision: no experiment under that pressure). What it could do (S, from OrbStack's documentation as I know it): arm64 Linux containers at near-native speed, x86_64 containers through Rosetta (usually 1.2 to 2 times slower than native, U for this engine). A Linux arm64 d2d is a different binary than the lab's x86_64 one; for soaks that must match the Linux bundle (ELF x86_64) use the worker host, the builder or an OrbStack x86_64 container after a measured engine build (labelled experiment still open, 1 agent day).
- The M1 has Command Line Tools only (clang 16, no Xcode) and 8 GB; it can likely build the engine with the same user-level recipe (U, not tried) but is a weak builder: Go only.

## 7. Capacity, disk, thermals, network (V unless marked)

| | M4 | M1 |
|---|---|---|
| CPU / RAM | 10 cores (S: 4 performance + 6 efficiency), 24 GB | 8 cores, 8 GB (the brief said 16 GB: `hw.memsize` is 8589934592) |
| memory in use now | swap 6.0 of 7.0 GB used; soak d2d 0.73 GB; other apps (browser, a gateway daemon, Xcode agent) | no swap; soak d2d 0.30 GB, d2bot 0.11 GB; browser plugins about 0.4 GB |
| disk free | 37 to 41 GB of 460 (91 percent full); trial folder 0.9 GB, Go 0.3 GB + module cache 0.8 GB | 61 GB of 228 |
| sleep | `sleep 0`, `autorestart 1`, `womp 1`, no caffeinate | `sleep 1` (one minute, prevented only while a background task holds an assertion), `autorestart 0` |
| network | wired, 0.5 ms to the worker host | Wi-Fi only (en0 inactive), 21 ms average, 18 to 25 ms, 0 loss in 3 pings |
| thermals | `pmset -g therm`: no warning recorded (S: passive mini, 10-core load 8 to 15 was sustained for the run) | not sampled |

Slot budget (S): the worker host's measured knee is 8 slots on 16 cores (docs/process, `worker-compute.md` in the ops repo: speed cliff between K 8 and 10). A slot here is about 1.5 cores and 1 GB: M4 cores allow 4 to 5 slots beside one soak; memory allows 2 until the owner frees about 6 GB (the soak and the owner's apps stay), then 4 to 5. The M1 stays a soak and Go-build machine. The admission rule for slots >= 4 needs the Mac capacity check (section 9).

## 8. Plan

Rule of the plan: nothing moves until the step before it is green; the the worker host path stays the reference until the Mac path has produced five matching nightly cycles (the same ledger rows, same verdict).

| Phase | What | Exit evidence | Cost (agent days) |
|---|---|---|---|
| P0 Go build host | Go user-level on both (done); labrun host env for both minis (section 9, `PATH`, `TMPDIR=/tmp`, `GOFLAGS`); route heavy Go cross builds and the portable packages to the M4 with `labrun M4-host`; a Mac package list for `go test` (the 17 failing packages tagged or excluded) | `labrun M4-host -- go test -short ./...` green for the Mac list; cross builds produce the three bundles | 0.5 |
| P1 lab engine for macOS | CI job `didle/mac-lab` green (section 3) and the native recipe (scripts exist); decide which is the source of truth for the engine the Mac nightly uses (the CI artifact is the reproducible one; the native build is the fast loop) | artifact and native binary both start `--lockstep --lab-verbs` | 0.5 (mostly waiting) |
| P2 one supervised Mac slot | the code and script changes of section 9 (d2denv `D2D_USER_DIR`, d2dslot bash 3.2, agentreap, `capacity-mac.sh`, prov.go loadavg, run.sh Mac mode with `PG_MIN_MB`), ledger rows get `D2D_HOST_ROLE=mac-m4` so a Mac result is never mixed with a Linux streak (the bot hash differs per OS anyway), three seeds x `-parallel 2` comparison with the worker host, an `agentrun`-wrapped launchd job | 3 seeds on the M4 vs the worker host: same pass/fail on a fixed row set; `writes after start: 0` from `d2cheat ledger --since-run` | 2 |
| P3 move nightly and agent lab runs | `labrun M4-host --lab` (or `--lane lab`) runs `tools/provingground/run.sh` on the M4 with 2 then 4 slots; nightly timer as a LaunchAgent; results through `labrun --pull provingground-out` and the ledger ingest; agents get the same `d2scenario` commands | one week of nightlies on the M4, the worker host idle for them; the worker host load graph | 2 |
| P4 the worker host mostly free | the worker host keeps interactive work, the GPU, live Wine games (instances i0 to i5), Windows/Linux-specific soaks; the builder keeps gates and fork Linux builds | agreed list (decision 4) | 0.5 |
| Supervision | LaunchAgents with `KeepAlive`, a heartbeat file the board reads, `caffeinate -s` as a LaunchAgent for the M1, disk and swap alarms | 7 days without a manual restart | 1 |
| Total | | | about 6.5 agent days, 2 of them waiting on CI or owner settings |

What stays where:
- the worker host: live Wine instances (all of i0 to i5 need Wine, Xvfb, ptrace), anything GPU, heavy parallel PG nightly beyond the M4's 4 to 5 slots until P3 proves out.
- the builder: the Go gate, fork Linux builds, the CI-equivalent Linux x86_64 engine.
- Windows (the Windows host): the Windows bundle soak; a mini cannot run it.
- Linux soak: needs Linux x86_64: the worker host or the builder (or an OrbStack x86_64 container after its experiment).
- M4: P0 build host now; macOS-bundle soak (already running there); then PG slots. M1: macOS 15 compatibility soak (minimum OS check) and a Go build helper; no slots (8 GB, Wi-Fi).

How agents are dispatched: today `labrun hosts` already lists `M4-host` and `M1-host` ("never auto-routed" for the M1); `labrun M4-host -- CMD` mirrors the repo to `~/labrun/...` and runs through `zsh -lc` with no lock, no nice and no lane (V: seen in this run). Proposed: a `lab` route for the M4 that wraps the command in `tools/agentrun.sh`-mac and `nice -n 19`, takes a slot through `d2dslot.sh`, and refuses when the capacity check says NO. `tools/instances.conf` is the map of Wine game instances, not of lockstep slots, so it does not change; the minis are slot hosts, not instances.

How results are collected: `labrun --pull provingground-out` (rsync over ssh, same as for the worker host; V: the mirror and pull path works on the minis); the PG ledger ingest command comes from the host env file (`PG_LEDGER_CMD`), so the M4 needs that file and ssh access to its target (owner decision). `slots.log` and `results.json` stay per run.

## 9. Proposed changes (not applied: the files are not owned by this card)

Public repo, one follow-up card "macslot" (P2). Sketches:
- internal/d2denv/proc.go, where `XDG_CONFIG_HOME` is set (line 254): also `"D2D_USER_DIR="+p.Home+"/config/d2d"`. Same path on Linux (fork userdir.hpp), needed on macOS.
- tools/d2dslot.sh line 120: see tools/macshims/d2dslot-bash32.patch.txt. `admit()` on Darwin: use `capacity-mac.sh`.
- tools/agentreap.sh line 11: same `ps -o lstart=` start-time as agentrun-mac.sh (or merge the two scripts with `uname` switch).
- cmd/d2scenario/prov.go: when `/proc/loadavg` is missing read `sysctl -n vm.loadavg`.
- internal/d2dreplay: `lock_darwin.go` with `syscall.Flock` (copy of lock_linux.go).
- tools/provingground/run.sh: `avail=` from `vm_stat` on Darwin (pages free + inactive + speculative, 16 KB pages), `sha256sum` fallback to `shasum -a 256`.
- A capacity check for the minis (read-only, about 10 s): `top -l 2 -n 0` for CPU idle, `sysctl vm.swapusage` (refuse when used is above 75 percent), `vm_stat` for free pages, `sysctl vm.loadavg` per core above 1.5 WARN and above 2.0 NO (same rule as the worker host).

Private ops repo patch (apply by the owner or the coordinator; sketch of `tools/labrun` HOSTS, from the file read in this run):

```diff
     "M4-host": {
-        "ssh": "M4-host", "os": "macos", "shell": "zsh -lc", "env": {},
-        "desc": "Apple M4: 10 cores, 24 GB, Xcode 27.1, Swift — Apple builds",
+        "ssh": "M4-host", "os": "macos", "shell": "zsh -lc",
+        "env": {"PATH": "$HOME/.local/go/bin:$HOME/lab-trial/bin:$PATH", "GOFLAGS": "-buildvcs=false", "TMPDIR": "/tmp",
+                "GOTOOLCHAIN": "local", "D2D_PROCS_DIR": "$HOME/lab-trial/procs"},
+        "desc": "Apple M4: 10 cores, 24 GB, Xcode 27.1 — Apple builds, Go cross builds, lab slots (2 now, 4 later)",
     },
     "M1-host": {
-        "ssh": "the M1 ssh alias", "os": "macos", "shell": "zsh -lc", "env": {},
+        "ssh": "the M1 ssh alias", "os": "macos", "shell": "zsh -lc",
+        "env": {"PATH": "$HOME/.local/go/bin:$PATH", "GOFLAGS": "-buildvcs=false", "TMPDIR": "/tmp", "GOTOOLCHAIN": "local"},
         "desc": "Apple M1 Mac mini: 8 GB, macOS 15.1, no Xcode, Wi-Fi only — Go builds and the macOS 15 soak, never auto-routed",
     },
```
and in `ROUTES`: nothing automatic (builds stay explicit: `labrun M4-host -- go build`). In `capacity.sh` (private ops) and `docs/process/worker-capacity.md`: add the two minis as hosts with the Mac check above; the "announce big runs" and 23:00 to 07:00 rule applies to the worker host only.

## 10. What the owner must set (I changed none of it)

M1 (`sleep` is 1 minute today; the soak survives only because a background task holds an assertion):
1. System Settings, Energy: prevent automatic sleeping when the display is off (or `sudo pmset -a sleep 0`), start up automatically after a power failure (`autorestart 1`).
2. Automatic login for the soak user, Wi-Fi joins at login, Remote Login on (already), software update set to notify, not restart.
3. Prefer a wired link (a USB-C Ethernet adapter): 21 ms Wi-Fi is fine for a soak but not for artifact pulls and nightly result traffic.
M4: already `sleep 0`, `autorestart 1`. Free memory (swap 6 of 7 GB): quit the browser, Xcode agent and idle daemons before P2, or accept 2 slots.
Both: a LaunchAgent needs a logged-in GUI session (both have one today); a reboot without auto-login stops everything. `caffeinate -s` can run from a LaunchAgent without sudo.
Disk: M4 at 91 percent: keep the build tree and Go caches under 5 GB (`~/lab-trial` plus `~/go`), or delete the 2025 backup archive in the home folder (owner's files, untouched).

## 11. Risks

- Determinism: arm64 vs x86_64 floating point and a different d2d binary: results are comparable by verdict, not by number (U). Keep Mac ledger rows separate (`host role`), never mix into a Linux stability streak.
- The macOS CI queue can stall for 15 minutes or more and cancel (V, run 47373170680); the native build is the fallback.
- Memory pressure on the M4 can slow the soak running there (S); slots must be refused above 75 percent swap.
- The first slot used a wrapper for `D2D_USER_DIR`; until the d2denv line lands, every Mac run needs it (V).
- Xcode 27 clang warnings-as-errors in third-party code (OpenAL) will recur on each toolchain update (V).
- Gatekeeper/quarantine on any binary copied by browser; `scp`/`rsync` copies carry none (V: the trial binaries ran).
- Loss of the dedicated the worker host path before the Mac path has five clean nightlies.

## 12. Decisions for the owner

1. Approve the M4 as the Proving Ground nightly host (2 slots now, 4 to 5 after memory is freed), with the the worker host path kept until five matching cycles.
2. Set the M1 sleep and power settings (section 10), or leave it as a short-lived soak machine only.
3. Free memory on the M4, or accept a 2-slot ceiling; and the 91 percent disk.
4. Start OrbStack on the M4 for one labelled x86_64 engine-build experiment (needs about 4 GB and a quiet hour), yes or no.
5. Where the ledger ingest target is allowed to be reached from the minis (the env file).
6. Does the Mac engine come from CI (reproducible, queue risk) or from the native build (fast, not byte-reproducible)? Recommended: native for the loop, CI artifact for anything that is recorded as evidence.
7. The `public-mirror` branch `didle/line-ci-mac-lab` may be deleted after the CI result is recorded (it exists only to trigger CI).

## 13. Evidence index

- tools/macshims/ (flock, setsid, agentrun-mac.sh, d2dslot patch, engine build and trial scripts).
- Fork branch `didle/mac-lab` (private remote), tip recorded in the card result; CI runs 47373170680 (not acquired) and 47376068223.
- Trial output on the M4: `~/lab-trial/out-trial` (bot log, cheats file, taps, journal); build logs in `~/lab-trial/build`.
- Probes and rules read: docs/standalone-macos.md, docs/research/macos-m1-engine-2026-12-03.md, docs/probes/andariel-heldout-paladin-2026-12-03.md, tools/provingground/run.sh, tools/d2dslot.sh, tools/agentrun.sh, cmd/d2scenario/run.go.

## 14. Status of P2 and P3 (card maclab, 2026-12-04; runbook: docs/process/mac-lab.md)

> Tags as above. Coordinator correction the same day (V, `memory_pressure` over ssh): the M4 soak is small (d2d 642 MB, bot 120 MB); the 6 to 7 GB of swap is stale swap macOS keeps until a reboot, not pressure. So section 1 line 5 and section 7 ("2 slots until memory is freed") are superseded: admit by memory-free percentage (at least 25 percent, growing swap refused), at most 4 slots on the M4 and 1 on the M1.

Done (V = ran on the minis through the dispatcher):
- Code: `D2D_USER_DIR` for macOS in `internal/d2dinput` (the scenario runner's launcher) and `internal/d2denv` (the bot's launcher); same path on Linux, nothing set there (unit test over darwin/linux/windows). Before the fix every Mac slot ended `BLOCKED prep d2d not in game` after 3 minutes (V, first dispatcher run); after it the same row ran.
- Scripts (bash 3.2, BSD tools): `tools/mac/capacity-mac.sh` (+ offline test), `tools/mac/pg-mac.sh` (on-Mac entry: shims, engine record, slot cap, per-job run dir and snapshot root, agentrun, results outside the mirror), `tools/labmac.sh` (dispatcher over labrun), `tools/d2dslot.sh` (macOS branch: no admission-free slots, capacity check per slot, agentrun-mac, bash 3.2 fix; pool size file `~/.config/d2lab/slots`), `tools/agentreap.sh` (macOS start time and `etime`), `tools/provingground/run.sh` (memory from `vm_stat`).
- Engines: M4 native lab build (commit d7e6d7769, sha256 prefix 1b55cc76); M1 cannot run it (built with minos 27), it uses the macOS CI engine of the installed bundle (lab flags present, copied read-only, sha256 prefix 1a224f62).
- Proof: docs/probes/mac-lab-prove-2026-12-04.md.
- Queue decision: the six staged-tier chains stay on the worker host (they are mid stage s2, hold the frozen tree and slots, and a chain must not change host in the middle: its pass rule is pre-registered per chain). New work (arena sweeps, nightly, new chains, explorations) goes to the Mac: `tools/labmac.sh run ...`. The lab-share switch of the worker host and the ops patch (labrun lab role lines, auto route, `PG_NIGHTLY_HOST` set to the M4's labrun name) are in the ops branch `agent/maclab-ops`.
- Still U: a nightly on a Mac; `featuresoak-row.sh` (bash 4); the CI engine job on `didle/mac-lab`; a day of unattended running (sleep settings of the M1: owner steps in the runbook).
