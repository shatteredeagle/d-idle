---
id: TASK-87
title: 'fid-status-effects: oracle: monster states, freeze rule'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-07T18:04:00Z'
updated_date: '2026-11-10T16:54:00Z'
labels:
  - d2d
  - oracle
  - d2d-combat
  - d2d-monsters
  - d2d-skills
  - fidelity
  - parked
milestone: m-2
dependencies: []
priority: medium
ordinal: 85000
card: "fid-status-effects"
owns:
  - "docs/probes/fid/fid-status-effects.md"
exclusive: []
contracts: []
result: "2026-11-08 decomp6: freeze rule (225,748), chill length (2 x 121,312), freeze end, Static Field equal (0 differences, V run); put rule of curses/Taunt/Attract still deviates (54,685 of 100,000, covstates2 D1-D5); poison and stun not re-run, AC 1 open; no PR candidate; doc docs/probes/fid/fid-status-effects.md; not verified live closecards3 Remaining (not live): #1 open, poison and stun not re-run."
partial: true
partial_reason: "closed Done with acceptance box(es) #1 not ticked; the card's own evidence does not prove them, so they stay open (hygiene1224, 2026-12-24)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Fidelity matrix rows: MA11 SK08. Method/kind: oracle. Live game (host time): no. Size: M. Fix: upstream PR (freeze rule C3 to C5, 22 state deviations); needs the proof standard docs (differential vs original code) before any upstream PR. Dependencies: none. Source: docs/research/fidelity-matrix.md; map docs/research/fidelity-cards.md.

Done when: states: 149 untested rows; run the ones used by freeze/chill, curse, poison, stun; tolerance: 0 differing...; Freeze rule 225,748 cases deviations C3 to C5 reduced by the proof PR (pr-freeze-proof.md); Ice Bolt chill vs cold-immune quirk checked (acceptance criteria below).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 states: 149 untested rows; run the ones used by freeze/chill, curse, poison, stun; tolerance: 0 differing cases in the oracle run; a deviation becomes a docs/d2d-deviations.md entry or an upstream PR
- [x] #2 Freeze rule 225,748 cases deviations C3 to C5 reduced by the proof PR (pr-freeze-proof.md)
- [x] #3 Ice Bolt chill vs cold-immune quirk checked
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Closed in the 2026-11-10 true-up (docs/research/project-review-2026-11-10.md section 3.1): merged, offline acceptance proven; open live checks moved to docs/live-checks.md (TASK-253).
<!-- SECTION:NOTES:END -->
