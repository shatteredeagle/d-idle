---
id: TASK-2027
title: 'mercdrink: merc potion line A/B at 50 against 75 in the Andariel arena'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - probe
  - lane-lab
milestone: m-21
dependencies: []
priority: medium
ordinal: 2027000
card: "mercdrink"
branch: agent/mercdrink
evidence: "git show 2f2ebddc09; internal/env/tuning_merc.go merc.potionLifePct Default 75"
verified: U
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/probes/mercdrink-2026-12.md"
exclusive: []
contracts: []
result: "obsolete: merc.potionLifePct default is 75, the SoloPlay line, since andystage (2f2ebddc09, internal/env/tuning_merc.go); the owner rule of 2026-12-17 aligns with SoloLeveling/SoloPlay unless our earned run proves it bad, so the 50 vs 75 arena A/B is not needed. Closed by bclean-todo1 2026-12-20."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
SoloPlay gives the merc a potion below 75 percent (Core/Globals.js:591); ours is merc.potionLifePct 50, and the merc died during the run in 3 of 8 anatomy cells. Done when: the A/B states merc deaths in the fight window and hero potions used at both lines.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 arena A/B with a living merc, 10 seeds per arm, knob only (merc.potionLifePct), no Go change (obsolete: merc.potionLifePct default is 75, the SoloPlay line, since andystage (2f2ebddc09, internal/env/tuning_merc.go); the owner rule of 2026-12-17 aligns with SoloLeveling/SoloPlay unless our earned run proves it bad, so the 50 vs 75 ...)
<!-- AC:END -->
