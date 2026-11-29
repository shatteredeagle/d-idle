# Draft (local, NOT posted): "The cube's new items carry game.exe's creation flags" (itemgen PR 1 of 6)

> status: 2026-11-29 (card upstreamsync2, TASK-1241). Draft only: no branch on upstream's base yet, nothing pushed to the GitHub fork, nothing posted. The change exists on the private fork in `itemgen-fix3` (`4cf9f11b8`, `bf7f64c4f`) and `didle/integrate-20261129` (`1475e4828`), on an older base. Order and shared prerequisites: docs/probes/upstream-sync-2026-11-29.md section 2.3. Tags: V verified (how said), S secondary, U unverified.

PR title (when unblocked): `cube: a new item gets the creation flags FUN_00565ab0 passes (no ethereal, no drop sockets unless asked)`

## What changes and why

When a recipe makes a new item (a `usetype`, code or type output), game.exe's transmute hands the item maker a creation record with flags: "never ethereal" unless the output says `eth`, in which case "always ethereal"; "no drop sockets" unless the output says `sock` with no count, in which case "sockets for sure". d2d's `cube_make` passes no flags, so every new weapon or armor from the cube runs the drop's 5 percent ethereal roll and the drop's 33 percent socket roll; and `eth` only sets the flag afterwards, so the item misses the ethereal defence bonus and the halved durability that the maker applies.

Upstream already reads three of these bits in `roll_item` (`record_flags`: 2 no ethereal, 4 force ethereal, 8 no sockets; added 2026-11-28 for start items and imbue). The PR:
- adds bit 0x10 (sockets for sure): the socket roll still draws, then counts as a hit;
- has `cube_make` build the flags from the output (`eth` 4 else 2; `sock` without a count 0x10, else 8) and pass them;
- drops the after-the-fact `item.ethereal = true` (the maker now does it, with its bonus).

## Evidence (game side)

| Claim | Evidence | Tag |
|---|---|---|
| The transmute sets 8 unless `sock` without a count (then 0x10), and 2 unless `eth` (then 4) | read of FUN_00565ab0 0x565fee..0x5660c0 (fork's `docs/research/re/cube.md`) | V read |
| The maker's ethereal step tests "never" before it draws; "always" still draws the 5 percent roll | read of FUN_00556ca0; same rule upstream uses for imbue | V read (fork), S upstream |
| The socket step draws its 33 percent roll before it reads "no sockets" | read of FUN_00556b60; upstream's `707c57a99` says the same | V read |
| End to end | the cube oracle (`drops.py cube`) runs FUN_00565ab0 natively on game.exe's compiled cube row, so the flags are game.exe's own; every cube cell below compares the ethereal flag, sockets, defence and durability | V run |

## Equality (after side, integration binary vs game.exe in the emulator)

Run on the worker host at nice 19, `drops.py cube ROWS CLVL CODES ILVL FIRST-LAST` against `drop-dump cube` (docs/research/itemgen-oracle.md section 6, docs/probes/fork-integration-2026-11-29.md):

| Cell | Items | Equal |
|---|---|---|
| socket rows, `useitem` and `usetype,mag` | 11 x 5,000 | 55,000 / 55,000 |
| forced rows (6, 7..10, 17, 18, 19) | 16,000 | 16,000 / 16,000 |
| crafted rows 64..99 x item level 20 / 40 / 60 / 90 | 144 x 300 | 43,200 / 43,200 |

These cells also exercise PRs 2, 4 and 5; this PR alone is checked by the ethereal and socket fields of the same lines.

Before (upstream main, owed, U): about one cube weapon or armor in 20 ethereal where game.exe gives none, and normal outputs with drop sockets; the `eth` output's defence 2/3 of game.exe's. To run: the same cells on the parent with only the oracle commit.

## Tests (proposed, from the fork's `test_cube.cpp`)

- creation flags on a normal armor: never ethereal over many seeds; always ethereal with its x1.5 defence; no sockets; sockets for sure gives a socketed item.
- a `drops.py cube` README row with the command and the expected 0 differ.

## Files touched

`components/rules/items/item_gen.hpp` (the 0x10 constant, comment), `components/rules/rules.cpp` (socket step), `components/rules/items/cube.cpp` (flags from the output), `tests/test_cube.cpp`. Oracle commit (first): `tools/emu/drops.py` (`cube` mode), `tools/drop-dump/drop-dump.cpp` (`cube` twin), `tools/emu/README.md` row.

## Risk and limits

- Changes the seed draws of every cube output that makes a weapon or armor (one draw fewer when "never ethereal"); outcomes of fixed outputs (gems, runes, potions) do not change.
- `sock=N` outputs keep their existing post-step (magic at most 3, set to crafted 1).
- Ethereal weapons' base damage: unchanged here (PR 2 notes the per-mod x1.5).
