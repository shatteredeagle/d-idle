---
id: TASK-1721
title: 'fiddyn: dynamic Andariel fidelity, game.exe 1.14d against d2d'
status: In Progress
assignee:
  - live-agent
created_date: '2026-12-04T23:50:00Z'
updated_date: '2026-12-04T23:50:00Z'
labels:
  - probe
  - d2d
dependencies: []
priority: high
ordinal: 738000
card: "fiddyn"
no_milestone: "follows the bossfidelity research card"
branch: agent/fiddyn
lane: now
verified: live
result: "DONE, verified live on game.exe 1.14d (hidden instance i5, Fiddy, CHEATED/IMPOSSIBLE hero, mechanics only). 13 valid game.exe windows (0 VOID), 10 d2d windows at the matched spot, 10 at the planned 6 cells, 10 with the same crowd. RETRACTED: the first verdicts 'd2d attack cadence 15 percent shorter' and 'd2d throws no bolts' were a setup difference (a crowd of 16-29 monsters in the game.exe arm only): with the same crowd on d2d attack gap is 37.4 vs 37.8 frames and bolts 3.13 vs 3.34 per 1,000 frames, 5 of 13 and 5 of 10 windows blocked. Equivalent: melee duration, attack gap, melee gap, bolt behaviour. One real small difference: the spray lasts 19 frames on game.exe against 18 on d2d (under 1 percent of her damage rate); fork fix candidate described, no fork edit, differential to run in the night window. Damage per hit and poison: not enough data (no clean game.exe window); potion/antidote not run on game.exe. See docs/probes/fidelity-dynamic-2026-12-04.md sections 1 and 8."
evidence: docs/probes/fidelity-dynamic-2026-12-04.md
controls: "see docs/probes/fidelity-dynamic-2026-12-04.md section 2 (ten lines filled before any run)"
exclusive:
  - "instance:i5"
owns:
  - "cmd/fiddyn"
  - "tools/fiddyn"
  - "docs/probes/fidelity-dynamic-2026-12-04.md"
  - "docs/probes/test-characters.md"
  - "data/seeds/heldout.json"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner approved 2026-12-04 the dynamic experiment of docs/research/boss-fidelity-2026-12-04.md section 5(b)/(c): the original game.exe Andariel against d2d's, parts 1 to 4 (cadence, damage per hit, poison dps, bolts launched vs hit). Done when: logger, d2d half, analysis script and pre-registered criteria are committed before any run, and each measure has a verdict from the committed script (or "not enough data" with the count).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Offline: logger, d2d half script, analysis script, setup plan and pre-registered criteria committed before any run
- [x] #2 game.exe setup rehearsal done, or the blocker recorded
- [x] #3 game.exe windows measured (count in the result)
- [x] #4 d2d windows measured (count in the result)
- [x] #5 Per-measure verdict from the committed analysis script in the probe doc
<!-- AC:END -->
