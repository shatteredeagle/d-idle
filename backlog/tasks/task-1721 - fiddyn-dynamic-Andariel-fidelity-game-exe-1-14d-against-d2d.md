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
result: "DONE with deviations, verified live on game.exe 1.14d (hidden instance i5, Fiddy, CHEATED/IMPOSSIBLE hero, mechanics only). 13 valid game.exe windows (0 VOID), 10 matched d2d windows plus 10 at the planned spot. Verdicts: attack-start cadence deviates (d2d 15 percent shorter, confounded by a crowd of 16-29 other monsters round the hero in every game.exe window), melee duration equivalent, spray duration deviates by one frame, bolts: game.exe throws them at the spot (118 in 5 windows), d2d none after the first frames, damage per hit and poison NOT ENOUGH DATA (no clean game.exe window), potion/antidote not run. Spot 15 subtiles not 30, void rule amended before measuring; see docs/probes/fidelity-dynamic-2026-12-04.md. FOLLOW-UP 2026-12-05: with the same crowd on d2d (10 windows, seeds 41-50) the bolt and cadence deviations vanish (attack gap 37.4 vs 37.8 frames, bolts 3.13 vs 3.34 per 1,000 frames, 5 of 13 and 5 of 10 windows blocked): a setup effect, not her think or walk-in time. One real difference: the spray lasts 19 frames on game.exe against 18 on d2d (under 1 percent of her damage rate); fork fix candidate described, differential not run."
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
