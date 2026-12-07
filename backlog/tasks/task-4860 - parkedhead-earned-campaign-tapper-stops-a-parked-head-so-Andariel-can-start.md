---
id: TASK-4860
title: 'parkedhead: earned campaign tapper stops a parked head so Andariel can start'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-06T23:00:00Z'
updated_date: '2026-12-06T23:00:00Z'
labels:
  - bot
  - bug
dependencies: []
priority: high
ordinal: 734000
card: "parkedhead"
no_milestone: "harness fix for the slgear earned Andariel rows"
branch: agent/parkedhead
lane: next
verified: U
ship: on
owns:
  - "cmd/d2scenario/tap.go"
  - "cmd/d2scenario/tap_test.go"
  - "internal/scenario/scenario.go"
evidence: "job 20261206-200220-173a4b-f1fcec: tools_of_the_trade/malus parked (gave_up, route guard life 180) at 20:19:58 and held the board for 1.7 h; Andariel read ready+risky with the act gate met over the margin wall but the offer was not startable (parked head holds the board)"
result: "Root cause: not the readiness word. A Blocked active chunk (Tools of the Trade, gave up at 20:19) holds every other row (desk.go offer: startable = !busy), so Andariel ready+risky had no Start button; the campaign tapper never answered a park. Fix: a campaign tapper (comma list or *) taps Stop on a parked chunk of its list, plays the other quests, comes back after tap_retry_min (else 600 virtual s), at most tapRetryMax stops; the why-not line now carries the offer's reason. Product board and gates unchanged (auto-start still safe-only, kit gates strict). Class-agnostic, tests with Paladin- and Sorceress-shaped boards. Offline tested; live verification run in the report."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the fresh earned Paladin runs (level.fresh-andariel-a/-b) never start the Andariel fight although the act gate is met. Done when: a parked quest of the tap list no longer holds the board in a campaign run, and the tapper taps a risky Andariel row.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Campaign tapper taps Stop on a parked chunk of its list and skips it for a while, then plays it again (bounded)
- [x] #2 Tests on two class-shaped boards (Paladin: Smith parked; Sorceress: Countess parked) and the why-not line names what holds a ready row
<!-- AC:END -->
