---
id: TASK-75882
title: 'floorsskip: TestFloorsReport skips when d2data.mpq is missing in D2_MPQ_DIR, then drop the gate -skip'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T06:40:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies: []
priority: medium
ordinal: 69402000
card: "floorsskip"
no_milestone: "ci hygiene"
branch: agent/floorsskip
lane: next
verified: U
result: "Card only, not started (filed 2026-12-26 for the bot lane); not verified live, no code changed."
partial: true
partial_reason: "new card, not started: the bot lane implements it"
owns:
  - "internal/power/floors_report_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: internal/power TestFloorsReport (floors_report_test.go) skips only when D2_MPQ_DIR is empty or unset and fails data.Open on any other value, so the merge queue wrapper (ops tools/gate-ci-env.sh, card mergeqtables) has to skip it by name via GOFLAGS -skip. Done when: the test stats D2_MPQ_DIR/d2data.mpq first and skips when absent (the other real-install tests already do), and the ops follow-up (drop the -skip) is named in the result. The test at line 124 also needs D2_FIXTURE=1 and may stay.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 internal/power/floors_report_test.go: TestFloorsReport stats D2_MPQ_DIR/d2data.mpq before data.Open and skips when it is missing (empty, unset or nonexistent dir), like internal/danger and town/sim; go test -short ./internal/power passes with D2_MPQ_DIR unset, empty, nonexistent and set
- [ ] #2 Ops follow-up named in the report: drop -skip=^TestFloorsReport$ from GATE_CI_SNIP in tools/gate-ci-env.sh (ops repo, lane-ops card) once this is on main
<!-- AC:END -->
