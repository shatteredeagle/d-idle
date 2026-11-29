# Does upstream already cover it? Step 0 for the approved PRs (2026-11-29)

> status: current (card upstreamprs, TASK-1316, 2026-11-29). Asked by the user before any PR branch: check each approved item against upstream main, upstream's PRs and issues, and the emulator differential, because upstream once ported the rare roll (#730) before us. Read-only on GitHub (`gh pr list`, `gh issue list`, no post). Tags: V verified (how said), S secondary, U unverified. Not verified live (no game instance used).

Upstream main read: `3fb9ed7c0` (merge of #838, fetched 2026-11-29 about 14:25 EST; V `git rev-parse upstream/main`). Since the index's `10cc53438` upstream merged 27 commits, none touching `components/rules/items/`, `rules.cpp`, `character_store.hpp`, `apps/d2d/main.cpp`'s clock or `components/devctl` (V `git log 10cc53438..upstream/main -- <paths>`). Our open PRs upstream: none (#835 and #837 merged; V `gh pr list --author`).

How each verdict was reached:

1. Code read of upstream main at the function the claim changes (V, `git show upstream/main:<file>`).
2. `gh pr list --state all --search` and `gh issue list --state all --search` on upstream for: cube, crafted, FUN_005c21d0, FUN_00565ab0, FUN_005c1560, FUN_005c1940, automagic, ethereal, socket, upgrade, `pre=`, forced, save atomic, fsync, lockstep, time scale; and `gh pr list --state open` filtered on the files each change touches (V, 2026-11-29). No open PR touches `cube.cpp`, `rules.cpp`, `item_gen.hpp`, `character_store.hpp` or a save writer.
3. The differential: game.exe's own code in the emulator (`tools/emu/drops.py igo` / `cube`, the oracle commit `6d305d033` of `prep/I1`, run on the worker host at nice 19) against `drop-dump` built from upstream main plus only that oracle commit. A before-count above 0 means upstream does not yet do what game.exe does there. Field counts say which field differs (`compare.py` in the lab dir splits each line into its fields).

## Verdicts

| # | Item | Verdict | Evidence |
|---|---|---|---|
| I1 | cube creation flags | NOT COVERED | Code: `cube_make` calls `generate_item(..., !expansion)` with no `record_flags` and sets `ethereal` after the maker (V read). Upstream's own `docs/research/re/cube.md` "Gaps" still lists the cube's gaps. Differential before: `usetype,mag` cells 81 / 15,000 equal; `eth` differs on 761 of them (the maker's 1 in 20 ethereal roll, which game.exe's cube never asks for) (V run). |
| I2 | cube output mods on the item | NOT COVERED | Code: `apply_mod(tables, mod, item.props, own)` with no item target, chance on the own seed (V read). Differential before: socket rows 0 / 40,000 equal, `sock` differs on all 40,000 (game.exe opens sockets, upstream none) (V run). |
| I3 | base upgrade remakes the base | NOT COVERED | Code: `useitem` + `mod` keeps the input's code (V read); upstream's cube.md "Gaps": "mod's new base doesn't recompute its stats" (V read). Differential before: 0 / 1,400 equal, `code` differs on all 1,400 (V run). |
| I4 | crafted roll | NOT COVERED | Code: `quality == 8 ? 6 : quality`, then relabelled 8 (V read); upstream's cube.md "Gaps": "crafted (`crf`) is made rare and then called crafted" (V read). Differential before: crafted asked directly 0 / 48,000 equal (`q` and names differ on all), the 36 crafted rows x 4 item levels 1,216 / 43,200 (V run). |
| I5 | forced `pre=` / `suf=` | NOT COVERED | Code: `pre=` / `suf=` parsed into the output, never passed on (V read); upstream's cube.md "Gaps": "forced `pre=` / `suf=` aren't applied" (V read). Differential before: forced rows 0 / 16,000 equal (V run). |
| I6 | class affix filter | NO OBSERVABLE GAP (dropped) | Code: the AutoMagic loop still asks `spawnable` and has no class or group test (V read). Differential before: rares on seven bases (class bases am1, ob1, dr1, sst among them) x 2 levels 140,000 / 140,000 and magic 30,000 / 30,000 already equal (V run). Why: 1.14d's AutoMagic.txt has every row spawnable, no class column value, and groups 300..305 that no MagicPrefix / MagicSuffix row uses (V read through `mpq-cat`), so the three filters change nothing with the game's tables. Not a PR ([I6.md](I6.md)). |
| F14 | atomic save | NOT COVERED | Code: `CharacterStore::replace` checks the `ofstream` before its close, then renames (V read). A data-backed test (`test_save_full_disk`, below) fails on upstream main. |
| F1 | lockstep clock, time scale | NOT COVERED | Code: no virtual clock, no `--lockstep` / `--time-scale`, the main loop reads `SDL_GetTicks` directly (V `git grep` on upstream main). No issue or PR asks for it (V). Part 2 feature: offered, not a fidelity claim, so no differential. |

## Differential counts per step (equal lines / lines)

Game side generated once per cell (`drops.py ... print`, 203 cells of the fork's verify list: socket, `usetype,mag`, forced, upgrade, crafted asked, crafted rows, rare, magic); each step's `drop-dump` compared line by line and per field (V, worker host, nice 19, 2026-11-29).

| Cells (lines) | upstream main + oracle | + I1 | + I2 | + I3 | + I4 | + I5 (tip) |
|---|---|---|---|---|---|---|
| socket `useitem` rows 123..126 (40,000) | 0 | 0 | 40,000 | 40,000 | 40,000 | 40,000 |
| `usetype,mag` rows 15, 16, 147 (15,000) | 81 | 0 | 15,000 | 15,000 | 15,000 | 15,000 |
| forced rows 6..10, 17..19 (16,000) | 0 | 0 | 0 | 0 | 0 | 16,000 |
| base upgrades 129..132 (1,400) | 0 | 0 | 0 | 1,400 | 1,400 | 1,400 |
| crafted asked directly (48,000) | 0 | 0 | 0 | 0 | 48,000 | 48,000 |
| crafted rows 64..99 x 4 levels (43,200) | 1,216 | 4,560 | 5,472 | 5,472 | 43,200 | 43,200 |
| rare, 7 bases x 2 levels (140,000) | 140,000 | 140,000 | 140,000 | 140,000 | 140,000 | 140,000 |
| magic, 3 bases x 2 levels (30,000) | 30,000 | 30,000 | 30,000 | 30,000 | 30,000 | 30,000 |
| total (333,600) | 171,297 | 174,560 | 230,472 | 231,872 | 317,600 | 333,600 |

A step can lower a cell's whole-line count while fixing its own field (I1 on the `usetype,mag` cells: the ethereal field goes from 761 differing lines to 0, but the seed lows now differ on every line until I2 draws the copy's seeds). The per-field counts are in the lab notes (`compare.py`); each PR file quotes the ones for its claim. Steps I1..I4 were measured with binaries built before a final autosquash that renamed one variable in `drop-dump` and reordered one include (no behaviour change); the tip was rebuilt after it and re-measured.

Upstream's own item oracle modes, unchanged by the series (V run): `drops.py items 1-10000` 9,994 / 9,995, `remade 1-5000` 5,000 / 5,000, `rare 1-5000` 4,993 / 5,000 on the tip, and the same three counts on upstream main + the oracle commit (the known misses are the elixir base roll FUN_0065e8e0, stubbed in d2d).
