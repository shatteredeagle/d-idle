---
id: TASK-2476
title: 'beltgrade: belt takes the best healing grade from the pack'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-06T13:00:00Z'
updated_date: '2026-12-06T13:00:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 736000
card: "beltgrade"
no_milestone: "potion grade follow-up of potgrade"
branch: agent/beltgrade
lane: next
verified: U
live_check: "Earned Paladin run; success: after `belt grade: swapping`, a better-grade potion sits in the belt box (no `could not move a potion out` warning); today 1,241 swaps against 1,241 failures"
lane_note: "needs-triage finding: in the 11 earned runs `belt grade: swapping N belt potions for a better grade` appears 1,241 times and `belt grade: could not move a potion out` (err: belt box did not lift the potion) appears 1,241 times, so no swap ever completed. Question: is the belt box click in d2d lifting the potion at all (same family as TASK-5420)?"
owns:
  - "internal/town/beltfill.go"
  - "internal/town/beltrepair.go"
  - "internal/town/beltgrade_test.go"
  - "internal/town/town.go"
  - "internal/combat/safety.go"
  - "internal/combat/beltbox_test.go"
  - "internal/env/tuning_town.go"
  - "cmd/d2scenario/bossarena.go"
  - "data/seeds/heldout.d/beltgrade.json"
  - "docs/probes/beltgrade-2026-12-06.md"
  - "docs/knobs.md"
evidence: "go test -p 1 ./internal/town/ ./internal/combat/ ./internal/env/ ok; M4 lab arms in docs/probes/beltgrade-2026-12-06.md | 2026-12-24 verifybatch1, tip 8c98abb7e5: newer pins P2 (34dbb43e24) and S2 (f72e6fe6d2): 0 'belt grade: swapping' and 0 'could not move a potion out'; the engine now logs 'belt grade: N belt potions could be swapped for a better grade, skipped (this input cannot lift a belt potion)' and 'drinking a weak belt potion for a better pack grade', so a swap into the belt was not exercised; the old 27 swaps vs 27 failures in P1 (6c033f5d1) were the bug; stays Verify"
result: "Town swaps weaker belt potions for a better pack grade and pulls a weaker front potion below a better one (town.beltUpgradeMax 8, 0 = off), combat column tier is the front potion; tested on Paladin and Sorceress in the sim. NOT verified live on d2d: the lab cannot lift a belt potion (verb refuses, click fails), so Barbarian clvl 22 Andariel A 1/8, B 1/8, A/A 0/8 show no effect; Paladin clvl 18 A 1/8, B 0/8 (not the potgrade cell); writes after start 0 on all runs. Cleanup 2026-12-20: stays Verify with a finding (every swap failed in earned runs)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Barbarian chickens at 20-28 percent life with a belt of Minor Healing while Light Healing drops sit in the pack (docs/probes/potgrade-2026-12-06.md, branch agent/potgrade). Done when: a town visit swaps weaker belt healing/mana potions for a better pack grade (knob town.beltUpgradeMax, default 8, 0 = old), tested on two classes, measured on Barbarian clvl 22 Andariel with A/A control.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 beltUpgrade swaps weaker belt potions for a better pack grade, class-agnostic, converges, knob 0 is the old behaviour
- [x] #2 tests on Paladin and Sorceress
- [x] #3 Barbarian clvl 22 and Paladin clvl 18 measured with A/A, writes after start 0
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): newer pins P2 (34dbb43e24) and S2 (f72e6fe6d2): 0 'belt grade: swapping' and 0 'could not move a potion out'; the engine now logs 'belt grade: N belt potions could be swapped for a better grade, skipped (this input cannot lift a belt potion)' and 'drinking a weak belt potion for a better pack grade', so a swap into the belt was not exercised; the old 27 swaps vs 27 failures in P1 (6c033f5d1) were the bug; stays Verify
