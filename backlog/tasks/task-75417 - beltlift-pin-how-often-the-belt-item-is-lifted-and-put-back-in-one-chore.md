---
id: TASK-75417
title: 'beltlift: pin how often the belt item is lifted and put back in one chore'
status: In Progress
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
branch: agent/beltlift
lane: next
verify: live
verified: U
result: "merged, not verified live. Sim (BeltSlotLifts, Sorceress and Paladin): one FillBelt chore lifts the worn belt once and puts it back once (2 clicks on the belt rectangle); the test fails above 2. Count is not above one, so no fix here. Cross-chore, V in the sim: a second FillBelt on the same Town lifts it again (2 more clicks), because the grade-swap loop in beltUpgradeWanted (internal/town/beltrepair.go:270) has no t.pulled guard (only the ORDER loop at :276 has it); on d2d (cannotLiftBeltPotion) the swap is skipped, so the live repeats are more likely the repair path (beltToPack, :163) retried per chore. Proposed follow-on: mark a lift that lifted the worn belt in t.pulled/a per-visit flag and skip that unit next chore."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "none: a recert log read can confirm worn set changed stops repeating"
controls: TODO
owns:
  - "internal/town/beltlift_test.go"
evidence: "go test -p 1 -count=1 -run TestBeltChoreLiftsTheWornBeltOnce -v ./internal/town (2 clicks per chore, both classes); go test -p 1 ./internal/town ok"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
fbrecover review section 5, L4 (V in logs, not traced): the belt item left and returned to slot 8 repeatedly during chores (3 minutes, one hero). Row R-low. If a fix is needed it is a follow-on card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 an offline test against the town fakes counts cursor lifts and put-backs of the belt in one belt chore and fails on more than one lift per slot
- [x] #2 if the count is above one, the cause (file and line, V) and a proposed fix are in the card result; no behaviour change in this card
- [ ] #3 Live check: none: a recert log read can confirm worn set changed stops repeating (live check)
<!-- AC:END -->
