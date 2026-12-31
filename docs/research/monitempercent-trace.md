# MonItemPercent in the drop path (card mipct)

Verdict: **clean** for the drop rule. game.exe 1.14d never reads MonItemPercent, and d2d does not read it either, so there is no d2d deviation and no PR candidate. The riskmap row "MonItemPercent not read" is a mislabel: it is not a gap against game.exe. Tags: V read/run, D data, S shown by an upstream proof, I inferred, U unverified. I did not re-read the game.exe disassembly myself; every game.exe claim below is S (upstream proof docs and their emulator check), so none is V.

## Q and answers

| Q | Answer | Tag |
|---|---|---|
| Q1 What is MonItemPercent? | A separate table MonItemPercent.txt, not a MonStats column. Four 4-byte columns: HeartPercent, BodyPartPercent, TreasureClassPercent, ComponentPercent. | S (upstream datatbls.md rows `+0x1854` and `FUN_00654f20`) |
| Q2 Where does game.exe load it? | `FUN_00654f20` loads it into the table pointer at `0x96d484`; `FUN_00654fc0` frees it; `FUN_00654fe0(n)` is the row getter. | S (upstream datatbls.md; getter, loader and free checked by `tools/emu/monster_tbls.py` `check_mip`, S) |
| Q3 Who reads it? | Nobody. `0x96d484` is touched only by loader, free and getter; the getter has no caller (orphan, byte-scanned). | S (upstream stubs.md, `FUN_00653d60..FUN_00654fe0` row; skills.md "Its gear never drops") |
| Q4 Drop chain and inputs | Death drop `FUN_005a6830` -> `FUN_005a6600` (class pick: superunique TC, champion TC2, unique TC3, else TC1, TC4 quest swap) -> `FUN_0055afa0` (level move) -> `FUN_0055a6d0` (roller). NoDrop, item count, quality and ilvl all come from the treasure class and unit level; MonItemPercent enters nowhere. | S (upstream skills.md); class pick V read + V run in docs/research/treasure-trace.md (78,309 of 78,309 equal); item level S (decomp31-drops.md Q2) |
| Q5 Does d2d read it? | No gameplay reader. A grep of the whole upstream main tree (GET tarball) finds the names only in `components/txtbin/bin_columns.inc` (lines 3498-3500 column defs, 3704 table entry, for the binary table loader) and in docs and emu tools. `components/game/items/loot.cpp` / `loot.hpp` (the drop code) never mention it. | V read (grep of the tree) |
| Q6 Prior PR? | `gh pr list --repo psi29a/d2decomped --state all --search MonItemPercent`: only #401 (MonEquip gear, merged) and #327 (MonsterTbls loaders, merged). None changes the drop rule. | V read (read-only listing) |

## What the gap really is
The "monster own gear drops" idea assumes a monster's worn items (MonEquip) could drop and MonItemPercent would scale it. In game.exe the drop calls the treasure class roller only and no inventory function (S). What happens to the worn items when the unit is freed is not traced (U). d2d makes the gear for Blood Raven and the Valkyrie (PR #401) and drops nothing from it, which matches the traced chain (S/I).

## Deviations
D1 none proven: both sides ignore the table (S plus V read on the d2d side). No differential needed. If anyone wants to close U: run `FUN_005a6830` in `tools/emu` on a fake Blood Raven unit that wears a bow, record every item-unit creation and every inventory call during the drop; oracle: the set of dropped items must equal the treasure class roll (d2d `Loot::drop`); an extra item would be a real deviation.

## Bot findings
B1 none: a search of the repo's Go, json and txt files finds no use of the table or its column names (V read). The bot's drop model uses the treasure class data, so bot effect on drops, potions and gold per kill is 0 from this table (I: game.exe ignores it, so there is nothing to be off by).

## PR candidate
No PR candidate: no d2d deviation exists, and the harness is not needed.

## Drill recipe
None for the fork verbs: nothing to confirm in the lab. Optional later check of the U above uses the emulator plan, not a game.

## Matrix and riskmap lines (proposed text)
- d2d-fidelity-riskmap.md todo (26): replace "MonItemPercent not read" with "MonItemPercent: not a gap; game.exe never reads the table either (monitempercent-trace.md). Open U: where a monster's worn items go on free."
- sme/d2decomped-findings-2.md row "Monster MonEquip gear ..., MonItemPercent not read": drop the MonItemPercent half; keep the MonEquip gear half (done in PR #401).

## Files read
docs/research/d2d-fidelity-riskmap.md, docs/d2d-gaps.md, docs/sme/d2decomped-findings-2.md, docs/design/fable-review-2026-11-19/02-fidelity-and-gaps.md, docs/research/treasure-trace.md, docs/research/decomp31-drops.md; upstream (read only): docs/research/re/stubs.md, datatbls.md, skills.md, components/txtbin/bin_columns.inc, tools/emu/monster_tbls.py, whole-tree grep.
