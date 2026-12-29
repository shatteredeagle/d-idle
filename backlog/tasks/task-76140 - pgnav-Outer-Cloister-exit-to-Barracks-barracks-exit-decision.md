---
id: TASK-76140
title: 'pgnav: Outer Cloister exit to Barracks, barracks exit decision'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-29T14:01:00Z'
updated_date: '2026-12-29T14:49:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 69507000
card: "pgnav"
serves: "evidence"
branch: agent/pgnav
lane: next
verified: U
result: "DECIDED, row retargeted, no nav code change (merged state not verified live): intended Barracks exit for a hero without a scroll or portal is TOWN. The Barracks to Outer Cloister door is a shut door of the Outer Cloister side (nav.ErrFarSideDoor, internal/nav/transition.go), unopenable from the Barracks; bot farSideToTown (internal/bot/goal.go, card 75939) leaves by ToTown once per travel and the route restarts from Rogue Encampment by waypoint and walk. Prior art SoloLeveling has no Barracks handling (grep 0), so the decision rests on the code and the lab logs (4/4 runs: shut-door line, town entry area 1 from 28 cause walk, hastp false). nav.barracks-return and .goto now assert the shut-door town-portal log line and town entry area 1 from 28 instead of Entered Outer Cloister, which cannot hold in the 10 virtual minute budget (the walk up from town is longer). The Outer Cloister to Barracks direction is the forward leg (act1.tools.*), untouched. Widened owns: tools/provingground/scenarios/navexit.json. Unverified: lab rerun needed."
evidence: "json valid; tools/preflight-local.sh; log lines from c78774f8b3 probe doc, 4 of 4 runs"
owns:
  - "internal/nav"
  - "tools/provingground/scenarios/navexit.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From lab runs (docs/probes/pg-cain-board-nav-rows-2026-12-29.md, branch agent/pgrows c78774f8b3): nav.barracks-return RED 4/4: the bot leaves the Barracks by town (walk, hastp false) while the row asserts another exit; decide the intended exit and the Outer Cloister to Barracks exit. Done when the decision is written in the card result and the row can assert it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Decide intended Barracks exit (town vs walk) and Outer Cloister to Barracks exit; record in result
- [x] #2 State what nav.barracks-return should assert
<!-- AC:END -->
