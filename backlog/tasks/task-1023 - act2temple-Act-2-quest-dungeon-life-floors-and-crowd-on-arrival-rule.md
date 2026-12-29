---
id: TASK-1023
title: 'act2temple: Act 2 quest dungeon life floors and crowd-on-arrival rule'
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-26T20:00:00Z'
updated_date: '2026-11-27T02:03:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-16
dependencies: []
priority: medium
ordinal: 486000
card: "act2temple"
lane: parked
evidence: "merge a2b81607f2 on origin/main changed files under the card owns (git diff --name-only a2b81607f2^1 a2b81607f2); drift.py code D before; board-drift-1229d"
verified: offline
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
owns:
  - "internal/plandata/admission.json"
  - "docs/plan/data/admission.json"
  - "internal/admit/"
  - "internal/combat/arrival.go"
  - "internal/combat/arrival_test.go"
  - "internal/combat/safety.go"
  - "internal/combat/fighter.go"
  - "internal/combat/crowd.go"
exclusive: []
contracts: []
result: "merged, not verified live: open box needs a live or lab run (drill.act2.amulet repeat 3 on the worker host); closed by board-drift-1229d after a git check of the merge. Earlier result: Act 2 quest dungeon road rows now carry life floors (Sewers, Halls of the Dead, Claw Viper Temple, Maggot Lair, Palace Cellar, Ancient Tunnels; SME ballparks, S and U), and an arrival crowd row (14 hostiles within 8 subtiles in the first 60 s in the Halls, Claw Viper Temple and Maggot Lair levels) makes the fighter open a portal at once with no retreat walk. Unit tested, gate green on the builder, not verified live. The drill run on the old code showed 19 to 21 hostiles 12 s into the walk, not a kill 1 s after arrival; the run with the new rule is not done (the worker host stopped answering labrun). Build-specific: none, rows are data keyed by archetype. closecards3 Remaining (live): #3 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: drill.act2.amulet repeat 3 on the worker host. Backlog cleanup 2026-12-20 (bclean-verify1): stays Verify, the only open item is the live check named in live_check."
live_check: "drill.act2.amulet repeated 3 times per class on the lab (Paladin was GREEN once in docs/probes/act2-integration-2026-12-13.md, Sorceress not run); success = GREEN 3 of 3, life floors and the arrival crowd row seen in the log; earned Act 2 stays frozen until Paladin Act 1 is green (owner rule)"
lane_note: "deferred 2026-12-25 (owner approved test-scope plan section 7.4, coordinator relay): frozen scope (cheated Act 2 drill, freeze 2026-12-14): no longer progress evidence; reopen when the freeze lifts, else keep as a regression test"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Claw Viper Temple stand-in dies 1 s after arriving among 22 to 39 hostiles (matrix note 80). Done when the arrival row sends the hero back at once and the drill has a named outcome.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Road rows of the Act 2 quest dungeons carry level and life floors
- [x] #2 Arrival crowd rule as data, unit tested
- [ ] #3 drill.act2.amulet repeat 3 on the worker host
<!-- AC:END -->
