# G1 Sorceress reading on pin d07a200e9c, 2026-12-27

Card g1sorc (TASK-76031), AC 1. Probe of ten Sorceress seeds on one pin, one attempt. Tags: V = read in the named file on the worker host (arm dirs under `.../exp-g1-sorc-2026-12-27/level.fresh-andariel-sorc-b-<seed>/`, files under `out/`), S = secondary (the brief, `ARM.txt` or `g1-notes.md` say so), U = unverified.

## Setup

- Pin: bot commit `d07a200e9caccd29d2bb523a622718a85327d305` (V: `ARM.txt` `pin`; `results.json` `official.bot_commit` and `ledger.jsonl` `bot_commit` read `d07a200e9c` on all nine judged arms). Engine `e882f88b` (V: `RUN.txt` `bin` and `tip` lines). Runner `official.code_on_main` true (V: results.json).
- Row `level.fresh-andariel-sorc-b`, class Sorceress, seeds 129348 to 129357, one attempt each, `parallel` 1, virtual cap 4000 min (V: `ARM.txt`, `results.json`). Knob `bot.deathPauseResumeMin=30` on every arm (V: `ARM.txt`). The scenario row is otherwise unchanged (S: `ARM.txt` claim text).
- Manifest sha256 `800ec695d73d...` (V: `ARM.txt`). The stop-loss rule was written before the first seed: 3 arms ended without a kill means FAIL (S: `ARM.txt`); it was not triggered (1 RED).
- Seeds 129348 to 129357 are listed with `registered_before_any_run` true (V: `seeds.json`); `label_basis.seed_registered` in each `results.json` not re-read (U).

## Table

| seed | label | writes after start (ledger.jsonl) | writes after start (d2cheat) | boss_killed | virtual min | wall min | clvl at kill | deaths | effcfg hash |
|---|---|---|---|---|---|---|---|---|---|
| 129348 | Earned, GREEN | 0 | 0 | ok | 1293.4 | 84.2 | 19 | 30 | ae314ba347fb |
| 129349 | not judged (VOID, stopped) | n/a | 0 (marker present, run stopped) | n/a | n/a | n/a | n/a | n/a | ae314ba347fb |
| 129350 | Earned, GREEN | 0 | 0 | ok | 1686.2 | 109.8 | 19 | 44 | ae314ba347fb |
| 129351 | Earned, GREEN | 0 | 0 | ok | 683.0 | 38.7 | 16 | 20 | ae314ba347fb |
| 129352 | Earned, GREEN | 0 | 0 | ok | 1338.6 | 104.5 | 19 | 35 | ae314ba347fb |
| 129353 | Earned, GREEN | 0 | 0 | ok | 1001.3 | 86.1 | 18 | 17 | ae314ba347fb |
| 129354 | Earned, GREEN | 0 | 0 | ok | 1046.5 | 88.4 | 18 | 26 | ae314ba347fb |
| 129355 | Earned, RED | 0 | 0 | ok | 1339.9 | 104.0 | 19 | 17 | ae314ba347fb |
| 129356 | Earned, GREEN | 0 | 0 | ok | 1549.9 | 97.5 | 19 | 33 | ae314ba347fb |
| 129357 | Earned, GREEN | 0 | 0 | ok | 1092.6 | 70.0 | 18 | 43 | ae314ba347fb |

Result: 8 of 10 kills, 8 GREEN Earned of the 9 judged arms (129348, 129350, 129351, 129352, 129353, 129354, 129356, 129357), 1 RED (129355), 129349 stopped before any outcome and not judged, writes after start 0 on every arm and 0 in total, median virtual minutes about 1193 over the 8 GREEN arms. Against the owner gate of 8 of 10 (S: decisions.md 2026-12-04 and 2026-12-20, as cited by the Paladin probe doc). The 8 of 10 reading counts a kill as runner status GREEN with the Earned label (S: `ARM.txt`).

