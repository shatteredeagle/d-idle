---
id: TASK-1239
title: 'wordsexec: the loadout words narrow own slots in play'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T14:24:00Z'
updated_date: '2026-11-29T14:53:00Z'
labels:
  - bot
  - feature
milestone: m-6
dependencies:
  - TASK-1238
priority: medium
ordinal: 586000
card: "wordsexec"
lane: next
ship: on
evidence: "go test -short ./internal/loadout ./internal/combat: TestWordPredicates, TestEligibleSkipsAndFallback, TestCompileInactiveWordKeepsSlotOut, TestValidateNoFallback, TestRotationForWords, TestExampleIgnoresWordState and the unchanged parity tests TestLoadoutSeamFollowExampleIdentical, TestLoadoutSeamSameFightOnTheSimulator, TestPresetFromProfileEqualsRotation; uishots click flows words, paladin, sorceress RESULT PASS"
result: "Built, verified offline (unit tests and the uishots headless click flows), not live. All seven words are active: Compile puts each word of an own slot on the compiled slot as a delivery.Cond (number or param or kinds from data/loadout/words.json), the Fighter records target, flags, distance, casts at it, crowd and nearest hostile each engage and cast-first tick, and rotationFor drops slots whose words do not hold (first applicable slot still fires). Unknown or inactive words keep the slot out with a note; an own list whose attack slots all carry words is refused with no_fallback; decision line combat loadout slot=<n> word=<id> once per switch, at most every 5 s per slot. Editor shows active words without the not-active note. Build-specific: nothing in code; thresholds live in the word table. Example, preset and Auto heroes carry no words and play unchanged (parity tests untouched)."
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
  - "tools/uishots/fixtures_loadout.go"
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
- [x] #1 each word's predicate evaluates from the Fighter's combat state, thresholds in data/loadout/words.json, tested for a Paladin and a Sorceress
- [x] #2 a slot with a word is eligible only while its predicate holds; first applicable slot fires; an inactive or unknown word keeps its slot out with a note
- [x] #3 an own list whose every damage slot has a word is refused with a typed error (no_fallback)
- [x] #4 rate-limited decision line 'combat loadout slot=<n> word=<id>' per switch
- [x] #5 the editor shows implemented words as active; docs/loadout-words.md lists active words and why any stays inactive
- [x] #6 follow-the-example parity tests unchanged and passing
<!-- AC:END -->
