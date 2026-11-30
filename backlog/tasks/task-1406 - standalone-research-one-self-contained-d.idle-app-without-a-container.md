---
id: TASK-1406
title: 'standalone: research one self-contained d.idle app without a container'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-30T21:34:00Z'
labels:
  - container
  - research
dependencies: []
priority: medium
ordinal: 657000
card: "standalone"
no_milestone: "new initiative (stand-alone app); a milestone is created if the user approves the plan"
branch: agent/standalone
lane: next
ship: on
evidence: "docs-only research: doc docs/research/standalone-app-2026-11-30.md, checks named in result"
owns:
  - "docs/research/standalone-app-2026-11-30.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Fable research asked by the user: how to turn d.idle (bot, goal manager, dashboard, d2d) into one stand-alone application that needs no container. Docs only. Done when the doc answers the eight questions of the brief with V/U tags.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Runtime dependencies of today's setup listed with evidence
- [ ] #2 Packaging options compared (effort, risk, size, updates, cross-platform)
- [ ] #3 Licensing and game-data rules worked out, no Blizzard asset redistribution
- [ ] #4 Game-file ingestion, offline, updates, saves, multi-instance, crash recovery covered
- [ ] #5 Fork patches that must ship or go upstream listed
- [ ] #6 Phased plan with smallest first slice, day estimates, ranked risks and user decisions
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
