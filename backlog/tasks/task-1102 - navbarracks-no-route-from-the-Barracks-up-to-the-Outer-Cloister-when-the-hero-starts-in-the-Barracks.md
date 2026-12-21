---
id: TASK-1102
title: 'navbarracks: no route from the Barracks up to the Outer Cloister when the hero starts in the Barracks'
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-28T05:18:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-16
dependencies: []
priority: medium
ordinal: 526000
card: "navbarracks"
lane: next
owns:
  - "internal/nav/"
  - "internal/d2dworld/"
exclusive: []
contracts: []
result: "Cause found offline, NOT verified live: unprovenTarget planned only every fifth cell of a 131 cell frontier, so a sealed pocket sorting before the 4 real strip cells hid them (live error reproduced by TestExitToFindsTheStripBehindASealedFrontierPocket, fails on the old code); fixed, plus stage 2 skips unreachable pockets. AC #1 needs the lab rerun (knobs3way barracks-return Paladin 11 3); U whether warp 38 64 lies inside the real 63000 cell grid. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: nav.barracks-return GREEN for Paladin seeds 11 and 3 with the knobs off and with nav.fullGrid, nav.warpRead, q. Backlog cleanup 2026-12-20 (bclean-verify1): stays Verify, the only open item is the live check named in live_check."
partial: true
partial_reason: "merged on origin/main (3b9260e75 Merge agent/navdodge: navdodge: ExitTo door toward); open box(es) not proven by the 2026-11-30 card sweep, check live or in a follow-up: #1 nav.barracks-return GREEN for Paladin seeds 11 and 3 with the knobs of"
merge_hash: "3b9260e75"
live_check: "Proving Ground row on a lab slot (tools/live.sh d2scenario -id <row>, scenario file tools/provingground/scenarios/navexit.json), seeds Paladin 11 and Sorceress 3; success = GREEN 3 of 3 with writes after start 0 (setups are CHEATED, so mechanics only) row nav.barracks-return, Paladin 11 and 3, with the knobs off and with nav.fullGrid, nav.warpRead, quests.layoutRead on; success = GREEN, route Barracks to Outer Cloister found"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

nav.barracks-return RED in all four knob arms (off, grid, gridwarp, all), identical: 'd2dworld: arrived in level 28: 0 adjacent entries, 1 levels not linked yet', then 44 x 'action failed travel to Outer Cloister: no route from Barracks (28) to Outer Cloister (27): nav: no exit to that level', failsafe ladder to rung 4 and pause within 15 s wall. With nav.warpRead 1 the warptriggers verb was read 18 times and the route was still missing. Side finding in the same log: the town portal click is dropped 3 times ('d2d portal: no object after the click'). U whether the fork or the bot loses the up exit. Run dir provingground-out/k3-000613. Evidence: docs/probes/lab-night-results-2026-11-28.md (lab night 2026-11-28, bot 2f2e092c3, not live-verified beyond the lab run). Blocks the nav.fullGrid and nav.warpRead ledger rows (5 areas).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 nav.barracks-return GREEN for Paladin seeds 11 and 3 with the knobs off and with nav.fullGrid, nav.warpRead, quests.layoutRead on
- [x] #2 A unit test covers a field start in level 28 with 0 adjacent entries
<!-- AC:END -->
