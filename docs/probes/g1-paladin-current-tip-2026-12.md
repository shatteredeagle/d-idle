# G1 Paladin reading on the current tip, 2026-12-22

Card g1pal (TASK-75256), AC 2. Probe of ten fresh Paladin seeds on one pin. Tags: V = read in the named file on the worker host (arm dirs under the night-2026-12-18-L cache, `SXP<seed>/level.fresh-andariel-b-recert-<seed>/out/`), S = secondary (a doc or card says so), U = unverified.

## Setup

- Pin: bot commit `cf5d8010d9` (V: `results.json` `official.bot_commit`, `ledger.jsonl` `bot_commit`, `ARM.txt` `pin`), an ancestor of main (V: `git merge-base --is-ancestor`). Engine `e882f88b` (V: `RUN.txt`). No knobs (V: `ARM.txt`).
- Row `level.fresh-andariel-b-recert`, class Paladin, seeds 6120 to 6123 and 6140 to 6145, one attempt each, `parallel` 1 (V: `results.json`).
- Seeds registered before the run in `data/seeds/heldout.d/andyrecert.json` spare_seeds (S: card g1pal result; `label_basis.seed_registered` true is V in every results.json).

## Table

| seed | label | writes after start | boss_killed | virtual min | wall min | clvl at kill | deaths | effcfg hash | results config_hash |
|---|---|---|---|---|---|---|---|---|---|
| 6120 | Earned | 0 | ok | 201.5 | 14.0 | 13 | 1 | 4eb96e13de5b | 4eb96e13de5b |
| 6121 | Earned | 0 | ok | 217.9 | 14.9 | 13 | 3 | 4eb96e13de5b | 4eb96e13de5b |
| 6122 | Earned | 0 | ok | 210.6 | 14.9 | 14 | 3 | 4eb96e13de5b | 4eb96e13de5b |
| 6123 | Earned | 0 | ok | 282.1 | 16.9 | 14 | 1 | 4eb96e13de5b | 4eb96e13de5b |
| 6140 | Earned | 0 | ok | 192.3 | 13.6 | 13 | 2 | 4eb96e13de5b | 4eb96e13de5b |
| 6141 | Earned | 0 | ok | 169.2 | 12.3 | 13 | 3 | 4eb96e13de5b | 4eb96e13de5b |
| 6142 | Earned | 0 | ok | 178.3 | 9.6 | 11 (12 at run end) | 0 | 4eb96e13de5b | 4eb96e13de5b |
| 6143 | Earned | 0 | ok | 179.0 | 10.5 | 12 | 2 | 4eb96e13de5b | 4eb96e13de5b |
| 6144 | Earned | 0 | ok | 245.4 | 14.2 | 13 | 3 | 4eb96e13de5b | 4eb96e13de5b |
| 6145 | Earned | 0 | ok | 166.1 | 10.1 | 12 | 2 | 4eb96e13de5b | 4eb96e13de5b |

Result: 10 of 10 kills, all GREEN, label Earned, writes after start 0, median virtual minutes about 197 (V: computed from the column). Against the owner gate of 8 of 10 (S: decisions.md 2026-12-04 and 2026-12-20) and the 0.1.9 reading of 5 of 10 (S: card g1pal result).

Column sources (V):
- label, writes after start: `ledger.jsonl` `run_label` and `writes_after_start`; `results.json` assert `no_writes` ok ("writes after start: 0").
- boss_killed: `results.json` assert `boss_killed` ok (the Andariel `killtime` line).
- virtual min, wall min: `results.json` `virtual_min`, `wall_sec` / 60 (wall includes the 90 s stop after the kill, `official.stopped_on`).
- clvl at kill, deaths: the last `minute` line of the bot log (`zstdcat out/*.bot.log.zst`, `clvl` and `deaths` fields) at or before the Andariel `killtime` line. Deaths agree with the count of `character died` lines on all ten seeds. `results.json` `state.level` is read 90 s after the kill (13, 13, 14, 14, 13, 13, 12, 12, 13, 12) and differs from the table only on 6142 (V).
- effcfg hash: `out/*.effcfg.json` `hash`. results config_hash: `results.json` `config_hash`. They are the same value because `cmd/d2scenario/run.go` `writeEffectiveConfig` returns the hash of the dump it writes (V: code read).

## The hash question: 4eb96e13de5b versus 39f8bed6fe65

They are two different identities, not a drift.

- `4eb96e13de5b` is the hash of the effective config resolved in scenario mode for this row (V: effcfg dump has `mode` "scenario", `row` "level.fresh-andariel-b-recert", `overlay` false). Computed by `cmd/d2scenario/run.go` `writeEffectiveConfig` via `effcfg.Resolve` with `ModeScenario`, row and class. The row layer sets six knobs (`boss.retreat`, `leveler.gearScore`, `quests.andarielGateLevel`, `quests.board`, `resource.gearDecisions`, `resource.pointsDecisions`, source `scenario-row`; V: dump) and none of the app presets.
- `39f8bed6fe65` in `release/gates.json` is the hash of `go run ./cmd/effcfg --app`: mode `app`, overlay true, with the app didle and player presets (for example `items.advisor`, `merc.auto` 0, `resource.povertySellMin` 8; V: ran `go run ./cmd/effcfg --app` in this worktree on current main, printed `39f8bed6fe65`, `mode` app). The pin is the same value at the run's tip (V: `git show cf5d8010d9:release/gates.json`). Its guard is `tools/ci/cfgpin_check.sh`, which compares the pin only to `effcfg --app`.
- The hash covers the whole Config JSON (`internal/effcfg/effcfg.go` `hash()`: sha256 of the marshalled config minus Hash and Warnings; V: read), so mode, row, overlay and env layers alone make the two differ.

Does G1 require them equal? No. The G1 text (`docs/process/gate-evidence-plan-2026-12-10.md` section 1; decisions.md 2026-12-20) asks for earned kills on the current shipping engine, writes after start 0, one attempt per code version, and the line `GATE G1: MET (Paladin <k> of 10 ..., engine <hash>, writes after start 0)`. It names the engine, not a config hash, and `tools/ci/cfgpin_check.sh` never looks at a scenario hash (V: read). The scenario row is a test fixture that differs from the shipped app on purpose (the `scenario-row` knobs above; whether the row's knobs are a fair stand-in for the shipped app preset is U, the gate text does not say). Recommend the report record both hashes and the label "row config vs app config", which this doc does. If the owner wants the G1 reading bound to the shipped config, that is a new rule (U), not an existing one.

## Card text proposed for TASK-75256 (not edited here)

- AC 2: tick; add `evidence: docs/probes/g1-paladin-current-tip-2026-12.md (branch agent/g1paldoc)`.
- Replace "(difference not explained here)" with: "the two hashes are different identities: 4eb96e13de5b is the scenario-mode hash of row level.fresh-andariel-b-recert, 39f8bed6fe65 is the effcfg --app hash; G1 does not require them equal (probe doc, hash section)".
- Delete the last sentence ("The probe doc table (AC 2) is still to be written").
