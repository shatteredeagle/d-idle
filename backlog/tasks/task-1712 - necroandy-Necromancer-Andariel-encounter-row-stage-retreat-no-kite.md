---
id: TASK-1712
title: 'necroandy: Necromancer Andariel encounter row (stage, retreat, no kite)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T22:00:00Z'
updated_date: '2026-12-05T15:41:00Z'
labels:
  - bot
  - feature
milestone: m-6
dependencies: []
priority: high
ordinal: 748000
card: "necroandy"
branch: agent/necroready3
lane: later
verified: U
owns:
  - "internal/plandata/actgates.json"
  - "internal/plandata/actgates.go"
  - "internal/plandata/actgates_test.go"
  - "internal/boss/encounters.json"
  - "internal/boss/encclass_test.go"
evidence: docs/research/necromancer-readiness-2026-12.md
result: "Offline, tests only (not live). encounters.json: enabled Necromancer Andariel row (stageAt arrival, holdRings, kite none, retreat portal at 50, chicken 12, 4 trips), numbers U and copied from no neighbour; onByDefault false (the arena arm turns retreat on with boss.retreat 1). actgates.json: provisional necromancer class row 18/18 (hypothesis H1, U, field provisional true), not a measurement."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: a Necromancer matches only the unscoped Andariel row (no class row): retreat is off by default (boss.retreat 0, only onByDefault rows run) and the script kite step is on, which pulls the hero away from its own army (stance behindArmy). Done when: a class row for the Necromancer exists as data with the stage, the retreat line and kite none, numbers tagged U until the arena measures them. Source: docs/research/necromancer-readiness-2026-12.md section 4, card 3. Build-flexibility: encounters.json row scoped by the profile class key, no class literal.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 encounters.json has an enabled Necromancer Andariel row with a stage note, retreat and kite fields; its numbers carry U in the note and are copied from no other class
- [x] #2 internal/boss/encclass_test.go proves pickEncounter chooses the Necromancer row for a Necromancer hero and still the Sorceress and Paladin rows for theirs
- [x] #3 onByDefault stays false until the arena card decides; the result line says so
<!-- AC:END -->
