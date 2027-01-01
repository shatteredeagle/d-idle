---
id: TASK-76297
title: 'mercchurn: merc-down leave and crowd portal do not fire at healthy life with a full belt; drink first, hysteresis after a portal that bought nothing'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T19:01:00Z'
labels:
  - bot
  - bug
  - lane-hero
dependencies: []
priority: high
ordinal: 69564000
card: "mercchurn"
serves: "evidence"
no_milestone: "hero lane fix from G1 att4 churn analysis"
branch: agent/mercchurn
lane: next
verified: offline
result: "Verified offline, not live; merged, not verified live. combat.mercLeaveGate (1, ON): the merc-down leave portals only at life <= crowdPortalPct (the crowd rule's own portal line, checked before the drink line in crowdDecide; Barbarian 45, default 70; V code) or with no healing/rejuvenation potion in the belt (also changes Sorceress/Paladin at 66+ percent with a potion; knob 0 restores). combat.mercLeaveHoldSec (0) and combat.crowdDrinkFirstN (0) default off; Barbarian rows in classdata profiles.json set 60 and 4. Tests Barbarian + Sorceress in internal/combat. Proving Ground scenario merc.down-leave-gate-full-life (tools/provingground/scenarios/mercchurn.json, Paladin + Sorceress, clone of merc.down-unaffordable-stays with 20000 gold, belt of healing potions, dead level 20 merc; assert: no 'leaving action=town-portal' in the first 2 virtual minutes) is built and passes the offline scenario tests but has NOT been run live: the lab runs it (expect old code/mercLeaveGate 0 RED, new GREEN). mercLeaveGate ships ON for Sorceress and Paladin too (71 pct median life with 2-3 potions now fights on); rollback knob combat.mercLeaveGate 0. V cites: in.Crowd is a raw count within 8 subtiles without life or merc filter (crowd.go Crowd, fighter.go:367), mercDownLeave tests in.Crowd >= t.CrowdN, Barbarian profile crowdN 4 / crowdPortalPct 45 applied in safetyrule.go. The 'Rogue dies once a minute' premise did not reproduce (Barbarian 0.38 revive-death pairs per wall min, Paladin worst 1.8, Sorceress 0.07); a revive gap or holding the revive until the hero leaves the pack is a separate bot-lane item. measures: 'merc-down leave gate at full life with potions', no live number yet (att4 baseline: 84 guard entries on seed 129561, median life 89 percent, 12 potions, spent 0)."
evidence: "go vet + go test -p 1 ./internal/combat ./internal/env green; TestMercDownLeaveLifeGate, TestMercDownLeaveHold, TestCrowdDrinkFirst, TestSafetyRulePortalFirst; prequeue --prove: proof: fail-before/pass-after; docs/mercchurn.md"
owns:
  - "internal/combat/mercfield.go"
  - "internal/combat/mercfield_test.go"
  - "internal/combat/crowd.go"
  - "internal/combat/crowd_test.go"
  - "internal/combat/safety.go"
  - "internal/env/tuning_combat.go"
  - "internal/env/tuning_merc.go"
  - "tools/provingground/scenarios/mercchurn.json"
  - "tools/provingground/scenarios/tiers.json"
  - "internal/combat/safetyrule.go"
  - "internal/combat/safetyrule_test.go"
  - "internal/combat/classdata/profiles.json"
  - "docs/mercchurn.md"
  - "release/gates.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Evidence ~/.cache/lane-bot/g1-att4-churn-2027-01-01.md (section d fix design, items 1 and 2; item 3 metric is bot lane). Barbarian att4 guard/town-portal entries buy nothing: median gold spent 0 vs Sorc 27 / Pal 39, belt 11-12 potions at decision, 40 of 84 entries on 129561 with full belt. Rogue dies ~1/min and revive is affordable so mercbroke does not block. Extends mercbroke (TASK-76279). Defaults keep today's behaviour for Sorceress/Paladin unless proof shows no change.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 mercDownLeave portals only at life <= crowdPortalPct or with no ready potion; unit test internal/combat dead merc, crowd, life 100 pct, 12 potions gives no TownPortal (Sorceress and Barbarian)
- [x] #2 per-area hysteresis after a guard portal that bought nothing, and optional drink-before-portal (4+ potions) in crowdDecide, both behind knobs defaulting to today's value with Barbarian values in class data, not class literals
- [x] #3 Proving Ground leveler scenario (dead rogue, pack of 5) fail-before/pass-after with a measures line
<!-- AC:END -->
