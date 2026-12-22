---
id: TASK-75417
title: 'beltlift: pin how often the belt item is lifted and put back in one chore'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T18:27:00Z'
labels:
  - bot
  - probe
  - lane-hero
dependencies: []
priority: low
ordinal: 69237000
card: "beltlift"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: agent/gapcards
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "none: a recert log read can confirm worn set changed stops repeating"
controls: TODO
owns:
  - "internal/town/beltlift_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
fbrecover review section 5, L4 (V in logs, not traced): the belt item left and returned to slot 8 repeatedly during chores (3 minutes, one hero). Row R-low. If a fix is needed it is a follow-on card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 an offline test against the town fakes counts cursor lifts and put-backs of the belt in one belt chore and fails on more than one lift per slot
- [ ] #2 if the count is above one, the cause (file and line, V) and a proposed fix are in the card result; no behaviour change in this card
- [ ] #3 Live check: none: a recert log read can confirm worn set changed stops repeating (live check)
<!-- AC:END -->
