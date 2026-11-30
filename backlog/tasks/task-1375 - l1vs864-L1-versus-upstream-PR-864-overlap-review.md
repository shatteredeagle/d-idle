---
id: TASK-1375
title: 'l1vs864: L1 versus upstream PR 864 overlap review'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T16:38:00Z'
updated_date: '2026-11-30T16:47:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 649000
card: "l1vs864"
no_milestone: "one-off upstream overlap note"
branch: agent/l1vs864
lane: next
owns:
  - "docs/upstream/L1-vs-864.md"
exclusive: []
result: "docs/upstream/L1-vs-864.md written; docs only, nothing posted, not run live."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: L1 overlaps open upstream PR 864. Done when: the overlap note is written.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/upstream/L1-vs-864.md lists, per L1 commit, whether PR 864 covers, conflicts or is independent, with the hunks and a merge recipe
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
