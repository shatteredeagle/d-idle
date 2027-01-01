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
verified: U
owns:
  - "internal/combat/mercfield.go"
  - "internal/combat/mercfield_test.go"
  - "internal/combat/crowd.go"
  - "internal/combat/crowd_test.go"
  - "internal/combat/safety.go"
  - "internal/env/tuning_combat.go"
  - "internal/env/tuning_merc.go"
  - "tools/provingground/scenarios/mercchurn.json"
  - "docs/mercchurn.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Evidence ~/.cache/lane-bot/g1-att4-churn-2027-01-01.md (section d fix design, items 1 and 2; item 3 metric is bot lane). Barbarian att4 guard/town-portal entries buy nothing: median gold spent 0 vs Sorc 27 / Pal 39, belt 11-12 potions at decision, 40 of 84 entries on 129561 with full belt. Rogue dies ~1/min and revive is affordable so mercbroke does not block. Extends mercbroke (TASK-76279). Defaults keep today's behaviour for Sorceress/Paladin unless proof shows no change.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 mercDownLeave portals only at life <= crowdDrinkPct or with no ready potion; unit test internal/combat dead merc, crowd, life 100 pct, 12 potions gives no TownPortal (Sorceress and Barbarian)
- [ ] #2 per-area hysteresis after a guard portal that bought nothing, and optional drink-before-portal (4+ potions) in crowdDecide, both behind knobs defaulting to today's value with Barbarian values in class data, not class literals
- [ ] #3 Proving Ground leveler scenario (dead rogue, pack of 5) fail-before/pass-after with a measures line
<!-- AC:END -->
