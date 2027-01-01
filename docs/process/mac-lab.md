# Mac lab: run Proving Ground jobs on the Mac minis (card maclab, 2026-12-04)

> status: current. Owner decision 2026-12-04: the testing lab (Proving Ground, boss arena, staged-tier chains, nightly lab runs; not the builders) runs on the Mac minis so the worker host is free for the owner. Plan and measurements: docs/research/mac-lab-fleet-2026-12-04.md. Tags V (measured this run), S, U.

> Note 2027-01-02 (owner, Orrery pilot, docs/decisions.md): until the Orrery cutover `labrun` is the fallback; the destination is `lab submit`. The `labrun` and `tools/labmac.sh` commands below are the labrun-era form.

> Amended 2027-01-01 (owner, questions 2 and 16): the worker host is open all day; the Mac minis are extra capacity, not a way to keep the worker free. The slots switch below is a coordinator tool, not a lab-arm rule.

## One page for agents

```
tools/labmac.sh setup                      # once per host: shims, engine record, dirs on the Mac (V: 9 s)
tools/labmac.sh sync-corpus                # once, and after a new hero set: hero corpus to ~/maclab/corpus
tools/labmac.sh run [--host m4|m1] [--ttl S] [--sc ROWSDIR] [--env K=V]... run|bossarena|staged [runner flags]
tools/labmac.sh status | tail JOB [-f] | cancel JOB | fetch JOB [DEST]
tools/labmac.sh official [--host m4] [--dry] (--seeds "S S" | --seeds-file F) ROW   # certifying run, label OFFICIAL (below)
```
- `run` checks capacity first (exit 75 = busy, nothing started), mirrors the repo with `labrun` (tree = the worktree you run it from), starts `tools/mac/pg-mac.sh` detached and prints the job id. Runner flags are those of `tools/provingground/run.sh` / `bossarena.sh` / `staged.sh` unchanged; `-out` is set for you.
- `--sc DIR` copies a local scenario dir (rows that are not in the repo) and passes it as `-dir`. `--env D2SCEN_STOP_AFTER_SPLIT=andariel` ends a boss row after the split so `results.json` is written (otherwise the hero keeps playing until the ttl).
- Results stay on the Mac in `~/maclab/runs/JOB/` (RUN.txt names engine, sha and bot tree; `out/`, `log`); `fetch` copies them to `provingground-out/mac-JOB`. Runs older than 7 days (`MACLAB_KEEP_DAYS`) are deleted at the next job start.
- Examples: `tools/labmac.sh run --sc rows run -id loadout.pallheld-t18 -class Paladin -parallel 3` | `tools/labmac.sh run bossarena -class Paladin -axis level -values 15,17 -gear T10 -merc on -attempts 8` | `tools/labmac.sh run staged Paladin 421` (needs `tools/provingground/staged.sh`, card stagedtier).
- Ledger rows carry host role `mac-m4` / `mac-m1`: never mix them into a Linux stability streak. A lab result names the engine: `~/maclab/engine/ENGINE.txt` (commit and sha256), printed in RUN.txt.

## Disk guard and prune
The M4 once ran out of disk (170 finished run dirs of about 2 GB) and five jobs died in the Go build. Guards now: `tools/mac/capacity-mac.sh` answers NO (`disk free N GB < 15 GB after prune`, exit 75) when the data volume has under `MAC_MIN_FREE_GB` (15) free, after first pruning runs older than `MAC_PRUNE_HOURS` (6). `tools/labmac.sh prune [--host m4|m1] [--hours N]` removes finished `~/maclab/runs/*` dirs older than N hours (default 6) and prints what it removed and the free space; it never removes a dir whose job id is listed by `labrun jobs` as running or appears in a running process, nor one touched (dir, `log`, `RUN.txt`) within N hours, so fetched-but-unread evidence survives its first hours. `labmac.sh run` and `official` prune (6 h) before the capacity check when under `MACLAB_PRUNE_BELOW_GB` (25) is free. `labmac.sh fetch JOB --prune` deletes the Mac copy right after a clean copy. Offline tests: `tools/labmac_test.sh`, `tools/mac/capacity-mac-test.sh` (fake ssh, rsync, labrun, df).

## Host names (not in the repo)
`tools/labmac.sh` reads `~/.config/d2lab/labmac.env` (or the environment): `MACLAB_M4_LABRUN`, `MACLAB_M1_LABRUN` (the names `labrun hosts` shows), `MACLAB_M4_SSH`, `MACLAB_M1_SSH` (ssh aliases), `MACLAB_CORPUS` (hero corpus dir to copy). Without them it stops with "set ...".

