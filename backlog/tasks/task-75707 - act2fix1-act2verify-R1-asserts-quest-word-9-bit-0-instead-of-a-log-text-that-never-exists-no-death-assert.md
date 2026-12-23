---
id: TASK-75707
title: >-
  act2fix1: act2verify R1 asserts: quest word 9 bit 0 instead of a log text that
  never exists, no death assert
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-23T18:03:00Z'
updated_date: '2026-12-23T18:32:00Z'
labels:
  - bot
  - bug
  - lane-lab
dependencies: []
priority: medium
ordinal: 69343000
card: "act2fix1"
no_milestone: "fix of act2rows1 asserts"
branch: agent/act2fix1
lane: next
verify: live
verified: offline
result: "act2verify r1 rows (3): cleared:radament log_line (text never logged) replaced by quest_bits record 9 set 0x0001 (Atma's thanks = Radament completed; kill alone is 0x2022, covered by boss_killed, kept); the no-death log_line assert removed from the 3 rows (deaths reported, never fail R1; death is inevitable). Seeds, build, budgets unchanged. U: word read at end of run stop_grace_s after the kill, a kill without hand-in reads RED on quest_bits (that is the finding). Merged-not-verified live: needs a rerun"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "Rerun act2v.paladin.r1.from-earned-save on the worker host: boss_killed and quest_bits record 9 bit 0 are judged, deaths do not fail"
started: 2026-12-23
owns:
  - "tools/provingground/scenarios/act2verify.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden"
exclusive: []
contracts: []
evidence: go run ./cmd/d2scenario validate (ok 441 scenarios); nice -n 19 go test -p 1 ./internal/scenario ./cmd/d2scenario ok; d2scenario setup-golden unchanged; effcfg --app --check holds 91c76e41246d
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 cleared:radament log_line replaced by quest_bits record 9 set 0x0001
- [x] #2 no-death assert removed from the three r1 rows
- [x] #3 d2scenario validate and scenario tests pass
- [ ] #4 Live check: Rerun act2v.paladin.r1.from-earned-save on the worker host: boss_killed and quest_bits record 9 bit 0 are judged, deaths do not fail (live check)
<!-- AC:END -->
