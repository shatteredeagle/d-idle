# d2-recon run records for Arach, Fetish, Vampire: what we can repeat

> status: research, 2026-12-17, card `reconruns` (TASK-2086). Docs only: no game, no emulator run, no Go change. Consumer: the fidelity open items card ([fidelity-open-items-2026-12-05.md](../fidelity-open-items-2026-12-05.md)). Sibling: [recon-intake.md](recon-intake.md) (same clone, commit `a2912c1`). Nothing is copied from the source project: names, run ids, counts, command shapes and short paraphrase only (docs CC BY 4.0, code MIT).
> Tags. **V** read by me in the local clone at the cited place (the clone's line numbers, good to a few lines). **U** not run by us: every count below is d2-recon's own claim; "upstream [C]" = they say it was checked by running game code, "upstream [I]" = read only. **J** a claim I did not open. A [C] of theirs is still U for a PR; our emulator stays the authority on a conflict.

## 0. Result in eight lines

1. The clone holds the run RECORDS (prose, counts, command lines in `docs/findings/ai/experiments.md`), not the run LOGS: the clone has no `workspace/` directory, no `*.log` and no `check*.txt` (V, directory listing and a name search inside the clone). Their commands read `workspace/logs/...`, which is their machine. So nothing here can be re-run from the clone alone (U for every count).
2. Two kinds of record exist for each of the three rows: (A) a no-game emulation of the think's first boundary on synthetic cases (Ghidra p-code emulator; only Fetish has one: `run:2026-10-30-ai-cat-emu-2`; Arach and Vampire were "not emulated", ai/0003 section 3); (B) game logs of real monsters (gdb logger on a Wine slot) checked by a model, with first-boundary and resume figures.
3. Arach: 119 decisions compared at the first boundary (one outcome), 75 decisions resumed in the 84 tour logs, 46 in the block check. The lay arm, the retreat arm (`v14` = 1) and the `St3or19` arm were reached by no log (upstream [I]).
4. Vampire: 43 (rev 4 logs), 56 (rev 6 logs), 100 decisions in the block check (99 ok, 1 stopped, 0 mismatches). The melee arm of step 2, the whole flee branch and the `Skills` helper are reached by no log (upstream [I]).
5. Fetish: 316 decisions resumed (rev 4), 4 first boundaries emulated on 240 synthetic cases, but the emulated boundaries draw nothing, so no control separates them (their own words). The hit-and-run arm (`v14` 2) is reached in the logs only on one dominant path (243 of 316 take one path).
6. Our counterparts are not their harness. The repeatable one is ours: `tools/emu/mai3_run.sh` replays game.exe's real think bodies on synthetic scenes against d2d `rules::mon_think` (worker host, no game). It already lists Arach, Fetish and Vampire. Their model tools (`ai_t28_check.py`, `ai_model_check.py`) cannot be pointed at our data: they need their log format (`AID`, `AIB`, `AIR`).
7. A game-side repeat needs the lab binary and the fork verbs (section 5): `debug goto`, `debug spawn`, then read the acts per think. The log lines have no counterpart in d2d; we compare acts, not boundary calls.
8. Nothing here is a PR candidate; every comparison with d2d is a proposed differential.

## 1. Files read

All inside the local read-only clone `diablo-2-recompilation` (the d2-recon project) at commit `a2912c1` (`git log -1` in the clone, V); the clone sits beside the other prior-art checkouts in the lab's prior-art directory (listed by `ls`, no root-wide find).

- `docs/findings/ai/experiments.md`: run entries `run:2026-10-30-ai-cat-emu-2` (89 to 141), `run:2026-11-03-ai` (772 to 800), `run:2026-11-03-ai-3` (902 to 931), `run:2026-11-04-ai-resume` (941 to 956), `run:2026-11-04-ai-r5` (1015 to 1067), `run:2026-11-04-ai-t28` (1076 to 1082), `run:2026-11-04-r72` (header only; the S1d addendum lines by grep, 1138 to 1140), `run:2026-11-15-ai-tour-1` (1291 to 1404), the tour-3 summary (1745 to 1770, by block), greps for `arach`, `R26`.
- `docs/findings/ai/0003-pool-b.md`: section 2.10 Arach (369 to 392), 2.12 Vampire (426 to 470, compact block start), 2.14 Fetish (530 to 563), section 3 emulation (564 to 600).
- `docs/findings/ai/0015-phase2-first-run.md` (greps), `0017-phase2-second-run.md` (180 to 215, 299 to 330 by block and grep), `0018-phase2-third-run.md` (35, 49, 50 by grep), `0005-pool-d.md` (Fetish related, by grep), `0014-community-cross-check.md` (C35, C42 by grep).
- `docs/specs/monsters/ai/catalogue.md`: R26 (855 to 900). `docs/specs/monsters/ai/README.md`: the H1 table (545 to 580).
- `tools/gdb/ai.py` header (1 to 60: the log line tags), `tools/ai_sessions.py` (the case table, grep and lines 106 to 140), `tools/ai_tour.py` (grep), `tools/ai_t28_check.py` header, `tools/ai_first_check.py` header.
- Ours: `tools/emu/mai3_ais.py` (header, `EXTRA`, `FLAGS0_IDLE`), `tools/emu/mai3_run.sh`, `tools/emu/mai3_mm.py` (header), `tools/emu/mf1_replay.sh` (header), `tools/emu/run-on-worker.sh` (header), `docs/research/priorart/arach-walk-check.md`, `docs/research/act1-monster-fidelity-2026-12-04.md` (greps), `docs/forkdbg.md` (grep), `docs/research/priorart/recon-intake.md`, `docs/research/priorart/engine-knowledge-2026-12-05.md` (greps).

Not opened (J): `findings/ai/0008`, `0016` to `0020` beyond the greps above; the `tools/ai_resume.py`, `tools/ai.py` and `tools/ai_model_check.py` bodies (headers and the experiment entries' own descriptions only); `re/ghidra_scripts/EmuBoundary.java`.

## 2. The records, per row

Common frame of the game-log records (B): game 1.14d expansion, Normal, one Sorceress character with Teleport and Nova (a level-85 sample built by a recipe, `CombatSor`), a gdb logger (`tools/gdb/ai.py` revisions 2 to 8, sourced by `ai-g4.gdb`) that logs one line per AI event, a pilot (`d2pilot.py`: waypoint, Nova sweep 130 to 300 s) steered by `tools/ai_sessions.py` cases, one fresh game process per case from the second batch on, a map seed per case (V, `run:2026-11-03-ai` and `-ai-3` setups, `-tour-1` setup). Their tag is "no breakpoint writes game memory" (rule 17) except the one Greater Mummy corpse probe (not relevant here).

Log lines (V, `tools/gdb/ai.py` 1 to 60): `AGM` (game pointer), `AIN` (event entry), `AID` (the think call, the decision's inputs: unit, class, AiCtl state, aip words, skills, target, distance, seeds), `AIB` (a boundary-function call from the think: function, return address, seed, AiCtl words 0x14/0x18/0x1C), `AIR` (its return), `MSM0`/`MSM1` (`MonSetMode` entry and exit), `PP0`/`PP1` (`PathPlan`), `SST0`/`SST1` (skill start), `AIL` (600-call limit reached), `AIX` (event exit), plus `R7W` word lines from revision 7. A decision = the lines that share `k`.

### 2.1 Arach (row 26, think `0x005F4510`, 7 records `arach1..arach7`)

| # | Record (their id) | What it ran | Inputs / state | Expected result (their claim, U for us) | Tag |
|---|---|---|---|---|---|
| A1 | `run:2026-11-03-ai` (first lane run, plan 0052 phase 2) | game logs, 31 case logs in 9 launches; Arach decisions: 73 of the first-boundary 119 | stage cases from `ai_sessions.py` (which stage held Arach is not stated in the entries I read: U), seed per launch 5201 to 5502 | first boundary `UnitLifePct(U)` at `0x005F4544`, one outcome | V read; run claim U |
| A2 | `run:2026-11-03-ai-3` | game logs, 21 kept sessions, rev 4 logger | seeds 5801+launch (batch 1), 5901+launch (batch 2) | 28 more Arach decisions at the same boundary (73 + 28 + 18 = 119) | V read; U |
| A3 | `run:2026-11-04-ai-r5` | game logs, 17 launches, rev 6 logger | seeds 5201 to 5901 per the case list in the entry | 18 more; S1b block model: R26 46 decisions, all fork-free, 0 mismatches, 91 calls past the first | V read; U |
| A4 | `run:2026-11-15-ai-tour-1` case `t-a1-catacombs` | game log, rev 7 logger, one fresh process | seed 7159, route `("stage", "1,9", 200)` (Catacombs, level 35 pool: bighead2, fallenshaman4, arach1), launch L4, 402 decisions, 247 s wall | R26 29 decisions (R4 94); first-call outcomes 5 over the 29; the resume flip lists row 26 with 29 fork-free decisions; `ai.py check` 0 mismatches over the 12 logs | V read; U |
| A5 | the 84-log summary (tour 1 to 3) | model check + resume over all logs | the tour cases of `tools/ai_tour.py` | row 26 own think: 75 decisions, 145 calls past the first, 7 of 7 two-way sites failing alone: sentence H1 met on the logged paths | V read; U |
| A6 | `ai-0003` section 2.10 | none (reading) | the instructions `0x005F4510` to `0x005F4840` | pseudocode of 9 steps; `UnitLifePct` first callee | upstream [I] |

Arms reached in the logs (block check R26): retreat state `v14` = 1 never; `v14` = 0 or 2; out of melee range `St3or19` 0, `v18` = 1 walk (15), the `v1C` count with the approach draw at `v1C` = 1 (3), `Ring(6)` (9), `Idle(15)` (18); one melee decision (`v14` <- 2, no A1, life at or above `aip(5)`, `Idle(15)`). Never reached by any log, therefore upstream [I]: step 2 (the retreat), the wrap past 20, `St3or19`, step 5's A1, step 6's walk, steps 7 to 9 (Spider Lay, `StepAway(t, 8, 0)`) (V, catalogue R26p, 891 to 893).

### 2.2 Vampire (row 28, think `0x005F4A70`)

| # | Record | What it ran | Inputs / state | Expected result (their claim, U) | Tag |
|---|---|---|---|---|---|
| V1 | `run:2026-11-03-ai-3` | game logs, 21 sessions, rev 4; Vampire stages in the case table: Catacombs 2 to 4 (Level 3 holds Vampires), Arcane Sanctuary, Travincal, Durance 2 | seeds 5801/5901 + launch | 43 decisions: first boundary 43 of 43 with one predicted outcome; resume: 43 resumed, 0 mismatches, 172 calls, 129 past the first; "short" of the 50 floor | V read; U |
| V2 | `run:2026-11-04-ai-r5` | rev 6 logs, 17 launches (cases include `a2-arcane`, `a3-travincal`, `a1-marsh` ...) | as the entry's case list | 56 decisions reached; 168 calls; 15 of 15 two-way sites fail alone; "Vampire reaches 50" prediction held | V read; U |
| V3 | `run:2026-11-04-ai-t28` | no game; `tools/ai_t28_check.py LOG...` over the 21 rev 4 and 18 rev 6 logs | from `workspace/logs/ai`, then once with each `--control always-y/b0-first/no-second/byte3` | `decisions=100 ok=99 mismatches=0 stopped=1` (a return site not armed, case `a2-arcane` launch L8); arms reached: far-wait 13, far-walk 12, in-pair 13, in-walk 4, keep-idle 17, keep-step 2, keep-walk 10, melee-a1 2, melee-idle 1, melee-pair 1, engaged-flee 1, `T56` at `0x005F4E55` 17 and at `0x005F4F46` 6; `Pair` Skill1 8, Skill4 6; controls: byte3 fails 23, no-second 2, always-y 1, b0-first 0 (it passes because that arm is never reached) | V read; U |
| V4 | `ai-0003` section 2.12 plus the S52a compact block | reading | instructions `0x005F4A70` to `0x005F4FCC` | the block with draw order (the draw at `0x005F4B0D` comes first) and the flee velocity guard (`p = Velocity > 0 ? clamp(Run*100/Velocity - 100, 0, 120) : 0`, `0x005F4BC0` to `0x005F4BEC`) | upstream [I] (guard read from the bytes, refinement entry) |

Never reached by any log: step 2's melee arm, the fleeing arm (`v14` = 2) except 1 decision "engaged-flee", `Skills`, and `T56` at `0x005F4D83` (V, t28 entry conclusion). `aip5` is a bit set (bit 0 pair, bit 1 Skill2 Firewall, bit 2 Skill3 Meteor): 3 in `vampire1`, 5 in `vampire2`, 7 in `vampire3`, 4, 6 to 9, 1 in `vampire5` (V, ai-0003 109 to 111).

### 2.3 Fetish (row 30, think `0x005F53E0`)

| # | Record | What it ran | Inputs / state | Expected result (their claim, U) | Tag |
|---|---|---|---|---|---|
| F1 | `run:2026-10-30-ai-cat-emu-2`, family `fetish` | NO GAME: Ghidra p-code emulator (`re/ghidra_scripts/EmuBoundary.java`), 240 synthetic cases, written by `tools/ai_cat_emu2.py cases` from `random.Random("r52c-fetish")`, run per family with `tools/ghidra.sh emuboundary <family>.cases <family>.mem`, then `ai_cat_emu2.py check` | declared image: game frame and difficulty, unit, monster data and AI control (state, `+0x14/+0x18/+0x1C`, parameter-list head, owner link), one parameter record, MonStats `aip` block, `Skill1..3` | `AI52C fetish cases=240 match=240 bad=0 stopped=0 traced=0 le_separating=0 d0_separating=0 site_control_passed=0 boundaries=4`. Zero separation: the four reached boundaries (record test, `GameFindUnit`, `AiParamsPop`, `UnitLifePct`) draw nothing and read no `aip`, so only the map of the record and mode/state tests is [C] | V read; U |
| F2 | `run:2026-11-03-ai-3` | game logs, 21 sessions (Flayer Jungle `a3-flayer`, Durance 2 `a3-durance`, melee Barbarian `s-barb-flayer`) | as V1 | 316 decisions, first boundary 316 of 316, one outcome; resume 316, 0 mismatches, 1,193 calls, 877 past the first; `PATH`: 243 of 316 take one path | V read; U |
| F3 | `run:2026-11-04-ai-r5` case `a3-flayer-p8` | rev 6 log, `/players 8`, seed 5602, launch L2 | prediction was 20 or more chained pairs | wrong: 15 Fetish decisions, 11 chained pairs | V read; U |
| F4 | `run:2026-11-15-ai-tour-1` (`t-h1h-a3-flayer-p8`, seed 5602, L6, 488 decisions) | rev 7; R78 14 decisions logged in it (a trap row, not Fetish) | - | not a Fetish record | V read |
| F5 | `ai-0003` section 2.14 and `ai-0005` 2.18 | reading | head-record kinds 1 and 14 (the kind-14 writer is FetishShaman row 65, `0x005F9C17` to `0x005F9C33`) | hit-and-run: after `aip3` (4 or 5) melee decisions against a target above `aip4` (33) percent life, `Ovr(2, 50, 0)` then `StepAway(t, 14, 1)`; return after two events beyond 12 | upstream [I] |

Fetish draws on 2 of 98 first-run decisions (V, ai-0015 line 36); the second run's wording is "reproduced, one dominant path". The pace (`Ovr(13, 50, 0)` / `Ovr(2, 50, 0)`) is what the Act 1 differential already counts: Fetish 182 of 3,000 differed in pace before the head fix, 14 of 3,000 after (V read, `act1-monster-fidelity-2026-12-04.md` rows F16 and section 14).

## 3. Sequences we can repeat, as table

"Repeat" has three levels. L1: re-run their method on their data (needs their machine and logs; not available, U). L2: re-run game.exe's think body ourselves on synthetic scenes against d2d (ours, no game). L3: observe the same monster in the lab binary (needs the lab, not run here). The column "our counterpart" names what exists today; "could be built" says how.

| # | Row | Sequence (their id, inputs) | Expected result | Level we can run | Our counterpart | Verdict |
|---|---|---|---|---|---|---|
| S1 | Arach | `run:2026-11-15-ai-tour-1` `t-a1-catacombs`: seed 7159, waypoint to Catacombs, stage `1,9`, Nova sweep 200 s | R26 29 decisions, 0 mismatches in the model check | L3 only: lab character, Catacombs 2 to 4 route, spawn or find `arach1` | `debug goto` + `debug spawn arach1` (fork verbs, `docs/forkdbg.md`); act compare through `mai3_run.sh Arach` (L2) | repeat at L2 today; L3 needs the lab (recipe in section 5) |
| S2 | Arach | first-boundary check: the decision's first call is `UnitLifePct(U)` at `0x005F4544`, one outcome, 119 decisions | callee and return address equal in 119 of 119 | L2: replay, but the emulator hooks the function; the first call is a no-draw boundary, our act differential cannot see it | none; could be built: log the call order at `0x005F4544` in our emulator image (`tools/emu` records hooks) and assert it is the first call of `0x005F4510` | not repeated, could be built (low value: the d2d side has no call log) |
| S3 | Arach | block model R26: 46 decisions, 91 calls past the first (`Walk13`, `v1C` count, `Ring(6)`, `Idle(15)`) | 0 mismatches | L2 on the emulator side | `mai3_run.sh Arach 1500 1` already compares acts (`walk`, `ring`, `idle`) with d2d per scene; `arach-walk-check.md` settles that `0x005DED40` walks (mode 2, path type 13) | repeated in a stronger form (343 of 1,500 charges seen); the retreat arm that their logs never reached is in our corpus |
| S4 | Vampire | `ai_t28_check.py` over 39 logs, plus the four controls | `decisions=100 ok=99 mismatches=0 stopped=1`; arms list in section 2.2 | L1 needs their 39 logs (not in the clone: U) | `mai3_ais.py` has `EXTRA = {"Vampire": 0x5f4a70}` and `FLAGS0_IDLE`: Vampire is in our differential; `mai3_mm.py` prints the pairing by act | repeat at L2: `mai3_run.sh Vampire 1500 1`; compare which of their [I] arms our cases reach (melee arm, flee arm) |
| S5 | Vampire | the never-reached arms: melee arm of step 2, `v14` = 2 flee, `Skills`, `T56` at `0x005F4D83` | upstream [I] only | L2 | our scene generator draws random AiCtl state and life, so these arms are reachable; to know which, list per case the act and `v14` after (a `mai3_mm.py` option) | open; could be built |
| S6 | Vampire | flee override `p = clamp(Run*100/Velocity - 100, 0, 120)` | read from bytes `0x005F4BC0` to `0x005F4BEC` | L2 (the move hook's third argument is logged by `mai3_mm.py`'s `asks=` fields) | check that d2d's port clamps the same, by reading the thinks file in the fork; not done | U |
| S7 | Fetish | `ai_cat_emu2.py` family `fetish`, 240 cases, four boundaries | 240 of 240 match, zero separation | L1 needs Ghidra and their project copy (not here) | none needed: the four boundaries draw nothing | not repeated; of little value (their own words) |
| S8 | Fetish | resume check over 316 decisions: hit and run arm, 877 calls past the first | 0 mismatches, 243 of 316 on one path | L2 | `mai3_run.sh Fetish 1500 1` (the Act 1 differential gave 14 of 3,000 with an extra back-off ask; `act1-monster-fidelity` F16) | repeat at L2; the 14 are the open item (card TASK-2094 compares the think line by line) |
| S9 | Fetish | `/players 8` Flayer Jungle (`a3-flayer-p8`, seed 5602) for chained pairs | 15 decisions, 11 chained pairs (the prediction of 20 was wrong) | L3 only, and not useful for d2d (no pair log) | none | not worth repeating |
| S10 | all three | kind-14 head record walk (`Ovr(13, 50, 0)`; `Walk(u, 0)`) for Fetish, writer FetishShaman | record map [C] up to `GameFindUnit` | L2: scene with a kind-14 head record | `mai_ais.py` line 71: Fetish and QuillRat scenes carry no leader command (d2d ports never receive one, per its own comments) | not covered by our scenes; could be built if d2d ever sends the record |

## 4. Mismatch between their tools and ours (so nobody tries the wrong thing)

- Their model tools (`ai.py check`, `ai_resume.py`, `ai_model_check.py`, `ai_t28_check.py`, `ai_first_check.py`) take their log text as input (V, headers). There is no log in the clone and no d2d log of the same shape: they are not a replay tool for us.
- Their emulator is Ghidra p-code with a case writer per family; ours is a CPU emulator of game.exe's bytes driven from Python (`tools/emu/mai*_ais.py`) that hooks the helpers and compares the ACT d2d chooses. They overlap at "first callee and its words" only on our side by hooks. Different oracles agreeing on an act is evidence; a difference is a question for both, not a verdict.
- Our emulator's hooks replaced `0x005DED40` by a hand label for a year; the replay with the mode logged ([arach-walk-check.md](arach-walk-check.md), V run by that card) is the one result where an upstream-style hook hid a fact. For Arach, Vampire and Fetish the same rule applies: a hooked helper hides its body; the cases that reach a hooked helper compare labels, not behaviour (V read, `mai3_ais.py` header and `arach-walk-check.md`).

## 5. Drill recipe (what to run in the lab to confirm later; not run here)

Use `docs/forkdbg.md` for the verbs, `docs/d2d-fork.md` and `docs/forkcheats.md` for the lab binary. Read-only on the game; one hidden slot, a throwaway Sorceress.

1. Arach (S1, S3): `debug goto` the Catacombs level the pool puts `arach1` on (their tour used stage `1,9`, level 35 pool), `debug spawn arach1 1` beside the character, `debug mon set <id> life` to cross `aip5` (25 to 45 percent) so the lay arm runs, `step <n>`, read `monsters` and the act per think. Expect: out of melee `Idle(15)` / `Ring(6)` and a walk on the 21-event cycle; below `aip5` the Spider Lay (state 22) with no target, then a back-off 8; after lay, `StepAway` 4 until above 75 percent life. Record what d2d does at the lay (the Act 1 audit counts it as a real deviation, 99 of 3,000).
2. Vampire (S4, S5): `debug goto` a level with `vampire1..vampire5` (Catacombs 3, Arcane Sanctuary, Travincal), spawn each `vampireN`, vary life across 33 and 74 percent (engaged flee below 33, back to engaged at or above 75), put the target inside 14 and beyond 30. Check which `aip5` bit (1, 5, 7, 3, 1) allows which skill: Firewall and Meteor by the bit set. Expected from the block: below 33 percent life a flee state with a step 8 away; at 75 percent back to 1.
3. Fetish (S8): spawn `fetish1` beside the character, stay in melee for `aip3` (4 or 5) decisions with the target above 33 percent life: expect a step 14 away (`StepAway(t, 14, 1)` with `Ovr(2, 50, 0)`), then two events beyond 12 and a return. Then the same with a spawned FetishShaman's breath to see the kind-14 record (needs the shaman's group call: U whether d2d sends it).
4. Common to all three: before each run read `docs/forkdbg.md` for the exact verb spelling (this card read only the grep lines). A run that needs more than the listed verbs (a way to log the think's boundary calls) is a fork-side change and not a recipe.

## 6. Differentials that could be built (proposals, none done)

| id | Proposal | Oracle | Needs |
|---|---|---|---|
| P1 | Per-case `v14`/`v18`/`v1C` after the think, for Arach, Vampire, Fetish, from the emulator, compared with d2d's control block after `mon_think` | game.exe bytes under the emulator | `mai3_mm.py` extension (our tools only); the d2d test side must expose the control words (U whether it does) |
| P2 | Arm census: which arm of the three catalogue blocks each of our 1,500 cases takes (the table "never reached by their logs") | catalogue R26 / T28 / 2.14 pseudocode as the map | a classifier script on the case dump, no game |
| P3 | Fetish extra back-off ask (14 of 3,000): decode the 14 with `mai3_mm.py`, compare with the reference text (card TASK-2094) | game.exe emulator | already scoped by that card |

## 7. Matrix cells proposed (text only, for the fidelity matrix owner)

- MA08 (Act 1 AI types): add "d2-recon run records exist for rows 26, 28, 30 as model checks on their logs (119, 100 and 316 decisions); arms never reached by any of their logs: Arach retreat and lay, Vampire melee and flee, Fetish none known (U); none of it is a result of ours (recon-runs.md)."
- MA07/MA24 (pack integration): no change; the kind-14 head record of Fetish is written by row 65 (V read), outside our scenes.

## 8. Open points and dead ends

- Their logs are not in the clone and I did not look for a second copy. If the project publishes them elsewhere, S4 and S8 become L1 repeats: U.
- I did not find which stage held Arach in the first-run logs (A1, A2, A3): the entries give counts per row, not per case for row 26. Only `t-a1-catacombs` (A4) is named for Arach (V).
- Counts for Fetish in the catalogue "R30" row were not read (only the `0003` and the run entries).
- Glossary: no new term needed; "first boundary", "resumed" and "fork-free" are d2-recon words and this doc defines them by use.
