---
id: TASK-1120
title: 'boardsidestart: a quest chunk started while the hero stands in a side level parks as gave_up within one second'
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-28T06:19:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-16
dependencies:
  - TASK-1102
priority: medium
ordinal: 533000
card: "boardsidestart"
owns:
  - "internal/questboard/"
  - "internal/bot/questboard.go"
exclusive: []
contracts: []
result: "Board side: a failure whose text is nav's 'no exit to that level' (or npc_out_of_reach, or a no-path refusal as before) repeated inside one minute is one try, also when the task layer prefixes its third report; three such tries a minute apart still park gave_up. The town fallback of box 1 is already on main since the lab run (live1 L1/L3: the repeat of a failed quest travel leg leaves by town portal; the lab bot f30206f0d predates it). Not build-specific. Unit test for both board classes, shown to fail without the change. Not verified live or on the lab (box 3). Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: board.sm.restart-mid-chain GREEN for Paladin 11 after the fix (lab run)."
partial: true
partial_reason: "merged on origin/main (2fe8c0f07 dur2: merge origin/main, cards TASK-1120 and TASK-); open box(es) not proven by the 2026-11-30 card sweep, check live or in a follow-up: #3 board.sm.restart-mid-chain GREEN for Paladin 11 after the fix (lab run"
merge_hash: "2fe8c0f07"
lane: "later"
live_check: "lab: tools/provingground/run.sh -id board.sm.restart-mid-chain -class Paladin -seed 11; success: GREEN; a no-exit failure repeated within a minute is one try (no gave_up within one second)."
lane_note: "kept in Verify: live check still wanted: board.sm.restart-mid-chain Paladin 11 not rerun since the fix."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

board.sm.restart-mid-chain Paladin 11 (lab rerun 2026-11-28, bot f30206f0d, run dir provingground-out/20261128-010108 of the labops2 lab checkout): the levelling plan had walked the hero into the Forgotten Tower ('d2dworld: arrived in level 20: 0 adjacent entries'); the tapped chunk search_for_cain/scroll started at 01:01:32, its step 'Go to the Dark Wood' failed three times between 01:01:33.0 and 01:01:33.9 with 'exit to Black Marsh: nav: no exit to that level: level 6 from 20', and the board logged 'parked search_for_cain/scroll ... gave up after 3 tries'. After the restart the park was kept (correct), so the chunk never ran. Root of the missing exit is the same as TASK-1102 (a level entered with 0 adjacent entries); this card is the board side: three identical failures in under a second are not three tries, and the chunk has a road through town. Evidence: docs/probes/lab-night-results-2026-11-28b.md. CHEATED setup (mechanics only), not live-verified beyond the lab run. Done when the criteria hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A chunk whose travel step fails with 'nav: no exit to that level' falls back to town (portal or waypoint) or waits and retries on a later tick, instead of three tries inside one second
- [x] #2 Unit test: hero in a level with 0 adjacent entries at chunk start, two classes, the chunk is not parked gave_up
- [ ] #3 board.sm.restart-mid-chain GREEN for Paladin 11 after the fix (lab run)
<!-- AC:END -->
