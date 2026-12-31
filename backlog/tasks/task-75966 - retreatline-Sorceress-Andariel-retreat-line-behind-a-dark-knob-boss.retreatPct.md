---
id: TASK-75966
title: >-
  retreatline: Sorceress Andariel retreat line behind a dark knob
  boss.retreatPct
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T14:55:00Z'
updated_date: '2026-12-27T16:03:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 69438000
card: "retreatline"
branch: agent/retreatline
result: "merged, not verified live: knob boss.retreatPct (dark, default 0) replaces the retreat line of the Sorceress Andariel encounter row only (field retreatPctTunable); knob 0 keeps the row (40) and the default play is unchanged; the Barbarian, Paladin, Amazon and Necromancer rows ignore it (TestRetreatPctKnobRow, Sorceress + Barbarian + Paladin). Build-specific: the Sorceress row in internal/boss/encounters.json. Needs boss.retreat 1 to matter (the staged retreat is off by default). Owner choice 2026-12-27 (portal safety design option B, ~/.cache/tick/portal-safety-design.md); correction to the design: the row line is already 40, the 31 percent seen in arena 7507 was a late crossing, so the test value is about 50, not 40. CFG card, config hash moves, send alone. Owns widened (blanket allow): all files named in owns."
evidence: "go test ./internal/boss ./internal/env ok; knobdump and effcfg hash in release/gates.json"
lane: next
ship: dark
verified: U
owns:
  - "internal/boss/encounter.go"
  - "internal/boss/encounters.json"
  - "internal/boss/encclass_test.go"
  - "internal/boss/run.go"
  - "internal/env/tuning_boss.go"
  - "docs/knobs.md"
  - "release/gates.json"
  - "data/darklaunch/boss.retreatPct.json"
  - "cmd/d2bot/boss.go"
exclusive: []
contracts: []
knob:
  - "boss.retreatPct"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Knob boss.retreatPct (dark, default 0) replaces the retreat line of the Sorceress Andariel row only; knob 0 keeps 40; other rows unchanged (Sorceress + Barbarian + Paladin test)
<!-- AC:END -->
