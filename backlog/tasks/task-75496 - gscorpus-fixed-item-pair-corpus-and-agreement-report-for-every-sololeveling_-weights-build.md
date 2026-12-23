---
id: TASK-75496
title: >-
  gscorpus: fixed item-pair corpus and agreement report for every sololeveling_*
  weights build
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T05:47:00Z'
updated_date: '2026-12-23T08:30:00Z'
labels:
  - bot
  - feature
  - lane-hero
milestone: m-14
dependencies: []
priority: medium
ordinal: 69273000
card: "gscorpus"
branch: agent/gscorpus
result: 'merged, not verified live; baseline agreement 97.1% over 1798 decisive pairs (32 builds, 54-57 decisive each, 192 excluded as unmapped; disagreements: resist cap 175 vs ours, negative resist clamp)'
evidence: 'nice -n 19 go test -p 1 -v -run Corpus ./internal/gearscore prints the table; corpus internal/gearscore/testdata/corpus.json, hand model typed from DynamicTiers.js lines cited per pair'
lane: next
verified: U
owns:
  - "internal/gearscore/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
OWNER DECISION 2026-12-23 (popup): derived gear scores must MATCH SoloLeveling first (target ~90% agreement per shipped sololeveling_* build on a fixed item-pair corpus), and may diverge only where earned runs show ours does better. Why: every derivation card needs the same yardstick. Build a fixed file of item pairs per slot, each with a hero state (class, build id, level, difficulty, worn resists), under internal/gearscore/testdata/, with the reference pick from our SoloLeveling arm Weights.Score (already tested in sololeveling_test.go); no JavaScript is executed. Report the agreement rate per shipped sololeveling_* build as the share of decisive pairs (reference margin above the equip margin) where a candidate scorer picks the same piece; pairs depending on unmapped terms are excluded and counted; every disagreement is listed with both scores. Study section 4. Size M.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A corpus file covers every shipped sololeveling_* build with at least one pair per slot the weights score
- [x] #2 A test or tool prints the agreement rate and the disagreement list per build for any scorer function passed in; the SoloLeveling arm scores 100 percent against itself
- [x] #3 Excluded pairs (unmapped terms) are counted per build in the report
<!-- AC:END -->
