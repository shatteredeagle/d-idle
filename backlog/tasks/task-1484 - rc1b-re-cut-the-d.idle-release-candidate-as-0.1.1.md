---
id: TASK-1484
title: 'rc1b: re-cut the d.idle release candidate as 0.1.1'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T03:40:00Z'
updated_date: '2026-12-02T03:55:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 693000
card: "rc1b"
no_milestone: "release re-cut"
branch: agent/rc1b
lane: next
owns:
  - "release/"
  - "docs/self-update-didle.md"
  - "docs/standalone-licences.md"
exclusive: []
contracts: []
result: "Pins moved to didle-line-20261202 (708d1213, run 46795735449, green), release.json 0.1.1 seq 2 rc; ABI step script passes by hand on the fork Linux artifact (max GLIBC_2.38); go test ./release/... ./internal/didleupdate/ ok. Not run live: the workflow itself is not run (U)."
evidence: "gh api tag/run/artifacts; hand run of the workflow ABI script on the downloaded artifact"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: didle-v0.1.0 has a broken Linux bundle and the tag is protected. Done when: pins and release.json are for 0.1.1.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fork pins moved to didle-line-20261202 (run 46795735449), verified with gh
- [x] #2 release.json is 0.1.1 seq 2 rc, admit rules checked
- [x] #3 Docs name the new pins and version
- [x] #4 ABI check script dry-run against the fork Linux artifact passes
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
