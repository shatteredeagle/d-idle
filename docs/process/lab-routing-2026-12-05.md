# Lab routing: which job goes where (card venuslab, 2026-12-05)

> status: point-in-time (2026-12-05), see the banner below. Owner request 2026-12-05: the desktop worker ran at load 49 on 16 cores with 15 agents, so lab work moves to the Windows PC, the Mac minis and the builder container. Tags V (run in this card), S (read in code or docs), U (not run). Hosts are roles; names are in `labrun hosts` and in the env files (`~/.config/d2lab/labmac.env`, `~/.config/d2lab/labwin.env`), never in the repo.

> Overtaken 2027-01-01 (owner, decisions.md section 2027-01-01, questions 2 and 16): the worker host is open all day with full resources; the 'never' and 'last' choices for the desktop worker and the load-49 premise are history. Placement is the coordinator's; new lab compute goes through the Orrery `lab` command. The Mac, builder and Windows-PC owner-guard rules below still apply.

## One page for agents

| Job | First choice | Then | Never |
|---|---|---|---|
| Go unit tests, `go vet`, per-package `go test -p 1` | builder (`labrun BUILDER`) | Mac M4 (`labrun` on the M4) | the small head box (4 GB), the desktop worker |
| Whole-repo gate (vet, race, leakcheck) | builder gate (`labrun BUILDER --gate`) | | the small head box |
| Arena and Proving Ground rows, boss arena, staged chains (lab engine, headless) | Mac M4 (`tools/labmac.sh run`, 4 slots) | Mac M1 (`tools/labmac.sh run --host m1`, 1 slot), then the Windows PC lab (`tools/labwin.sh run`, 3 slots), the desktop worker last | |
| Builds (Go, Swift, fork engine) | Mac M4 for Apple, builder for Linux | | |
| game.exe under Wine, live instances i1..i5 | the desktop worker only (`tools/live.sh`) | | every other host |

`BUILDER` stands for the labrun alias `builder` (the builder container, S: the alias table of `labrun`). `tools/labvenus.sh` is a one-line stub for `tools/labwin.sh` (repo file names avoid the private host name).

Every dispatcher exits 75 when the host is busy and has started nothing: on 75 try the next host of the row, do not wait in a loop.

## 1. Go tests and vet on the builder (V)

```
labrun BUILDER -- nice -n 19 go test -p 1 ./internal/plandata            # V 12 s, exit 0
labrun BUILDER -- nice -n 19 go vet ./internal/plandata ./internal/combat/...    # V 4 s, exit 0
labrun BUILDER --light -- git status                                    # light lane: short probes only, own lock
```
- Run it from INSIDE your worktree (the tree that is mirrored is the one of the current directory; `--cwd DIR` when the shell sits elsewhere). The mirror carries uncommitted work.
- The builder is one container (6 cpu, 8 GB), ONE main-lane job at a time: `lockrun` queues you behind a running job and waits up to 60 minutes; a job over 45 minutes is killed (exit 124). `labrun` prints "builder is busy (load N)" as a warning only; it does not exit 75. Per-package tests with `-p 1` fit; whole-repo `go test ./...` belongs to the gate (`labrun BUILDER --gate`), races to `--lane long`.
- Read go test's own exit code: `labrun` returns the remote command's. Do not pipe it through `tail` without `set -o pipefail`.
- The builder is not for the lab engine: slots there are off, the container has no game data.

## 2. Arena rows on the Mac minis (S: docs/process/mac-lab.md)

```
tools/labmac.sh status [--host m1]                 # one capacity line first
tools/labmac.sh run [--host m4|m1] --ttl 1800 --env D2SCEN_STOP_AFTER_SPLIT=andariel bossarena -class Paladin -axis level -values 17 -gear T10 -merc on -attempts 1 -seed N
tools/labmac.sh tail JOB | cancel JOB | fetch JOB
```
M4 admits at most 4 slots, M1 (8 GB, Wi-Fi) one. Exit 75 means the host is full: other agents' jobs count (V 2026-12-05 15:55: M4 4 of 4, M1 2 of 1). The M1 is allowed for lab jobs since 2026-12-05 (owner), still only one slot and small rows, never the soaks.

## 3. Arena rows on the Windows PC lab (V, this card)

The PC is the owner's personal machine. Rules built into the tools: nice 19 and idle IO priority, 6 of the 8 cores of the Linux distro (`taskset`), at most 3 slots, a 12 GB cap by the distro's own memory limit, and an owner guard: nothing starts and a running job is stopped when the owner is using the PC.

```
tools/labwin.sh status                 # guard verdict, slots, recent jobs
tools/labwin.sh run [--ttl S] [--sc DIR] [--env K=V]... run|bossarena|staged [flags as tools/provingground/*.sh]
tools/labwin.sh tail JOB [-f] | cancel JOB | fetch JOB [DEST] | sync-corpus | setup
```
Same flags and result layout as `tools/labmac.sh`; results stay on the PC under `~/venuslab/runs/JOB/` (RUN.txt names the engine, its sha256, the bot tree and host role `winpc-linux`) until `fetch` copies them to `provingground-out/win-JOB`.

