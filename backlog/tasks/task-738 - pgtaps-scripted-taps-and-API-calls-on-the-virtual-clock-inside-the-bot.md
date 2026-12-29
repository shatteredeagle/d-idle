---
id: TASK-738
title: 'pgtaps: scripted taps and API calls on the virtual clock inside the bot'
status: Done
assignee:
  - live-agent
created_date: '2026-11-21T04:46:00Z'
labels:
  - bot
  - feature
  - lane-lab
milestone: m-14
dependencies: []
priority: high
ordinal: 344000
card: "pgtaps"
verified: offline
result: "merged, not verified live: offline/tooling: scripted taps run on the virtual clock and are covered by offline tests; the two-run equal-tick pair was never run. Earlier result: Steps 1 and 2 done. Step 1: board tapper polls the bot virtual clock grid (30 virtual s), taps_at recorded. Step 2: d2bot --scripted-taps FILE (scenario.TapScript JSON: quest, chunks, every_s): scenario.TapEngine decides the Start and Hand in taps on a virtual-second grid and presses desk.Start/HandIn from d2denv.LateClock.OnSleep, i.e. on the stepping goroutine, lockstep d2d only; writes FILE.taps.json; d2scenario uses it with D2SCEN_SCRIPTED_TAPS=1 (default stays the HTTP tapper, which stays for sandbox e2e). API calls (trigger.api) stay wall clock. Offline only (fake clock and desk, -race): tap seconds equal across runs of different wall speed. AC 3 (two-run pair equal D1 and Start tick) is NOT ticked: needs the live lab pair. U: that Desk.Start and HandIn are safe called inside a bot Sleep (desk lock vs a Sleep under it). Remaining (live): AC 3, the two-run lab pair (equal D1 and Start tick). Status stays In Progress. Remaining (live): AC 3 two-run pair of one board scenario with equal D1 and Start tick. Remaining (live): AC 3 two-run pair of one board scenario (board.sm.* ids twice) with equal D1 and equal Start tick; Run 1 of the night plan. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: two-run pair of one board scenario has equal D1 and equal Start tick. Backlog cleanup 2026-12-20 (bclean-verify1): stays Verify, the only open item is the live check named in live_check."
evidence: "merged on origin/main; offline tests named in the result; no live run (board-drift-1229c)"
owns:
  - "cmd/d2bot/ladder.go"
  - "cmd/d2scenario/tap.go"
  - "internal/scenario/taps.go"
  - "cmd/d2scenario/run.go"
  - "cmd/d2scenario/tap_test.go"
  - "internal/scenario/result.go"
exclusive: []
contracts: []
lane: later
partial: true
partial_reason: "merged on origin/main (2a0dbd60d Merge agent/pgclock2: pgclock2: scripted taps, tic); open box(es) not proven by the 2026-11-30 card sweep, check live or in a follow-up: #3 two-run pair of one board scenario has equal D1 and equal Start tick"
merge_hash: "2a0dbd60d"
live_check: "run one board scenario twice with d2bot --scripted-taps FILE on the lab: success = equal D1 and equal Start tick in the two runs (determinism pair)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Design section 2.8 step 3, 7 card 4. Medium risk: touches the bot answer path. Design: docs/design/fable-review-2026-11-21/proving-ground-gate.md. Owner approved 2026-11-21 (all 10 questions as recommended).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 --scripted-taps file with rules evaluated on the stepping goroutine
- [x] #2 HTTP tapper stays for sandbox e2e, those runs are never stable
- [ ] #3 two-run pair of one board scenario has equal D1 and equal Start tick
- [x] #4 STEP 1: board tapper polls on virtual time (grid), taps_at recorded, wall fallback, tests
<!-- AC:END -->

remaining: two-run pair of one board scenario has equal D1 and equal Start tick. (To Do 2026-11-29 by tools/backlog/reap_stale.py: partially merged, no unmerged branch commit for 8 days (limit 3), not in the merge queue; set In Progress when work restarts.)
