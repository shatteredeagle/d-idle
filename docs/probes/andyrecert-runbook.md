# Andariel G1 recertification runbook (card andyrecert)

> status: current. Defines the runs; nothing has been run (U). Why: weekly review 2026-12-09 actions A-2 and A-4, release gate G1 (8 Andariel kills of 10 per class) must hold on the SHIPPING engine (`release/fork-pins.json`, line `didle-line-20261209`, `e882f88bd`); all phase 2 evidence is on engine `d7e6d7769`.

## What runs
- `level.fresh-andariel-b-recert` (Paladin, seeds 6100-6109) and `level.fresh-andariel-sorc-b-recert` (Sorceress, 6110-6119): copies of the `-b` control rows (same start table, taps and knobs, default shipping config, no treatment knob). Fresh hero, zero setup writes, expected label Earned.
- Spares for VOID runs (a run cut by the window or wall cap before its budget): Paladin 6120-6123, Sorceress 6130-6133, used in order. All registered in `data/seeds/heldout.d/andyrecert.json` before any run.
- Cost (S, phase 2 doc): Paladin 64-96 wall min per run, Sorceress 318-490. 10 Sorceress runs plus 10 Paladin runs is about 12 slot-nights at 480 min; with 3 slots that is 4 nights: nights 1 to 3 three Sorceress each, night 4 the tenth Sorceress plus two slots of about 5 Paladin runs.

## Prerequisites (worker host)
1. A lab build of the shipped commit, its file name holding the first 8 characters of the pin (`d2d.<line>-e882f88b-linuxbuild`); `andyrecert.sh` refuses any other `PG_D2D_BIN` and records `engine e882f88b` in each run's `RUN.txt`.
2. Capacity check first: the worker-host top check from AGENTS.private.md (idle plus nice at least 25 percent); at most 3 concurrent, hidden instances only.

## Night 1 (start at 23:00 EST, repeat every night until the queue is done)
```
cd <worktree on origin/main that holds this card>
export PG_D2D_BIN=$HOME/d2d-lab/fork/bin/d2d.<line>-e882f88b-linuxbuild PG_DATA=$HOME/d2d-lab/data PG_HERO_CORPUS=$HOME/d2d-lab/hero-corpus
tools/provingground/andyrecert.sh drain --dry     # what it would take tonight
tools/agentrun.sh andyrecert --ttl 30000 -- tools/provingground/andyrecert.sh drain
```
`drain` runs 3 slots; each takes the next undone queue entry (Sorceress first) that still fits before 07:00 EST (Sorceress needs 490 min left, Paladin 96), and exits when none fits. Results land in `~/.cache/andyrecert/sum/<row>-<seed>/` (`RUN.txt` with `rc`, `out/*/results.json`). A run is done when its `RUN.txt` has an `rc` line. Re-running `drain` the next night skips done runs; a run killed at 07:00 has no `rc` line: delete its folder to retry it, or leave it and use the next spare if its seed went VOID.

## Judge (any time, reads files only)
```
python3 -I tools/provingground/andyrecert.py report --ledger <ledger.jsonl> --write docs/probes/andariel-table-e882f88b-$(date +%F).md
```
Prints `Paladin: kills x of 10` and `Sorceress: kills x of 10` and the line `GATE G1: MET` or `GATE G1: PARTIAL`; the written file is what `release/gates.json` G1 matches (`docs/probes/andariel-table-*.md`, marker `^GATE G1: MET`). MET needs 10 valid runs per class, at least 8 each with the `boss_killed` assert ok, ledger label Earned, writes after start 0 and engine the pin. VOID runs (no measured event) are skipped and replaced by spares; a run on another engine is VOID. Without `--ledger` no run reads Earned, so the gate stays PARTIAL.
Offline test: `python3 -I tools/provingground/andyrecert_test.py`.
