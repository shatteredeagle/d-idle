---
id: TASK-1336
title: 'prfinal: final PR texts for the upstream feature and fidelity PRs'
status: Done
assignee:
  - live-agent
created_date: '2026-11-30T02:49:00Z'
updated_date: '2026-11-30T03:01:00Z'
labels:
  - docs
  - upstream-pr
milestone: m-8
dependencies: []
priority: medium
ordinal: 632000
card: "prfinal"
branch: agent/prfinal
lane: next
ship: on
evidence: "docs only: tools/ci/check.sh passes"
wireframe: n/a
owns:
  - "docs/upstream/"
exclusive: []
contracts: []
result: "PR texts for itemgen, F14, F1, L1, L2 match the final tips and carry the WARN answers; not verified live (docs only)."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Update docs/upstream/prs texts to the final branches. Done when the texts are on main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 PR texts match the final tips, counts and WARN answers
- [x] #2 Open-PR overlap checked against upstream rules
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
