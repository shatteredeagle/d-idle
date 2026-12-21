---
id: TASK-75026
title: 'sordeath: why the Sorceress dies in the GK and GL runs'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T05:43:00Z'
updated_date: '2026-12-18T06:22:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-14
dependencies: []
priority: high
ordinal: 69001000
card: "sordeath"
branch: agent/sordeath
lane: now
verified: "offline"
owns:
  - "docs/probes/sorceress-deaths-2026-12-18.md"
exclusive: []
contracts: []
result: "Docs only, not verified live (no run). 230 Sorceress deaths on PIN-G/K/L read (snapshot 12-18 00:51 EST): 173 in the Monastery and Catacombs (14.8 per 100 game minutes against 1.0 elsewhere). Ranked: town portal opened but not entered, bot fought on (98); portal click dropped (44); burst from 60% life in 5 s (44); potion-first at the leave-game line with no exit (29); empty belt (15). Character side: 112 to 116 life at clvl 14 to 17, 10 of 17 skill points in Nova and Static Field that the lightning profile does not cast. No death looks load-induced (lockstep, flat rate by pace). sldrink, routedanger and boss.brCasterLevel 9: small or no expected effect; six other changes named with their data location. Build-specific parts: profile sorceress/lightning and build table sololeveling_sorceress_start (data, no Go). | Closed Done offline 2026-12-20 (bclean-verify8): docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D)"
evidence: "docs/probes/sorceress-deaths-2026-12-18.md; grep of character died and death autopsy lines in the night cache bot logs; code read of internal/combat/safety.go, internal/nav/pursuit.go, internal/bot/failfight.go, cmd/d2bot/adapters.go; go run ./cmd/leakcheck -mode fail; tools/preflight-local.sh | closing basis: docs/research/finding card: its output is the named doc or probe, nothing runs live; tests/commits as listed above, not re-run in the cleanup"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner go 2026-12-18 (Fable review). Read-only analysis of existing Sorceress journals and bot logs (GK 6150-6155, GL 6170-6171, GS 6131, earlier Sorceress runs under ~/.cache/andyrecert/night-2026-12-18). Question: which deaths are the bot's decisions (route, potions, merc, fight choice) and which are the character or game; ranked causes with counts and journal references; which of sldrink, routedanger, brCasterLevel 9 or another change would help, with expected effect. No new runs, no live game.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ranked death causes with counts and journal references in docs/probes/sorceress-deaths-2026-12-18.md
- [x] #2 each proposed change named with expected effect and the build-specific data location
<!-- AC:END -->
