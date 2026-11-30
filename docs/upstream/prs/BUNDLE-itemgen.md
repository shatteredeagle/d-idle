# The item series I1..I5 as one batch PR (user direction 2026-11-29: ONE PR, oracle commit first; PR body, NOT posted)

> status: final 2026-11-29 (card prfinal). ONE normal fidelity PR (no top section; user decision 2026-11-29). Tip `c14ee4a5e` on the private remote (`final/itemgen`), 6 commits on upstream main `52b4e211d`, 10 files, +674 / -43. NOT opened: it needs the user's go. Tags: V verified (how said), S secondary, U unverified. Not verified live.

## Why one PR and not five

All five claims change `components/rules/items/cube.cpp` and four of them `rules.cpp` / `item_gen.hpp`. Upstream's AGENTS.md section 5 asks for one open pull request per file. The user's direction (2026-11-29): ONE pull request from the tip (`prep/I5`: the oracle commit first, then I1..I5, one claim per commit). The commits are a stack: none of I2..I5 applies without the commits below it (independent verifier, V `git apply --check`), so the series can only be cut from the top (drop I5, then I4, ...), not one commit from the middle. The body says so.

I6 (class affix) is dropped: no differential can show it on 1.14d's tables ([I6.md](I6.md)).

## Body (paste as is after the user's go; fill the ctest counts from the run)

---

## What changes

The Cube and the item maker as game.exe 1.14d makes them, in five claims: a new Cube item gets the creation flags (no stray ethereal or drop sockets); output mods go on the item (the socket recipes give sockets); a base upgrade takes the tier's base and redraws its defence and durability; a crafted item gets its own roll (1..4 affixes by item level), not a relabelled rare; a recipe's `pre=` / `suf=` row is taken. `docs/research/re/cube.md` "Gaps" loses the four lines this closes. The first commit adds the oracle (`tools/emu/drops.py igo` / `cube`, `drop-dump igo` / `cube`) that checks every claim against game.exe's own code.

## Evidence from game.exe 1.14d

| Address | What it shows |
|---|---|
| `FUN_00565ab0` | the transmute: the creation args (+0x68 / +0x74 forced rows, +0x80 flags at 0x565fee..0x5660c0), the tier class (0x565e09), the mods' chance on the unit seed (0x566204) |
| `FUN_00660240` | an output mod applied to the item, then `FUN_0065e4d0` on an ethereal item |
| `FUN_0055a2a0`, `FUN_00557ab0` | a copied input: a save and reload, then the maker without its quality step |
| `FUN_005c21d0` | the crafted roll (quality case 8 of `FUN_00557450`) |
| `FUN_005c1560` | the affix pick: a forced row past the level window |
| `FUN_00556b60`, `FUN_00556ca0` | the socket and ethereal steps and the flags they read |

## Claims

Before / after per row: the I1 row's "before" is main + the oracle commit; every later row's "before" is the commit below it (the claim alone). The per-cell numbers on plain main are in the series line under the table.

| Commit | Claim or change | Evidence | Re-check (before = the commit below) |
|---|---|---|---|
| tools: drops.py igo and cube | the oracle and its twin; `CubeMade::seeds` for the twin | runs `FUN_00557ab0` / `FUN_00565ab0` natively | `uv run python drops.py cube 123 40 aar,qui 20 1-2500` |
| cube: creation flags | 2 / 4 / 8 and a new 0x10 passed by `cube_make` | `FUN_00565ab0`, `FUN_00556b60`, `FUN_00556ca0` | `drops.py cube 15,16,147 40 axe,lsd 30 1-2500`: the `eth` field differs on 761 of 15,000 before, 0 after; `test_cube` |
| cube: output mods on the item | `apply_mod` with the item, chance on the unit seed, a copy's seeds, ethereal x1.5 per mod | `FUN_00660240`, 0x566204 | socket rows 123..126 and 15 / 16 / 147: 0 / 55,000 equal before, 55,000 / 55,000 after; `test_cube` |
| cube: base upgrade | the tier's code; defence and durability redrawn | `FUN_0055a2a0`, `FUN_00557ab0` | rows 129..132, seven `IN>TIER` bases: 0 / 1,400 before, 1,400 / 1,400 after; `test_cube` |
| items: crafted | `roll_item` quality 8 | `FUN_005c21d0` | `drops.py igo rin,amu,aar,sst 8 <20/40/60/90>` 0 / 48,000 before, 48,000 after; the 36 crafted rows x 4 levels 5,472 / 43,200 before, 43,200 after; `test_cube` |
| items: forced rows | `ForcedAffixes` beside `record_flags`; the pick takes the row past its level window | `FUN_005c1560` | rows 6..10, 17..19: 0 / 16,000 before, 16,000 / 16,000 after; `test_cube` |

