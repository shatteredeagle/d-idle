---
id: TASK-75870
title: >-
  approachcap: bound d2dctl.approach so a stuck player cannot livelock the verb
  by renewing its deadline
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-26T04:36:00Z'
updated_date: '2026-12-26T08:50:00Z'
labels:
  - bot
  - bot-fix
  - lane-core
dependencies: []
priority: high
ordinal: 69401000
card: "approachcap"
no_milestone: "follows invclock 75857 reassessment; lane-decomp ctrlsock-rootcause 2026-12-25"
branch: agent/approachcap
lane: next
verify: live
verified: offline
result: "merged, not verified live: approach stall renewals capped at 90 s of game time over the base budget (longest legit walk seen 16-38 s DRILLS5, no logged failure over ~24 s); dead hero (state life 0) ends the verb; error names npc, budget, cap, last position. No sibling verb renews a deadline (grep deadline =, budget +=: only approach). No danger flag readable cheaply (Level has no life or monsters), so only cap + dead. No knob, no config hash change."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an Earned arm with deaths and town portals: no mode-no-exit above 600 s, no approach that runs past the cap; the verb failure line names the NPC and the cap"
started: 2026-12-25
owns:
  - "internal/d2dctl/town_verbs.go"
  - "internal/d2dctl/approachcap_test.go"
exclusive: []
contracts: []
evidence: go test -count=1 -p 1 ./internal/d2dctl; approachcap_test.go fails on old code (hour of game time), passes now; GOOS=windows go vet
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-25 (lane-decomp interim d2d-source trace, doc ~/.cache/tick/ctrlsock-rootcause-2026-12-25.md follows): the 4.5 wall-min stall in SXPC6683 was NOT a blocked socket: d2d answered every call (~3100 ticks/s), the goroutine dumps show ToTown -> EnterPortal -> approach -> routeAround on different ticks, and the +33383 s virtual is d2d lockstep stepped by the bot's own calls (~124x wall). Likely cause (code read, U until the rig test): internal/d2dctl/town_verbs.go approach renews deadline = Now()+cells+4s at EVERY stall when routeAround plans cells>0 (lines ~324-329), so a player that stays stuck while re-planning livelocks the verb; the 20 s client Timeout bounds only each single Do. Fix: an overall bound with a clean failure. Core file named in owns on purpose (coordinator rule: core file rides in a lane's card only when owns names it). This is a bug fix, no knob: a walk that needs more than the cap is a livelock by definition; pick the cap from the longest legitimate approach in stored arm logs (e.g. grep d2dctl approach durations, the nights under the andyrecert cache) and say it in the result. If the cap needs a knob after all STOP and report. callbudget 75859 stays on hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 d2dctl.approach (internal/d2dctl/town_verbs.go ~268-330): the deadline renewal at every stall (routeAround cells>0, budget += ...) is bounded by an overall cap (total time since the verb started, and/or a maximum number of renewals); at the cap the verb returns a clean error naming the target, the cap and the last position, never a hang; sibling verbs in internal/d2dctl with the same renew-on-stall pattern are bounded the same way (grep budget +=, deadline = d) or the card says there are none
- [x] #2 Rig test with a fake client: a player that never moves while routeAround keeps planning cells>0 makes the verb fail within the cap (virtual Now, no real sleeps); a walk that makes progress and a legitimate long route (cells large) still succeeds; two NPC/portal targets
- [x] #3 go vet and go test -p 1 ./internal/d2dctl pass; the cap is generous (set from the longest legit approach seen in the stored arm logs, evidence in the result); GOOS=windows go vet ./internal/d2dctl
- [ ] #4 Live check: an Earned arm with deaths and town portals: no mode-no-exit above 600 s, no approach that runs past the cap; the verb failure line names the NPC and the cap (live check)
<!-- AC:END -->
