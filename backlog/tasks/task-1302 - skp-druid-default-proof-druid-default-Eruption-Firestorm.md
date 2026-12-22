---
id: TASK-1302
title: 'skp-druid-default: proof druid default: Eruption, Firestorm, ...'
status: Deferred
assignee:
  - live-agent
created_date: '2026-11-29T18:50:00Z'
labels:
  - bot
  - drill
  - lane-hero
milestone: m-26
dependencies:
  - TASK-1292
priority: medium
ordinal: 607000
card: "skp-druid-default"
branch: agent/skillmatrix
lane: parked
ship: on
evidence: "run: loadout.druid-fire-cheated seed 11 (druid_fire_normal30, CHEATED, 1 seed, GREEN; the default variant is the -v2 table, S): Firestorm 1117 and Eruption 502 kills; docs/probes/skill-proof-druid-2026-12-01.md"
verify: live
owns:
  - "tools/provingground/scenarios/loadout.json"
  - "data/capabilities/proven.json"
  - "docs/probes/"
exclusive:
  - "d2d-lab-binary"
contracts: []
lane_note: "skill proof of a frozen class. Freeze (owner 2026-12-14, AGENTS.md Freeze): no third class; the Paladin and the Sorceress are the two classes worked. Unpark when the owner lifts the third-class freeze (the first class green in an act opens that act for the others)."
updated_date: '2026-12-20 23:50'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Why: user direction 2026-11-29, every skill a build uses is proven in the lab or blocked. docs/skill-proof-matrix.md lists druid/default skills with no proven.json row: Eruption [experimental], Firestorm [experimental], Molten Boulder [experimental], Cyclone Armor [experimental], Oak Sage [experimental], Heart of Wolverine [experimental], Spirit of Barbs [experimental], Summon Grizzly [experimental], Summon Fenris [experimental], Summon Spirit Wolf [experimental], Raven [experimental]. Our own build (no friend is known to play it). Route: one Proving Ground scenario row per skill group, like loadout.paladin-example-fresh (zero setup writes, EARNED hero); skills above the clvl a fresh hero reaches in a lab window start from a staged earned save with `pre.from_save` (merged, docs/process/proving-ground.md section 11) or a longer zero-write row. No promotion rows here; the promote card writes them after GREEN in 2 of 3 runs. Lab window 23:00 to 07:00 EST, hidden slots.

Done when: every castable skill above is GREEN (2 of 3 zero-write seeds) or has a written reason it cannot be proven today, and the matrix is regenerated.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 scenario row(s) for the castable skills of druid/default written and `d2scenario validate` passes
- [ ] #2 zero-write runs: writes after start 0 in every counted run, skill line present in 2 of 3 seeds
- [ ] #3 docs/skill-proof-matrix.md regenerated (python3 -I tools/skillmatrix/gen.py --write)
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
bclean-proposed1 2026-12-20: parked: skill proof of a frozen class. Freeze (owner 2026-12-14, AGENTS.md Freeze): no third class; the Paladin and the Sorceress are the two classes worked. Unpark when the owner lifts the third-class freeze (the first class green in an act opens that act for the others).
<!-- SECTION:NOTES:END -->
