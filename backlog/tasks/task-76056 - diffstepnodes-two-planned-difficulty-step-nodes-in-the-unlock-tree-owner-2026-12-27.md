---
id: TASK-76056
title: 'diffstepnodes: two planned difficulty-step nodes in the unlock tree (owner 2026-12-27)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T04:20:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-22
dependencies: []
priority: medium
ordinal: 69466000
card: "diffstepnodes"
serves: "player:unlock ladder"
branch: agent/diffstepnodes
lane: next
verified: U
result: "Two planned grant nodes in automations.json (difficulty_step_nm: Baal Normal feat, prereq auto_imbue, cell 4/2; difficulty_step_hell: Baal Nightmare feat, prereq the first, cell 5/2), branch automation; every planned node now has state planned (Parse fills it, the wire says planned), the gate never lists, lays or unlocks it (test). Hash check: NOT a CFG mover as built: effcfg --app hash c2b1ba0fd83f before and after, level.fresh-andariel-sorc-b Sorceress 0140026caf78 and app.preset-fresh-andariel Sorceress 03a51948e410 unchanged, because effcfg reads only the automations list, not planned; gates.json untouched. Engine stays with sldiffauto TASK-75616 (deferred). Not verified live."
evidence: "go test -count=1 -p 1 ./internal/automation ./cmd/d2bot ./internal/effcfg ok (TestPlannedNodesHaveNoEngine); go run ./cmd/effcfg --app hash and the two scenario rows compared with main"
owns:
  - "data/unlocks/automations.json"
  - "internal/automation/automation.go"
  - "internal/automation/automation_test.go"
  - "docs/automation-unlocks.md"
  - "backlog/tasks/task-75616*"
exclusive: []
contracts: []
updated_date: '2026-12-28 04:30'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner popup via the coordinator 2026-12-27. Data and a state field only; the engine stays with sldiffauto (TASK-75616), deferred.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 data/unlocks/automations.json has planned grant nodes difficulty_step_nm (Baal Normal feat, after auto_imbue) and difficulty_step_hell (Baal Nightmare feat, after the first), branch automation, with pos and prereq
- [x] #2 every planned node carries state planned; the gate never lists it, lays a knob for it or unlocks it; the lab preset is unchanged
<!-- AC:END -->
