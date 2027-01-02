---
id: TASK-76389
title: 'stagedfix2: review items 5-6 on stagedladder/chickenpct (Staged() vs Behaviour 0, global chicken line readers, two +10 thresholds, stance ordering, stale texts, hellChickenFloor, config_hash)'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-02T01:03:00Z'
labels:
  - bot
  - bug
  - lane-hero
dependencies: []
priority: high
ordinal: 69606000
card: "stagedfix2"
serves: "evidence"
no_milestone: "review follow-up epic-decisiontree items 5-6"
branch: agent/stagedfix2
lane: next
epic: epic-decisiontree
verified: U
owns:
  - "internal/combat/fighter.go"
  - "internal/combat/fight.go"
  - "internal/combat/castguard.go"
  - "internal/combat/hard.go"
  - "internal/combat/hell.go"
  - "internal/combat/safety.go"
  - "internal/combat/stagedfix2_test.go"
  - "internal/decide/policy_chores.json"
  - "internal/env/tuning_combat.go"
  - "data/bandhealth.json"
  - "GLOSSARY.md"
  - "docs/stagedfix2.md"
  - "release/gates.json"
  - "internal/watch/testdata/policysheet/preview-paladin.json"
  - "internal/loadout/survival_test.go"
  - "internal/bot/chickenprior_test.go"
  - "tools/provingground/golden/setup-played.tsv"
  - "tools/provingground/golden/setup-banked.tsv"
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/corpse.json"
  - "internal/combat/bandhealth.json"
  - "internal/combat/sim_test.go"
  - "internal/resource/hell.go"
  - "internal/resource/hell_test.go"
  - "internal/resource/policy_test.go"
  - "internal/resource/beltplan_test.go"
  - "internal/decide/parity_oracle_test.go"
  - "docs/chickenpct.md"
  - "backlog/tasks/task-76300 - chickenpct-chicken-threshold-follows-SoloLeveling-owner-Q15-as-class-profile-data.md"
  - "docs/knobs.md"
  - "internal/combat/chickenpct_test.go"
  - "internal/combat/bandhealth_test.go"
  - "internal/combat/castguard_test.go"
  - "internal/combat/crowd_test.go"
  - "internal/combat/packdrink_test.go"
  - "internal/combat/pure_test.go"
  - "internal/combat/safety_test.go"
  - "internal/combat/softleave_test.go"
result: "Carries agent/chickenpct (TASK-76300). D2-2 Staged() now honors boss.behaviour (one stagedTune helper applies the row line and the hardcore max); D2-3 CastExposed reads stagedTune, fight.go and hard.go no longer read the chicken line; D6-4 the two thresholds read DrinkRejuvPct (40; Hell antidote back at 40, reaction sleep 35 to 40), pinned by TestLifeThresholdsFollowTheRejuvLine; D6-3 stance ordering DOCUMENTED not retuned (docs/stagedfix2.md), stale texts fixed (policy Balanced says, bandhealth note; GLOSSARY already current); resource.HellTuning Hell floor 25 removed so one Hell line exists; chickenpct left resource/decide/combat tests red, fixed by pinning 25/30 in test tunings (resource TestAbortFight/TestTripBudget, decide parity oracle) and life 60 in TestDeadIsReported. Counts: knobs 0/0 (chickenPct/chickenHellPct defaults 25/30 to 10 came with chickenpct), decision paths -1 (Hell floor), override rows unchanged, no new literals; 3 redundant chickenPct 10 arm pins deleted (corpse.json, levelfresh.json x2) so the decision-budget ratchet holds (decisionbudget --strict ok: K 552, D 2233, L 562). config_hash 65ee39f6e4e7 to 597b54dc936f. Offline, merged not verified live; whole-repo tests not run here. BEHAVIOUR CHANGE (not a constants removal): the reaction sleep in fight.go (a survival action waits ReactionMs only while life is above the threshold) had threshold 35 and now reads t.DrinkRejuvPct = 40; the fixed 35/40 constants were removed to pass the decision-budget ratchet, the Hell antidote threshold stays 40; att5 is judged with it. The chickenPct 10 arm pins removed from the corpse.json and levelfresh.json knob maps leave those scenarios unchanged because 10 is now the default; verified by: U, not yet run by lab (only go test ./internal/scenario and the setup golden are green, which is not a lab run). Decision budget after: K 552, D 2233, L 562 (--strict ok). Merge-gate fixes (#4844): TestChickenPriorDefaultsUnchanged now pins the softcore default 10 (SoloLeveling LifeChicken softcore 10, libs/config/<Class>.SoloLeveling.js:95-98, ToolsThread.js:698); TestSurvivalValuesMonotonicEveryClass: the leave slider stops are [45 35 10 20-22 15] since the default 10 is the knob floor, a KNOWN INVERSION (Aggressive and the late end sit above the usual point, the stance problem D6-3): the test now holds only the first three stops monotone for combat.chickenPct (smaller option than lowering the knob floor to 5 and retuning the 14 Aggressive rows 20-22 to about 8, which would change stance behaviour and config_hash); in the Loadout UI the Leaving-the-game slider still reads late = leaves at 20-22, earlier than usual, until the owner retunes; policy preview golden regenerated, diff only the 25 to 10 text and delta (2 to 4 fights). PLAIN STATEMENT (owner 2027-01-04 as relayed by the coordinator: B stays here, A is follow-up card TASK-76396 sliderfloor): the first three leave-slider stops are ordered (45 35 10); the late end (20-22 / 15) reads EARLIER than the usual stop (10) with the new default; TestSurvivalValuesMonotonicEveryClass asserts only the first three stops (weakened on purpose); the retune is TASK-76396."
evidence: "go test -count=1 -short ./internal/combat ./internal/resource ./internal/decide ./internal/boss ./internal/env; go run ./cmd/effcfg --app --check"
exclusive: []
contracts: []
updated_date: '2027-01-02 02:58'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Review ~/.cache/tick/review-stagedladder-2027-01-03.md items 5-6. chickenpct TASK-76300 (agent/chickenpct 7dfc0ed4d1) is NOT merged yet: it moves combat.chickenPct/chickenHellPct 25/30 to 10 in tuning_combat.go; this branch should carry it (rebase or fold) together with the fixes. Knob freeze: no new knob, net deletion or zero, before/after counts.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 D2-2 Staged() true while Behaviour 0 ignores the row line: make Staged() honor it or document; D2-3 fight.go:308, castguard.go:175, hard.go:101 still read the global chicken line: route through the staged tune or document
- [x] #2 D6-4 the two +10 thresholds (reaction-sleep 35 to 20, Hell antidote 40 to 20) moved by chickenpct: pin with a test or a fixed value, no new knob
- [x] #3 chickenpct D6-3: stance ordering in policy_chores.json retuned relative to the new default 10 or the layering documented; stale texts fixed (policy says, GLOSSARY.md:245, bandhealth.json 25/30); hell.go hellChickenFloor 25 vs safety.go 10 reconciled; config_hash bumped last (effcfg --app --check)
<!-- AC:END -->
