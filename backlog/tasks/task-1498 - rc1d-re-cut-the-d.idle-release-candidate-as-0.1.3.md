---
id: TASK-1498
title: 'rc1d: re-cut the d.idle release candidate as 0.1.3'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-02T11:39:00Z'
labels:
  - container
  - chore
milestone: m-12
dependencies: []
priority: medium
ordinal: 697000
card: "rc1d"
branch: agent/rc1d
lane: next
owns:
  - "release/"
  - "docs/self-update-didle.md"
  - "docs/standalone-licences.md"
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
- [ ] #1 release pins and release.json re-cut as 0.1.3 against the fork tag-push run 46873038160
- [ ] #2 Linux ABI allow-list checked against the fork artifact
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
