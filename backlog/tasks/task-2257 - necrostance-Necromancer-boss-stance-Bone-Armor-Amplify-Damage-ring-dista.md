---
id: TASK-2257
title: 'necrostance: Necromancer boss stance (Bone Armor, Amplify Damage, ring distance, Bone Prison, retreat line)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-05T20:30:00Z'
updated_date: '2026-12-05T20:30:00Z'
labels:
  - docs
  - research
  - lane-bot
  - parked
dependencies: []
priority: low
ordinal: 2257000
card: "necrostance"
no_milestone: "proposed by priorartround2, coordinator picks the milestone"
lane: parked
verified: U
owns:
  - "docs/research/necrostance-2026-12.md"
exclusive: []
contracts: []
lane_note: "bclean-todo1 2026-12-20: parked. Koolo-based arena study (priorartround2, 2026-12-05) that predates the owner order of 2026-12-17: align to SoloLeveling unless OUR earned run proves it bad (docs/decisions.md 2026-12-17 line); arena cells are CHEATED direction only. The Necromancer Act 1 path is docs/probes/act1-ready-necromancer-2026-12-20.md (SL Start table, earned rows). Unpark if earned Necromancer runs die at Andariel."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Koolo 2026 `necromancer_leveling.go`: Bone Armor up, Amplify Damage on the boss, stand 10 to 12 tiles, Bone Prison inside 15, step back under 6, portal out under 30 percent life. Done when: the measurement below is run and written up.

Rule: put those five numbers into the Necromancer combat profile data (not Go code) and test them on Andariel.

No-regression check: Arena Andariel at clvl 16 and 18, with and without the stance, three seeds: deaths and kill seconds; also run a second class so the rule is data only.

Source: docs/research/priorart/reading-round2-2026-12-05.md. Consumer: the plan data and combat profile owner (coordinator picks the card when the result is in).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The rule is tried in the lab or arena with the no-regression check, writes after start 0, kit recorded
- [ ] #2 Result and a proposal for the plan data or profile, not made in this card
<!-- AC:END -->
