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
verified: U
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
- [ ] #1 Offline: logger, d2d half script, analysis script, setup plan and pre-registered criteria committed before any run
- [ ] #2 game.exe setup rehearsal done, or the blocker recorded
- [ ] #3 game.exe windows measured (count in the result)
- [ ] #4 d2d windows measured (count in the result)
- [ ] #5 Per-measure verdict from the committed analysis script in the probe doc
<!-- AC:END -->
