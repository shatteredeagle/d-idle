---
id: TASK-75140
title: 'dxsetupflip: file set-up becomes the default for measured rows'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-19T18:12:00Z'
labels:
  - bot
  - feature
  - lane-lab
milestone: m-8
dependencies:
  - TASK-75139
priority: medium
ordinal: 69067000
card: "dxsetupflip"
branch: agent/dxsetupflip
lane: parked
lane_note: "owner-approved defer 2026-12-27 (ready-queue re-rank: player-facing work first)"
verified: U
owns:
  - "internal/scenario/d2dargs.go"
  - "tools/provingground/scenarios/"
  - "docs/probes/dx-setupflip.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 19, 3 h. Off-switch: D2SCEN_SETUP=verbs. d2dargs.go is also owned by dxsetupfile: run after it. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 default file for rows whose pre the emitter expresses; the others are listed with the missing operation
- [ ] #2 one night of the Proving Ground on the new default with the previous night's pass set unchanged, or each change explained
- [ ] #3 --lab-verbs is no longer in the argument list of any measured row (test)
<!-- AC:END -->
