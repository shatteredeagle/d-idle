---
id: TASK-75481
title: "gsrows: earned Barbarian and Druid Andariel rows with gearScore on, SoloLeveling builds"
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T01:54:00Z'
labels:
  - bot
  - chore
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 69266000
card: "gsrows"
branch: agent/gsrows
partial: true
partial_reason: "card only, work not started; stays open after the board batch merges"
result: 'merged, not verified live; earned runs by lane-lab pending. Rows level.fresh-andariel-bar-b (sololeveling_barbarian_start) and -dru-b (sololeveling_druid_start) in levelfresh.json; tiers.json and setup-banked.tsv rows added (preflight needs them). Seeds 6270-6273 and 6280-6283 are placeholders, unregistered.'
lane: next
verified: U
evidence: "merge df68b7a3ce of agent/gsrows on origin/main (groomapply1224, TASK-75744, 2026-12-24)"
owns:
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: no level.fresh-andariel-* row exists for Barbarian or Druid; the Act 1 earned rows of the other five classes set leveler.gearScore 1 and resource.gearDecisions 1 on a sololeveling_* build. Done when: levelfresh.json has level.fresh-andariel-bar-b (sololeveling_barbarian_start) and level.fresh-andariel-dru-b (sololeveling_druid_start) with leveler.gearScore 1 and resource.gearDecisions 1, same shape as the necro-b row. Lane note: tools/provingground/scenarios/ is class commons in lanes.tsv; the card carries lane-lab. Size S.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 levelfresh.json has level.fresh-andariel-bar-b and -dru-b with leveler.gearScore 1, resource.gearDecisions 1 and the sololeveling_barbarian_start and sololeveling_druid_start builds
- [x] #2 Scenario data checks pass (Proving Ground setup golden files if touched)
<!-- AC:END -->
