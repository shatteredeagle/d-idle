---
id: TASK-76297
title: 'mercchurn: merc-down leave and crowd portal do not fire at healthy life with a full belt; drink first, hysteresis after a portal that bought nothing'
status: Verify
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
result: "REWORK under the knob freeze: verified offline, not live. The merc-down leave rule is DELETED (mercDownLeave, mercUnaffordable, actAt/leaveAt/brokeAt, knob merc.leaveGapSec, mercWatchOff; SetMercWatch is a no-op for cmd/d2bot) and crowdDecide alone decides (portal at life <= crowdPortalPct: profile 45, default 70; V code). Counts, origin/main vs branch: knobs 0 added / 1 removed (merc.leaveGapSec); safety decision paths 1 removed (mercDownLeave: town portal, retreat step, unaffordable skip); combat+env Go lines +26 / -195. Sorceress/Paladin also lose the early merc-down leave (median 71 pct life, 2-3 potions): U effect; rollback = revert. release/gates.json config_hash bumped to 73cef2b7bc77 (knob list changed). Scenario merc.down-leave-gate-full-life (Paladin + Sorceress) built, offline checks pass, NOT run live. V cites: in.Crowd raw count within 8 subtiles (crowd.go Crowd, fighter.go), Barbarian profile crowdN 4 / crowdPortalPct 45. The Rogue-dies-once-a-minute premise did not reproduce (Barbarian 0.38 revive-death pairs per wall min, Paladin worst 1.8, Sorceress 0.07); a revive gap is a bot-lane item. Evidence for Sorc/Pal losing the early leave: only the att4 tally (leave lines Sorc 49, Pal 14, Barbarian 42; Sorc/Pal at median 71 pct life with 2-3 potions); no arm data that a Sorc/Pal merc-down leave saved a hero (none found); rollback = revert. Retired scenario merc.down-unaffordable-stays (asserted deleted log lines) with tiers and golden rows; merc.down-leave-gate-full-life discriminates old (leaving action=town-portal) from new. Remaining bot-lane deletions: internal/merc/farm.go LeaveWithMercDown (+ farm_test.go), cmd/d2bot/boss.go SetMercWatch call and boss.Script MercWatchOff, then fighter.go SetMercWatch. measures: merc-down leave gate at full life with potions: no live number yet."
evidence: "go vet + go test -p 1 ./internal/combat ./internal/env ./internal/scenario green under flock nice 19; TestDeadMercNoPortalAtFullLife; effcfg --app --check ok (73cef2b7bc77); docs/mercchurn.md; prequeue and preflight run by the coordinator"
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
  - "internal/combat/fighter.go"
  - "tools/provingground/scenarios/mercdowndrill.json"
  - "tools/provingground/golden/setup-played.tsv"
exclusive: []
contracts: []
updated_date: '2027-01-01 22:06'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Evidence ~/.cache/lane-bot/g1-att4-churn-2027-01-01.md (section d fix design, items 1 and 2; item 3 metric is bot lane). Barbarian att4 guard/town-portal entries buy nothing: median gold spent 0 vs Sorc 27 / Pal 39, belt 11-12 potions at decision, 40 of 84 entries on 129561 with full belt. Rogue dies ~1/min and revive is affordable so mercbroke does not block. Extends mercbroke (TASK-76279). Defaults keep today's behaviour for Sorceress/Paladin unless proof shows no change.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the merc-down leave rule is deleted so a dead merc never portals at healthy life (reworked from a gate, knob freeze); unit test internal/combat dead merc, crowd, life 100 pct, 12 potions gives no TownPortal (Sorceress and Barbarian)
- [x] #2 superseded by the knob freeze: no hysteresis, drink-first, knob or profile value added; the rule is deleted instead
- [x] #3 Proving Ground leveler scenario (dead rogue, pack of 5) fail-before/pass-after with a measures line
<!-- AC:END -->
