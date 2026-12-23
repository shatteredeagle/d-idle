---
id: TASK-1200
title: 'layoutgrad: quests.layoutRead graduates default-on, knob deleted'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T04:08:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
milestone: m-9
dependencies: []
priority: medium
ordinal: 567000
card: "layoutgrad"
lane: next
ship: on
evidence: "Fake-backend tests: d2dworld TestLayoutRead* (waypoint, superunique Countess, far object and room), cmd/d2bot TestLayoutReadWalksStraightToTheTree; sandbox window closed clean 2h"
result: "Knob deleted (RetiredKnobs), layout read always on in d2denv, boss-not-found layoutRead hint removed, ledger default-on, scenario triggers dropped and setup golden regenerated. Split from agent/lootquests without the loot.rulesEngine change. Proof is synthetic (fake d2d verbs: levelmap waypoint, far object, Countess superunique preset, Tree of Inifuss walk); the read path has no class code. Not verified live."
owns:
  - "internal/env/tuning.go"
  - "internal/env/tuning_quests.go"
  - "internal/bot/task.go"
  - "internal/bot/task_test.go"
  - "internal/d2denv/"
  - "data/darklaunch/quests.layoutRead.json"
  - "tools/provingground/"
  - "data/stepgrounds/steps.json"
  - "docs/knobs.md"
exclusive: []
contracts: []
knob:
  - "quests.layoutRead"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Split out of agent/lootquests (task-1199) so it merges without the loot stage 1 default. The layout read is always on; stock d2d or a verb error still falls back to exploring. Done when the knob is gone.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 knob deleted, RetiredKnobs entry, ledger default-on
- [x] #2 scenario triggers drop the knob, setup golden regenerated
<!-- AC:END -->
