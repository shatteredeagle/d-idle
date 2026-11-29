---
id: TASK-1236
title: 'wordsdata: loadout condition word table and loader'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T13:06:00Z'
updated_date: '2026-11-29T14:07:00Z'
labels:
  - bot
  - feature
milestone: m-6
dependencies:
  - TASK-1227
priority: medium
ordinal: 583000
card: "wordsdata"
lane: next
ship: on
evidence: go test ./internal/loadout -run Words (the table loads; a known word compiles as 'not active yet', never drops a slot)
result: "Built, verified offline, not live (behaviour-neutral: no executor reads a word). data/loadout/words.json holds seven words (tough, groups, hurt, opening, mana, close, far) with a one-line meaning, the slot purposes each may narrow, the engine predicate, the reveal row word.<id> and a stash-gold price (all placeholders, U). internal/loadout loads it strictly; Validate knows the words (word_unknown, word_not_for_use, word_number), CheckLocked gives word_locked, Labels names the editor labels a word fits, and Compile plays a slot with known words exactly as without them (note word_inactive). Build-specific: nothing; words, purposes and labels are data. Proof: go test ./internal/loadout -run 'Words|WordLabels|CheckLocked' (Paladin and Sorceress)."
owns:
  - "data/loadout/"
  - "internal/loadout/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Card 1 of 3 of the loadout words (O3, design docs/design/combat-loadout-2026-11-28.md section 6, amendment Q1 to Q3). Done when the table loads, validates and the loadout validator and compiler know the words without changing play.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 data/loadout/words.json: id, label, phrase, one-line meaning, purposes it applies to, predicate, reveal row word.<id>, price (placeholders, U)
- [x] #2 loader with strict validation in internal/loadout; Validate knows the words (word_unknown, word_not_for_use, word_number) and CheckLocked gives word_locked
- [x] #3 behaviour-neutral: a known word compiles as inactive (the slot plays as without it, a note says not active yet); tests for two builds
<!-- AC:END -->
