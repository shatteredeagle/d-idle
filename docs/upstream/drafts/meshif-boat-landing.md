# Draft (local, NOT posted): "Meshif's boat lands the hero at Lut Gholein's spawn index 5, as FUN_00579d60 asks"

> status: r1, awaiting the independent verifier (card 52500). Branch `didle/meshif-arrival-pr` on the private fork remote, two commits on upstream `953ef361b`: oracle and test `9d05d5a75`, claim `3cbed021d`. Trace and the attack list: [../../research/pn-meshif-boat-landing-2026-12-10.md](../../research/pn-meshif-boat-landing-2026-12-10.md). Nothing here is posted.

PR title: `Meshif's boat lands the hero at Lut Gholein's spawn index 5, as FUN_00579d60 asks`

## What changes

`World::deal`'s Meshif (Kurast Docks, hcIdx 0x108) arm took the hero to `Level::start` of Lut Gholein, the start of spawn group 0 (the south gate), the spot Warriv's caravan uses. game.exe's `FUN_00579d60` calls `FUN_0054b830(0x28, 5)` for that NPC (`0x57a743..0x57a756`); `FUN_0061b060` turns index 5 into the tile of the DS1's special 31, which in Lut Gholein is the harbour (tile 41,11; the south gate is index 0 at tile 30,40). The arm now uses `spawn_at[5]` and falls back to `start`, the way the Warriv Act 2 arm four lines below already does. One file, 6 added lines.

## Evidence

| Address | What it shows |
|---|---|
| `FUN_00579d60` `0x57a743..0x57a756` | class 0x108: `push 5 / push 0x28 / call FUN_0054b830`; class 0x9b pushes `0 / 0x28`, class 0xaf pushes `5 / 1` |
| `FUN_0054b830` `0x54b901..0x54b90b`, `FUN_0053aec0` `0x53af7d`, `FUN_0053acc0` `0x53ad84..0x53ad87` | the index goes unchanged to `FUN_0061b060` on both the same-act and the act-change arm (the second only read) |
| `FUN_0061b060` / `FUN_0066ac40` / `0x667d09` | index to a spawn entry of the level (special 30 + n gives n, 31 + n gives 5 + n), the tile `*5+3`, the nearest free subtile |

Counted differential (V run, the worker host; tree = upstream `953ef361b` plus the branch): `tools/emu/act_hop_landing.py CLASS LEVEL SEEDS` runs game.exe's real 0x38 packet path (`FUN_0054d750` to `FUN_0061b060`) on game.exe's own DRLG level with every room up and prints where the hero is put, level-relative subtiles; `tests/game/test_act_hop_landing.cpp` runs the real `World::deal(cmd::Caravan{npc})` on a `World` built from the real data for the same seeds.

| 24 rows (seeds 1, 2, 3, 5, 7, 11, 23, 82; Warriv Act 1, Warriv Act 2, Meshif Act 3) | differ |
|---|---|
| parent | **8** (Meshif: game.exe 208,58, d2d 153,203, every seed; the two Warriv rows equal on all 16) |
| claim | **0** |

## How to re-check

```sh
python3 tools/pr_guard.py upstream/main HEAD
cmake --build build --target test_act_hop_landing
cd tools/emu && uv sync
for a in "264 40" "175 1" "155 40"; do uv run python act_hop_landing.py $a 1 2 3 5 7 11 23 82 | grep '^expect'; done > /tmp/expect.txt
../../build/tests/test_act_hop_landing /tmp/expect.txt
```

(`tools/emu/act_hop_landing.expect` is that output, committed.)

## Limits (said plainly)

- The oracle stubs the player's room and level, the player-data lookup, and the act bookkeeping, so `FUN_0053aec0` takes its same-act arm; the act-change arm calls `FUN_0061b060` with the same index by reading, not by running.
- The two comparands are the free subtile `FUN_0061b060` returns and the hero's subtile after `arrive`; both are free subtiles here, so nearest-free ordering is not part of this claim.
- Live game: not verified. Two other hops (`FUN_00579d60` classes 0x208 and 0x16f) were read but are not part of this PR.

## How this could be wrong (the verifier attacks first)

1. The act-change arm (`FUN_0053acc0`) is unrun: if it alters the index or level, the claim falls.
2. The oracle's hand-set state: quest words all 0xff and a fake player unit; Meshif A3 has no gate (decomp67, V run over 65536 words), but rerun with random words and a hero built by the game's own path.
3. d2d's level for a seed against game.exe's: the spawn entries were read on 3 seeds in game.exe (one entry per group); the test compares the landing on 8 seeds.
4. The Kurast Docks Meshif is looked up by `hc_idx == 264` in the real level; check that this is the NPC the client's click sends.
