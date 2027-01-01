---
id: TASK-76233
title: 'leavefall2: leave-fall to none repeated 0.5 to 1.2 per vh on the new pin, up from 0.1 to 0.4, gate asks down 80 percent'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-31T16:48:00Z'
labels:
  - bot
  - bug
  - lane-hero
dependencies: []
priority: medium
ordinal: 69548000
card: "leavefall2"
serves: "player:the hero acts on a leave verdict instead of repeating it"
no_milestone: "fabletrack TASK-75278 gate 2 failed in a lab read"
branch: agent/leavefall2
lane: next
verified: U
owns:
  - "internal/combat/safety.go"
  - "internal/combat/fighter.go"
  - "internal/combat/leavefalllog_test.go"
exclusive: []
contracts: []
partial: true
partial_reason: "box 1 needs a lab read (leave-fall to=none lines per vh on a sorc-b group); merged, not verified live"
result: "log throttle, no behaviour change, gate NOT passed (owner/coordinator 2026-12-31). leaveFall falls to none (portal held, no step, cast refused) and the fight goes on; the line was written every 3 s while the crowd lasts, now once per 30 s for the none rung (safety.go leaveFallNoneGap). Fabletrack gate 2 stays open until leavefall3 (distinct crowd episodes with no action, potion-not-drunk-for-crowd root cause) passes a real lab read. Not verified live."
evidence: "go test -p 1 -run LeaveFall ./internal/combat; gofmt, vet clean"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Gate 2 (R3-final.md 6.3: safety verdicts repeated 3 times with no action down at least 80 percent). Got: leave-fall to=none 21/23/31 (Fire Ball) and 77/34/39 (Nova) lines, 0.5 to 1.2 per vh, all from crowd-abandon with hasPortal true and canRetreat false; old pin 0.1 to 0.4 per vh (6 to 23 lines). Potion-not-drunk-for-crowd lines 11 to 22 per vh against 2.4 to 4.6 old. FAIL. Read: ~/.cache/tick/fable24-read.py over night-2026-12-24-AD (pin f72e6fe6d2, six arms SXA/SXB 6113 6114 6116, Earned, writes after start 0) against old-pin Sorceress arms of the same row level.fresh-andariel-sorc-b (night-2026-12-23-T SXND6113 SXND6114, night-2026-12-23-V SXND6112 SXND6113; pins 969c823063, 51a3cd5d3e). Gates: R3-final.md 6.3. Proxies, U: baseline is not the pre-fix 12-22 group (that night dir is gone); life lost per kill is not measurable (lifeLost is 0 in minute lines). Rates per virtual hour, vh from minute age. Suspected: internal/combat/safety.go crowd-abandon with a portal available. Acceptance: re-read on a new group passes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 leave-fall lines with to=none per vh on a sorc-b group at least 80 percent below the old-pin group
- [ ] #2 (leavefall3) the gate counts distinct crowd episodes with no action, not raw lines; sorc-b group passes it
- [ ] #3 (leavefall3) potion-not-drunk-for-crowd lines (11-22 vs 2.4-4.6 per vh) get a root cause and a fix or a written reason
<!-- AC:END -->
