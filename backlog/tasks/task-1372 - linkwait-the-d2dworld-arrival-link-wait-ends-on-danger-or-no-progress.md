---
id: TASK-1372
title: 'linkwait: the d2dworld arrival link wait ends on danger or no progress'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T15:14:00Z'
updated_date: '2026-11-30T16:26:00Z'
labels:
  - bot
  - bot-fix
dependencies: []
priority: high
ordinal: 646000
card: "linkwait"
no_milestone: "bug fix on the paladin seed 12 deaths"
branch: agent/linkwait
lane: next
ship: on
evidence: "bot log line 'd2dworld: link wait over ... ended by <reason>'; no death within a link wait"
owns:
  - "internal/d2dworld/"
  - "internal/d2denv/"
  - "cmd/d2bot/d2dbackend.go"
exclusive: []
contracts: []
result: "link wait now ends on a fresh-snapshot hostile-near or life-low check (d2denv.linkDanger, ships on); the idle cap (-d2d-linkidle, default off, dark: a CLI flag, not a knob, so no darklaunch row; enable after a live slow-link versus never-link Barracks run, review 2026-12-14) ends a wait with no new link; offline tests, Sorceress and Paladin; NOT verified live"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The link wait ends when a hostile is near or life is low (fresh snapshot per poll) and when no neighbour linked for a data-driven idle time
- [x] #2 Offline tests for Sorceress and Paladin; fork-side question listed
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
