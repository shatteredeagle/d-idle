---
id: TASK-1376
title: 'buildguides: community build answers for 1.14d Normal to clvl 30'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T16:52:00Z'
updated_date: '2026-11-30T17:02:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 650000
card: "buildguides"
no_milestone: "docs-only research, no initiative"
branch: agent/buildguides
lane: next
owns:
  - "docs/research/community-builds-2026-11-30.md"
exclusive: []
contracts: []
result: "Research doc written, offline, nothing verified live; Hammer needs only Holy Bolt plus clvl 18 (A1), no source gates it behind Andariel."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Consumer: the plan tables (internal/plandata) and docs/research/class-early-game.md. Community answers on Hammerdin, Sorceress, Zealot for 1.14d Normal. Done when the doc is committed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Research doc with sourced SRC/CONSENSUS/DISAGREE tags and a d.idle comparison table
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
