---
id: TASK-74863
title: 'epicnolane: epics carry no code lane label'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T14:40:00Z'
updated_date: '2026-12-17T15:00:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68955000
card: "epicnolane"
no_milestone: "lane process card, owner decision 2026-12-17"
branch: agent/epicnolane
lane: next
ship: on
evidence: "python3 -I tools/backlog/test_check.py; tools/preflight-local.sh | closing basis: offline class O; tests/commits as listed above, not re-run in the cleanup"
verified: "offline"
result: "Howto Code lanes section says epics carry no lane label; test_epic_needs_no_code_lane pins that check.py requires none (it only caps at one). Offline docs and test, merged, not verified live. | Closed Done offline 2026-12-20 (bclean-verify8): offline class O (verify-matrix 2026-12-17): tooling/checker covered by the tests named in evidence"
owns:
  - "docs/backlog-howto.md"
  - "tools/backlog/test_check.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-17, epics are lane-agnostic. Done when: the howto says so and a test pins that check.py requires no lane label on an epic.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/backlog-howto.md Code lanes: one line says epics carry no lane label
- [x] #2 tools/backlog/test_check.py pins that an epic without a lane label passes
<!-- AC:END -->
