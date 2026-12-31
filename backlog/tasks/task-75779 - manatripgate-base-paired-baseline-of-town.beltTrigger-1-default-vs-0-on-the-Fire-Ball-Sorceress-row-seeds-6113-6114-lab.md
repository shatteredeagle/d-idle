---
id: TASK-75779
title: 'manatripgate-base: paired baseline of town.beltTrigger (1 default vs 0) on the Fire Ball Sorceress row, seeds 6113 6114 (lab)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-25T03:46:00Z'
labels:
  - bot
  - d2d-measure
  - lane-lab
dependencies: []
priority: medium
ordinal: 69376000
card: "manatripgatebase"
no_milestone: "fabletrack review TASK-75278, coordinator request 2026-12-25"
branch: agent/lab-cards-2026-12-25
lane: next
partial: true
partial_reason: "card only, nothing run yet"
result: "not started: card only"
verified: U
controls: TODO
owns:
  - "docs/probes/manatripgatebase-2026-12-25.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: coordinator request for fabletrack TASK-75278 box 4 (manatripgate TASK-75268) and the delta gates in item 12: no before-arm exists (the 2026-12-22 read had no mana trip lines). Knob-only: town.beltTrigger 1 (default, SoloLeveling empty-belt rule of TASK-75268) vs 0 (old count gates) through D2SCEN_KNOBS on row level.fresh-andariel-sorc-b, Fire Ball Sorceress, seeds 6113 and 6114 only; same tip and engine pin in ARM.txt of both arms. Run at load < 30 after the Fire Ball R1 rows. Read the 'mana trip' lines, potions bought per virtual hour and deaths per Andariel run. Also report whether the pprof sidecar was on: a stall read of zero over 1216 s windows is a V only with the sidecar on.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Paired arms on seeds 6113 and 6114, same tip and engine pin in ARM.txt: control town.beltTrigger 1 (default) and treatment town.beltTrigger 0 (knob only via D2SCEN_KNOBS, no code change), Earned, writes after start 0
- [ ] #2 Per arm: mana trip line count, potions bought per virtual hour, deaths per Andariel run, Andariel kill yes or no, sidecar on or off; numbers in the result line; no default flips
<!-- AC:END -->
