---
id: TASK-75228
title: 'bhygiene: backlog hygiene report with ratchet baseline'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T23:36:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69104000
card: "bhygiene"
no_milestone: "backlog tooling chore, owner 2026-12-20 cleanup"
branch: agent/bhygiene
lane: next
verified: U
owns:
  - "tools/backlog/hygiene.py"
  - "tools/backlog/test_hygiene.py"
  - "tools/backlog/hygiene-baseline.json"
  - "tools/ci/check.sh"
  - "docs/process/backlog-hygiene.md"
  - "docs/process/coordinator-runbook.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 hygiene.py reports the metrics and --check ratchets against the baseline
- [ ] #2 wired into tools/ci/check.sh with a unit test
- [ ] #3 docs/process/backlog-hygiene.md and the runbook section written
<!-- AC:END -->
