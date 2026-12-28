---
id: TASK-75616
title: 'sldiffauto: difficulty step without an owner go, SoloLeveling predicate (O7, D1)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-23T16:38:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 69337000
card: "sldiffauto"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/sldiffauto
lane: parked
lane_note: "owner-approved defer 2026-12-27 (ready-queue re-rank: player-facing work first)"
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
owns:
  - "internal/diffready/diffready.go"
  - "internal/diffready/difficulty_ready.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 2. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 4 O7, section 1.7, D1.
Owner decision 2026-12-23 item 4: ALIGN. Advance when the last boss is dead, clvl >= cap (33 / 65), weapon not broken, resists not negative after the next penalty, over-level +2 / +5 (Globals.js:815-840), with no owner go. Never step down stays (KS has none).
Config card: goes alone.
Done when: predicate as KS, test on two classes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Predicate as KS Globals.js:815-840, no consent step, two-class test
<!-- AC:END -->

## Note (lane-bot, 2026-12-27)
Its feat and data nodes now exist as planned nodes in `data/unlocks/automations.json`: `difficulty_step_nm` (Baal Normal feat) and `difficulty_step_hell` (Baal Nightmare feat), card diffstepnodes. The engine is still this card (deferred); the gate never lays knobs for a planned node.
