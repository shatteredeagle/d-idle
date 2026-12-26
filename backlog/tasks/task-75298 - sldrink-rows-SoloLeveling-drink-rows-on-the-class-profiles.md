---
id: TASK-75298
title: 'sldrink-rows: SoloLeveling drink rows on the class profiles'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-21T18:09:00Z'
updated_date: '2026-12-21T21:48:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69171000
card: "sldrink-rows"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/sldrinkrows
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
verified: offline
result: "Paladin rows pending the replication arm (D4): all 5 Paladin profiles keep 55/25, pinned by TestPaladinDrinkLinesPinned. 24 profiles got the SoloLeveling softcore drink row (life 75, mana 55; Sorceress fire/cold/blizzard/meteor/nova mana 65; lightning rows untouched; rejuv stays 40, chicken stays 25 and 30 Hell: DrinkRule has no chicken field and the 25 vs 10 pair is not shown consistent, see description of the safety order: portalEarly 40, chicken 25, drink 75). Golden regenerated (every fighter/guard/fighter-resource life 55 to 75, mana 25 to 55 or 65; knob-path rows unchanged until sldrink-one-bot 75297 reads ResolveDrink). 8 combat tests that assumed the 55 line adjusted. Config hash edf2daca12 unchanged. Merged, not verified live."
live_check: "lane-lab: one arm group (profile rows on vs off, same pin and seeds); deaths per arm first."
owns:
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/testdata/drinksource.golden.txt"
  - "internal/combat/drinkrule_test.go"
  - "internal/combat/cause_test.go"
  - "internal/combat/dangerwire_test.go"
  - "internal/combat/fightwire_test.go"
  - "internal/combat/fightend_test.go"
  - "internal/combat/ladder_t0_test.go"
  - "internal/combat/packfight_test.go"
  - "internal/combat/pinned_test.go"
  - "internal/combat/sim_test.go"
exclusive: []
contracts: []
evidence: go test -p 1 ./internal/combat ./internal/resource; D2LOD_WRITE_GOLDEN=1 go test ./internal/combat -run DrinkSource; go run ./cmd/effcfg --app (hash unchanged); GOOS=windows go vet
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 6; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: SoloLeveling drinks life at 75 and mana at 55 (Sorceress 65), rejuvenation 40 to 50 (`Paladin.SoloLeveling.js:102-104`, `Sorceress.SoloLeveling.js` UseHP 75 UseMP 65; PAL C1/C3, BARB 4, AMA 3, ASS 5, DRU 2, NEC 3). Ours: no `drink` row on any Paladin, Barbarian, Amazon, Assassin, Druid or Necromancer profile, so every consumer reads 55/25 (`tuning_combat.go:134`); the Sorceress `fire` profile has none either. Add per-profile rows (values differ per class, synthesis conflict 8); rejuvenation stays 40. sorcexp cell C: fire plus drink knobs bought heal potions at 1.2 to 5.4 per vh, so the drink row is not a proven cost lever (U whether it moves kills).

Metric: potions per game hour, share of fights ending under 40 percent life, deaths per game hour; arm vs same pin. The chicken (10 vs 25) and portal (35 vs 40) lines are NOT touched.

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Behaviour change: the test runs against two builds (the default Sorceress and one other class), per AGENTS.md build flexibility; builds are data (profile or class rows), no class check in Go.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Done when: the change merged with its test, metric read on the next arm group; the card is filed only, work not started.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The change is made as described in the description (data row or code, no new knob) and its test passes for two builds
- [ ] #2 Live check (lane-lab): next arm group (profile rows on vs off, same pin and seeds): deaths per arm not above control; potions bought per game hour read beside it.
<!-- AC:END -->
