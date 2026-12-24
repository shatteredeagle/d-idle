---
id: TASK-75334
title: 'portalwire: wire Fighter.OnTownIntent to Runner.NoteTownIntent so fight-loop portals carry emitter=fight'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T21:15:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies:
  - TASK-75328
priority: medium
ordinal: 69202000
card: "portalwire"
no_milestone: "Fable review R3 card 7 follow-up; coordinator 2026-12-21 22:15"
branch: agent/portalwire
lane: next
ship: on
evidence: "go test -count=1 -p 1 -short ./cmd/d2bot ./internal/bot ./internal/combat (worker host) ok; TestWireTownIntent; merge 3881f20fe9 of agent/portalwire on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
verify: live
verified: offline
result: "merged, not verified live: Fighter.OnTownIntent wired to Runner.NoteTownIntent at the d2d and live bot.New sites via nil-safe wireTownIntent; logs only, config hash unchanged"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lane-lab: after the next pin, town entries from a fight-loop portal show emitter=fight with a cause in the 'town entry' lines of an arm log"
owns:
  - "cmd/d2bot/d2dbackend.go"
  - "cmd/d2bot/live.go"
  - "cmd/d2bot/portalwire_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Bot-lane half of cfportal (TASK-75328, merged): combat.Fighter.OnTownIntent(emitter, cause) fires at both 'town portal cast' log sites when the ctx is tagged via combat.WithCause. Wire it to Runner.NoteTownIntent (internal/bot/townentry.go:35) right after each bot.New: cmd/d2bot/d2dbackend.go (~line 431, feedFighter) and cmd/d2bot/live.go (~line 157, bh.combat; check it is non-nil there). Logs only, no behaviour change, no knob, no hash change.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Live check: lane-lab: after the next pin, town entries from a fight-loop portal show emitter=fight with a cause in the 'town entry' lines of an arm log (live check)
<!-- AC:END -->
