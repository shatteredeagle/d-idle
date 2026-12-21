---
id: TASK-75263
title: >-
  upfloor: drop the caster minMaxLife 100 floor of the underground_passage road
  (data row)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T06:10:00Z'
updated_date: '2026-12-21T07:27:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69149000
card: "upfloor"
branch: agent/upfloor
lane: next
ship: on
evidence: "go vet; go test on the worker host -count=1 -p 1 ./internal/bot ./internal/admit ./internal/plandata ./internal/reach (bot targeted rerun after fixes ok); named failure: 4 of 4 fire arms (SXA3009, SXA3010, SXA3011, SXA6199): 'refused (route_closed) ... route guard (life 100 needed for the underground_passage road (max life 50..99))', Catacombs-4 trip refused 40 times per arm, 0 Andariel attempts at game age 1400-1950 with gold 800-2900 and potions 4-9"
verified: U
result: "merged, not verified live. The caster minMaxLife key of underground_passage is removed (schema: missing key = no floor, admit.go min>0), so casters at max life 50 with clvl 8 and the kit pass; level, kit and melee 180 floors unchanged. The live Andariel-attempt check on the fire arms is open for lane-lab."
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
Named failure: all 4 fire arms refuse the Catacombs-4 trip 40 times each on the underground_passage caster life floor 100 (SoloLeveling Sorceress has 50 life at clvl 11, 99 at clvl 16). Change: remove the caster key of minMaxLife in internal/plandata/admission.json (the schema treats a missing key as no floor, admit.go: min>0), keep the level and kit floors and the melee floor 180. Data row, NO new knob. Metric: fire arms making an Andariel attempt per game age; before: 0 of 4 at age 1400-1950. Removal/review: re-evaluate after the treatment arm (same fire row, same pin, seeds 3009/3010 first; owner lab), 14 days after merge.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Test, two casters (Sorceress, Necromancer) and a melee: a caster at max life 50 and clvl 8 with kit passes underground_passage (admit.MayEnter and earlyRouteCheck agree), the melee floor 180 still refuses max life 100, unknown class errors naming it
- [x] #2 Goldens pinning the admission row updated minimally (act2floors_test, reach known_flags and pre-fix test) and listed in owns
- [x] #3 go vet, go test of internal/plandata admit reach bot, tools/preflight-local.sh and the GOOS=windows vet clean
- [ ] #4 LIVE (lane-lab, leave unticked): the fire arms make an Andariel attempt (treatment vs the existing A arms)
<!-- AC:END -->
