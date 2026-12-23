---
id: TASK-75097
title: >-
  sorcarmordrop: drop the Shiver Armor and Chilling Armor rows from the
  Sorceress profiles
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T22:07:00Z'
updated_date: '2026-12-19T03:33:00Z'
labels:
  - bot
  - chore
  - lane-bot
  - merged-not-verified
milestone: m-21
dependencies: []
priority: low
ordinal: 69032000
card: "sorcarmordrop"
branch: agent/sorcarmordrop
lane: next
verified: offline
owns:
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/tablecover_test.go"
  - "internal/combat/barbshouts_test.go"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): profiles.json rows removed for armors the Sorceress build never buys; TestSorceressProfilesNameOnlyBoughtSkills guards it; the default hero is unchanged (Frozen Armor stays first), so no live check applies. Original result: merged, not verified live (no play change on the default hero: Frozen Armor stays first; the four named armor tests needed no edit, so owns was not widened)"
evidence: "go vet ./internal/combat; go test -p 1 ./internal/combat ok; new TestSorceressProfilesNameOnlyBoughtSkills; cleanup 2026-12-20: internal/combat tests on origin/main; merge f9798b4262 (agent/sorcarmordrop)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/sorc-table-gap-2026-12-18.md (card sorctablegap): none of the 17 Sorceress tables buys Shiver Armor or Chilling Armor (Frozen Armor comes first in the group); DROP the two profile rows and reword the knownTableGaps/tableGapNotes entries; Charged Bolt stays (inert on the default fire hero, live as a fallback and on the cold/sololeveling tables), reword its stale gap note (tablecover_test.go:15: default table is sorceress_normal30_atk on the fire profile). Check the four test files that assume a three-name armor group (buffrecast_test, castlog_test, class_test, classapply_test) and adjust them (add them to owns, say so). No play change in the default hero. Result: merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 rows dropped, gap notes reworded, four armor-group tests adjusted
<!-- AC:END -->
