# Night runbook 2026-12-10 (tools/night.sh)

> status: current for the tool, superseded in policy 2027-01-01 (owner, q2): the window and the 00:20 start-by refusal are history; the guards in tools/night.sh remain until the guard card removes them.

Owner of the sequence: the coordinator. All times EST. The script only prints, checks and, behind an explicit flag, arms. It never kills
anything and never touches the main checkout. Tested with fakes in `tools/night_test.sh` (not run against the real lab: U).

## Sequence

| Time | Command (from the nightsh or main worktree) | What it does |
|---|---|---|
| any | `tools/night.sh status` | load, disk, registered agents, soak dirs, d2d.current, Mac run-F tail, next step |
| 22:00 | `tools/night.sh pin --dry` then `tools/night.sh pin` | fetch origin; require `lastnote=` in tools/macsoak.sh on origin/main (macsoakfix #2772); advance the detached worktree `~/code/d2lod-wt/main-night` to origin/main; check `effcfg --app --check` is `bfaf8094fdc6`; print the diffstat of internal/combat boss nav town since `1767faa24`; write the commit to `~/.cache/tick/night-engine-commit.txt`. Refuses when load1/core is above 2 (`--force` overrides). |
| after pin | `tools/night.sh soak --dry` then `--go` | arms `WT=main-night tools/agentrun.sh linuxsoak5w --ttl 86400 -- ~/.cache/linuxsoak5/launch.sh`. Refuses if launch.sh is missing, WT is not the night worktree (the launcher's own default `soakh4` must not be used), macsoakfix is absent, HEAD differs from night-engine-commit.txt, or linuxsoak5w is already registered. launch.sh itself waits for 00:00. |
| 23:30 | `tools/night.sh flip --dry` then `--go` | prints the current d2d.current target and the rollback command, checks load, then `ln -sfn d2d.line20261209-e882f88b-linuxbuild d2d.current`. Run only when no runs are active. |
| 00:00 | `tools/night.sh drain --dry` then `--go` | sets LABFORK, PG_D2D_BIN (the e882f88b build), PG_DATA, PG_HERO_CORPUS; runs `andyrecert.sh drain --dry`; with `--go` starts `tools/agentrun.sh andyrecert --ttl 31000 -- tools/provingground/andyrecert.sh drain`. |

## Refusals worth knowing

- Drain after 00:20 and before 08:30: refused. A Sorceress slot needs 490 min and the window ends 08:30, so it cannot finish; there is no
  retry slot. Paladin slots (96 min) would still fit, but the script does not start a partial drain: run andyrecert.sh by hand if wanted.
- `--dry` wins over `--go`. `pin --dry` still runs `git fetch` in the night worktree (the only network call).
- Pin without `--dry` edits only the night worktree (a detached checkout) and the cache note.

## Rollback and checks

- Engine: the flip prints `ln -sfn <previous> .../bin/d2d.current`; the known good previous build is `d2d.rebase-20261208-e1c33aac-linuxbuild`.
  The first night run is the live smoke: if it does not start, roll back.
- Nothing here stops a run. To stop what the script armed: `tools/agentreap.sh linuxsoak5w` or `tools/agentreap.sh andyrecert` (by hand).
- Nightly timers stay stopped until 08:30 on 12-11 (`systemctl --user start d2-pg-nightly.timer d2-nightly-race.timer`).

## Overridable commands (tests)

`NIGHT_DATE`, `NIGHT_LOADAVG`, `NIGHT_NPROC`, `NIGHT_LABRUN`, `NIGHT_WT`, `NIGHT_CACHE`, `NIGHT_SOAK_DIR`, `NIGHT_LABFORK`, `NIGHT_ENGINE`,
`NIGHT_EFFCFG`, `NIGHT_BASE`, `MAC_LABRUN_HOST` (the Mac labrun host, as in tools/macsoak-gate-evidence.sh), `NIGHT_MAC_TAIL` (U: the Mac run-F samples path `~/macsoak-0.1.6/run-F/out/samples.log` is a guess from the run-C note).

## Not done here

The notes' drill-row, HELD GROUP 1 queue order and engine-pin write-ups are merge-queue work and are not part of the script.
