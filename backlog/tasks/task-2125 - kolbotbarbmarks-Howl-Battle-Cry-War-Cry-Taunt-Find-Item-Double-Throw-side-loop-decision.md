---
id: TASK-2125
title: 'kolbotbarbmarks: Howl, Battle Cry, War Cry, Taunt, Find Item, Double Throw, side loop decision'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - feature
  - lane-hero
milestone: m-6
dependencies: []
priority: medium
ordinal: 749000
card: "kolbotbarbmarks"
branch: agent/kolbotbarbmarks
lane: next
ship: on
evidence: docs/research/kolbot-skill-matrix-2026-12-05.md
verified: U
owns:
  - "internal/combat/mark.go"
  - "internal/combat/slot_test.go"
  - "internal/combat/markdark_test.go"
  - "internal/combat/classdata/profiles.json"
  - "internal/env/tuning_combat.go"
  - "data/darklaunch/combat.darkMarks.json"
  - "release/gates.json"
result: "merged, not verified live (offline tests only). Battle Cry and War Cry mark rows ship dark behind combat.darkMarks (default 0); AC3 (capability flips) not done, see Notes."
partial: true
partial_reason: "AC3 capability flips need earned proof rows (data/capabilities/proven.json); none exists"
exclusive: []
contracts: []
lane_note: "bclean-todo1 2026-12-20: kept To Do. Act 1 is open for the other classes after the Paladin earned kill; docs/probes/act1-ready-barbarian-2026-12-20.md lists this card as candidate 6 (SL precasts Taunt, Howl, Battle Cry from clvl 12)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
SoloPlay BarbarianAttacks.js rules: Howl for a scareable pack (12-19, 189-191), Battle Cry on curseable monsters within 5 (20-26, 205-209), War Cry for non elite monsters outside a boss list (28-35), Taunt at ranged and dangerous class lists (38-91), Find Item after a clear (Attacks/Barbarian.js:185-269). TestProfileSideLoops keeps the Barbarian a slot list class, which blocks mark rows: decide first. Done when the criteria are ticked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Decision recorded: Barbarian gets mark rows (side loop) or the loadout slot design takes them
- [x] #2 Howl, Battle Cry, War Cry rows with a source tag; life at or below 85 percent condition for Howl as a row field
- [ ] #3 Capability drivers for Whirlwind, Battle Command, Battle Cry, Find Item flipped through skb-unsupported with proof rows
- [x] #4 Double Throw weapon count read or left out with a reason
<!-- AC:END -->

## Notes

- AC1 decision: the Barbarian is already a side loop class. Card barbsme added the Howl crowd row and changed TestProfileSideLoops to require a barbarian side loop (slot_test.go:140); the stale note in the research matrix (section 4.3, "TestProfileSideLoops keeps the Barbarian a slot list class") predates it. So mark rows are the home of Howl, Battle Cry and War Cry, the loadout slot design is not used for them, and no guard test was edited.
- AC2: rows are profile data (Self rows, radius 5, minNear 2, source tags S, Kolbot BarbarianAttacks.js lines 20-26/195-209 and 28-35/211-216, paraphrased, no code copied). Howl's 85 percent life gate is the existing `maxLifePct` field. New generic when value `trash` (not boss, not elite) for the War Cry non-elite rule; the boss list is the driver's Boss flag. Differences from Kolbot (U): the driver's self rule needs two hostiles or an elite where Kolbot casts at one; the curse exclusion list (Decrepify, Terror, Taunt) is not modelled. Both rows are `dark` because the builds are played by plan tables; the generic knob `combat.darkMarks` (default 0, data/darklaunch/combat.darkMarks.json) enables dark rows. Tests: markdark_test.go (shipped data, knob gate, trash rule on two classes).
- AC3 not done: Whirlwind, Battle Command, Battle Cry and Find Item are already `unsupported` in capabilities.json (capgen -tiers). Flipping needs a proof row in data/capabilities/proven.json from an earned run; none exists, the Battle Cry row is dark and Whirlwind waits for fidelity A6. Find Item needs corpse targeting and a weapon swap.
- AC4 left out: Double Throw is `unsupported`, no profile names it, and a thrown-stack count needs an item quantity read in the inventory/equipment snapshot (U whether d2 exposes it); build it with the card that adds a throwing build.
