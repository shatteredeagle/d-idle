---
id: TASK-80
title: 'fid-layout-act1: oracle: layouts of the other Act 1 areas'
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-07T18:03:00Z'
updated_date: '2026-11-10T16:54:00Z'
labels:
  - d2d
  - oracle
  - d2d-levels
  - d2d-pathing
  - fidelity
  - parked
  - lane-decomp
milestone: m-2
dependencies: []
priority: high
ordinal: 78000
card: "fid-layout-act1"
evidence: "merge 3c4750c5fc on origin/main changed files under the card owns (git diff --name-only 3c4750c5fc^1 3c4750c5fc); drift.py code D before; board-drift-1229d"
verified: offline
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
live_check: "Same-save check (scenario 8, Stony Field) first-load monster/object list equals on a pinned seed"
owns:
  - "docs/probes/fid/fid-layout-act1.md"
exclusive: []
contracts: []
result: "merged, not verified live: open box needs a live or lab run (Same-save check (scenario 8, Stony Field) first-load monster/object list equals on a pinned seed); closed by board-drift-1229d after a git check of the merge. Earlier result: decomp8 2026-11-09, offline only (not verified live): ids 5-7 and 9-39 equal game.exe on upstream 83fc7ba1, tiles/units/seeds/monsters, seeds 1..30 and two 32-bit ranges, 0 differ (170 + 340 comparisons, 13,497 + 9,184 populated rooms); Lut Gholein now equal; AC 3 (same-save first load) open, needs a game; docs/probes/fid/fid-layout-act1.md closecards3 Remaining (live): #3 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Same-save check (scenario 8, Stony Field) first-load monster/object list equals on a pinned seed. Backlog cleanup 2026-12-20 (bclean-verify1): Deferred. Layout oracle proven offline (docs/probes/fid/fid-layout-act1.md); the same-save live check is not wanted until a mismatch shows."
lane: "parked"
lane_note: "same-save first load of Stony Field (scenario 8, pinned seed) needs a game.exe run; AC1 and AC2 proven offline (0 differ on ids 5-7 and 9-39); unfreeze: decomp lane runs the same-save check or a layout mismatch is seen live"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Fidelity matrix rows: MA04. Method/kind: oracle. Live game (host time): no (offline emulator, tools/emu seedspawn). Size: L. Fix: upstream PR where the DRLG differs (0 of 102 outdoor ports verified); needs the proof standard docs (differential vs original code) before any upstream PR. Dependencies: none. Source: docs/research/fidelity-matrix.md; map docs/research/fidelity-cards.md.

Done when: Extend the seedspawn oracle to Burial Grounds, Cave 1/2, Dark Wood, Black Marsh, Tamoe Highland, Outer...; Per-area result table in docs/probes/fid/fid-layout-act1.md (cases, differ, fix state); Same-save check (scenario 8, Stony Field) first-load monster/object list equals on a pinned seed (and 1 more criteria below)
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Extend the seedspawn oracle to Burial Grounds, Cave 1/2, Dark Wood, Black Marsh, Tamoe Highland, Outer Cloister, Barracks/Jail, Catacombs 1-4, Forgotten Tower, Crypt, Mausoleum, Tristram; map seeds 1..30; tolerance: 0 differing cases in the oracle run; a deviation becomes a docs/d2d-deviations.md entry or an upstream PR
- [x] #2 Per-area result table in docs/probes/fid/fid-layout-act1.md (cases, differ, fix state)
- [ ] #3 Same-save check (scenario 8, Stony Field) first-load monster/object list equals on a pinned seed
- [x] #4 Lut Gholein tile mismatch (act 2) recorded as an open row, not fixed here
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Closed in the 2026-11-10 true-up (docs/research/project-review-2026-11-10.md section 3.1): merged, offline acceptance proven; open live checks moved to docs/live-checks.md (TASK-253).
<!-- SECTION:NOTES:END -->
