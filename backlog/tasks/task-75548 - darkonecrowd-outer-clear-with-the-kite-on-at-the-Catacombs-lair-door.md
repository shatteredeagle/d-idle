---
id: TASK-75548
title: 'darkonecrowd: outer clear with the kite on at the Catacombs lair door'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-23T13:01:00Z'
updated_date: '2026-12-23T16:00:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies:
  - TASK-75543
priority: medium
ordinal: 69301000
card: "darkonecrowd"
no_milestone: "follow-up cards of the amazonboss2 study (TASK-75542)"
branch: agent/darkonecrowd
lane: next
verify: live
verified: U
result: "merged, not verified live. No row value changed: kite is already on (Kite empty), outer clear and holdRings already run, the crowd line equals the row line (45, does nothing, V study 4.1) and no number in the study supports a better one (deaths also happened under 60/70, U for any other). Added internal/boss/darkonecrowd_test.go pinning the Amazon crowd fields and the unchanged Sorceress row. config_hash 91c76e41246d before and after."
evidence: "go vet ./internal/boss; go test -p 1 ./internal/boss; nice -n 19 go run ./cmd/effcfg --app (hash unchanged)"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Amazon arm has fewer Catacombs 4 door deaths than the 9 of seed 6212"
started: 2026-12-23
owns:
  - "internal/boss/encounters.json"
  - "internal/boss/darkonecrowd_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/amazonboss2-cause-2026-12-23.md finding 4 (9 of 15 deaths at board-run ends in Catacombs 4, Dark One 7). Crowd fields in the Amazon row; tested against two classes. Same file as amazonrowline: do after it, alone if the hash moves.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Amazon row crowd fields examined against the study; no value change (no evidence for a better number), pinned by a test on two classes
- [x] #2 config_hash effect stated
- [ ] #3 Live check: an earned Amazon arm has fewer Catacombs 4 door deaths than the 9 of seed 6212 (live check)
<!-- AC:END -->
