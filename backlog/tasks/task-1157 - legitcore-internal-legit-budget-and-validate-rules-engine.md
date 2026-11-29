---
id: TASK-1157
title: 'legitcore: internal/legit budget and validate rules engine'
status: Done
assignee:
  - live-agent
created_date: '2026-11-28T18:37:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - bot
  - feature
milestone: m-11
dependencies: []
priority: medium
ordinal: 547000
card: "legitcore"
lane: next
owns:
  - "internal/legit/"
exclusive: []
contracts: []
result: "internal/legit: Budget (class, level, quests per difficulty) and Validate (H2-H4, P1-P4, G1, Q1-Q3) over the existing d2s parser, never in the save path. Impossible only from V rules; S/U rules give unchecked; the U reward-bit reading only suspicious/info. Table-free tests on Sorceress and Paladin (18 mutation cases each), golden tests on three real sandbox saves (Sorceress, Necromancer, Paladin) with the extracted tables: clean, and level/skill/stat/prerequisite/purse mutants all caught. Finding: on 2 of 3 played saves Den of Evil was paid but its word has no bit 0, so the bit-0 reading is wrong for d2d (kept at suspicious). Build-specific: none; class data from charstats/skills/experience tables. Offline, not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Phase 1 card 2 of docs/design/legit-hero-generator-2026-11-28.md
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Budget(class, level, quests, difficulty) returns stat, skill, gold and per-skill allowances from tables; unknown class is an error naming it
- [x] #2 Validate(save) returns findings with severity impossible/suspicious/unchecked/unsupported; facts tagged U never emit impossible
- [x] #3 tests on two classes plus mutation tests (level without points, skill over budget, broken prerequisite)
<!-- AC:END -->
