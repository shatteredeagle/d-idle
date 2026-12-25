---
id: TASK-320
title: >-
  lootmemory: remember drops beyond the pickup radius and walk back for
  worthwhile ones
status: Done
assignee:
  - credit-runner
created_date: '2026-11-11T18:55:00Z'
updated_date: '2026-11-11T19:21:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-20
dependencies: []
priority: medium
ordinal: 218000
card: "lootmemory"
owns:
  - "internal/loot/memory.go"
  - "internal/loot/memory_test.go"
  - "internal/loot/export_test.go"
  - "internal/loot/loot.go"
  - "internal/loot/pickup.go"
  - "internal/env/tuning_loot.go"
  - "internal/bot/goal.go"
  - "internal/bot/observe.go"
  - "docs/lootmemory.md"
  - "docs/knobs.md"
exclusive: []
result: "Built and tested offline on Sorceress and Paladin (sim, game tables on the worker host); NOT verified live. Build-specific: nothing (class-generic, knobs loot.mem*). closecards3 Remaining (live): #4 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Live check after a pack fight on d2d, the hero walks back for a pile dropped beyond 30 subtiles (loot_memory l. Backlog cleanup 2026-12-20 (bclean-verify1): stays Verify, the only open item is the live check named in live_check."
contracts: []
lane: "next"
live_check: "after a pack fight on d2d, the hero walks back for a pile dropped beyond 30 subtiles: success = loot_memory log line followed by a pickup of that pile; earned drain night (tools/night.sh, andyrecert row, writes after start 0), close rule section 4 of docs/probes/verify-matrix-2026-12-17.md"
evidence: "2026-12-24 verifybatch1, tip 8c98abb7e5: stored Earned logs (ledger run_label Earned, writes_after_start 0, GREEN): P2 night-2026-12-23-R/SXAB6210 Paladin 6210 pin 34dbb43e24 has 47 'loot_memory: going back for X' lines and 47 'loot_memory: N trips, picked N' lines; S2 night-2026-12-24-AD/SXA6114 Sorceress 6114 pin f72e6fe6d2 has 206 and 204; each going-back is followed by nav.trace and a picked line (first 2026-12-23T02:40:02 Gold in Blood Moor)"
verified: live
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: drops beyond the 30-subtile pickup radius (pack chases, legs, flights) were forgotten. Done when: they are remembered per game and fetched at quiet moments (docs/lootmemory.md).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Per-game loot memory records wanted drops (gold/items the pickit takes), forgets picked/gone/trashed ones, caps and evicts, resets on a new game
- [x] #2 WalkBack fetches remembered drops beyond the pickup radius at quiet moments, nearest first, limited by memMinGold, memMaxDist, memMaxTrips; aborts on a hostile; offline tests on Sorceress and Paladin
- [x] #3 Knobs loot.memEnabled/memMinGold/memMaxDist/memMaxTrips/memCap in docs/knobs.md; docs/lootmemory.md written (V/S/U)
- [ ] #4 Live check: after a pack fight on d2d, the hero walks back for a pile dropped beyond 30 subtiles (loot_memory log line)
<!-- AC:END -->

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): stored Earned logs (ledger run_label Earned, writes_after_start 0, GREEN): P2 night-2026-12-23-R/SXAB6210 Paladin 6210 pin 34dbb43e24 has 47 'loot_memory: going back for X' lines and 47 'loot_memory: N trips, picked N' lines; S2 night-2026-12-24-AD/SXA6114 Sorceress 6114 pin f72e6fe6d2 has 206 and 204; each going-back is followed by nav.trace and a picked line (first 2026-12-23T02:40:02 Gold in Blood Moor)