Column sources:
- label: `ledger.jsonl` `run_label` (Earned on all nine judged arms) and `verdict` (GREEN or RED); `results.json` `status` agrees (V).
- writes after start, ledger: `ledger.jsonl` `writes_after_start` and `results.json` assert `no_writes` ("writes after start: 0") (V). 129349 has no `writes_after_start` key in its ledger line (the line is a VOID); its `reason` text says "writes after start: 0" (V).
- writes after start, d2cheat: run `d2cheat --ledger out/<scenario>_Sorceress_<seed>.cheats.jsonl ledger --since-run level.fresh-andariel-sorc-b_Sorceress_<seed>`, built from this worktree with `go build ./cmd/d2cheat`, read-only. It printed `writes after start: 0` with exit 0 on all ten arms, run id from the `runstart` entry in each `cheats.jsonl` (V: ran it). For 129349 the marker exists and the count is 0, but the run did not finish, so it carries no weight.
- boss_killed: `results.json` assert `boss_killed` ok on nine arms (the Andariel `killtime` line, V). On 129355 it is ok too (see the RED paragraph).
- virtual min, wall min: `results.json` `virtual_min`, `wall_sec` / 60 (wall includes the 90 s stop after the kill, `official.stopped_on` "boss_killed + 90 s", V).
- clvl at kill, deaths: last `minute` line of the bot log (`zstdcat out/*.bot.log.zst`, `clvl` and `deaths` fields) before the first Andariel `killtime` line (V). Deaths equal the count of `character died` lines on all nine arms, and the log-end values equal the kill values (V). `results.json` `state.level` read 90 s later is 19, 19, 16, 19, 18, 18, 19, 19, 18 in the table order of the judged arms (V).
- effcfg hash: `out/*.effcfg.json` `hash`; `results.json` `config_hash` is the same value on the judged arms (V). It is `ae314ba347fb` on every arm, including the knob `bot.deathPauseResumeMin=30`. The value `0140026caf78` named in the brief and in `ARM.txt` is the row hash at the pin WITHOUT the arm knob (S: `ARM.txt`, from `go run ./cmd/effcfg --scenario level.fresh-andariel-sorc-b --class Sorceress`), not re-run here (U). The two differ by the one knob; I did not re-resolve them.
- Deaths are high (17 to 44 per arm). The table reports them; whether the number matters for the gate is not judged here.

## The RED arm, 129355

Cause: not a death or timeout. Andariel was killed (assert `boss_killed` ok, virtual 1339.9 of the 4000 cap, V). The RED comes from the runner invariant `potion-not-drunk`: wanted 0 hits, got 1 hit (V: `results.json` asserts and `run.log`). The single hit is a `potion-not-drunk` WARN in the bot log on clvl 11, at the "Touch the cairn stones" quest step: life 38% under the 75% line, `beltHP=4`, no drink for 8 s, 14 hostiles (V: bot log, 2026-12-27 16:03 local, before the Andariel step). Writes after start were 0 and the label is Earned (V). By the rule of this attempt (kill = runner status GREEN, S: `ARM.txt`) it counts as not a kill. Whether the invariant is correct, or the bot misses drinks, is not judged here (U).

## 129349, stopped and not judged

On 2026-12-27 11:41 local a slot race let launcher subshells start extra arms (8 alive against a cap of 4). The lab lead stopped the four newest arms by exact name, by start order only, before any outcome (S: `STOPPED-SEEDS.txt`, `g1-notes.md`). 129349 (started 11:29) is one of them. Its ledger line is verdict VOID, "no measured event at game minute 134: stopped by request ... not judged; writes after start: 0" (V: `129349/out/ledger.jsonl`); there is no `results.json`. The seed is spent and never reused (S: `STOPPED-SEEDS.txt`). It is not counted as a kill, a failure or a VOID rerun. The brief's tally (8 GREEN, 1 RED, 1 not judged) is what the files give (V). Whether an add-on seed replaces it is outside this doc; the notes say replacement seeds go in a later add-on manifest (S), and none is in this reading.

## Impact note for later commits

Pin d07a200e9c is the current tip of this reading; impact note for later commits: not written. `git log d07a200e9c..origin/main` lists 249 commits (V: ran it); the first 40 are cards, merges, CI and docs work, but I have not classified the rest and make no judgement of their effect on bot behaviour (U). The method for such a note is `docs/probes/g1-impact-paladin-2026-12-27.md`; there is no Sorceress note. Until one is written, this reading is evidence for the pin only, not for later commits.
