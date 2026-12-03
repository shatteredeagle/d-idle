---
id: TASK-1167
title: 'cuberetire: retire bot.cubeJobs and the bot''s cube chore'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-28T23:28:00Z'
updated_date: '2026-11-30T00:26:00Z'
labels:
  - bot
  - chore
milestone: m-9
dependencies: []
priority: medium
ordinal: 554000
card: "cuberetire"
lane: next
ship: on
evidence: "removal only: the knob defaulted to 0, so no behaviour changes; town and env tests stay green"
owns:
  - "internal/town"
  - "internal/env"
  - "cmd/d2bot"
  - "tools/knobdump"
  - "data/darklaunch"
  - "docs/knobs.md"
  - "docs/items.md"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

User decision 2026-11-28: cubing becomes player-driven through a future UI cube panel; the bot chore has no job.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 bot.cubeJobs, its chore code and the knobs only it read are deleted; RetiredKnobs lists them; ledger row retired
- [x] #2 Transmute, internal/cubejobs (advisor, sim) and town.sellLowGems stay
- [x] #3 gofmt, vet, tests of touched packages, contracts/backlog/darklaunch checks, leakcheck pass
<!-- AC:END -->
