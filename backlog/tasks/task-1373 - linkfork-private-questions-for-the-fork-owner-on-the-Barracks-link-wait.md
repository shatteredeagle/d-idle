---
id: TASK-1373
title: 'linkfork: private questions for the fork owner on the Barracks link wait'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T15:21:00Z'
updated_date: '2026-11-30T15:57:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 647000
card: "linkfork"
no_milestone: "follow-up of pal12deaths and linkwait; fork question list"
branch: agent/linkfork
lane: next
ship: on
evidence: "docs only: the note file exists"
result: "private question note for the fork owner drafted (docs only, nothing posted); checks clean (backlog, contracts, leakcheck, ownscheck); NOT verified live, no game run"
owns:
  - "docs/research/d2d-link-wait-questions-2026-11-30.md"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: the Barracks of seed 12 never links in 60 s wall. Done when: the note exists, tagged, under one page.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Private note drafted with the questions, evidence list and a bot-side repro recipe; nothing posted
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
