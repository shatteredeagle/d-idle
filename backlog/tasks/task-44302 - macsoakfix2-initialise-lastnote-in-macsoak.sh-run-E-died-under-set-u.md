---
id: TASK-44302
title: 'macsoakfix2: initialise lastnote in macsoak.sh (run-E died under set -u)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-10T22:34:00Z'
updated_date: '2026-12-15T20:46:00Z'
labels:
  - ops
  - bug
  - lane-ops
milestone: m-23
dependencies: []
priority: medium
ordinal: 42102000
result: "offline-verified: tools/macsoak_test.sh ok 2026-12-20 (lastnote initialised); later runs F and G ran with the fix (docs/probes/mac-soak-runG-2026-12-10.md)."
card: "macsoakfix2"
branch: agent/macsoakfix
lane: next
verified: offline
evidence: "tools/macsoak_test.sh ok; docs/probes/mac-soak-runG-2026-12-10.md"
owns:
  - "tools/macsoak.sh"
  - "tools/macsoak_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 lastnote initialised; regression test runs the record-only note path under set -u
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: tools/macsoak_test.sh ok 2026-12-20 (lastnote initialised); later runs F and G ran with the fix (docs/probes/mac-soak-runG-2026-12-10.md).
