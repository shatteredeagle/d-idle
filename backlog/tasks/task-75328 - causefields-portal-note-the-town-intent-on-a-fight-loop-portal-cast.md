---
id: TASK-75328
title: 'causefields-portal: note the town intent on a fight-loop portal cast'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T20:16:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69197000
card: "causefields-portal"
no_milestone: "board follow-up cards of the process wave 2026-12-21; no initiative of its own"
branch: agent/cfportal
lane: next
ship: on
evidence: "go test -p 1 ./internal/combat (TestPortalCastNotesTownIntent, Sorceress+Paladin, key capture identical); merge a05de61c3f of agent/cfportal on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
verify: live
verified: offline
result: "merged, not verified live: Fighter.OnTownIntent fires on a non-guard portal cast (log only, commands identical); bot wiring is a lane-bot patch"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lane-lab: share of town entries with emitter=fight/none in the next arm group"
owns:
  - "internal/combat/portal.go"
  - "internal/combat/portalverb.go"
  - "internal/combat/fighter.go"
  - "internal/combat/cause.go"
  - "internal/combat/cause_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A portal cast from the fight loop is not seen at town arrival, so the town-entry line (internal/bot/townentry.go, merged) cannot attribute emitter=fight and falls back to none. Measured failure of the log, not of play. Behaviour-neutral: N card: commands identical. The consumer lives in lane-bot (townentry.go, not edited here); this card only adds the note on the combat side; verify exact files with lane-of before editing. Metric: share of fight-portal town entries with emitter=none (target 0). Review at 14 days.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Combat's portal cast notes the town intent (emitter=fight) so internal/bot/townentry.go can attribute it; commands identical (behaviour-neutral, log only)
- [x] #2 Test: a fight-loop portal cast followed by town arrival yields emitter=fight; the pair compare (tools/d2ddet/pair.sh --compare) is identical
- [ ] #3 Live check: lane-lab: share of town entries with emitter=fight/none in the next arm group (live check)
<!-- AC:END -->
