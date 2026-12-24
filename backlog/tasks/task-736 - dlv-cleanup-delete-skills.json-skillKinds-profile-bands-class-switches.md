---
id: TASK-736
title: 'dlv-cleanup: delete skills.json, skillKinds, profile bands, class switches'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-11-21T04:45:00Z'
updated_date: '2026-12-24T18:29:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-17
dependencies:
  - TASK-723
  - TASK-727
  - TASK-730
  - TASK-731
  - TASK-732
parent_task_id: TASK-1331
priority: medium
ordinal: 357000
card: "dlv-cleanup"
owns:
  - "internal/combat/"
  - "internal/power/"
  - "tools/ci/"
exclusive: []
contracts: []
lane: parked
lane_note: "owner 2026-12-24: parked in the grooming pass, never started; reopen by restoring status"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Design: docs/design/fable-review-2026-11-21/combat-engine-d-cards.md (user-approved 2026-11-21, all Q1-Q11 as recommended). Delete skills.json, skillKinds, profile bands, layouts, classOptions, Sorceress default helpers; CI literal check at zero for internal/combat.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Every driver knob at 2 for the agreed number of green nightly runs
- [ ] #2 CI literal check at zero
- [ ] #3 Two builds tested (Paladin + Sorceress), no class or skill literal added, literal count reported in result (may only fall)
- [ ] #4 Knob combat.delivery.<driver> 0/1/2 where a driver ships; rollback is the knob
- [ ] #5 go test -race -count=20 on touched packages; tools/ci/check.sh, contracts/backlog checks and leakcheck clean
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
bclean-proposed1 2026-12-20: kept open: still valid: skills.json is now generated (internal/combat/classdata/skills.json, dlv-data TASK-718) and skillKinds is still read in internal/delivery and internal/agency; the delete waits for every driver knob at 2, so the open dlv slices are its dependencies. lane later.
<!-- SECTION:NOTES:END -->
