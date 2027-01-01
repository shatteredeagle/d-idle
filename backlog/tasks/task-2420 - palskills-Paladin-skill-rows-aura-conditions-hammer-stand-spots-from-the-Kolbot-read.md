---
id: TASK-2420
title: >-
  palskills: Paladin skill rows, aura conditions and hammer stand spots from the
  Kolbot read
status: Done
assignee:
  - live-agent
created_date: '2026-12-05T21:00:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: high
ordinal: 2420000
card: "palskills"
no_milestone: "owner priority 2026-12-05, implements the research findings"
branch: agent/palskills
lane: next
ship: on
live_check: "Earned Paladin andyrecert row, registered seed; success: the bot log shows no cast that breaks a skill-row condition (Holy Bolt only at undead, Smite without walking, Blessed Hammer held off dolls, Holy Shield with a shield worn, Redemption with corpse and mana), grep the cast lines per skill"
verified: offline
result: "merged, not verified live: offline: Paladin SkillRows tested offline only. Earlier result: Offline only, not verified live. SkillRows (Holy Bolt undead filter, Smite no-walk, Blessed Hammer hold-off from dolls, Holy Shield worn-shield check, buff margin) ship ON on the Paladin profiles; Redemption mana and corpse conditions, travel Vigor and Cleansing are aura data on the zealer build only; hammer stand spots are wired but Stand is off on all four hammer profiles. Arena no-regression NOT run: the M4, the M1 and the Windows lab refused every start (busy) for the whole session and the worker host is outside its night window, so there are no kills-of-8 numbers; cells are registered, commands in docs/probes/palskills-2026-12.md. Vengeance driver and Redemption on shipped profiles left open. Cleanup 2026-12-20: stays Verify; conditions are not yet read from an earned log."
evidence: "docs/research/kolbot-skill-matrix-2026-12-05.md | 2026-12-24 verifybatch1, tip 8c98abb7e5: not evaluated from the stored Earned logs in this batch (needs a join of backoff/fight.tick/cast lines with monster kind or a death with 0 durability armor, medium effort); stays Verify"
owns:
  - "internal/combat/skillrows.go"
  - "internal/combat/skillrows_test.go"
  - "internal/combat/auraconds_test.go"
  - "internal/combat/aura.go"
  - "internal/combat/classdata.go"
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/fight.go"
  - "internal/combat/fighter.go"
  - "internal/combat/necro.go"
  - "internal/combat/upkeep.go"
  - "internal/combat/hammerspot.go"
  - "internal/combat/hammerspot_test.go"
  - "internal/combat/rotation.go"
  - "internal/combat/preset.go"
  - "internal/delivery/rotation.go"
  - "data/seeds/heldout.d/palskills.json"
  - "docs/probes/palskills-2026-12.md"
exclusive: []
contracts: []
partial: true
partial_reason: "arena not run: M4, M1 and the Windows lab refused every start (busy); commands in docs/probes/palskills-2026-12.md"
controls: "free: offline unit tests only, no run. 1 claim: none made about kills. 2 event: n/a. 3 hero: n/a. 4 gear: n/a. 5 seeds: registered, none drawn. 6 code: origin/main at branch point. 7 clock: n/a. 8 judge: go test. 9 can fail: tests assert the refusals. 10 rule: owner brief 2026-12-05."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner priority 2026-12-05, implement the research findings for the Paladin: cards kolbotpaladin (2124), kolbotbuffs (2121, Paladin buffs only), hammerspot (1910) wiring. Ideas from Kolbot Attacks/Paladin.js, Precast.js and SoloLeveling (GPL, ideas and numbers only); rules and numbers ours. Done when the offline criteria are ticked; the arena no-regression cells are registered in data/seeds/heldout.d/palskills.json and run when a lab host is free.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 SkillRows profile data: Holy Bolt undead-only filter, Smite no-walk, hold-off from exploding dolls for Blessed Hammer, Holy Shield worn-shield check, buff recast margin per row; tests on Paladin and a second class
- [x] #2 Aura conditions as data: Redemption by mana and corpse count, travel aura (Vigor), Cleansing while poisoned; round trip through the delivery slot
- [x] #3 Hammer stand spots wired into the fight behind a per-row Stand flag (ships off)
- [x] #4 Seeds registered before any run (data/seeds/heldout.d/palskills.json)
- [ ] #5 Arena no-regression: Paladin clvl 16 and 18 Andariel, 8 seeds per arm, A/A at 18, writes after start 0
- [ ] #6 Vengeance driver from none after a Proving Ground row
<!-- AC:END -->

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): not evaluated from the stored Earned logs in this batch (needs a join of backoff/fight.tick/cast lines with monster kind or a death with 0 durability armor, medium effort); stays Verify
