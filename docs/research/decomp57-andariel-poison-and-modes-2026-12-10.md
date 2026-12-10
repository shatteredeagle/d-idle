# decomp57: Andariel's poison numbers corrected in the boss docs, and her five mode rates run against d2d (2026-12-10)

> status: current, 2026-12-10 (card decomp57, Sonnet; docs and `tools/emu/d57_*` only: no game, no Go change, no fork change, nothing pushed or posted). Continues decomp56 (`docs/research/decomp56-melee-el-side-parts-2026-12-10.md`) (branch `agent/decomp56`, pending merge: cited by name, its data files are not in this tree). Part 1 corrects the wrong poison claims B1 to B4 of decomp56 section 7 in the boss docs (docs only). Part 2 runs the one differential that [boss-fidelity-static](boss-fidelity-static-2026-12-04.md) R1 / G1 left "written, not run": the animation rate of Andariel in each of her modes. Data: [decomp57-andy-modes-game.txt](data/decomp57-andy-modes-game.txt) (game.exe's rate for each of 567 cases), [decomp57-andy-modes-compare.txt](data/decomp57-andy-modes-compare.txt).

Tags: **V read** disassembly read (never alone behind a claim a PR rests on); **V run** game.exe's own code run under the emulator; **D** MPQ tables; **S** an upstream or earlier proof, cited; **I** inferred; **U** unverified.

## 0. Answer

1. **The poison claims in the boss docs are corrected (docs only).** Six files carried the x 16 wrong melee poison (330 a frame, 32 life/s, 77 life in all) or the "unit not resolved" status; each now carries the corrected value next to the old one (section 4). The true Normal value is 20 a frame in 256ths for 60 frames = 4.7 life, 1.9 life/s for 2.4 s (V run, decomp56 Q3).
2. **A second claim built on the wrong number was also reversed:** boss-fidelity-static section 0 item 4 said "a melee hit cuts a running bolt poison down to 60 ticks". With 20 a frame against the bolt's 32 to 64, the rule it quotes (the stronger or equal rate replaces, a weaker one is ignored, `57ac50`, V read) means the opposite: melee never cuts a running bolt or spray poison, and a bolt landing during a melee poison replaces it (I for the comparison, V read for the rule; decomp56 did not run `57ac50`). So the worst running poison is the bolt, and a hit taken while poisoned by a bolt adds no new poison danger.
3. **Andariel's mode rates equal d2d on 567 of 567 cases (V run).** game.exe's own `FUN_00623f50` (the rate it stores as unit +0x4c) and d2d's `rules::monster_mode_rate` agree for NU, WL, GH, A1 (bolt and melee), SC and SQ over three Velocity percents (75 / 25 / 125), three attack rates (100 / 50 / 150), three other-anim rates and FHR 0 / 50 and IAS 0 / 40 (section 2).
4. **No deviation, no PR candidate.** Drill recipes in section 6.

## 1. Questions

| Q | Question | Answer | Where | Tag |
|---|---|---|---|---|
| Q1 | At default stats, what rate does game.exe store for each of her modes? | NU 160 (the AnimData speed), WL 192 (256 x 75 percent), GH 128, A1 256 (bolt and melee alike), SC 256, SQ 256. With rate 256 an animation advances one frame a tick, so her A1 / SC lengths in ticks are the AnimData frame counts of the static trace (+16 / +18 ticks to the end; the arithmetic is I here, the frame counts D from boss-fidelity-static Q1) | `FUN_00623f50` run from its entry by the fork's `mode_rates.py game` | V run (rates), D and I (ticks) |
| Q2 | Does d2d store the same rate in every case? | Yes, 567 of 567: the table of the five modes under 81 stat combinations each (7 mode rows x 81) | d2d: `rules::monster_mode_rate` through `tests/game/test_mode_rates.cpp --mode-rates`, upstream main scratch build | V run both sides |
| Q3 | Is the walk really 75 percent of the base (the claim "she runs at 8, faster than the walk" in two bot note texts)? | The WL rate is 192 = 75 percent at Velocity stat 75, so the walk animation runs at 0.75. Her Velocity 8 x 0.75 = 6 pace is V read (boss-fidelity-static Q11), not re-run: the rate says nothing about pace. "Runs at 8" is not what game.exe does in her think (no run branch, Q11); whether 6 is above the hero's walk is U | `andy.game` WL rows | V run (rate), V read (pace), U (comparison with the hero) |
| Q4 | Does chill, FHR or IAS move her A1 / SC cadence the same in both? | Yes in all 567 (stats 68 / 69 at 50 / 150, FHR, IAS in the grid); she is not slowed by anything in the plan, so this only closes the grid | `andy.cases` | V run |

## 2. Method

`tools/emu/d57_andy_modes.sh OUT` on the worker host (run with `D2_LABRUN_HOST=<worker> tools/emu/run-on-worker.sh --ttl 900 d57_andy_modes.sh /tmp/d2agent-decomp57/andy`, 2 minutes): `fids_modes_gen.py` writes the 567 cases (class 156 = andariel, Skills 164 AndrialSpray, 201 AndyPoisonBolt); the game side is the fork's `tools/emu/mode_rates.py game` (checkout `cbd04ef7b`, a read-only `git archive`) running `FUN_00623f50` with game.exe's own loaded tables; the d2d side is `test_mode_rates.cpp` compiled by hand against the libraries of the existing upstream-main scratch build (`scratch-dp55`, the build decomp55 used; its commit is not recorded in the tree, so "upstream main of 2026-12-09" is the most exact label, I). `mode_rates.py compare` printed `567 cases, 0 differ`.

## 3. Deviations D1.. (d2d against game.exe)

None found in this card. The earlier unknowns for Andariel stay as boss-fidelity-static recorded them (D1 SQ against SC mode name, D2 first-tick order, D3 her thinks while the hero is in town, D4 Pierce on monster-owned rows, all I / U). The differential for D2 and D3 does not exist under `tools/emu`: D2 would be a player-poison harness (R2 of boss-fidelity-static: run `580810` / `580610` / `57ac50` natively with the stat getters hooked, oracle the life after each frame), D3 needs the live game (R4).

## 4. Doc corrections made (docs only)

| File | Claim | Now |
|---|---|---|
| boss-fidelity-static section 0 items 3 and 4, Q14, B2, R3 | 330 a frame, 32 life/s, 77 life; "melee cuts a running bolt poison"; "the worst running poison is the melee one"; R3 expects 330 | each line keeps the old text marked WRONG and carries 20 a frame, 1.9 life/s, 4.7 life (V run decomp56) and the reversed replacement direction (I) |
| boss-fidelity E8 | "read only", unit "not resolved" | V run, equal to d2d (decomp56) |
| boss1-trace Q6 | "unit not resolved, U" | a percent of the level's damage, 4.7 life, V run |
| fidelity-matrix MA15, MA20 | 330 a frame; "the conversion is not understood for long rows" | corrected; MA20 CLOSED (decomp56: the percent step was skipped, d2d equal on 640 of 640 comparable cases) |
| act2-monster-fidelity-d-bosses item 7, R1, D3, ranking row 1 | the poison unit question "highest value" | closed by decomp56 |
| priorart/engine-knowledge c | "U on the Q14 arithmetic" | the arithmetic was corrected by decomp56 |

The corrections cite decomp56 as pending merge; if decomp56 is renamed at merge the citations still name its doc file.

## 5. Bot findings B1.. (described, not changed)

- B1. `internal/boss/encounters.json:90` (Sorceress row) and `:115` (Necromancer row): "she runs at 8, faster than the walk (V monstats)". game.exe's think has no run branch for her and her pace is Velocity 8 x 0.75 = 6 (V read, boss-fidelity-static B1 and Q11); the stat table says Velocity 8, not run. The 0.75 walk rate is now V run (Q3). Tag of the note stays EXP / U; the wording "she runs" should go.
- B2. `internal/boss/act1.go:173` (`RaisedAdds(5, 12, 10*time.Second)` in her hazard list): Andariel has no minions and raises nothing (boss1-trace Q6: minion none, quest mod 22 only); the hazard can fire only on the Catacombs crowd the lair door lets in (comment at `act1.go:169`). Not wrong, but it is not an Andariel mechanic (I).
- B3. `internal/boss/act1.go:174` (`PreAntidoteBelow: 75`, `MinPotions: 3`): still no number behind it; decomp56 B2 stands: the three poison sources are the bolt (3.1 to 6.3 life/s for 32 s), the spray (same rate for 16 s) and the 4.7-life melee hit, and the stronger replaces (the melee never does), so the potion need is set by the bolt rate and the time at range, not by melee hits (I).
- B4. Her cadence for a retreat or kite plan: a think +31 ticks (1.24 s) after a bolt or melee, +33 after a spray (Normal), now backed by equal rates in both engines (V run Q2); a script that assumes a faster cadence than 1.24 s between her actions has no rule behind it (I).

## 6. Drill recipe for the fork verbs (NOT run)

Lab binary `d2d.lab-debug-skills` (docs/forkdbg.md, docs/d2d-fork.md, docs/forkcheats.md). One hidden slot, a throwaway Sorceress with a huge life pool:
- U1 (replacement direction, section 0 item 2): `debug goto` her level, `debug spawn andariel`; read `dump stats` (stat 0x4a, the poison rate) per `step 1` across one bolt landing during a melee poison and one melee hit during a bolt poison. Expected: bolt rate 32 to 64 replaces melee 20; melee 20 leaves the bolt's rate and length unchanged. This tests d2d only; game.exe's side needs R2 (V run) or the live game.
- U2 (D3, her thinks in town): `debug goto` town, `step 1500`, return; `monsters` mode and position of her (expected, d2d: unchanged; game.exe I: she keeps wandering one step).
- U3 (cadence, G1): `monsters` per `step 1` over 10 actions: ticks between mode changes expect +16 / +18 then the idle to +31 / +33.

## 7. Matrix cell updates (proposed text, not applied)

- MA13 (fidelity-matrix): append "her five mode rates V run equal to d2d on 567 cases (decomp57); the cadence frame counts remain D".
- boss-fidelity-static G1: "CLOSED as a rule (V read) and for the animation rate (V run, 567 of 567); the AnimData frame counts and the think timer arithmetic stay D / I, no whole-cycle run".
- MA15: "replacement direction with the corrected 20 a frame: melee never replaces a running bolt / spray poison (I; U1 recipe)".

## 8. Dead ends and open

- Whole-cycle run (spawn her, run `5dead0` / `5539b0` / `5a73e0` and count ticks) not built: the rate equality plus the D frame counts is the argument (I). Would need a unit with a room and the AI timer hooks of decomp54's harness.
- Door aggro, minions: she has none (boss1-trace Q6); the lair door crowd is the Catacombs population, covered by decomp55 (active rooms) and decomp53 (path and crowd at doors).
- Did not run `57ac50` natively: the replacement direction in item 2 rests on the V read rule and decomp56's V run values.

Missing glossary term: none new.
