# Monster record seed step D1 (FUN_0057b7d0 at 0x57bc47) against d2d

Card critd1 (TASK-76244). Docs only, no game, no run. Follow-up to lead D1 of [decomp-row27-trace.md](decomp-row27-trace.md).

Tags: V read (read in source or disassembly notes), V run (observed running), D data, S upstream proof, I inferred, U unverified.

## Verdict

FINDING, unproven: d2d upstream main has no step that matches game.exe's rand(1) at 0x57bc47 (V read of the whole tree, below). game.exe's side is the earlier read of the row-27 trace and is NOT re-read here (I from this card's view, V read in the row-27 trace). Nobody has run FUN_0057b7d0 and counted seed steps (V read of the docs, Q2). So this is not a PR candidate yet: the contract needs a differential with mismatches before > 0 and 0 after. The value of a fix is hash parity only (every later draw of that unit shifts by one; damage distributions are unchanged).

## Q1. Does d2d take a rand(1) / seed step on the attacker's seed in the record build?

Searched: the fork checkout's `upstream/main` ref (c625b2b11, 2026-12-28, V read with git grep) and then the current upstream main (e661326e2, 2026-12-31, 593 commits newer; whole-tree tarball of the repository, GET through the API; code search through the API was unavailable). Same results in both.

| Search | Result | Tag |
|---|---|---|
| `57bc47`, `0x57bc` in all .cpp / .hpp / .md / .py | only `tools/emu/venom_length.py:29` (0x57bbbf..0x57bc0c), `tools/emu/vengeance_chill.py:15` and `components/rules/combat/combat.cpp:1195` (comments about the poison-length and chill branch just before it); no mention of 0x57bc47 or a rand(1) there | V read |
| a draw with literal bound 1 on any seed variable (`rng(1)`, `seed(1)`, `rolled(1)`, `defence(1)`, ...) in components/ and apps/ | four hits, none in combat: `rules/monsters/uniques.cpp:48`, `game/objgroups.cpp:456, 457, 620` | V read |
| `Rng::operator()` (rules.hpp:186..) | `bound < 1` rolls 0 with NO step; `bound == 1` DOES step and returns 0, so a d2d rand(1) is expressible and would match game.exe's step; `range(min, max)` with `max <= min` takes no step | V read |
| `monster_record` (combat.cpp:1616..1735 at e661326e2; 1597.. at c625b2b11) draws | to-hit `rng(100)` (unless sure / running); block / dodge on the defender's seed; physical `rolled((high-low)*256)` unless `exact`; per element: chance `rng(100)` when pct < 100, then `rolled.range`; drain chances and rolls; enchant rolls; poison roll. No unconditional step | V read |
| `monster_blow` (1739..) | plain record, then `monster_crit` = one `attacker_seed(100)` when `crit > 0`; on a crit it rebuilds from the saved seeds and restores the after-crit seed. No extra step | V read |
| `player_record` (1289..) and `player_blow` | to-hit, physical, crit / deadly rolls (`roll(chance)`), skill range, element `range`; no bound-1 step. The same missing step would apply to player blows (game.exe's record build is one function for both attacker types, per the row-27 trace) | V read (d2d); I (the game side for players) |
| callers of `monster_blow` (ai.cpp, missile_flight.hpp, fight/*.cpp) | the callers add no step around the call (the greps for `.next()` / `(void)` in these files show only unrelated uses: spawn seeds, knock, crush, shatter) | V read |

Answer: absent (V read). The only d2d draw order in a monster blow is to-hit, physical, elements, crit; game.exe's (row-27 trace, V read) is to-hit, physical, style rolls, element rolls, the 0x57bc47 step, then the crit.

## Q2. Did anyone already run FUN_0057b7d0 and count seed steps?

- `tools/emu/dc38_burn.py` `build` (V read of the script): runs the real FUN_0057b7d0 (`e.call(0x57b7d0 ...)`) for a type-1 attacker with the stat getter hooked (stats 62 / 63 only) and prints the attacker's seed after each case. It was used for the mana field (dc38-lane-d.md, V run for +0x3c); nobody compared the seed after with the expected step count, and its cases roll the mana burn, which steps the seed through FUN_0057a8e0, so it does not isolate 0x57bc47 as is. No stored output was found (U for what it would show).
- `tools/emu/monster_hit.py`: FUN_0057d9b0 (to-hit) and FUN_0057b420 (physical) and the get-hit test only, seeds compared, never FUN_0057b7d0 as a whole.
- decomp35-combat.md, decomp39-melee-walls.md, decomp61 (fire hit), verifystateev2.md, sk-state-events-trace.md: mention FUN_0057b7d0 by its fields and event sites (0x57bcad); none counts seed steps, none mentions 0x57bc47 (V read, grep of docs and tools/emu).
- The row-27 trace's `monster_crit.py` oracle (crit draw only) is not in tools/emu of this checkout (U where it lives).

Answer: no. The closest existing harness is `dc38_burn.py build`.

## Q3. Verdict and the oracle plan for lane-lab

D1 (d2d vs game.exe): game.exe takes one extra attacker-seed step per record build at 0x57bc47 (V read, row-27 trace, not re-read here); d2d takes none (V read, Q1). Differential: could be built from the existing script, not yet run.

Oracle plan (for lane-lab; this card writes no tool):
1. Base: `dc38_burn.py build` (boot, stat getter 0x625480 answering from a dict, hooks for 0x625500, 0x627260, 0x535d10, 0x63e940, 0x63ee90 (hireling test, 0), 0x535bc0, 0x6259b0, 0x57b660, 0x57b6a0; attacker type 1, defender type 0, `e.call(0x57b7d0, tgt, rec, 0, src, ecx=att, edx=att)`).
2. Cases: stats zeroed (no mana burn, no element, no leech, no crit stats 0x151 / 0x8d / 0x149), SrcDam 0x80; a few hundred random attacker seeds (low, high words), a few with the third argument 0 and a few with the missile / skill flags the callers pass; add variants with one element and with a mana burn to see the element steps separately.
3. Oracle: the attacker's seed pair at +0x20 / +0x24 after the call. Compute k, the number of LCG steps (low * 0x6AC690C5 + high) from the start seed that gives the pair; expected from the row-27 read: k = 1 for the bare record (the rand(1)), +1 per rolled field. Also run it with the record's physical roll (FUN_0057b420 path) enabled to see the whole order.
4. d2d side: the same case through `monster_blow` with `sure = true` on an all-zero MonStats (no to-hit draw) and count `Rng` steps: expected 1 physical step; game.exe's expected k = physical + 1. The mismatch count before is then the number of cases with k_game != k_d2d, after = 0 once d2d adds `(void)rng(1)` at the matching place.
5. The step's exact place in the order matters only for shared seeds (the attacker's seed also draws to-hit, crit): d2d must put it after the element rolls and before the crit (V read, row-27 trace).

Is a fix a legitimate upstream claim? Only after step 1..4 give a clean before / after: it is a state-hash parity claim ("one more attacker-seed step per record build"), not a damage claim. It changes every later draw of the attacker (and of players' blows if the step is also in the player build, I), so it will move all fork baselines and replays; the upstream owner may or may not want hash parity with game.exe. Say plainly: value is hash parity only. No PR candidate: no differential run, nothing local in the fork.

## Deviation list

| id | Rule in game.exe | d2d | Tag | Differential |
|---|---|---|---|---|
| D1 | one rand(1) step on the attacker's seed at 0x57bc47 in every record build, between the element rolls and the crit | none (Q1) | V read both sides; U for the run | buildable from `dc38_burn.py build`, plan above; not run |

## Bot findings

None. The bot does not model unit seeds (U: no grep of internal/ done beyond the row-27 trace's B1, which is about crit damage, not the step).

## Drill recipe (lab, forkdbg verbs; not run)

As in the row-27 trace, step 1: read the monster's seed with `debug seed` (docs/forkdbg.md) before and after one swing of a Crit-0 monster; d2d should show 2 steps on a hit (to-hit, physical). game.exe would show 3 (U: that is what this trace predicts); on game.exe a lab reading needs the real game, which is not available in the fork lab binary, so the emulator plan above is the practical oracle.

## Matrix updates

None: no matrix row changes until the differential runs. Proposed note for the row-27 trace's D1 line: "Q1 of monster-record-seedstep-d1-trace.md: absent in d2d at e661326e2 (V read of the whole tree); no run of FUN_0057b7d0 counting seed steps exists".

## Files read

docs/research/decomp-row27-trace.md, dc38-lane-d.md, decomp35-combat.md, decomp39-melee-walls.md, decomp61-fire-hit-tohit, verifystateev2.md, sk-state-events-trace.md; tools/emu/dc38_burn.py, monster_hit.py; d2d: components/rules/rules.hpp (Rng), components/rules/combat/combat.cpp (player_record, monster_record, monster_blow), the full tree of both refs by grep.

## Glossary

Missing term: "record build" (the damage record FUN_0057b7d0 fills).
