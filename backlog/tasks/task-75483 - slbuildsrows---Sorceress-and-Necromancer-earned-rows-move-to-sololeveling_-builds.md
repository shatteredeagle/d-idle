---
id: TASK-75483
title: "slbuildsrows: Sorceress and Necromancer earned rows move to sololeveling_* builds"
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T01:56:00Z'
labels:
  - bot
  - chore
  - lane-lab
milestone: m-14
dependencies:
  - TASK-75482
  - TASK-75481
priority: medium
ordinal: 69268000
card: "slbuildsrows"
branch: agent/slbuildsrows
partial: true
partial_reason: "AC1 unmet by decision: rows stay as labelled controls; SL-build arena/door rows need a sorc-b earned save"
result: 'scoped down 2026-12-22: rows kept as labelled controls (notes only); SL-build arena/door rows need a save earned by sorc-b (lab follow-up); merged, not verified live'
lane: next
verified: U
owns:
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/doorbench.json"
  - "tools/provingground/scenarios/earnedsave.json"
  - "tools/provingground/scenarios/necro.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: sorc-c and the doorbench and earnedsave Sorceress rows use sorceress_leveling_vitfirst, necro-c uses necromancer_summoner_normal30 and necro.json rows use necromancer_summoner_sme; none is a SoloLeveling build, though gearScore is on. Move them to the sololeveling_sorceress_* and sololeveling_necromancer_* builds. Only after card sldecision is merged (it supersedes D3 for these rows); sequence after gsrows (same levelfresh.json file) and slbuildsdata. Controls (-a rows, sorc-a) stay as default-equip controls. Size S.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The named rows use sololeveling_* builds, with leveler.gearScore 1 and resource.gearDecisions 1 kept
- [x] #2 Controls and rows with gearScore off are untouched
<!-- AC:END -->
