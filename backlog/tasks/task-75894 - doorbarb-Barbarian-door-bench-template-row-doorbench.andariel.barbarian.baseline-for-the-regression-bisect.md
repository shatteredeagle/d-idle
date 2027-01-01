---
id: TASK-75894
title: >-
  doorbarb: Barbarian door-bench template row
  (doorbench.andariel.barbarian.baseline) for the regression bisect
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-26T14:51:00Z'
updated_date: '2026-12-26T21:33:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69407000
card: "doorbarb"
no_milestone: "lab redesign stage 0; Barbarian kill-rate regression bisect"
branch: agent/doorbarb
lane: next
verified: U
owns:
  - "tools/provingground/scenarios/doorbench.json"
  - "tools/provingground/golden/setup-played.tsv"
  - "tools/provingground/doorbench.py"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
exclusive: []
contracts: []
partial: true
partial_reason: "AC 2 is the live batch of the new row on the promoted save; needs the live game, not run by this offline worker"
result: "Row doorbench.andariel.barbarian.baseline added (build sololeveling_barbarian_start, the act2v.barbarian.r1.fresh build; key bar-earned-before-andariel-6807). doorbench.py key_class only allowed Sorceress and Paladin, so it got a small Barbarian allowance (owns also extended by the worker with doorbench.py and golden/setup-banked.tsv and scenarios/tiers.json (tier row, T4 map like the other doorbench rows), which setup-golden regenerates for a hero_profile banked row; coordinator to confirm). plan lists 10 jobs offline. Not run live (AC 2 open). Not covered: staged-retreat row, Rogue merc choice (the save decides)."
evidence: "doorbench.sh plan --keys bar-earned-before-andariel-6807=Barbarian lists 10 jobs; d2scenario validate and smoke; tools/preflight-local.sh"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The Barbarian kill rate fell from 5/6 arms (12-24 pin 2483a2dbbf) to 0/6 (12-26 pin b207e5da90), 0 kills in 564 boss runs (lab-redesign A.3): a probable regression 88 merges apart. A cheap bisect needs a Barbarian door-bench row: today doorbench.json holds only Sorceress and Paladin rows. The promoted Earned save bar-earned-before-andariel-6807 (Barbarian clvl 18, hero corpus) is the first key.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/provingground/scenarios/doorbench.json has a Barbarian baseline template row (class Barbarian, build sololeveling_barbarian_start = the build of the arm that played the save, not barbarian_melee_normal30, pre.from_save rewritten by doorbench.py like the Sorceress and Paladin rows); doorbench.sh plan --keys bar-earned-before-andariel-6807=Barbarian lists 10 jobs; d2scenario validate and smoke pass
- [ ] #2 one live batch of the new row on the promoted save bar-earned-before-andariel-6807 reports kills of 10 and the end column per run (mechanics evidence, label Unverified or Stopped)
<!-- AC:END -->