## Slots, admission, limits
- M4: at most 4 slots; M1 (8 GB, Wi-Fi): 1. `tools/mac/capacity-mac.sh` is the check (read-only; a machine guard, not a load policy, owner Q16): NO (exit 75) when memory free (`memory_pressure`) is below 25 percent or would fall under 15 percent after the new slot (1 GB each), swap used grew by more than 512 MB in 10 minutes, load1 per core is above 2.0, or the slot cap is reached. Resident old swap that does not grow is ignored (coordinator measurement 2026-12-04). `tools/d2dslot.sh` calls it for every slot on macOS; `-parallel` above the cap is clamped.
- Never stop or touch the soaks (`~/didle-0.1.4`) on either mini. Hidden/lab only, `nice -n 19`, no sudo, no Homebrew.
- The M1 is for one slot or a small run, not a lab host: check `labmac.sh status --host m1` first.

## What is installed on a Mac (V)
`~/maclab/{bin,engine,corpus,sc,runs,procs,pg,chains,data}`; `bin/` has the Go `flock` and `setsid` of tools/macshims and a `sha256sum` wrapper; `data` is a link to the read-only game folder; `engine/d2d.lab` is the native lab engine (commit d7e6d7769 of the lab line `rebase-20261130-d7e6d776`, game-only Release build, copied from `~/lab-trial/build/eng-b`, sha256 in ENGINE.txt). No LaunchAgent is installed; no system setting was changed. Jobs are detached by labrun (nohup) and survive the ssh session, not a reboot or a logout.

## Switch for the worker host
`echo 0 > ~/.config/d2lab/slots` on the worker host: `tools/d2dslot.sh run` exits 75 and names this page; running slots finish. `1` allows one slot, deleting the file restores 7; `D2D_SLOTS` in the environment wins. While migrating run there only at nice 19.

## Owner steps (nothing here was run: it needs sudo)
M1, so unattended runs survive: `sudo pmset -a sleep 0 disksleep 0 displaysleep 10`, `sudo pmset -a autorestart 1`, `sudo pmset -a womp 1`; automatic login for the soak user; a wired adapter if possible. M4 already has `sleep 0`, `autorestart 1`. Both: a reboot without auto-login stops jobs.

## Known gaps
- `featuresoak-row.sh` uses bash 4 (`exec {fd}>`): not ported. Linux-only Go packages stay on the worker host.
- Nightly on a Mac (`tools/mac/pg-mac.sh nightly`, ops `PG_NIGHTLY_HOST` set to the M4 labrun name) is U: no night has run there.
- The macOS CI engine job (fork branch `didle/mac-lab`) is not the engine used here; the native build is (decision 6 of the plan doc).

## Certifying runs (`labmac.sh official`, card officialtool)
The labrun mirror has no `.git`, so a row run there is EXPLORATORY for the OFFICIAL axis; its run label (Verified, Earned or Unverified) is computed from `MIRROR_FACTS.json`, which `labmac.sh run` writes and sends (docs/process/run-labels.md). `official` ships a git bundle of origin/main (the Mac keeps a bare mirror in `~/maclab/official/mirror.git`; later runs ship only the new commits), clones it at the current HEAD, and runs `tools/mac/official-mac.sh drive` from the clean clone: `-dir` inside the repo, `-parallel 1`, one attempt per seed, host busy (75) retried. Refused locally: a dirty tree (untracked files count) or a HEAD that is not on origin/main. `D2D_ENGINE_COMMIT` is the 40-hex commit in `~/maclab/engine/ENGINE.txt` and `D2D_DATA_VERSION` is `1.14d Patch_D2.mpq sha256:<hash of the data folder's Patch_D2.mpq>`; both are read on the Mac and the run stops with exit 3 when either is missing (nothing is invented). `fetch JOB` copies `~/maclab/runs/<stamp>/seed-N/` and writes `ledger.jsonl` (the runner's lines, per seed) and `results.tsv`. `--dry` does the guards, bundle, clone and the two reads, then removes the clone. The seeds must be registered and merged first (docs/official-rows.md).
`virtual_min` in a result is the last `pace` line (one per wall minute) or the last `vtMs` of the bot log, whichever is larger: rows that finish in under a wall minute (Andariel from town, 30 to 40 s) read 0.0 before card officialtool because no pace line existed. `load_start`/`load_end` stay 0 on the Mac (U, not looked into).
