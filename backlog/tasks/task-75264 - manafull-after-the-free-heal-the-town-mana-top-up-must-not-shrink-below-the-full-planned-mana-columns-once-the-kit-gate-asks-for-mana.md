---
id: TASK-75264
title: >-
  manafull: after the free heal the town mana top-up must not shrink below the
  full planned mana columns once the kit gate asks for mana
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T07:03:00Z'
updated_date: '2026-12-21T07:40:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
milestone: m-14
dependencies: []
priority: high
ordinal: 69149000
card: "manafull"
branch: agent/manafull
lane: next
ship: on
result: "merged, not verified live. Smallest change: one condition in shop.go (skip the free-heal mana shrink from resource.kitGateLevel for a mana-need-2 build, the chores.go mana-trip test); below the level the akaraheal gold economy is unchanged, Barbarian and Paladin unchanged (test). Build-specific: mana need comes from resource.ManaNeedFor. FALLBACK if the metric does not move (not this card): count pack mana potions in the kit read like healing (kitgate.go kitRead). Expect only a partial effect."
evidence: "SXA3009: 100 kitgate-trip cycles, 387 Minor Mana Potions bought vs 454 drunk, 'shop: potion plan' wantMP 2 at slots 8 (two mana columns hold 4), beltMP 2 after the visit; kitgate-trip lines whole log SXA3010 144, SXA3011 48, SXA6199 55; 0 Andariel attempts at game age 2300+"
verified: U
owns:
  - "internal/town/shop.go"
  - "internal/town/akaraheal_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Lever freeze (owner 2026-12-20). Named failure: after the free Akara heal the shop shrinks the mana top-up to resource.mpFirst (2), so a mana-need-2 caster leaves town with 2 of 4 belt mana, drinks about 4.5 on the walk to Catacombs 4 and the boss kit gate (belt mana only, resource.kitMinMP) reads 0 at the door. Metric: fire arms making an Andariel attempt per game age; reading before 0 of 4 at age 2300+. Expect only a PARTIAL effect (the walk drains about 4.5 per cycle, the belt holds 4). No new knob; review 14 days after merge; the treatment arm is lane-lab's after upfloor. Fix: skip the heal shrink from resource.kitGateLevel for a mana-need-2 build (the same test as chores.go mana trip). Smallest change: one condition in shop.go, reusing the existing level knob; below the level the akaraheal early gold economy is untouched. FALLBACK if it does not move the metric (NOT part of this card): count pack mana potions in the kit read like healing (kitgate.go kitRead). Prior art V: SoloLeveling TownOverrides.js buyPotions fills each belt column to its full count.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Sorceress (mana need 2) at clvl >= resource.kitGateLevel with a free heal that refills mana buys up to the full planned mana columns; below the kit level it still shrinks to resource.mpFirst; Barbarian and Paladin unchanged (test TestHealFirstShrinksManaTopUp)
- [x] #2 go vet and go test -count=1 -p 1 for internal/town internal/resource internal/bot pass; GOOS=windows vet line; tools/preflight-local.sh clean
- [ ] #3 LIVE (lane-lab): treatment arm after upfloor: fire arms making an Andariel attempt per game age rises from 0 of 4 at age 2300+
<!-- AC:END -->
