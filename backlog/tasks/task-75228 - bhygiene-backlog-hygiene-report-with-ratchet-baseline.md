---
id: TASK-75228
title: 'bhygiene: backlog hygiene report with ratchet baseline'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-20T23:36:00Z'
updated_date: '2026-12-21T00:26:00Z'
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
result: "merged, not verified live (offline tool): hygiene.py reports 13 metrics, --check ratchets against hygiene-baseline.json, wired into tools/ci/check.sh; 11 unit tests pass"
evidence: "python3 -I tools/backlog/test_hygiene.py; python3 -I tools/backlog/hygiene.py; tools/ci/check.sh --hygiene-only; verified offline 2026-12-25 (verifysprint): python3 -I tools/backlog/test_hygiene.py OK; hygiene.py runs (metrics printed); merge d24d7095c4"
verified: offline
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
- [x] #1 hygiene.py reports the metrics and --check ratchets against the baseline
- [x] #2 wired into tools/ci/check.sh with a unit test
- [x] #3 docs/process/backlog-hygiene.md and the runbook section written
<!-- AC:END -->
