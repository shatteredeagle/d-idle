---
id: TASK-1603
title: 'readycombat: dark-launch readiness test, four combat switches'
status: Done
assignee:
  - live-agent
created_date: '2026-12-04T02:43:00Z'
updated_date: '2026-12-04T07:16:00Z'
labels:
  - ops
  - probe
milestone: m-13
dependencies: []
priority: medium
ordinal: 730000
card: "readycombat"
branch: agent/readycombat
lane: next
verified: "synthetic lab proof (hidden lab slots, lockstep, CHEATED setup, writes after start 0 in 84 of 84 ledger lines); no live game, no code or default changed"
result: "Tested on the accelerated lab, seeds 300 to 305, 84 finished runs, report docs/probes/darklaunch-ready-combat-2026-12-03.md. deliveryUpkeep mode 2: PASS on no regression (12 A/B pairs, 0 shadow lines, 0 deaths), Sorceress uptime 0.93, Barbarian 0.62 in both arms, Paladin not testable; missileDodge: fires, no benefit vs lightning, fire wall and hydra not testable; standOK: not testable (case never arose, arms identical); checkpointEnable: FAIL, the cast is cancelled before the click in 9 of 9 runs (suspected self-cancel in the guard, S). Verified in the lab, not live. Build-specific: the Barbarian scenario needs build barbarian_frenzy_guide plus two setup points; data in tools/provingground/scenarios/readycombat.json."
evidence: "docs/probes/darklaunch-ready-combat-2026-12-03.md"
owns:
  - "docs/probes/darklaunch-ready-combat-2026-12-03.md"
  - "tools/provingground/scenarios/readycombat.json"
  - "tools/provingground/readycombat_stats.py"
  - "tools/provingground/readycombat.sh"
  - "tools/provingground/scenarios/tiers.json"
  - "internal/scenario/skillid_test.go"
  - "tools/provingground/golden/setup-played.tsv"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Owner approved the test 2026-12-03. Test and report only; no default is changed. Done when the report lists a verdict per switch.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Four switches tested with their enable criteria in the lab, on vs off, seeds 300-305
- [x] #2 Report docs/probes/darklaunch-ready-combat-2026-12-03.md with PASS/FAIL/NOT TESTABLE, numbers, commands, recommendation per switch
- [x] #3 Checks clean: ownscheck, backlog, contracts, leakcheck
<!-- AC:END -->
