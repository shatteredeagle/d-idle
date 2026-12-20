---
id: TASK-1547
title: >-
  bossarena: boss Testing Ground, field-start boss rows and a one-parameter
  sweep
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-03T05:18:00Z'
updated_date: '2026-12-03T06:41:00Z'
labels:
  - bot
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 711000
card: "bossarena"
no_milestone: "user idea 2026-12-03, tooling for boss iteration"
branch: agent/bossarena
owns:
  - "cmd/d2scenario/bossarena.go"
  - "cmd/d2scenario/bossarena_test.go"
  - "tools/provingground/bossarena/"
  - "tools/provingground/bossarena.sh"
  - "docs/process/boss-arena.md"
  - "docs/probes/bossarena-2026-12-03.md"
  - "cmd/d2scenario/main.go"
result: "Boss arena tool (d2scenario bossarena plan/report, tools/provingground/bossarena.sh) built and unit-tested offline; NOT run live, no sweep yet. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: One small sweep run on the worker host, or the exact command (live check)."
exclusive: []
contracts: []
lane: "later"
live_check: "lab: tools/provingground/bossarena.sh plan then report for one small sweep (Paladin Andariel, 1 cell x 3 seeds); success: report prints a kill table per cell."
lane_note: "kept in Verify: live check still wanted: arena tool never run as a sweep by this card (arenarun and bossbehaviour used it later, so a small sweep is cheap)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Andariel field-start arena row template and sweep generator (one axis per sweep)
- [x] #2 Attempt report parser: kill/death, time to kill, lowest life, potions, trips, merc, hits
- [x] #3 Unit tests for generator and parser, two classes
- [x] #4 docs/process/boss-arena.md and probe record; every run labelled CHEATED/IMPOSSIBLE-setup, mechanics only
- [ ] #5 One small sweep run on the worker host, or the exact command (live check)
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
