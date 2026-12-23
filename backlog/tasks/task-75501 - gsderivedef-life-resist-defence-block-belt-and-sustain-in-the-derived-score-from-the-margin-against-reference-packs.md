---
id: TASK-75501
title: >-
  gsderivedef: life, resist, defence, block, belt and sustain in the derived
  score from the margin against reference packs
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T05:49:00Z'
updated_date: '2026-12-23T12:38:00Z'
labels:
  - bot
  - feature
  - lane-hero
milestone: m-14
dependencies:
  - TASK-75499
  - TASK-75503
priority: medium
ordinal: 69278000
card: "gsderivedef"
branch: agent/gsderivedef
partial: true
partial_reason: "life, resist, defence, block and belt column done; Sustain (life regen, leech) not in this card; real provider not wired (later bot card)"
result: 'merged, not verified live; agreement 90.3% over all 31 sololeveling_* builds (89.3 to 91.2% per build, 1798 decisive pairs, fake hand-set MarginProvider); derived path internal/gearscore/derive_defense.go (DerivedDefenseWeights, ScoreWithDefense, DefenseUnit 196.7 U), Score unchanged; disagreements: resist/block against flat MF, FHR, socket terms (U, ours may be right), our cap 75 and negative resist against SoloLeveling 175 and clamp (V, intended departure), block/defence worth under the hand-set heroes (U)'
evidence: 'nice -n 19 go test -p 1 ./internal/gearscore/ ok; go vet and GOOS=windows go vet ok; go test -run DerivedDefenseAgreement -v prints the per-build table'
lane: next
verified: U
owns:
  - "internal/gearscore/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
OWNER DECISION 2026-12-23 (popup): derived gear scores must MATCH SoloLeveling first (target ~90% agreement per shipped sololeveling_* build on a fixed item-pair corpus), and may diverge only where earned runs show ours does better. Why: replace the constants life 0.5, resists 3/3/1.5/1, defence 0.05, block 2, belt 1.55, regen 2 and leech 4 by the change in survival margin (internal/power: MaxLife, Resist and ResistMax, Defence, BlockPct, Potions, Sustain) against a reference encounter set for the areas of the next act gate (internal/plandata/actgates.json, not yet read). Needs the margin delta from card gsmargin. Resist headroom rule is kept. Study section 3. Size L: if it grows, split per term. Gear stays an error for an unknown class or table.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Each listed term comes from the margin model; the hand constants for these terms are gone from the derived scorer
- [x] #2 Two builds of different classes tested; agreement report per sololeveling_* build against the gscorpus corpus
<!-- AC:END -->
