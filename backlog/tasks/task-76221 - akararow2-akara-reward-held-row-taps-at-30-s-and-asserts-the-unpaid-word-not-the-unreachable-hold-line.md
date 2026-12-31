---
id: TASK-76221
title: 'akararow2: akara-reward-held row taps at 30 s and asserts the unpaid word, not the unreachable hold line'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-31T10:20:00Z'
labels:
  - bot
  - drill
  - lane-bot
dependencies: []
priority: medium
ordinal: 69546000
card: "akararow2"
serves: "infra"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/akararow2
lane: next
verified: U
controls: TODO
result: "data fix, merged not verified live: akara-reward-held taps at 30 s (first board sample is ~15 s after start) and asserts accepted tap + no Akara reward talk + saved word 0x800e; the hold line is dropped because boardStep never runs once reach:13 is met"
partial: true
partial_reason: "data-only; the hold itself (boardAwait on a goal tick) is not proved and needs a live drill with a goal that keeps the board stepping"
evidence: "go run ./cmd/d2scenario validate (453 scenarios ok); setup-golden ok, no regen; logs rerun7 Paladin-11 and Sorceress-3"
owns:
  - "tools/provingground/scenarios/board.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 board.akara-reward-held: tap at 30 s, hold-line assert replaced, validate ok
<!-- AC:END -->
