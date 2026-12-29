---
id: TASK-76075
title: 'townplan2default: town.plan default becomes stage 2'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T17:29:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69477000
card: "townplan2default"
serves: "bot-pilot"
no_milestone: "coordinator housekeeping batch"
branch: agent/townplan2default
lane: next
ship: on
evidence: "'town plan (shadow)' and stage 2 guard lines in the canary log; invariant monitor shows no new hard breach"
verified: U
owns:
  - "internal/env/tuning_town.go"
  - "internal/town/"
exclusive: []
contracts: []
knob:
  - "town.plan"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-28: town.plan default becomes stage 2 (the only stage with a closed clean sandbox window; docs/probes/darkcap-overdue-2026-12-28.md). Moves the config hash, so it merges ALONE with a re-pin of release/gates.json config_hash. Stages 3 to 5 stay unproven and off. Done when the branch is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 town.plan code default is stage 2; stages 3, 4, 5 stay off and unproven
- [ ] #2 Stage 2 scenario set green (scenario run named in the result)
- [ ] #3 config_hash re-pinned in release/gates.json (ship lane file, owns widened by the lead) in the same branch; effcfg --app --check holds
<!-- AC:END -->
