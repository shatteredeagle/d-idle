---
id: TASK-76386
title: 'stageddrill: retire scenario stagedladder.andariel.low-life-escape (cannot discriminate); proof is the two unit tests plus att5'
status: Done
assignee:
  - credit-runner
created_date: '2027-01-01T23:38:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
priority: medium
ordinal: 69605000
card: "stageddrill"
serves: "evidence"
no_milestone: "scenario removal"
branch: agent/stageddrill
lane: next
epic: epic-decisiontree
verified: U
owns:
  - "tools/provingground/scenarios/stagedladder.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-played.tsv"
  - "docs/stagedladder.md"
exclusive: []
contracts: []
result: "Scenario stagedladder.andariel.low-life-escape retired: file, tiers row and golden rows removed, docs/stagedladder.md updated. Reason, as reported by the coordinator (lab legs, not re-checked by me): the new branch and the parent both came back RED with identical results and 0 staged=true decisions, because a field start in area 37 never enters a staged fight. Proof is the unit tests TestStagedRunStillEscapesAtLowLife and TestDecideIgnoresStagedFlag plus att5 Andariel-area escape counts. Net deletion, no config change. Not verified live."
evidence: "removal committed in this branch; lab legs as relayed by the coordinator 2027-01-03; go test ./internal/scenario"
updated_date: '2027-01-02 01:14'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Lab ran stagedladder.andariel.low-life-escape, NEW fa8b1c61b8 vs PRE: both RED with identical results, 0 staged=true decisions in either (a field start in area 37 never enters a staged fight; staged is set by the Andariel boss script). Same removal as the mercchurn drill.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 scenario file, tiers row and golden rows removed; docs/stagedladder.md states the proof: TestStagedRunStillEscapesAtLowLife and TestDecideIgnoresStagedFlag (fail-before on the parent) plus att5 Andariel-area escape counts
<!-- AC:END -->