Every cell, whole series (V, run on our copy; field-by-field counts in our notes): before (main + the oracle commit) 171,297 / 333,600 lines equal (1,297 / 163,600 of the Cube and crafted lines); after the last commit 333,600 / 333,600. Regression cells (rares on seven bases x 2 levels, 140,000; magic on three x 2, 30,000) equal before and after.

## Verification of the final tip

Presubmit method: `tools/presubmit.py` in a docker ubuntu-26.04 image matching CI (gcc 15 build, clang-tidy 21), run on the final tip. ctest ran and passed. Windows, console and mobile builds were NOT built or run (unverified). Result: 0 FAIL, 1 WARN, answered here:

- **Absolute words in `docs/research/re/drops.md` (lines 515 and 522, the crafted-roll notes):** the words "all", "every" and "never" there describe what the one routine `FUN_005c21d0` does on the item's own seed, as read in the disassembly and matched by the oracle cells above (48,000 / 48,000 crafted lines equal). They are not claims about other code paths; we checked no path outside that routine.

## How to re-check

```sh
python3 tools/pr_guard.py
cmake --build build && ctest --test-dir build --output-on-failure
./build/tests/test_cube
cd tools/emu
uv run python drops.py cube 123 40 aar,qui 20 1-2500
uv run python drops.py cube 15,16,147 40 axe,lsd 30 1-2500
uv run python drops.py cube 130 40 'cap>xap,buc>xuc,ltp>xtp,brs>xrs' 30 1-200
uv run python drops.py cube 6 40 amu 50 1-2000
uv run python drops.py cube 7,8,9,10 40 rin 30 1-2000
for il in 20 40 60 90; do uv run python drops.py igo rin,amu,aar,sst 8 $il 1-3000; done
uv run python drops.py cube 64 20 fhl 20 1-300
uv run python drops.py igo rin,jew,aar 6 30 1-10000
```

## Limits

- The commits are a stack (each needs the ones below it); cut the series only from the top.
- The Cube oracle runs the transmute natively but replaces two of game.exe's routines with Python models: the item copy routine (a `useitem` / `mod` input saved and reloaded) and the new-item routine (a fresh item unit). Their seed draws (two game-seed draws per unit, own seed the second, unit seed restarted from the fingerprint) follow our disassembly read of those routines (V read, not run). So for the copied-input cells (the socket rows and the upgrades) the copy's seed placement is checked against that model, not against game.exe's own code.
- The upgrade cells feed normal items without sockets and set the tier base by hand (the twin does not run the recipe match). That quality, affixes, a unique / set row and socketed items survive an upgrade is covered by `test_cube`, not by the differential.
- Case counts below our own 100,000-case target for two claims: the upgrades 1,400 lines, the forced rows 16,000. An independent re-run added cells (upgrades 4,400, forced 21,000, crafted at the floor boundaries 30/31, 50/51, 70/71), all equal (S: our verifier's report). Raising them is a cheap re-run if wanted.

- The Cube oracle hands `FUN_00565ab0` the match array (it does not run the recipe match) and models the input as a normal item made without sockets; inventory placement and the transmute's events are hooked.
- An ethereal weapon's base damage takes the per-mod x1.5 in game.exe; d2d's item does not keep a weapon's base damage, so it is not applied. Block chance, attack speed and base damage of an upgraded base follow the code as before.
- Crafted: a pick that finds no row next to a filled slot was never seen in game.exe; d2d takes the slot.
- A classic item takes no forced row (no classic recipe was re-read for one).

## Checklist

- [x] Tests in `tests/` (`test_cube`, made-up rows, no game data)
- [x] `python3 tools/pr_guard.py` and `--sorted`: 0 FAIL, 0 WARN
- [x] `ctest`: passed (docker ubuntu-26.04 presubmit run)
- [ ] Labels: `port`, `oracle` (please add)

---

Agent: Claude Code
