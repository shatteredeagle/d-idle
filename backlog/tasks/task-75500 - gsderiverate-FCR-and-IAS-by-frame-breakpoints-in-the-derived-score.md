---
id: TASK-75500
title: 'gsderiverate: FCR and IAS by frame breakpoints in the derived score'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T05:49:00Z'
updated_date: '2026-12-23T12:03:00Z'
labels:
  - bot
  - feature
  - lane-hero
milestone: m-14
dependencies:
  - TASK-75499
priority: medium
ordinal: 69277000
card: "gsderiverate"
branch: agent/gsderiverate
result: 'merged, not verified live; agreement of the derived FCR/IAS terms vs SoloLeveling 95.6% over 31 shipped builds (1611 of 1685 decisive pairs); per build 83.9% (necromancer_poison) to 98.2%; below 90%: necromancer_poison 83.9, druid_start 89.3, druid_elemental 89.3, sorceress_start 89.3; barbarian_singer not derivable (no damage skill with a rate, errors naming it); default Score unchanged; config hash 91c76e41246d unchanged'
lane: next
verified: U
evidence: 'nice -n 19 go test -p 1 ./internal/gearscore/... ok; go vet and GOOS=windows go vet ./internal/gearscore ok; go test -p 1 -run RatesAgreement -v ./internal/gearscore (95.6 percent); effcfg --app --check hash 91c76e41246d unchanged'
owns:
  - "internal/gearscore/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
OWNER DECISION 2026-12-23 (popup): derived gear scores must MATCH SoloLeveling first (target ~90% agreement per shipped sololeveling_* build on a fixed item-pair corpus), and may diverge only where earned runs show ours does better. Why: replace the constants FCR 5, IAS 0.5 and 4 and the Assassin override by CastTicks and AttackTicks before and after (worth zero between breakpoints, a step at one), study section 3. Size S.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 FCR and IAS worth comes from the frame data of the main attack, no per-class constant; two builds of different classes tested
- [x] #2 Agreement against the gscorpus corpus reported per build; each disagreement filed as ours right, SoloLeveling right or unknown
<!-- AC:END -->

## Result

Code: `internal/gearscore/derive_rates.go` (RateModel, RatePlan, DerivedRateWeights, RateWeights.Value, ScoreWithRates, ScoreDerived), tests `derive_rates_test.go` (Sorceress and Paladin builds, plus all other classes in the report). The worth of FCR or IAS is RateUnit x (ticks before / ticks after - 1) on the build's main attack from the game cast and attack rate tables and frame counts; only the stat that shortens that attack counts. RateUnit 550 is a calibration (U). Agreement per build: `go test -p 1 -run RatesAgreement -v ./internal/gearscore`.

Per-pair disagreements (every build of the listed set; all filed):
- `res-fire-near-cap-normal`, `res-negative` (all builds, 2 pairs each, not a rate term; also in the default arm): difficulty-aware resist cap and counting negative resist as a loss vs SoloLeveling's flat 175 cap. Ours right (U, documented departure in SOURCES.md, no earned run yet).
- `caster/ring-fcr-vs-life`, `amu-fcr-vs-mf`, `head-fcr-vs-def`, `glove-fcr-vs-ias` on sorceress_start (Blizzard, 45 delay frames), druid_start and druid_elemental (Eruption, 50 delay frames): the main attack is bound by its own delay, FCR saves no tick. Ours right (V on the delay in skilldamage.json; U that Blizzard and Eruption are the played attack).
- necromancer_poison (`caster/ring-fcr-vs-life`, `amu-fcr-vs-mf`, `head-fcr-vs-def`, `glove-fcr-vs-ias`, `glove-ias-vs-fcr`, `ring-leech-ias-vs-fcr`, `amu-leech-vs-mf`): main attack Poison Dagger is a weapon skill (attack rate), so IAS counts and FCR does not; SoloLeveling follows the caster flag. Ours right (V on rate_kind, U on the dagger being the played attack).
- assassin_* (`ring-leech-ias-vs-fcr`, `amu-leech-vs-mf`): SoloLeveling's Assassin IAS 4 per point; the trap attack (S2) needs 18 IAS for its first tick, so +10 is worth 0. Ours right (V table, U weapon class and that trap animations use the attack rate).
Unknown: nothing left unfiled.

Not derived: the weapon class, weapon speed modifier and worn rate of other slots come from the caller (tests: U guess by build name); the main attack comes from the caller.
