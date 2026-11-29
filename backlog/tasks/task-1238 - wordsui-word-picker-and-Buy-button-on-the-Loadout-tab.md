---
id: TASK-1238
title: 'wordsui: word picker and Buy button on the Loadout tab'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T13:25:00Z'
labels:
  - watch
  - feature
dependencies:
  - TASK-1237
priority: medium
ordinal: 585000
card: "wordsui"
lane: next
ship: on
evidence: "click flow /__loadout?lo=words on the uishots harness: RESULT PASS (Words card, picker, save with a word, Buy)"
owns:
  - "internal/watch/web/loadout.js"
  - "internal/watch/web/loadout.css"
  - "internal/watch/loadoutui.go"
  - "tools/uishots/fixtures_loadout.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Card 3 of 3 of the loadout words. The editor only: no executor change; words stay 'not active yet'.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the when field of an own slot lists the hero's revealed words that fit it: owned ones selectable and marked not active yet, the others locked with meaning and price
- [ ] #2 a Words card lists the revealed words with meaning, a [?] with the how sentence, the price and a Buy button (stash gold), or yours (first word free) and not active yet; no alert dialogs
- [ ] #3 headless click flow on the uishots harness passes for words, paladin, sorceress, necro, off; screenshots described in the result
<!-- AC:END -->
