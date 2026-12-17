# detdc prep: the r3 d2d binary for the death-corpse hash check

> status: prep record for TASK-74986 (card detdc). Written 2026-12-17. No fork code or patch text here.

## Branch (the private remote; V: `git ls-remote` on 2026-12-17)
```
419de750aa1d7e6898b52818f5924347190ea10c  refs/heads/detdc-r3
```
- `detdc-r3` = `detmb-base` (0d3e596ed, the lab patch set merged onto upstream d4533c915; docs/probes/detmb-prep.md) plus the
  two commits of the private-remote branch `fid/death-corpse-exp-r3` (tip 18b52e092), cherry-picked in order
  (9018d625d, 18b52e092; they sit on d4533c915). Worktree `<lab>/sr-work/detdc-r3` (`<lab>` is the d2d lab dir on the worker host).
- Resolution (V): no conflict; git auto-merged one file (components/game/world/travel.cpp) without a marker. No manual resolution.
- V: `git diff detmb-base detdc-r3 --stat` = 4 files, 213 insertions, 1 deletion: components/game/world/travel.cpp,
  tests/game/test_death_penalty.cpp (the pin test), tools/emu/README.md, tools/emu/death_penalty.py. Only the r3 claim files;
  no lab-patch noise.

## Build (V)
Script `<lab>/sr-work/detdc-build.sh` (same as detmb-build.sh: cmake Ninja, Release, `-DD2D_WERROR=OFF -DD2D_BUNDLED_STORMLIB=OFF`,
target `d2d` only, `nice -n 19`, ninja -j4), run through `tools/agentrun.sh d2-detdc --ttl 5400 -- <lab>/sr-work/detdc-build.sh`.
Build dir `<lab>/sr-work/detdc-r3-build`.

| binary | build time | rc | sha256 |
|---|---|---|---|
| r3 | 509 s | 0 | 70daed63294e7b00254444b7203a15e360700797c7ff4df67b7ff687bf1fee2b |

## Path for pair.sh (`D2D_BIN`)
`<lab>/sr-work/detdc-r3-build/apps/d2d/d2d`. The baseline for the pair is the existing detmb-base binary
(`<lab>/sr-work/detmb-base-build/apps/d2d/d2d`, sha in detmb-prep.md), which is the same tree minus the r3 claim.

## Not done / U
- U: the binary was not run (no game). The pin test (tests/game/test_death_penalty.cpp) was not built or run (target `d2d` only).
- Untouched: the detmb build dirs, arm X run directories, the fork `bin` and `data`, the `p0` worktree, the branches
  `scenario-runner`, `detmb-base`, `detmb-r4`, `didle/line-20261209`.
