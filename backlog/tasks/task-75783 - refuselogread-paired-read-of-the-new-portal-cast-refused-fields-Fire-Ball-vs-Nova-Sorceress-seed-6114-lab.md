---
id: TASK-75783
title: 'refuselogread: paired read of the new portal cast refused fields, Fire Ball vs Nova Sorceress, seed 6114 (lab)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-25T03:58:00Z'
labels:
  - bot
  - d2d-measure
  - lane-lab
dependencies: []
priority: medium
ordinal: 69378000
card: "refuselogread"
no_milestone: "fabletrack review TASK-75278 boxes 2 and 3, coordinator request 2026-12-25"
branch: agent/lab-cards-2026-12-25
lane: next
partial: true
partial_reason: "card only, nothing run yet"
result: "not started: card only"
verified: U
controls: TODO
owns:
  - "docs/probes/refuselogread-2026-12-25.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: coordinator; lane-hero agent/refuselog 9effe12da5 (log-only) adds obsKnown, obsDps, static, exposureSec, lifeFrac to the 'portal cast refused' line. Run only after refuselog is on main. One paired read on seed 6114: Fire Ball row level.fresh-andariel-sorc-b and Nova row level.fresh-andariel-sorc-b-recert, same tip and engine pin in ARM.txt, no knobs beyond the declared bot.deathPauseResumeMin=30, Earned, writes after start 0. Read the new fields at every refusal: obsKnown=false means bound the prior (hero fix); obsDps about life/6 s means real exposure (gate or LifeFrac is an owner call). Numbers per arm go in the result line; no default flips. Slot order: after the Fire Ball R1 rows, load < 30, disk > 55 GiB.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Paired arms on seed 6114 (Fire Ball and Nova), same tip with refuselog and same engine pin, Earned, writes after start 0
- [ ] #2 Per arm: count of 'portal cast refused' lines and, per line, obsKnown, obsDps, static, exposureSec, lifeFrac; verdict line per the coordinator rule (obsKnown false = prior bound; obsDps about life/6 = real exposure); no default flips
<!-- AC:END -->
