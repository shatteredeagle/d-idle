---
id: TASK-76184
title: 'brokenoutoftown: what the hero does when broke with no town portal away from town (Amazon 129502 stall); walk-to-town fallback and proposal'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-30T09:28:00Z'
labels:
  - bot
  - research
  - lane-bot
dependencies: []
priority: medium
ordinal: 69529000
card: "brokenoutoftown"
serves: "bot-pilot"
no_milestone: "from G1 Amazon 129502 VOID triage"
branch: agent/brokenoutoftown
lane: next
verify: live
verified: offline
result: "Investigation done, no code. After vmin 253 the G1 Amazon 129502 was mostly in the Rogue Encampment (3048 Paused minute lines in area 1, 281 in Blood Moor), 351 town entries, chore 'ammo, shop' 118 times, so town.ammoMeleeExit (dark, default 0, ran defaults) had a chance on every visit; walk-to-town (internal/town/trip.go:186) exists and worked (167 times); the failsafe ladder (loop.go escalate, line 744) climbs to relaunch (240 restarts) because it needs real kills to reset; saving_for is only a why-label. Fix: enable and review town.ammoMeleeExit via TASK-76183 (test case: meleeExitDue at gold 22, ammo 0, no TP); no bot-lane card now (coordinator 2026-12-30)."
live_check: "n/a: investigation card; the fix gets its own card and earned run"
started: 2026-12-30
owns:
  - "docs/probes/brokenoutoftown-2026-12-30.md"
exclusive: []
contracts: []
evidence: bot log of ~/.cache/andyrecert/exp-g1-amazon-andretreat-74d6d90213/level.fresh-andariel-amazon-b-129502 read by a Sonnet worker (findings file broke-away-from-town.md); file:line cited in the result
updated_date: '2026-12-30 09:53'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
G1 Amazon 129502 ended with gold 22, no TP scroll and no potions, so the hero may never reach a town visit where the new town.ammoMeleeExit fires (it only acts in town); the stuck-broke state is the bot-lane saving_for loop outside town. Investigate what the hero does when broke with no TP away from town, whether a walk-to-town fallback exists, and propose the fix (report first). Coordinator 2026-12-30; lower priority than the 76176/76180 log reads. Consumer: ammoexitreview (TASK-76183).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Findings: what the bot does broke (gold 22, no TP, no potions) away from town: Paused, failsafe ladder 229 lines, restarts 240 in 129502; where saving_for / the failsafe ladder decide; whether a walk-to-town fallback exists, with file:line and log lines
- [x] #2 Proposal (report first, no code): the fix and where it goes (bot lane vs hero lane), tested for Amazon and one other class
- [x] #3 Live check: n/a: investigation card; the fix gets its own card and earned run (live check) [n/a: investigation card]
<!-- AC:END -->
