---
id: TASK-36300
title: 'decomp68: Act 3 end to end for the earned runs, game.exe against d2d against bot'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T19:00:00Z'
updated_date: '2026-12-10T19:00:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-decomp
milestone: m-18
dependencies: []
priority: medium
ordinal: 36300000
card: "decomp68"
branch: agent/decomp68
lane: next
verified: offline
controls: "free: docs-only decomposition (emulator, no game run)"
result: "docs/research/decomp68-act3-2026-12-10.md: game.exe's own Act 3 levels: Docks, Travincal and Durance 3 are one map in every seed, Durance 1 and 2 mazes always connect up tile to down tile on foot (12 of 12 seeds, 119 to 436 steps); Travincal's Council is classes 345, 345, 346 (no 347, so the bot's third Council script never matches); the flail drops at the first Council death only (FUN_005bbc00 read); the orb breaks at the second operate with Khalim's Will as weapon, no Council kill needed (FUN_005bb980 read), the stairs object 386 is operable only in mode 2; Durance 3 holds Hydra-casting Council Members (346 x1, 347 x4 to 6), six spirits and Mephisto at a fixed spot; d2d equals game.exe on levels 83, 100, 101, 102 (units, monsters, collision, objgroups, layout, 6 of 6 seeds) and on the Docks except the object-group room seed (0 of 6, cause not located); no PR candidate; bot findings B1 to B9 with a ranked risk list; offline, not verified live"
owns:
  - "docs/research/decomp68-act3-2026-12-10.md"
  - "tools/emu/d68_*"
  - "docs/research/data/decomp68-*"
exclusive: []
contracts: []
evidence: "merged on origin/main, commit 4aadb0d03 (Merge agent/decomp68: Merge branch 'main' into decomp68); closed by the stale-claim sweep, nothing re-run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the earned runs cross Act 3 (Docks, relic legs, Council, orb, Durance, Mephisto) and the bot's Act 3 assumptions were never compared with game.exe's own levels and quest code. Done when: a trace doc decomposes the Act 3 chain from the real entries, with tags, deviations, ranked bot risks and a drill recipe.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 trace doc with V run, V read and U tags, ranked bot risks
<!-- AC:END -->
