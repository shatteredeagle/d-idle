---
id: TASK-1239
title: 'wordsexec: the loadout words narrow own slots in play'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T14:24:00Z'
labels:
  - bot
  - feature
dependencies:
  - TASK-1238
priority: medium
ordinal: 586000
card: "wordsexec"
lane: next
ship: on
evidence: "go test ./internal/loadout ./internal/combat: TestWordPredicates, TestEligibleSkipsAndFallback, TestRotationForWords and the unchanged parity tests (TestPresetMatchesRotation and the slot tests)"
owns:
  - "internal/loadout/"
  - "internal/delivery/rotation.go"
  - "internal/combat/slot.go"
  - "internal/combat/words.go"
  - "internal/combat/words_test.go"
  - "internal/combat/fight.go"
  - "internal/combat/castfirst.go"
  - "data/loadout/words.json"
  - "internal/watch/web/loadout.js"
  - "internal/loadoutwords/"
  - "docs/loadout-words.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Card after wordsdata/wordsreveal/wordsui: the executor reads the words (design combat-loadout-2026-11-28 section 6). Only own loadouts with a bought word change; heroes on the example are untouched.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 each word's predicate evaluates from the Fighter's combat state, thresholds in data/loadout/words.json, tested for a Paladin and a Sorceress
- [ ] #2 a slot with a word is eligible only while its predicate holds; first applicable slot fires; an inactive or unknown word keeps its slot out with a note
- [ ] #3 an own list whose every damage slot has a word is refused with a typed error (no_fallback)
- [ ] #4 rate-limited decision line 'combat loadout slot=<n> word=<id>' per switch
- [ ] #5 the editor shows implemented words as active; docs/loadout-words.md lists active words and why any stays inactive
- [ ] #6 follow-the-example parity tests unchanged and passing
<!-- AC:END -->
