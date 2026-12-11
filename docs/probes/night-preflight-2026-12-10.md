# Night pre-flight, worker window 2026-12-11 00:00 to 08:30 EST (checks only, nothing started)

> status: current. Author: agent nightpre. Tags: V = run or read today on the worker host (2026-12-10 about 12:50 EST), U = unverified. Plan: `docs/probes/night-plan-v2-2026-12-10.md`.

## Go/no-go
| # | item | result |
|---|---|---|
| 1 | andyrecert (3aa84dde4) and nightv2 (c99cbbe37) on origin/main | GO (V `merge-base --is-ancestor`); `andyrecert.sh` has `ANDY_WIN_START/END/SLOTS` (V grep) |
| 2 | drain dry run, engine, sha | GO. Needs `export LABFORK=...` on its own line first (in one `export` statement `$LABFORK` expands empty and the engine path becomes `/bin/...`). Engine found, pin e882f88b, sha256 equals a176430d... (V). Dry run lists Sorceress seeds from 6114; claims are not made in `--dry`, so repeated seeds across slots are expected (V) |
| 3 | soak E prep | GO with a fix. `PREP_ONLY=1` prints `prep ok` (V: bundle sha 997cf512..., bot commit 1767faa24, cfg bfaf8094fdc6). `macsoak.sh` on main has the h4 record-only floor (V). Hero Soakg: no files under run-E (V, game dir has no key or saves). FIX: the launcher's default `WT=the soakh4 worktree` no longer exists (V); arm with `WT=a clean main worktree` or any clean main worktree |
| 4a | slots and capacity | GO with a watch item: `d2dslot.sh status` shows 7 slots (0-3 free, 4-6 admission-gated, V). The soak is not a d2d slot. Load now 39 on 16 cores (V `uptime`: daytime agents act2m4, decomp61d, plus the production container). The 00:00 start needs load1 per core at most 1.5; re-check at 23:30 |
| 4b | disk | GO: root 292 G free (83 percent), the cold disk 1.5 T free (V) |
| 4c | stale processes | GO: agentreap list shows only act2m4, decomp61d (2), macsoak016c; the `didle` tester container is the production stack, leave it (V) |
| 4d | nightly timers | GO: `d2-pg-nightly.timer` and `d2-nightly-race.timer` show no next run (stopped, V) |
| 4e | placerlive row | GO: `vault.placer-player-chain` in `scenarios/vaultplacer.json` on main (V) |
| 4f | `drill.act1.kill-to-sail` row | NO-GO: not on main. It exists only on branch `agent/hopreview` (unmerged, `questdrill.json` line 5036, V). FIX: merge hopreview before 23:30, or drop the row from the leftover-slot list (main has `drill.act1.sail`) |
| 5 | command order | see below |

## Command order (EST)
Common env (LABFORK, LABDATA, LABHERO come from tools/env.sh), then `export PG_D2D_BIN=$LABFORK/bin/d2d.line20261209-e882f88b-linuxbuild PG_DATA=$LABDATA PG_HERO_CORPUS=$LABHERO`. Work from a clean main worktree W (not `~/code/d2lod-bot`, which sits on a branch).

22:00 arm both waiters (they wait for 00:00 themselves):
```
cd W && tools/provingground/andyrecert.sh drain --dry
cd W && WT=W tools/agentrun.sh linuxsoak5w --ttl 86400 -- ~/.cache/linuxsoak5/launch.sh
cd W && ANDY_SLOTS=4 tools/agentrun.sh andyrecert --ttl 86400 -- tools/provingground/andyrecert.sh drain
```
23:30 load check, then flip:
```
top -bn2 -d1 | grep '^%Cpu' | tail -1; awk '{print $1}' /proc/loadavg
ln -sfn d2d.line20261209-e882f88b-linuxbuild $LABFORK/bin/d2d.current
# rollback: ln -sfn d2d.rebase-20261208-e1c33aac-linuxbuild $LABFORK/bin/d2d.current
```
Today `d2d.current` points at the e1c33aac build (V); the drain uses PG_D2D_BIN directly, the flip matters for the flex-slot rows only.
00:00 soak and drain start by themselves; confirm with `tools/agentreap.sh --list` (linuxsoak5e, andyrecert) and `tools/d2dslot.sh status`.
01:00 speed reading and add-more decision: section 4 of the night plan (threshold 5.6 virtual s per wall s, load1/core 1.5).
08:30 `tools/agentreap.sh andyrecert; ... andyrecert2; ... nightv2; ... linuxsoak5e; tools/agentreap.sh --list`.
