---
id: TASK-75520
title: >-
  tapcap: the Andariel tapper stops asking after 40 Stops parked for transient
  reasons (cmd/d2scenario/tap.go tapStopHardMax)
status: Done
assignee:
  - live-agent
created_date: '2026-12-23T07:18:00Z'
updated_date: '2026-12-23T08:32:00Z'
labels:
  - bot
  - bug
  - lane-lab
dependencies: []
priority: medium
ordinal: 69285000
card: "tapcap"
no_milestone: "lab tooling bug found by the sorcdoor1 study of an earned run"
branch: agent/tapcap2
lane: next
verified: U
result: "merged, not verified live: tapStopHardMax (40) now counts Stops per hero level (hardBase reset when the level rises at the cap); at an unchanged level the cap still bounds the loop, a wait never lifts it. Chosen as the simplest rule: the tapper cannot tell a transient park from the board why-text reliably, and a level change is the existing readiness signal. Test TestTapperHardCapIsCountedPerHeroLevel (red before). No scenario or config hash change."
evidence: "go test -p 1 ./cmd/d2scenario (new test red on pre-fix code), go vet and GOOS=windows go vet, tools/preflight-local.sh"
owns:
  - "cmd/d2scenario/tap.go"
  - "cmd/d2scenario/tap_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: in the Sorceress ND6110 run (tip 1c2f70fda2, never reached Andariel in 4000 game minutes) the Andariel tapper tapped Start 40 times; each was parked within seconds on the caster life-100 floor and counted as a Stop, so it hit the hard cap tapStopHardMax = 40 (cmd/d2scenario/tap.go:77-78) and never asked the bot again. Source: lane-bot study docs/probes/sorcdoor1-cause-2026-12-23.md (read by the coordinator; U here until the worker re-reads the tapper log). Done when: a Stop counts toward the cap only when the chunk parked for a non-transient reason, or the cap is lifted when readiness changes (offline-first, with a test in cmd/d2scenario that fails on the current code: 40 transient parks must not exhaust the budget). Related: TASK-75512 sorcdoor1 (its second criterion), TASK-75518 andyhold (the bot side).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 test: 40 Start taps parked for a transient reason do not exhaust the Stop budget (red on current code)
- [x] #2 a non-transient park still counts and the hard cap still bounds the loop
<!-- AC:END -->

## Note for card TASK-75512 (sorcdoor1; not editable from this branch because ownscheck limits a card branch to its own card)
- gatedoor.go is not the cause of the ND6110 failure (the door lines were symptoms); root cause per lane-bot study docs/probes/sorcdoor1-cause-2026-12-23.md: the caster life-100 floor on the underground_passage road (48% of the run); the floor/table choice is an owner call.
- Its second criterion (seed 6110 reaches an Andariel attempt) needs TASK-75518 andyhold and this card.
