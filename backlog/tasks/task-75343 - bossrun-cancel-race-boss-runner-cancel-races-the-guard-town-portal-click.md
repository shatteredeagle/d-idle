---
id: TASK-75343
title: 'bossrun-cancel-race: boss runner cancel races the guard town-portal click'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T03:47:00Z'
updated_date: '2026-12-22T05:50:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 69208000
card: "bossrun-cancel-race"
no_milestone: "defect from QN6110 night run 2026-12-18"
branch: agent/bossrun-cancel-race
lane: next
verify: live
verified: U
result: "merged-not-verified-live: d2dTown.ToTown now ignores the guard's trip-due cancel (tripTolerant, cmd/d2bot/d2dwire.go); every other cause still stops it; unit tests pass, the Andariel live check is open"
evidence: "go test -p 1 ./cmd/d2bot -run Portal; GOOS=windows go vet ./cmd/d2bot"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an Andariel boss run with no 'd2d portal: context dead, not clicking' line"
owns:
  - "cmd/d2bot/d2dwire.go"
  - "cmd/d2bot/d2dwire_test.go"
  - "cmd/d2drill/portal_copy.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Evidence (V, read in the log): ~/.cache/andyrecert/night-2026-12-18-L/SXQN6110/level*/out/*.bot.log lines ~148226 and ~313752: 'd2d portal: context dead, not clicking', 'portal cast cancelled before the click', 'open portal did not lead to town err context canceled', 'reflex: the cancelled action did not return in time waitedMs 1200'. Worker notes (V, grep): the first line is printed in cmd/d2bot/d2dwire.go (portal closure, try loop, line ~390: if ctx.Err() != nil then portalDead(ctx), wrapping town.ErrPortalCancelled) and the copy in cmd/d2drill/portal_copy.go:138; the retry-once is internal/bot/portalretry.go; the err text comes from internal/town/trip.go:122; the 1200 ms line is internal/bot/safetylat.go:187. Likely fix shape (U): the portal action runs under the boss runner's ctx, so a runner cancel in the same tick as the guard's click kills it before the click; run the click step on a context detached from the runner cancel (context.WithoutCancel with the guard's own deadline) once the guard owns the action, or check ctx.Err only before the cast starts. Do not fix in the card that filed this.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Unit test with a fake clock and context: when the boss runner context is cancelled in the same tick, the guard's town-portal click still completes (or is cleanly retried), no portalDead return before the click
- [ ] #2 Live check: an Andariel boss run in a fresh bot log has no 'd2d portal: context dead, not clicking' line and no 'open portal did not lead to town err context canceled'
- [ ] #3 Live check: an Andariel boss run with no 'd2d portal: context dead, not clicking' line (live check)
<!-- AC:END -->
