---
id: TASK-1238
title: 'wordsui: word picker and Buy button on the Loadout tab'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T13:25:00Z'
updated_date: '2026-11-29T14:08:00Z'
labels:
  - watch
  - feature
milestone: m-6
dependencies:
  - TASK-1237
  - TASK-1230
priority: medium
ordinal: 585000
card: "wordsui"
lane: next
ship: on
evidence: "click flow /__loadout?lo=words on the uishots harness: RESULT PASS (Words card, picker, save with a word, Buy)"
result: "Built, verified offline by a headless-browser click flow, not live. The when field of an own slot shows its words as chips 'not active yet' and a word picker with the hero's revealed words that fit the slot (owned: selectable; not bought: a disabled entry with meaning and price); a Words card lists each revealed word with its meaning, a [?] tooltip with the how sentence, and either the price with a Buy button (stash gold; disabled with the reason when the stash is short or the reserve would suffer) or 'yours' (first word free) and 'not active yet'. No alert dialogs; Buy answers in the page line. Proof: go run ./tools/uishots serve plus headless Chrome on /__loadout?lo=words: RESULT PASS (Words card with four words, [?] says how, picker owned versus locked, far absent on an Aura slot, pick tough and Save, Buy mana: owned, stash 3,000 to 500, mana now selectable); paladin, sorceress, necro and off flows still PASS. Screenshots (not committed): 390 px after the flow shows slot 1 Zeal with the chip 'tough - not active yet' and the line 'Learned: mana.'; 1366 px shows the Words card: tough yours and free, mana 2,500 gold Buy, close and far 4,000 gold Buy disabled with 'costs 4,000 gold, the stash holds 3,000'. Asset budget test passes without a raise."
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
- [x] #1 the when field of an own slot lists the hero's revealed words that fit it: owned ones selectable and marked not active yet, the others locked with meaning and price
- [x] #2 a Words card lists the revealed words with meaning, a [?] with the how sentence, the price and a Buy button (stash gold), or yours (first word free) and not active yet; no alert dialogs
- [x] #3 headless click flow on the uishots harness passes for words, paladin, sorceress, necro, off; screenshots described in the result
<!-- AC:END -->
