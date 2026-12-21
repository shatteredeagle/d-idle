---
id: TASK-25748
title: 'winsmoke: one-command Windows bundle smoke and soak (winsoak.sh)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T18:40:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-23
dependencies: []
priority: medium
ordinal: 25621000
card: "winsmoke"
branch: agent/winsmoke
lane: next
verified: live
result: "verified live: Windows smoke of the 0.1.6 bundle ran 30 of 30 samples, 0 deaths, GATE G4 MET (docs/probes/windows-smoke-0.1.6-2026-12-10.md); tools/winsoak_test.sh ok 2026-12-20."
evidence: "docs/probes/windows-smoke-0.1.6-2026-12-10.md (GATE G4: MET, 30 of 30 samples); tools/winsoak_test.sh ok"
owns:
  - "tools/winsoak.sh"
  - "tools/winsoak-win.ps1"
  - "tools/winsoak_test.sh"
  - "docs/process/windows-soak.md"
  - "docs/probes/windows-smoke-2026-12-09.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/winsoak.sh smoke and soak, offline test with fake ssh
- [x] #2 docs/process/windows-soak.md
- [x] #3 30-minute smoke run live on the test PC (needs the PC reachable)
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (live). verified live: Windows smoke of the 0.1.6 bundle ran 30 of 30 samples, 0 deaths, GATE G4 MET (docs/probes/windows-smoke-0.1.6-2026-12-10.md); tools/winsoak_test.sh ok 2026-12-20.
