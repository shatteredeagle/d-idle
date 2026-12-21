---
id: TASK-1811
title: 'ciwinfix: Windows CI job needs long paths to check out'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T15:09:00Z'
labels:
  - ops
  - bug
  - lane-ops
milestone: m-23
dependencies: []
priority: medium
ordinal: 1804000
card: "ciwinfix"
branch: agent/ciwinfix
lane: next
verified: live
evidence: "GitHub Actions CI run 50694881824 on main, job test-windows conclusion success (gh run view, 2026-12-20)"
result: "The test-windows job failed at checkout on windows-latest because two backlog card file names exceed the Windows path limit; a first step sets git core.longpaths (.github/workflows/ci.yml line 71, commit 2dde1d7b57). Checked: CI run 50694881824 on main (2026-12-20) job test-windows success."
controls: "free: a one-line workflow setting; the run after the push is the check"
owns:
  - ".github/workflows/ci.yml"
exclusive: []
contracts: []
updated_date: '2026-12-20 23:50'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the test-windows job checks out and runs on windows-latest
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
bclean-proposed1 2026-12-20: closed: The test-windows job failed at checkout on windows-latest because two backlog card file names exceed the Windows path limit; a first step sets git core.longpaths (.github/workflows/ci.yml line 71, commit 2dde1d7b57). Checked: CI run 50694881824 on main (2026-12-20) job test-windows success.
<!-- SECTION:NOTES:END -->
