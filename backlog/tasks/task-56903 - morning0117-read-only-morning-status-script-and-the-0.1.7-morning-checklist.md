---
id: TASK-56903
title: 'morning0117: read-only morning status script and the 0.1.7 morning checklist'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T07:08:00Z'
updated_date: '2026-12-15T20:53:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-23
dependencies: []
priority: medium
ordinal: 56401000
card: "morning0117"
branch: agent/morning
result: "offline-verified: tools/morning_test.sh all ok 2026-12-20; status screen already run read-only live at 02:05 EST on the 0.1.7 night."
lane: next
verified: offline
evidence: "tools/morning_test.sh ok"
owns:
  - "tools/morning.sh"
  - "tools/morning_test.sh"
  - "docs/process/morning-0.1.7-checklist-2026-12-11.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/morning.sh prints the morning status read-only; test with fakes passes
- [x] #2 morning checklist doc written
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: tools/morning_test.sh all ok 2026-12-20; status screen already run read-only live at 02:05 EST on the 0.1.7 night.
