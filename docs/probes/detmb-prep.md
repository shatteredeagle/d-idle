# detmb prep: the two d2d binaries for the monster-block hash check

> status: prep record for TASK-74979 (card detmb). Written 2026-12-17. No fork code or patch text here.

## Why
The lab patch set does not apply cleanly on upstream main d4533c915 (5 conflicts). The shared base is therefore the
`scenario-runner` merge of the lab patch set onto d4533c915 (P0, docs/probes/sr-p0-merge.md), commit 0d3e596ed, so both
binaries carry one identical conflict resolution.

## Branches (the private remote; V: `git ls-remote` on 2026-12-17)
```
0d3e596eda337c4d55c33caf7c8bf31d2023fc55  refs/heads/detmb-base
0a7407ec7246da7dab1e3ceeadf2edd063dc163d  refs/heads/detmb-r4
```
- `detmb-base` = 0d3e596ed (V: created with `git worktree add ... -b detmb-base 0d3e596ed`).
- `detmb-r4` = detmb-base plus the three commits of `fid/monster-block-r4` (tip 87b31853b), cherry-picked in order
  (f98a367ac, bc94582a9, 87b31853b). All three applied with no conflict (V: no conflict output; git auto-merged two
  gamedata files only). No resolution was needed.
- V: `git diff detmb-base detmb-r4 --stat` = 8 files, 399 insertions, 3 deletions, only the claim files: ai/units.hpp,
  gamedata.hpp, gamedata_load.cpp, rules/monsters/montypes.hpp, docs/research/re/combat.md, tests/game/test_monster_block.cpp,
  tools/emu/README.md, tools/emu/monster_block.py. No lab-patch noise.

## Build (V)
Worktrees `<lab>/sr-work/detmb-base` (`<lab>` is the d2d lab dir on the worker host) and `detmb-r4`; build dirs next to them. Script `<lab>/sr-work/detmb-build.sh
base|r4` (cmake Ninja, Release, `-DD2D_WERROR=OFF -DD2D_BUNDLED_STORMLIB=OFF`, target `d2d`, `nice -n 19`, ninja -j4), run one
after the other through `tools/agentrun.sh d2-detmb --ttl 5400 -- <lab>/sr-work/detmb-both.sh`.

| binary | build time | rc | sha256 |
|---|---|---|---|
| base | 573 s | 0 | 4b326292f19331bbe5f8b8f1981f03076b3de239b886dda861b2072f331f2fd6 |
| r4 | 511 s | 0 | 9493a93dfd3a7afc4502d1c4a2fd74495a78e16d26e27923bbe50db8f97ce5dd |

## Paths for pair.sh (`D2D_BIN`)
- base: `<lab>/sr-work/detmb-base-build/apps/d2d/d2d`
- r4:   `<lab>/sr-work/detmb-r4-build/apps/d2d/d2d`

pair.sh reads `D2D_BIN` (default the fork's `bin/d2d.lab6`) and `D2D_DATA` (`<lab>/data`); it needs only the d2d, the
bot binary built by tools/d2ddet/build.sh and its own `d2dslot.sh`. Example: `D2D_BIN=<path above> ./pair.sh TAG d2bot.det SEED TICKS`.

## Not done / U
- U: neither binary was run (no game). Whether the binary named lab6 has extra build flags beyond the above is U; these
  were built with the same flags as the scenario-runner P0 build script.
- U: the r4 test (tests/game/test_monster_block.cpp) was not built or run (target `d2d` only).
- Untouched: the arm X run directories, the fork `bin` and `data`, the `scenario-runner` and `didle/line-20261209` branches.
