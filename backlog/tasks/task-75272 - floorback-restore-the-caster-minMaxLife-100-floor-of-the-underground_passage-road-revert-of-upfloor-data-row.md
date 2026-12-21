---
id: TASK-75272
title: >-
  floorback: restore the caster minMaxLife 100 floor of the underground_passage
  road (revert of upfloor, data row)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T08:37:00Z'
updated_date: '2026-12-21T09:38:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69157000
card: "floorback"
branch: agent/floorback
lane: next
ship: on
evidence: "SXF3009 and SXF3010 (upfloor+manafull arms) paused 'too many deaths' at game age 258 and 194 with 11 and 10 deaths (F3009: Cave L1 x2, Dark Wood x5 at maxLife 48-50, Tamoe x2, Barracks x3; F3010: Underground Passage x2 at maxLife 48, Stony Field x4); 0 of 4 control arms paused, controls had 5 deaths at those ages; commands run: go vet and go test -count=1 -p 1 ./internal/bot ./internal/admit ./internal/plandata ./internal/reach on the worker host (all ok), GOOS=windows vet clean"
verified: U
result: "merged, not verified live. The caster minMaxLife 100 key of underground_passage is back (exact pre-upfloor row) with its tests, known_flags and config_hash e328955b7c52 from effcfg --app; upfloor_test.go is removed because the restored tests pin the floor. The fire-arm early-death check (F3009/F3010 not paused before game age 600) is open for lane-lab."
owns:
  - "internal/plandata/admission.json"
  - "internal/plandata/act2floors_test.go"
  - "internal/admit/admit_test.go"
  - "internal/bot/upfloor_test.go"
  - "internal/reach/reach_test.go"
  - "internal/reach/known_flags.txt"
  - "internal/bot/kitplan_test.go"
  - "internal/bot/admission_test.go"
  - "release/gates.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Named failure: SXF3009 and SXF3010 (upfloor + manafull arms) paused 'too many deaths' at game age 258 and 194 with 11 and 10 deaths (F3009: Cave L1 x2, Dark Wood x5 at maxLife 48-50, Tamoe x2, Barracks x3; F3010: Underground Passage x2 at maxLife 48, Stony Field x4); 0 of 4 control arms paused, controls had 5 deaths at those ages. Change: restore exactly the pre-upfloor row (road underground_passage minMaxLife melee 180, caster 100) and the tests pinned to it; revert of upfloor (TASK-75263) data effect only. LEVER FREEZE (owner 2026-12-20): metric 'early deaths per fire arm before game age 600 and arms paused before 600'; before: 2 of 2 F arms paused, 0 of 4 controls; review 14 days after merge. No new knob. CORRECTED PREMISE: upfloor assumed the floor blocked Andariel attempts; A3009 shows the floor was only one blocker: the fire arms hit the kit mana-potion loop and later went broke at the portal guard (gold 2,700 -> 19 in about 50 wall minutes, 519 scrolls bought). U (unverified): the cause of the early deaths is upfloor (2 arms; other commits differ: manafull, shadowout, stallinv, darkrows). Two-build test as for upfloor: Sorceress and Necromancer refused at max life 50 on the road; Paladin melee floor unchanged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Test, two casters (Sorceress, Necromancer) at max life 50 are refused the underground_passage road, pass at 100; Paladin at max life 100 still refused by the melee floor 180
- [x] #2 Pre-upfloor goldens restored (act2floors_test, reach known_flags, TestPreFixSorceressTableNoLongerFailsRoad) and config_hash in release/gates.json from effcfg --app
- [x] #3 go vet, go test of internal/plandata admit reach bot, tools/preflight-local.sh and the GOOS=windows vet clean
- [ ] #4 LIVE (lane-lab, leave unticked): fire arms F3009/F3010 do not pause before game age 600
<!-- AC:END -->
