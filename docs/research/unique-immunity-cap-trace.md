# Unique / champion / boss immunity pick and cap (FUN_005a1370) against d2d

> status: current, 2026-12-31, docs only (card immcap, TASK-76251). No game, no emulator run in this card; the V run numbers are from earlier cards and cited. Nothing pushed or posted.

Question: how does game.exe pick the elemental immunities of uniques, champions and boss packs, is there a cap on how many a monster ends with, and does d2d match (the comment "at most two immunities skipped, 005a1370")?

Tags: V read, V run (an earlier card ran game.exe's code in the emulator against an oracle; cited, not repeated here), D table, S upstream proof, I inferred, U unverified.

## Q1. Where the immunity comes from (who calls FUN_005a1370)

- Only the MonUMod init table at `0x73c008` reaches it: ids 8 (resist), 9 / 17 / 18 (fire, lightning, cold enchanted), 23 (poisonhit), 25 (manahit), 27 (spectralhit), 28 (stoneskin) -> `5a1370` (V read, monster-mods-trace.md row "init table"; verifyresistq.md Q3). Ids 9 / 17 / 18 / 25 call it after their own damage init.
- Who runs the inits: `FUN_005a2120(game, unit, 1)`: minions first, the fixed mods 1..4, then the unit's own mod bytes (V read, monster-mods-trace.md). Random uniques and champions come from `FUN_005a0760` (champion 20 %, else `rand(1)+1+difficulty` mods, Normal one, Nightmare two, Hell three, D/S-run uniqmods-trace.md line 44-51); champion packs `FUN_005a48c0`; superuniques `FUN_005a49b0` with the fixed list from the record (V read).
- Minions get the init with flag 0 and the function returns at once for them: a minion never gets a resist or stone skin (V read; S-run Bishibosh and Corpsefire minions read 0 / 0 / 0).
- Champion packs and boss packs use no separate immunity picker: one unit gets the mods, its minions take only the flagless inits (V read).

## Q2. The rule and the cap

FUN_005a1370 (V read, verifyresistq.md; V run: a model of it against game.exe's real function, 20,000 + 60,000 random stat sets with boundary values, 0 mismatches, all 8 active ids and 14 inactive ids):
1. Nothing happens unless the unit is a monster and the flag is non-zero.
2. Stone skin (28) doubles defence (stat 0x1f) FIRST, before the count test.
3. It counts the six resist stats (physical 0x24, magic 0x25, fire 0x27, lightning 0x29, cold 0x2b, poison 0x2d) that are 100 or more. Count 2 or more: return, nothing else is added (this includes the +75 enchants, +50 stone skin DR, +20 mana burn).
4. Else: 8 adds +40 to cold, fire, lightning in that order, each only if under 100, re-testing the count before the 2nd and 3rd; 9 / 17 / 18 add a flat +75 own element (no under-100 test); 23 +75 poison; 25 +20 magic; 27 +20 cold, fire, lightning each only if under 75; 28 +50 physical.

What "cap" means (I from the above, no new run): there is no hard limit on the number of immunities a monster ends with. The count is tested before each mod's add, so a monster with no base immunity and mods that each add one (the three Enchanted) stops at two from mods; a monster whose MonStats row already has immunities counts them (base 1 + one more add, base 2 + nothing). A single Enchanted add can push one element past 100 even when the count is 1, giving 2 immune; the cap does not look at what the result would be. Because the count includes physical, magic and poison, a base poison immunity (skeleton archers, constructs; D immune-answers-2026-12.md section 1) uses one of the two slots.

## Q3. d2d side

`components/rules/monsters/uniques.cpp` `boss_stats`, the `resist` lambda (upstream main read via GET today, line numbers of that file at that read: 220-241; the comment about FUN_005a1370 is at `uniques.hpp:187-190`, the "238" of the brief is a stale number from an older file revision, I). It returns for a minion (V read, matches Q1), sets `double_defense` for stone skin before the count (matches step 2; the old deviation S1, defence half of game.exe's with two immunities, was fixed by the merged mods PR, pr-mods-proof.md D1, S), counts `base(i) > 99` over all six (matches step 3: `> 99` equals `>= 100`, integers), `add(index, value, below)` re-tests nothing but increments the count when a result crosses 99, so the 2nd and 3rd adds of Magic Resistant and Spectral are gated as in game.exe; enchants +75 flat, mana burn +20 magic, stone skin +50 physical (all match Q2 step 4, V read both sides). The resists seen are MonStats row + earlier adds (resist_add), the same stat game.exe reads at spawn (I; the stat list at that moment holds the row value, fixed mods 1..4 add no resist).

Differential, already run (V run, S): pr-mods-proof.md Q2: umod_stats.py ran game.exe's real inits for all single mods and 100,000 random six-resist sets against d2d's rules for c / u / s, 0 differ; upstream `test_boss_resists` is in the upstream tree. The same run at 157,618 cases (boss_level.py) found the only immunity-related residual, S1 (stone skin doubling), now fixed upstream. verifyresistq.md Q3 adds a model run of 80,000 cases on game.exe's function. Not run: named superunique mod lists as rows (S: the lists are fixed data in the record; Bishibosh, Corpsefire, Blood Raven lie inside the single/two-mod space already run).

## Deviation list

None open. D1 (stone skin doubling skipped with two immunities, d2d half of game.exe's defence) was V run and fixed upstream (the code above sets `double_defense` before the gate). The wording "at most two immunities skipped" in the d2d comment is loose (the gate stops all adds, not just the third immunity); behaviour matches, so no PR candidate. Existing upstream PR search "immun": only #834 (revive), unrelated.

## Bot findings (described, not changed)

- B1. `internal/combat/affix.go:21-31` (`AffixResists`, the monstats fallback): the rule is "skip an add only if it would create a third immunity" (comment lines 10-12, from the Arreat text), while game.exe stops ALL adds at count 2 (including adds that stay under 100, e.g. Fire Enchanted +75 on a base fire 20 with two immunities already present). Also `immuneCount` (line 64-71) counts magic, fire, lightning, cold, poison but not physical (game counts six), and the Enchanted add is skipped when the element is already at 100 (harmless: stays immune). Mana Burn +20 magic, Poison Hit +75 poison, Spectral +20 and Stone Skin +50 physical are absent (they are never matched to an Affix in the fallback, I). Effect: wrong only when a monster already has two base immunities and carries a mod; in Normal Act 1 no hostile monster has two (D, immune-answers-2026-12.md: Normal has poison on archers/constructs and one fire row only), so the bot effect on Act 1 kill time is none (I, from the table counts). Live stat list wins over this fallback (S, uniqmods-trace.md B4), so even a deviation here only matters when the stat list is unavailable. Nightmare/Hell where two base immunities and a mod coexist: effect on kill time U, not measured.
- B2. Minions: the fallback adds the resist bonuses to minions too (uniqmods-trace.md B4); game.exe gives minions none. Already filed as B4 there; fallback only.

## Matrix-cell updates (proposed)

For the monster-mods / uniques row of the fidelity matrix: "immunity pick and cap: FUN_005a1370 matches d2d `boss_stats` (V run 100k, 0 differ; S1 fixed upstream); remaining U: none for c / u / s; bot fallback AffixResists differs only with two base immunities (B1)".

## Oracle plan (not needed, if one is wanted later)

Run game.exe `FUN_005a1370` (hooks for the stat getter/setter as in `tools/emu/vq_mods.py`) over MonStats rows of each difficulty plus random mod pairs, compare with `boss_stats` res_add through `test_boss_resists`; exhaustive over (row x difficulty x two ids) is about 10^6 cases. Already covered by the cited runs for random sets.

## Drill recipe (lab, U only)

Not needed for the d2d question. For B1 in Nightmare, in the lab spawn (cheat tools, throwaway hero) a Fire Enchanted unique in an area whose base row has two immunities and read its stat list (forkdbg stat-list verb) to confirm no add; U until run.

## Files read

docs/research/{monster-mods-trace, verifyresistq, pr-mods-proof, uniqmods-trace, immune-answers-2026-12, model-ab-skresist}.md, docs/probes/fid/fid-boss-mods.md, docs/difficulty.md line 134, internal/combat/affix.go, upstream components/rules/monsters/uniques.{hpp,cpp} (GET). docs/research/unique-mods-thief-bossdeath-trace.md is not in this worktree (U what it says).

## Verdict

CLEAN (no deviation, no PR candidate). The cap is "stop all adds once two of six resists are at 100 or more, tested before each add", not a limit on the final count; d2d matches it. One bot finding (B1) with no Act 1 effect.
