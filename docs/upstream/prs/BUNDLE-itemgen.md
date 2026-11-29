# The item series I1..I5 as one batch PR (user direction 2026-11-29: ONE PR, oracle commit first; PR body, NOT posted)

> status: prepared 2026-11-29 (card upstreamprs, TASK-1316). Nothing posted to GitHub. Branch `prep/I5` in the private fork (pushed to the private remote only) holds the whole series; `prep/I1`..`prep/I4` are its prefixes. Tags: V verified (how said), S secondary, U unverified. Not verified live.

## Why one PR and not five

All five claims change `components/rules/items/cube.cpp` and four of them `rules.cpp` / `item_gen.hpp`. Upstream's AGENTS.md section 5 asks for one open pull request per file, and allows a batch from one subsystem with one claim per commit, a row each, each commit standing alone. So the recommended shape is ONE pull request from the tip (`prep/I5`, six commits: the oracle, then I1..I5), opened from the public GitHub fork after the user's go. If the maintainer prefers them one at a time, `prep/I1` .. `prep/I5` are ready as a stack (each PR merges before the next opens). The maintainer asked for "the best solution": this is it, and the drafts' one-PR-per-claim order still holds inside the batch.

I6 (class affix) is dropped: no differential can show it on 1.14d's tables ([I6.md](I6.md)).

## Body (paste as is after the user's go; fill the ctest counts from the run)

---

## What this adds

Five fixes that make d2d's Horadric Cube and item maker match game.exe 1.14d. A Cube item no longer turns ethereal or gets sockets when the recipe does not ask for it. The socket recipes now give sockets, and the upgrade recipes give the upgraded base. Crafted items get their own roll, and recipes that name an affix give that affix.

**Fidelity:** this makes d2d match game.exe. Differential below: 171,297 / 333,600 lines equal on main, 333,600 / 333,600 with this PR.

## Why it was built

d2d's own `docs/research/re/cube.md` "Gaps" lists most of these. Players notice them: socket recipes do nothing, upgrades eat the gems and return the same item, and crafted items have rare affix counts. We found them while checking Cube results against game.exe for an offline bot, and the fixes have run in our fork since 2026-11-28.

## Other pertinent info

- **Size:** six commits, about 190 lines of code plus about 160 lines of tests. The first commit adds the oracle (`drops.py igo` / `cube` and their `drop-dump` twins, about 300 lines). There is one claim per commit, so you can drop any one.
- **How to review:** read the oracle commit first, then one claim at a time. Each claim row below has the command that re-checks it.
- **Risk:** medium. Cube outputs and crafted items change, and each claim moves some seed draws. Drops, uniques, sets and plain rares do not change: the regression cells are equal before and after, and so are your `items` / `remade` / `rare` oracle modes.
- **Turning it off:** not needed. This is game.exe behaviour, not an option.
- **Not included:** the AutoMagic class-affix filter. It cannot change anything with 1.14d's tables.
- **Verified:** emulator differential on 203 cells (333,600 items), `test_cube`, the item unit tests and `pr_guard`. **Not run:** the whole `ctest` and a live transmute in the game.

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

| Commit | Claim or change | Evidence | Re-check |
|---|---|---|---|
| tools: drops.py igo and cube | the oracle and its twin; `CubeMade::seeds` for the twin | runs `FUN_00557ab0` / `FUN_00565ab0` natively | `uv run python drops.py cube 123 40 aar,qui 20 1-2500` |
| cube: creation flags | 2 / 4 / 8 and a new 0x10 passed by `cube_make` | `FUN_00565ab0`, `FUN_00556b60`, `FUN_00556ca0` | `drops.py cube 15,16,147 40 axe,lsd 30 1-2500`: the `eth` field differs on 761 of 15,000 before, 0 after; `test_cube` |
| cube: output mods on the item | `apply_mod` with the item, chance on the unit seed, a copy's seeds, ethereal x1.5 per mod | `FUN_00660240`, 0x566204 | socket rows 123..126 and 15 / 16 / 147: 0 / 55,000 equal before, 55,000 / 55,000 after; `test_cube` |
| cube: base upgrade | the tier's code; defence and durability redrawn | `FUN_0055a2a0`, `FUN_00557ab0` | rows 129..132, seven `IN>TIER` bases: 0 / 1,400 before, 1,400 / 1,400 after; `test_cube` |
| items: crafted | `roll_item` quality 8 | `FUN_005c21d0` | `drops.py igo rin,amu,aar,sst 8 <20/40/60/90>` 0 / 48,000 before, 48,000 after; the 36 crafted rows x 4 levels 5,472 / 43,200 before, 43,200 after; `test_cube` |
| items: forced rows | `ForcedAffixes` beside `record_flags`; the pick takes the row past its level window | `FUN_005c1560` | rows 6..10, 17..19: 0 / 16,000 before, 16,000 / 16,000 after; `test_cube` |

Every cell, whole series (V, run on our copy; field-by-field counts in our notes): before (main + the oracle commit) 171,297 / 333,600 lines equal (1,297 / 163,600 of the Cube and crafted lines); after the last commit 333,600 / 333,600. Regression cells (rares on seven bases x 2 levels, 140,000; magic on three x 2, 30,000) equal before and after.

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

- The Cube oracle hands `FUN_00565ab0` the match array (it does not run the recipe match) and models the input as a normal item made without sockets; inventory placement and the transmute's events are hooked.
- An ethereal weapon's base damage takes the per-mod x1.5 in game.exe; d2d's item does not keep a weapon's base damage, so it is not applied. Block chance, attack speed and base damage of an upgraded base follow the code as before.
- Crafted: a pick that finds no row next to a filled slot was never seen in game.exe; d2d takes the slot.
- A classic item takes no forced row (no classic recipe was re-read for one).

## Checklist

- [x] Tests in `tests/` (`test_cube`, made-up rows, no game data)
- [x] `python3 tools/pr_guard.py` and `--sorted`: 0 FAIL, 0 WARN
- [ ] `ctest` with the game data: N passed, N failed, N skipped (our run: the 18 item tests named in the index passed; the whole ctest owed)
- [ ] Labels: `port`, `oracle` (please add)

---

Agent: Claude Code
