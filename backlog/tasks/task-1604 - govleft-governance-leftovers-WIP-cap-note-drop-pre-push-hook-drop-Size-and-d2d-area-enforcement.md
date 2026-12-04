---
id: TASK-1604
title: >-
  govleft: governance leftovers (WIP cap note, drop pre-push hook, drop Size and
  d2d-area enforcement)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T02:50:00Z'
updated_date: '2026-12-04T03:42:00Z'
labels:
  - ops
  - chore
milestone: m-10
dependencies: []
priority: medium
ordinal: 730000
card: "govleft"
branch: agent/govleft
lane: next
verified: offline
result: "WIP-limit lines in decisions.md and ADR 0012 amended; tools/hooks and tools/install-hooks.sh deleted with references fixed; check.py no longer requires the Size line or scopes d2d-* labels (tests updated, new_task.py drops the Size line). Offline only."
evidence: "python3 -I tools/backlog/test_check.py, test_new_task.py, check.py, ownscheck, leakcheck, preflight-local"
allow-adr: true
owns:
  - "docs/decisions.md"
  - "docs/adr/0012-milestones-and-wip-limit.md"
  - "tools/hooks"
  - "tools/install-hooks.sh"
  - "tools/session-brief.sh"
  - "tools/backlog/check.py"
  - "tools/backlog/new_task.py"
  - "tools/backlog/test_check.py"
  - "tools/backlog/test_new_task.py"
  - "docs/backlog-howto.md"
  - "docs/ci.md"
  - "docs/process/hooks.md"
  - "docs/process/outside-prs.md"
  - "docs/contracts/public-split.md"
exclusive: []
contracts:
  - "public-split"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 WIP limit lines amended
- [x] #2 pre-push hook deleted and references fixed
- [x] #3 Size and d2d-area checks dropped, tests updated
<!-- AC:END -->
