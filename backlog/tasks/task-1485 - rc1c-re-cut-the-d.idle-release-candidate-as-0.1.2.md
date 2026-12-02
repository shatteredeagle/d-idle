---
id: TASK-1485
title: 'rc1c: re-cut the d.idle release candidate as 0.1.2'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-02T04:31:00Z'
labels:
  - container
  - chore
milestone: m-12
dependencies: []
priority: medium
ordinal: 694000
card: "rc1c"
branch: agent/rc1c
lane: next
owns:
  - "release/"
  - "docs/self-update-didle.md"
  - "docs/standalone-licences.md"
  - ".github/workflows/didle-release.yml"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 release pins and release.json re-cut as 0.1.2 against the fork tag-push run
- [ ] #2 pin-check failure message names found vs expected branch
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
