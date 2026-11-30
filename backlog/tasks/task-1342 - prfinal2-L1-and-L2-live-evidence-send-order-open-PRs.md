---
id: TASK-1342
title: 'prfinal2: L1 and L2 live evidence, send order, open PRs'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T04:01:00Z'
updated_date: '2026-11-30T04:22:00Z'
labels:
  - docs
  - upstream-pr
milestone: m-8
dependencies: []
priority: medium
ordinal: 634000
card: "prfinal2"
branch: agent/prfinal2
lane: next
ship: on
evidence: "docs only: no runtime effect"
result: "L1, L2 and the maintainer index now say: Cube half verified live in the real game 1.14d single player (3 Dol + Chipped Emerald -> Hel Rune), runeword refused live, unique half not tested live; send order and open PRs 854, 855 added. Docs only; checks: backlog, contracts, leakcheck, ownscheck, ci check."
wireframe: n/a
owns:
  - "docs/upstream/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Update upstream PR texts with the ladder live check. Done when texts say Cube half verified live, runeword refusal seen live, unique half not live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 L1.md, L2.md and MAINTAINER-INDEX.md carry the live check result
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
