---
id: TASK-1230
title: >-
  loadouteditor: the Loadout tab, a skill bar of slots the player orders, Auto
  and Make it mine
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T10:28:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - watch
  - feature
  - T0
milestone: m-6
dependencies:
  - TASK-1229
priority: medium
ordinal: 581000
card: "loadouteditor"
lane: next
ship: on
evidence: page /watch/loadout draws the bar from GET /api/loadout; go test ./internal/watch -run TestLoadoutPage; headless click run against a fake API (screenshots described in the result)
result: "Offline only, not verified live. /watch/loadout, fourth tab of the Skills area: a skill bar of slot tiles plus the fixed plain attack, a picker per slot listing only the hero's usable skills, drag, Alt or Ctrl plus arrows and arrow buttons to reorder, add, remove, Undo change, Save, Discard, Undo last save, Auto, Make it mine, Back to the example; read-only on the example with names and the 'when' (delivery-type default) greyed, dotted underline and an unlock tooltip; sealed words show their meaning; not supported yet and passive in the tray; the demotion note; 'not available' when the API is off, the ceiling line for side-loop classes. Click flow on the screenshot harness (tools/uishots fixture, /__loadout, headless Chrome on the worker host): paladin 28 PASS 0 FAIL over six steps, necro, off and sorceress PASS. Screenshots (not committed): 390x844 example shows five greyed tiles (Zeal, Sacrifice not learned, Holy Fire with the word groups, Might, Prayer with resting and hurt) and the Plain attack tile; 1366x768 own list after Save shows six editable tiles with pickers, 'set aside for now' tags on both Zeal slots and the plain demotion note; Necromancer shows the ceiling line, no Make it mine and no Auto. No alert dialogs."
owns:
  - "internal/watch/loadoutui.go"
  - "internal/watch/loadoutui_test.go"
  - "internal/watch/web/loadout.js"
  - "internal/watch/web/loadout.css"
  - "internal/watch/web/nav.json"
  - "internal/watch/testdata/nav_test.cjs"
  - "tools/uishots/fixtures_loadout.go"
  - "tools/uishots/serve.go"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Card L5 of docs/design/combat-loadout-2026-11-28.md, v1 without words.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Loadout tab in the Skills area: a skill-bar row of slots mirroring the in-game bar, each slot a picker of the hero's own skills
- [x] #2 Reorder by drag and by keyboard, add, remove, Auto, Make it mine, Back to the example, Save, Undo; read-only on the example from the start with greyed dotted-underline parts and an unlock tooltip; the when field shows the delivery-type default
- [x] #3 not supported yet beside unsupported skills, the demotion note, no game-knowledge hints; graceful fallback when the API is off
- [x] #4 Headless-browser click run against a fake API with screenshots described in the card result; no alert dialogs
<!-- AC:END -->
