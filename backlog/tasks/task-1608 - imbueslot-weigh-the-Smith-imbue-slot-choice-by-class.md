---
id: TASK-1608
title: 'imbueslot: weigh the Smith imbue slot choice by class'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T04:25:00Z'
updated_date: '2026-12-04T05:45:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
  - lane-bot
milestone: m-15
dependencies: []
priority: medium
ordinal: 731000
card: "imbueslot"
branch: agent/imbueslot
verified: offline
result: "merged, not verified live: offline: imbue slot weight is data plus unit tests; live imbue hand-in is covered by 8601, not an earned run. Earlier result: PickImbue multiplies the imbue gain by a per-class slot weight (plandata imbue-slots.json), so a weapon or body armor beats boots; offline tests (Paladin, Sorceress), not verified live"
evidence: "docs/town.md update 2026-12-03 (imbueslot); go test ./internal/town ./internal/plandata | 2026-12-24 verifybatch1, tip 8c98abb7e5: P2 Paladin 6210 and S2: 0 'pick imbue' lines (24 / 176 'worn set changed' but not from an imbue pick); P1 6140 pin 6c033f5d1 has 0 pick imbue in the bot.log. The imbue path did not fire in any stored Earned Paladin log, so the slot question is unanswered; stays Verify"
owns:
  - "internal/town/imbue.go"
  - "internal/town/imbue_test.go"
  - "internal/plandata/imbue_slots.go"
  - "internal/plandata/imbue-slots.json"
  - "internal/plandata/chores_defaults_test.go"
  - "docs/town.md"
exclusive: []
contracts: []
lane: "later"
live_check: "read the imbue pick in an earned Paladin run (npc: talk Charsi pick imbue, then 'worn set changed'); question: is slot 8 (belt) the per-class weight winner in internal/plandata/imbue-slots.json for Paladin, or a regression of the weapon/body armor preference?"
lane_note: "needs-triage: needs-triage: andyrecert night 2026-12-18 row F run level.fresh-andariel-b-recert-6140 (Paladin seed 6140, bot tip 6c033f5d1 on main, engine e882f88b, run_label Earned, writes_after_start 0, GREEN) imbued slot 8 (belt) while the card says a weapon or body armor beats boots; and the Sorceress run says 'imbue quest skipped: optional (class has no use for the imbue)' (andyrecert night 2026-12-18-L row RN6180 run level.fresh-andariel-sorc-b-recert-6180 (Sorceress seed 6180, tip 169d67da8, engine e882f88b, run_label Earned, writes_after_start 0, GREEN))."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the flat rare score made the weakest worn slot (Chain Boots) win the Smith imbue. Done when: slot weights are data and the pick favours weapon and body armor.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 PickImbue multiplies the gain by a data slot weight; weapon and body armor beat boots
- [x] #2 Tests for Paladin and Sorceress; fail first
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): P2 Paladin 6210 and S2: 0 'pick imbue' lines (24 / 176 'worn set changed' but not from an imbue pick); P1 6140 pin 6c033f5d1 has 0 pick imbue in the bot.log. The imbue path did not fire in any stored Earned Paladin log, so the slot question is unanswered; stays Verify
