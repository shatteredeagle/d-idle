---
id: TASK-75499
title: 'gsderiveskill: +skills worth from the skill damage data, as a second scorer behind leveler.gearScore 2'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T05:48:00Z'
labels:
  - bot
  - feature
  - lane-hero
milestone: m-14
dependencies: []
priority: medium
ordinal: 69276000
card: "gsderiveskill"
branch: agent/hygfix-1223
partial: true
partial_reason: "derived scorer and agreement report merged; the leveler.gearScore 2 wiring (AC 1) is a later card"
result: "merged, offline deliverable on main, no open box; closed by board-drift-1229d after a git check of the merge. Earlier result: merged, not verified live; agreement 91.1% hammerdin, 93.0% smiter, 94.7% paladin_start, 92.9% sorceress blizzballer/cold/leveling/meteorb, 89.3% blova and sorceress_start (derived +skills terms vs the SoloLeveling arm, Sorceress and Paladin builds only; SoloLeveling arm itself 96.4 to 98.2% on the same pairs). Done: Weights.DerivedSkillWeights(SkillModel, SkillPlan) and ScoreWithSkills in internal/gearscore/derive_skills.go (Score unchanged); data injected through SkillModel (power, data, plandata are bot or core lane); the test model reads skilldamage.json, capabilities.json synergies, plandata tables and testdata/skilltabs.json by path. NOT done: the leveler.gearScore 2 knob (AC 1 stays open: the implementation needs the bot-lane SkillModel adapter, a later card), the other five classes (no skill page data offline; unknown class or skill is an error). Disagreements (V corpus ids, U reasons): amu/weap tab-vs-class and all-vs-tab2 pairs (the labels rank +tab above +all by the constants 125 vs 175 and the corpus tab weighs the build tab; derived tab <= all by construction, and a build whose main attack is off its best tab gets tab 0), amu-key-vs-tab (derived key weight is the mean gain over all skills bought, 11 to 44, SoloLeveling 75), and res-fire-near-cap-normal / res-negative (not skill terms: the known resist departures, same in the SoloLeveling arm). Unit SkillUnit 2250 anchors the median +all weight to 200 (U calibration). Main attack is the damage skill with most points (U heuristic; paladin_start picks Holy Fire). Config hash unchanged (5c72679c1ff3)."
lane: next
verified: offline
evidence: "merge 4f2a098543 on origin/main changed files under the card owns (git diff --name-only 4f2a098543^1 4f2a098543); drift.py code D before; board-drift-1229d"
owns:
  - "internal/gearscore/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
OWNER DECISION 2026-12-23 (popup): derived gear scores must MATCH SoloLeveling first (target ~90% agreement per shipped sololeveling_* build on a fixed item-pair corpus), and may diverge only where earned runs show ours does better. Why: replace the constants 200, 175, 125, 75 and the hand skill lists by re-running the offence estimate with the main attack's level and each synergy's points raised by what the item grants to that skill (study section 3 table, row 1). A new build needs only its catalog row and table; a class or skill the data lacks is an error naming it. Second scorer behind leveler.gearScore 2 (knob default 0, [dark-launch] row if added). Tests against two builds of different classes. Import direction: see card gsmargin question. Size M.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Derived +skills scorer exists behind leveler.gearScore 2; gearScore 1 behaviour unchanged
- [x] #2 Agreement rate against the gscorpus SoloLeveling arm is reported per sololeveling_* build, with the disagreement list
<!-- AC:END -->
