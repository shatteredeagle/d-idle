---
id: TASK-3077
title: >-
  necrosolid: Necromancer clvl 18 Andariel cell, cause of the 50 percent and the
  fixes
status: Done
assignee:
  - credit-runner
created_date: '2026-12-06T12:00:00Z'
updated_date: '2026-12-24T22:44:00Z'
labels:
  - bot
  - bug
  - lane-bot
  - parked
dependencies: []
priority: high
ordinal: 735000
card: "necrosolid"
no_milestone: "owner priority 2026-12-06: first classes solid before new classes"
branch: agent/necrosolid
lane: parked
verified: U
lane_note: "Necromancer Andariel cell; other classes wait for the first class green in Act 1 (owner rule b, Paladin first); unfreeze when Paladin is green in Act 1, then rerun the necrosolid cell on a registered seed set"
owns:
  - "data/seeds/heldout.d/necrosolid.json"
  - "internal/scenario/logline.go"
  - "internal/scenario/actseg_test.go"
  - "internal/plandata/build-necromancer_summoner_solid.json"
  - "internal/plandata/build-catalog.json"
  - "internal/combat/position.go"
  - "internal/combat/position_test.go"
  - "internal/combat/fight.go"
  - "internal/combat/testdata/tablerotations.golden.txt"
  - "docs/probes/necrosolid-2026-12-06.md"
evidence: "docs/probes/necrosolid-2026-12-06.md"
result: "Cause: a judge gap (boss killed by the minions after the hero fight loop ended has no combat kill line; 4 of 8 base reds had a dead boss) and a cave-mouth approach loop that parked the boss quest (5 of 24 runs). Fixes: boss_killed also accepts the killtime line; approachPointClear turns the approach point around a mouth. M1 cells of 12 new seeds, runner-judged, writes after start 0: base 4 old judge / 8 re-judged, A/A 8, table solid 6, approach fix 11 and 10 (21 of 24). Verified in the lab arena (CHEATED setup, kit-solid direction only), not live earned play. Table solid gave no gain. Not done: official.go judge, second host, a second class lab control. Cleanup 2026-12-20: Deferred, not closed: fix is merged but its cell is not wanted before the first class is green."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Necromancer clvl 18 Andariel cell was about 50 percent (docs/probes/necro-cell-reconcile-2026-12-05.md) and the owner wants the first classes solid before new ones. Done when: the cause of the reds is named from d2why on 24 runs, data or small code fixes are measured on 12 new registered seeds per cell with an A/A on the same host, and the result says 8 of 10 or better or what blocks it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cause of the reds named from the logs of 24 base and A/A runs
- [x] #2 Fixes applied as data or small code with tests on two classes where the code is shared
- [x] #3 Cells measured on registered seeds with an A/A on the same host, runner-judged, writes after start 0
<!-- AC:END -->
