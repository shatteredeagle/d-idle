---
id: TASK-75796
title: 'act5ai-cells: oracle cells for monster AIs never run in the ledger'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-25T17:08:00Z'
labels:
  - d2d
  - oracle
  - lane-lab
  - fidelity
milestone: m-25
dependencies: []
priority: low
ordinal: 69384000
card: "act5ai-cells"
branch: agent/labcards
lane: next
verified: U
owns:
  - "tools/emu/act5ai_cells.py"
  - "tools/emu/act5ai_cells.sh"
exclusive: []
contracts: []
result: "not started: card only"
partial: true
partial_reason: "card only, no worker briefed yet; the boxes are the work"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/research/covmonai2-trace.md item 8 lists the AIs it could not run (no hook set or no think) and docs/coverage/denominators.tsv monster.ai has 146 names; the rule-coverage.md gap row for monster.ai falls to 40 untested, mostly town NPCs, traps and scripted Baal and Ancient statues. This card takes the ones that matter for Acts 2 to 5. Lane note: tools/emu/ is lab; no workers; oracle runs only at worker-host load below 33, no game instance. Size: about 2 worker sessions; hook-set discovery may make some AIs NOT RUN. Done when: each box has a verdict or an honest NOT RUN reason.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 BaalCrab (unexplained differences in covmonai2): cause found, cell run, verdict
- [ ] #2 BaalTaunt: hook set found or NOT RUN with the reason
- [ ] #3 BaalThrone: hook set found or NOT RUN with the reason
- [ ] #4 BaalToStairs: hook set found or NOT RUN with the reason
- [ ] #5 EvilHole: hook set found or NOT RUN with the reason
- [ ] #6 InvisoSpawner: hook set found or NOT RUN with the reason
- [ ] #7 MosquitoNest: hook set found or NOT RUN with the reason
- [ ] #8 SkeletonMage (27 monstats rows, d2d port, 36 upstream corpus cases S): cell run on game.exe vs d2d
- [ ] #9 Trap AIs (Trap-Melee, Trap-Missile, Trap-Nova, Trap-Poison): one cell each or NOT RUN with the reason
- [ ] #10 Ledger-ready counts per AI handed to the ledgerfresh-style card (docs/coverage/ledger.tsv is not edited here)
<!-- AC:END -->
