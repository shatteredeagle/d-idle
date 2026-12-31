---
id: TASK-76242
title: 'hirelist2: hire list built once per NPC (FUN_00576070 / FUN_00578b30) against d2d'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-31T19:16:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69550000
card: "hirelist2"
serves: "upstream"
no_milestone: "decomp lane docs, no milestone"
branch: agent/hirelist2
lane: next
verified: U
result: "clean on once-vs-every-open (d2d keeps the list, shared.cpp:508 V read); talk-join roll order in game.exe still U (E1 proposed); no PR candidate; not verified live, nothing run"
evidence: "read-only API reads of d2d tick.cpp, shared.cpp, commands.cpp plus earlier packs; see the trace doc"
owns:
  - "docs/research/hire-list-once-trace.md"
exclusive: []
contracts: []
updated_date: '2026-12-31 20:56'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Next pack pick rank 2/4: P12 hire list once per NPC. Docs only. Read docs/upstream/hirepack-assessment-2026-12-23.md first.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Trace names game.exe addresses; every claim tagged V/D/S/I/U with how it was read
- [x] #2 Verdict: do the lists differ at all (finding / PR candidate / clean), d2d side read with file:line
- [x] #3 preflight clean
<!-- AC:END -->
