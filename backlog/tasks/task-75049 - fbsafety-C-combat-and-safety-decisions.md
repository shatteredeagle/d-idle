---
id: TASK-75049
title: 'fbsafety: C: combat and safety decisions'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T14:41:00Z'
updated_date: '2026-12-18T15:15:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-24
dependencies: []
priority: high
ordinal: 69014000
card: "fbsafety"
branch: agent/fbsafety
lane: now
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): review report only; on main, no behaviour to check live (its findings became cards such as leavetime 75096, guardone 75087). Original result: merged, not verified live; review only: ranked design critique of the safety layer (top 5), per-build data table, measurements and seven proposed cards as text in docs/probes/fable-review-fbsafety-2026-12-18.md"
evidence: "code reads of internal/combat (safety, crowd, castguard, danger, potioneffect, mercfield, arrival, fighter, fight), internal/resource/castguard.go, internal/bot (loop, failfight, earlyexit, safetylat, routeguard); grep -n marker extraction and a scratch count over ten Sorceress bot.logs of night-2026-12-18 (GK, GK2-4, GS, GL1, GL2: 445 deaths, 1415 portal decisions); git merge-base --is-ancestor for the pin; no run, no game; cleanup 2026-12-20: docs/probes/fable-review-fbsafety-2026-12-18.md present on origin/main (checked 2026-12-20); merge 8916c865a5 (agent/fbsafety)"
owns:
  - "docs/probes/fable-review-fbsafety-2026-12-18.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner go 2026-12-18 (Fable read-only review, one of five parallel agents A-E). Does the safety layer (town portal, potion, chicken, retreat, merc, cast-exposure guard) make sense as a whole, which rules fight each other; bot.monDmgPct still 0 makes the guard block every early portal; read docs/probes/sorceress-deaths-2026-12-18.md and docs/probes/dmgunits-paladin-2026-12-18.md and the castguard card. Output: the report in the owned doc with file:line references, V/U tags, a ranked list, and proposed cards as text only (filed by nobody).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 report with ranked findings, file:line references and proposed cards
<!-- AC:END -->
