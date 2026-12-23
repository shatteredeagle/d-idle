---
id: TASK-75544
title: >-
  amazonbowup: the sololeveling Amazon upgrades her bow before the first boss
  run
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-23T12:59:00Z'
updated_date: '2026-12-23T14:02:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69297000
card: "amazonbowup"
no_milestone: "follow-up cards of the amazonboss2 study (TASK-75542)"
branch: agent/amazonbowup
lane: next
verify: live
verified: U
result: "merged, not verified live; live check: earned Amazon rerun logs a weapon upgrade. Cause: nothing replaced a worn launcher (leveler score.go:500, town rebuy.go foundGear skipped filled weapon slot); fix: town upgrades a worn bow to a better same-family bow, loot keeps it; config_hash 91c76e41246d unchanged; bot half optional, see docs/probes/amazonbowup-cause-2026-12-23.md"
evidence: "go test -short -p 1 ./internal/town ./internal/loot (CI-equivalent and normal), go vet and GOOS=windows go vet, effcfg --app --check 91c76e41246d"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Amazon run shows zone entry dmg above 1-4 before the first board run"
started: 2026-12-23
owns:
  - "internal/town/rebuy.go"
  - "internal/town/amazonbowup_test.go"
  - "internal/loot/loot.go"
  - "internal/loot/wear.go"
  - "internal/loot/loot_test.go"
  - "docs/probes/amazonbowup-cause-2026-12-23.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/amazonboss2-cause-2026-12-23.md finding 1 (Short Bow dmg 1-4 from clvl 3 to 19, Andariel at 88-100 percent in 28 of 34 runs). Study first: why no weapon upgrade in 15 clvl (gear rebuy only naked or under gearDecisions policy, weapon slot scoring, vendor stock). Owner decision: emulate SoloLeveling, so check SL launcher and bow tiers and put them in build data, no skill ids in code. Owns is a first guess: the worker may re-scope with the coordinator (hero lane). Done when: offline test on Amazon plus a second class; hash effect stated.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 doc or card note says why the bow was never replaced (file:line) and which SoloLeveling bow tier applies
- [x] #2 fix with tests on Amazon and one other class; config_hash effect stated
- [ ] #3 Live check: an earned Amazon run shows zone entry dmg above 1-4 before the first board run (live check)
<!-- AC:END -->
