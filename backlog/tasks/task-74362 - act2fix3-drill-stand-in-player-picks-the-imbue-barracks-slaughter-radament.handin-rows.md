---
id: TASK-74362
title: 'act2fix3: drill stand-in player picks the imbue; barracks, slaughter, radament.handin rows'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T04:59:00Z'
labels:
  - bot
  - drill
  - lane-bot
dependencies: []
priority: medium
ordinal: 68734000
card: "act2fix3"
no_milestone: "drill harness fixes under the owner goal: all Act 2 quests working"
branch: agent/act2fix3
lane: next
verified: offline
controls: TODO
owns:
  - "cmd/d2scenario/tap.go"
  - "cmd/d2scenario/tap_test.go"
  - "tools/provingground/scenarios/act1more.json"
  - "tools/provingground/scenarios/questdrill.json"
  - "internal/town/choice.go"
  - "internal/town/choice_test.go"
  - "internal/bot/goal.go"
  - "tools/provingground/golden/setup-banked.tsv"
  - "internal/bot/questboard_goal_test.go"
exclusive: []
result: "U (barracks row is a scenario-only CHEATED setup: clvl 32, reach:50, portalLifePct 20, chickenPct 12, Unverified; all runs CHEATED setups, Unverified, writes after start 0 by design, lab engine on the M4): GREEN drill.act2.shaft seed 7 (20261212-235741-24ac64-249ab7), act1.andariel.slaughter and drill.act2.radament.handin (20261213-000142-271236-33d564, rows fixed). RED act1.tools.malus and act1.tools.barracks: three bot causes fixed with failing tests first (tapper never made the item-choice tap; imbue list offered the Horadric Malus; reward job never served under a level goal), the Smith is killed and the choice is recorded, the Charsi imbue itself then leaves record 3 unchanged (run 20261213-002018-2dd4e8-80f883, 20261213-002057-2deaaf-c01a1d). Closed Done 2026-12-20 (verify6): verified offline, needs no further live check."
evidence: "merged to main, merge commit c1f79125e (board-close sweep 2026-12-17: status from the card and git, no new run). Closed 2026-12-20 (backlog cleanup verify6): lab drill with a CHEATED setup and writes after start 0: mechanics evidence only, never progress evidence; the acceptance criteria are met as written"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner goal, all Act 2 quests working; the drill sweep of 2026-12-12 left tools.malus, radament.handin, andariel.slaughter, shaft (seed 7) and tools.barracks red or unrun. Done when: each is green or its remaining cause is named.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools.malus: tapper makes the item-choice tap (test red then green)
- [x] #2 radament.handin, andariel.slaughter, tools.barracks rows corrected and rerun
- [x] #3 shaft seed 7 run
<!-- AC:END -->
