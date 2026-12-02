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
result: "Re-cut as 0.1.2 (seq 3, rc), pinned to fork tag-push run 46804173999 (708d1213, didle-line-20261202, success; artifacts d2d-Linux and d2d-Windows exist, V by gh api); pin-check message now names found vs expected branch. go test -p 1 ./release/... ./internal/didleupdate/ ok. Not verified live (release workflow not run)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 release pins and release.json re-cut as 0.1.2 against the fork tag-push run
- [x] #2 pin-check failure message names found vs expected branch
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
