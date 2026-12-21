---
id: TASK-53
title: 'abmerc: paired A/B of the merc revive reserve; A/B standard'
status: Deferred
assignee:
  - live-agent
created_date: '2026-11-06T22:36:00Z'
updated_date: '2026-11-10T16:54:00Z'
labels:
  - ops
  - feature
  - gate
  - lane-lab
milestone: m-0
dependencies: []
priority: medium
ordinal: 52000
card: "abmerc"
owns:
  - "tools/ab/prep"
  - "tools/ab/mercrun.sh"
  - "tools/ab/mercab.sh"
  - "tools/ab/mercan.py"
  - "tools/ab/test_mercan.py"
  - "docs/ab-merc.md"
  - "docs/ab-design.md"
  - "docs/backlog-howto.md"
exclusive: []
contracts: []
result: "harness and one dry seed pair (0.5 virtual hour, slot 4) verified live on the worker; the full 16-run A/B (criterion 3, second half) not run yet, host busy; prep experience line untested live Status sync 2026-11-07: stays open, AC 3 (the full 16-run A/B) has not run. closecards3 Remaining (live): #3 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Run plan (wall hours, slot hours, earliest start) written; the full 16-run A/B recorded when the host allows. Backlog cleanup 2026-12-20 (bclean-verify1): Deferred. Harness and dry run stay as built (docs/ab-merc.md); the full 16-run A/B was never run; the shipped default is already arm A (merc.reviveReserveLow 0, High 50, Clvl 13, docs/knobs.md) and the SL-aligned wave replaces the reserve policy."
lane: "parked"
lane_note: "unfreeze when the SL-aligned merc revive policy (merc revive every visit, ARM.txt wave 1) is measured worse than the SME reserve rule on deaths; the 16-run reserve A/B is moot while the owner rule says align with SoloLeveling"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

User decision 2026-11-06: set up the merc reserve A/B and make paired A/B the standard. Arm A = SME rule (merc.reviveReserveLow 0, High 50, Clvl 13); arm B = old policy emulated with fixed reserves.

Done when: Harness (prep tool, one-run script, driver, analysis with tests) for the clvl 11 start variant; Dry run of one seed pair at a short horizon proves the harness end to end; Run plan (wall hours, slot hours, earliest start) written; the full 16-run A/B recorded when the host allows (and 1 more criteria below)
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Harness (prep tool, one-run script, driver, analysis with tests) for the clvl 11 start variant
- [x] #2 Dry run of one seed pair at a short horizon proves the harness end to end
- [ ] #3 Run plan (wall hours, slot hours, earliest start) written; the full 16-run A/B recorded when the host allows
- [x] #4 Rule in docs/backlog-howto.md and docs/ab-design.md: strategy changes get a paired A/B before the long gate
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Closed in the 2026-11-10 true-up (docs/research/project-review-2026-11-10.md section 3.1): merged, offline acceptance proven; open live checks moved to docs/live-checks.md (TASK-253).
<!-- SECTION:NOTES:END -->
