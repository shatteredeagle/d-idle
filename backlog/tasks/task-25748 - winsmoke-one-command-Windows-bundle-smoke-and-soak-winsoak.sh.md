---
id: TASK-25748
title: 'winsmoke: one-command Windows bundle smoke and soak (winsoak.sh)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-09T18:40:00Z'
labels:
  - ops
  - chore
milestone: m-23
dependencies: []
priority: medium
ordinal: 25621000
card: "winsmoke"
branch: agent/winsmoke
lane: next
verified: U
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
- [ ] #1 tools/winsoak.sh smoke and soak, offline test with fake ssh
- [ ] #2 docs/process/windows-soak.md
- [ ] #3 30-minute smoke run live on the test PC (needs the PC reachable)
<!-- AC:END -->
