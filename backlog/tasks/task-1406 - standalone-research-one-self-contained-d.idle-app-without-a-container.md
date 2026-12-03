---
id: TASK-1406
title: 'standalone: research one self-contained d.idle app without a container'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T21:34:00Z'
updated_date: '2026-11-30T21:51:00Z'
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
result: "Research doc written (docs only, no Go change, not verified live: no game was run). Recommends one bundle per OS with a Go launcher and the fork d2d binary as a child process; ten user decisions listed. Checks: go run ./cmd/leakcheck -mode fail (0 hits), python3 -I tools/backlog/check.py, python3 -I tools/contracts/check.py, python3 tools/ci/doclinks.py (no link of this doc broken). Evidence run: CGO-free cross-compile of d2bot, d2dview, d2dsetup, didleboot, d2watch for linux, windows, darwin."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Fable research asked by the user: how to turn d.idle (bot, goal manager, dashboard, d2d) into one stand-alone application that needs no container. Docs only. Done when the doc answers the eight questions of the brief with V/U tags. Consumer: the owner (decisions D1 to D10 in section 8 of the doc) and the coordinator session, which cards the first slice after the go.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Runtime dependencies of today's setup listed with evidence
- [x] #2 Packaging options compared (effort, risk, size, updates, cross-platform)
- [x] #3 Licensing and game-data rules worked out, no Blizzard asset redistribution
- [x] #4 Game-file ingestion, offline, updates, saves, multi-instance, crash recovery covered
- [x] #5 Fork patches that must ship or go upstream listed
- [x] #6 Phased plan with smallest first slice, day estimates, ranked risks and user decisions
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
