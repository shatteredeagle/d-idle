---
id: TASK-2022
title: 'potpack: class and level rows for the pack potion stock (healing and mana)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - feature
  - lane-hero
milestone: m-15
dependencies: []
priority: medium
ordinal: 2022000
card: "potpack"
branch: agent/potpack
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
evidence: "merge f53de6f9d7 on origin/main changed files under the card owns (git diff --name-only f53de6f9d7^1 f53de6f9d7); drift.py code D before; board-drift-1229d"
verified: offline
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
owns:
  - "internal/env/tuning_loot.go"
  - "docs/probes/potpack-2026-12.md"
  - "internal/loot/loot.go"
  - "internal/loot/potionplan.go"
  - "internal/env/packstock_test.go"
  - "internal/loot/lootskip_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-20 23:50'
partial: true
partial_reason: "AC2 is a lab run (staged tier run, mana trips counted); plan stage 4 kit sizing (internal/town/planshadow.go) still uses the scalar knobs"
result: "merged, not verified live: open box needs a live or lab run (staged tier run before and after, mana trips counted; pack cell budget checked against loot.freeCellsKeep); closed by board-drift-1229d after a git check of the merge. Earlier result: merged, not verified live. Class/level rows (pal, sor; default row 4/2) in env.PackStockRows, read by Looter.potionBuffer. Owns widened, approved by the coordinator 2026-12-16 (internal/loot/loot.go, potionplan.go, internal/env/packstock_test.go). Owns widened again for internal/loot/lootskip_test.go (gate fix: two old pack-buffer tests pinned 4/2 and fail with the real class tables), approved by the coordinator 2026-12-16."
live_check: "staged tier run, Paladin and Sorceress, before (rows off) and after (rows on), zero writes after start: count mana trips per hour and the Paladin heal potions used; check the pack cells left against loot.freeCellsKeep"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
SoloPlay carries 4 to 8 healing and 4 to 10 mana potions in the pack at level 1 to 12 (BuildFiles/*/*StartBuild.js); ours is 4 and 2 for every class. Done when: per class and level stock rows exist as data and a staged run shows the effect on mana trips and on the Paladin heal.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 rows as data, not a formula in Go; table test for two builds at three levels
- [ ] #2 staged tier run before and after, mana trips counted; pack cell budget checked against loot.freeCellsKeep
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
bclean-proposed1 2026-12-20: kept open: merged (f53de6f9d7) and ON (env.PackStockRows is data, no knob gate); only the lab run of AC2 is open, so status Verify with a live_check line. Code lane bot; lane later.
<!-- SECTION:NOTES:END -->
