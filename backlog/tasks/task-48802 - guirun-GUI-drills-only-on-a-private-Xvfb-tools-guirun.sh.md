---
id: TASK-48802
title: 'guirun: GUI drills only on a private Xvfb (tools/guirun.sh)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T00:55:00Z'
updated_date: '2026-12-11T01:12:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-23
dependencies: []
priority: medium
ordinal: 47001000
card: "guirun"
result: "offline-verified: tools/guirun_test.sh ok 2026-12-20 (fakes); rule in docs/process/gui-drill-isolation.md."
branch: agent/guirun
lane: next
ship: on
evidence: "tools/guirun_test.sh ok"
verified: offline
owns:
  - "tools/guirun.sh"
  - "tools/guirun_test.sh"
  - "docs/process/gui-drill-isolation.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/guirun.sh runs a command on its own Xvfb (>=90) with a scrubbed env
- [x] #2 tools/guirun_test.sh passes without a display
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: tools/guirun_test.sh ok 2026-12-20 (fakes); rule in docs/process/gui-drill-isolation.md.
