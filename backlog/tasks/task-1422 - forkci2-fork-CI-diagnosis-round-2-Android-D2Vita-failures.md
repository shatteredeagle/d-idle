---
id: TASK-1422
title: 'forkci2: fork CI diagnosis round 2 (Android, D2Vita failures)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T00:07:00Z'
labels:
  - d2d
  - research
dependencies: []
priority: medium
ordinal: 663000
card: "forkci2"
no_milestone: "follow-up of the fork CI diagnosis"
branch: agent/forkci2
result: "merged on origin/main; docs/research/fork-ci-diagnosis2-2026-11-30.md lists failing jobs with class and carries the recommended patch as a diff. Docs only."
lane: next
ship: on
evidence: docs-only research doc, no runtime effect
owns:
  - "docs/research/fork-ci-diagnosis2-2026-11-30.md"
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
- [x] #1 Doc lists each failing job with first error and class
- [x] #2 Doc carries the recommended patch as a diff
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