- Exit 75: the guard says the owner is using the PC (a window with a busy app in the interactive session, non-lab CPU above 40 percent, 3D GPU above 25 percent, or free Windows RAM below 8 GB), or the lab side is full (3 slots, memory under 5 GB, load per core above 2.0). Nothing was started.
- Owner watchdog: after the start `tools/labwin.sh` launches `tools/winlab/watch-winpc.ps1` as a Windows-side process (a CIM process, so it outlives the ssh session). Every 60 s it runs the guard; two busy answers in a row stop the job (`agentreap` of its group) and write `stopped: owner activity` to RUN.txt. It ends when the job has written `rc`. A stopped job is VOID for any gate.
- What is installed (V, inside the distro, user area `~/venuslab`): `sdk/go` (the dev host's Go 1.27.3), `engine/` (the lab engine of the nightly build, the same bytes as on the desktop worker, plus the libraries it was linked against and a loader wrapper `d2d.lab`, see below), `data/` (links to the MPQs of the owner's own game install in the distro; the eight MPQs are byte-identical to the worker host's), `corpus/` (hero corpus, `sync-corpus`), `runs/`, `procs/`, `tree/` (one unpacked tree per job, removed after 7 days). Nothing outside `~/venuslab` and the staging folder `C:\d2lab\venuslab` on the PC is touched; no Windows setting, service or scheduled task was changed.
- Engine and glibc (V): the nightly lab engine is a native Linux x86_64 build made on a rolling distro (needs glibc 2.44 and libstdc++ 3.4.36); the PC's distro has older ones, so `engine/d2d.lab` is a two-line wrapper that starts `d2d.real` through the bundled loader and libraries. The wrapper is what the runner hashes: `results.json` `d2d_sha256` is the wrapper's, the engine's own sha256 is `engine_sha256` in RUN.txt (bf8470cc... = the nightly engine on the worker host).
- Detached jobs (V): a process started over ssh must not be a child of the ssh session; the dispatcher starts the job with `setsid nohup`, waits 4 s and checks it is alive (a launcher that exits at once takes the job with it, V: first two tries died silently).
- Windows interop does not work from an ssh session (V: `UtilAcceptVsock ... 110`), so the Linux side cannot call `powershell.exe`; the guard runs on the Windows side only.
- The distro stays up while its runner session is open; if the owner reboots or closes WSL, jobs end (rc missing in RUN.txt, no `rc` line): rerun.

## 4. Twin check of the hosts (V, table below)

Same seed, same row, same bot source and the same engine bytes on the PC and on the worker host; the Mac uses its own native build. Outcome class and map are compared, not numbers (docs/research/seed-determinism-and-twin-2026-12-04.md: a seed fixes the world, not the run). Row: `boss.arena.andariel.paladin.level.17`, Paladin T10 gear, merc on, seed 9701 (registered in `data/seeds/heldout.d/venuslab.json`, a routing smoke, no gate).

| host (role) | engine | load1 | Andariel | time to kill (virtual s) | lowest life | potions | hits taken | runner | wall time of the cell |
|---|---|---|---|---|---|---|---|---|---|
| Windows PC lab, run 1 (winpc-linux) | nightly engine bf8470cc (same bytes) | 1.1 | killed | 65 | 43 % | 3 | 54 | GREEN, writes after start 0 | about 3 min incl. build |
| Windows PC lab, run 2 and run 3 (same seed again; run 3 after the file renames) | same | 0.95 / 0.0 | killed | 65 | 43 % | 3 | 54 | GREEN | about 3 min |
| worker host (the desktop worker, nice 19 beside 15 agents) | same bytes | 37.3 | killed | 94 | 92 % | 0 | 34 | GREEN | slot wait 7 min, then 2 min |

- Map (V): the first four `debug levelmap` response hashes of the d2dctl journals are identical on all three runs (534c83f8ba11, c78d1accea9a, 0373a4f2145c, bd6103b52041): the same world.
- Outcome class (V): the boss died in all three, no hero death, runner GREEN, `no_writes` true (setup writes only before the start; the row is CHEATED/IMPOSSIBLE-setup, mechanics only).
- Trajectory (V): the three PC runs agree on every number and on the first 1,265 of about 1,960 commands; the loaded worker host leaves the common path at command 119 and plays a different fight (slower kill, fewer potions). That is the finding of the 2026-12-04 twin research: a seed fixes the world and the class of outcome, not the run, and load changes how soon the paths part.
- Not the same bot bytes (U): `bot_sha256` is b3063ecd on the PC lab and 6fdff7d6 on the worker host for the same source tree and the same build flags (`go version -m` agrees); the cause was not chased (candidates: cgo link inputs of the two distros, a file of the working copy that the tree copy leaves out). Compare outcome classes, never a number, across hosts.
- Macs: not compared in this run, both minis were full (M4 4 of 4 slots, M1 2 of 1; V 15:55 to 16:05 EST).


## 5. Owner steps

- Ops repo: nothing required. The dispatcher does not use `labrun`; the PC is not a `labrun` host (a Windows host with a Linux distro needs the file mirror over scp, which `labwin.sh` already does). If the owner wants `labrun hosts` to list it, that is a separate ops change.
- Optional: the lab keeps working only while the distro stays up; the existing runner session keeps it up. A reboot of the PC needs no action beyond rerunning jobs.
- Never run lab work on the PC while the owner plays; the guard errs on the side of exit 75.
