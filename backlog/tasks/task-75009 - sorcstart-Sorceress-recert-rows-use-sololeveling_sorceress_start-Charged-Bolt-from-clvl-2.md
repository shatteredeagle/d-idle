---
id: TASK-75009
title: >-
  sorcstart: Sorceress recert rows use sololeveling_sorceress_start (Charged
  Bolt from clvl 2)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-18T00:34:00Z'
updated_date: '2026-12-18T01:17:00Z'
labels:
  - bot
  - bot-fix
  - lane-lab
dependencies: []
priority: high
ordinal: 68990000
card: "sorcstart"
no_milestone: "owner order SL alignment 2026-12-17"
branch: agent/sorcstart
lane: now
verified: U
owns:
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/golden/setup-banked.tsv"
exclusive: []
contracts: []
result: "Only level.fresh-andariel-sorc-b-recert named the leveling table; it now names sololeveling_sorceress_start (combat lightning, read from the build file). Unit tests green; not verified live."
evidence: "go test -p 1 ./internal/scenario ./internal/leveler ./internal/plandata; tools/preflight-local.sh"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the Fire Bolt vs Charged Bolt investigation (TASK-75008).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Sorceress recert rows name the start build; the build resolves; setup golden and scenario tests green
<!-- AC:END -->
