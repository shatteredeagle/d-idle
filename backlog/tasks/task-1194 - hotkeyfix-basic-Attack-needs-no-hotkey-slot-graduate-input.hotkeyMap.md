---
id: TASK-1194
title: 'hotkeyfix: basic Attack needs no hotkey slot, graduate input.hotkeyMap'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T02:33:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
milestone: m-9
dependencies: []
priority: medium
ordinal: 564000
card: "hotkeyfix"
lane: next
ship: on
evidence: "synthetic: Paladin and Sorceress maps with Attack as main apply all slots from 0 and read back on a fake binder that rejects id 0 (cmd/d2bot TestApplyHotkeyMapBasicAttackMain); user policy 2026-11-28, ADR 0031"
owns:
  - "internal/hotkeymap"
  - "internal/combat/classdata"
  - "internal/combat/classdata.go"
  - "cmd/d2bot/hotkeymapwire.go"
  - "cmd/d2bot/hotkeymapwire_test.go"
  - "cmd/d2bot/d2dwire.go"
  - "internal/env/tuning_input.go"
  - "internal/env/tuning.go"
  - "data/darklaunch/input.hotkeyMap.json"
  - "docs/knobs.md"
exclusive: []
contracts: []
result: "Basic Attack (no skill row) is data in classdata/basic.json and takes no hotkey slot; map applies from slot 0 and reads back for Paladin and Sorceress on a fake binder; input.hotkeyMap retired, default-on. Not verified live (synthetic proof, ADR 0031)."
knob:
  - "input.hotkeyMap"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Fix for the pal2 WARN 'skill Attack not known'. Done when the tests pass and the knob is retired.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Basic Attack is data (classdata/basic.json), gets no hotkey slot; two-build tests with read-back
- [x] #2 input.hotkeyMap graduated: knob deleted, RetiredKnobs entry, ledger default-on, docs/knobs.md regenerated
<!-- AC:END -->
