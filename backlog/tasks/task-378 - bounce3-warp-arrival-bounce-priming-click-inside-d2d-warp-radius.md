---
id: TASK-378
title: 'bounce3: warp arrival bounce, priming click inside d2d warp radius'
status: Done
assignee:
  - pro-runner
created_date: '2026-11-12T20:03:00Z'
updated_date: '2026-11-27T02:02:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-16
dependencies: []
priority: high
ordinal: 241000
card: "bounce3"
owns:
  - "internal/d2dinput"
  - "internal/bot/loop.go"
  - "internal/bot/observe.go"
  - "internal/bot/areaskip_test.go"
  - "tools/bounce3"
  - "docs/bounce3.md"
exclusive: []
contracts: []
result: "Root cause V: the priming click after a level change landed within d2d's 2-cell warp-take radius of the return warp (walk_to/use_warp); kickSafe places it >= 3 cells from every warp; headless repro 6/12 bounces on main, 0/12 on the branch; breaker skips the deeper side; minute line bouncesPer100. Not yet verified live. closecards3 Remaining (live): #5 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Bounce rate on the sandbox over 30 min after deploy measured (live). Backlog cleanup 2026-12-20 (bclean-verify1): stays Verify, the only open item is the live check named in live_check."
lane: "next"
live_check: "30-minute earned run (Paladin and Sorceress), count warp arrival bounces: success = bounce rate near 0 per 30 min (headless repro 0 of 12 on the branch); grep the nav bounce lines in the bot log; earned drain night (tools/night.sh, andyrecert row, writes after start 0), close rule section 4 of docs/probes/verify-matrix-2026-12-17.md"
evidence: "2026-12-24 verifybatch1, tip 8c98abb7e5: stored Earned logs (writes 0, GREEN): lifelog 'arrival' lines carry cumulative bounces: P2 Paladin 6210 pin 34dbb43e24 3 bounces in 308 arrivals over 315.8 virtual min (about 0.3 per 30 min), S2 Sorceress 6114 pin f72e6fe6d2 5 in 2220 arrivals over 2918.7 virtual min (about 0.05 per 30 min); 'arrival bounce' lines 3 and 5"
verified: live
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the hero ping-ponged Cold Plains and Cave Level 1 (34 of 99 arrivals bounced on devp4) and the breaker banned Cold Plains. Done when: the headless repro passes, the breaker never bans the shallower side and the sandbox bounce rate is measured after deploy.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 End-to-end headless repro fails on main and passes on the branch (tools/bounce3/repro.sh)
- [x] #2 Priming click lands outside the warp take radius of every warp (unit tests)
- [x] #3 Bounce breaker skips the deeper side, never the transit (unit test)
- [x] #4 Minute line carries bouncesPer100
- [x] #5 Bounce rate on the sandbox over 30 min after deploy measured (live)
<!-- AC:END -->

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): stored Earned logs (writes 0, GREEN): lifelog 'arrival' lines carry cumulative bounces: P2 Paladin 6210 pin 34dbb43e24 3 bounces in 308 arrivals over 315.8 virtual min (about 0.3 per 30 min), S2 Sorceress 6114 pin f72e6fe6d2 5 in 2220 arrivals over 2918.7 virtual min (about 0.05 per 30 min); 'arrival bounce' lines 3 and 5
