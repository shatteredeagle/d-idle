---
id: TASK-75246
title: 'causefields-bot: one cause line per town entry'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T01:38:00Z'
updated_date: '2026-12-21T16:43:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies:
  - TASK-75266
priority: medium
ordinal: 69137000
card: "causefields-bot"
no_milestone: "architecture review R3 plan, day-1 card (owner approved 2026-12-20)"
branch: agent/causefields-bot
lane: next
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
verified: U
result: "merged, not verified live: every area change into a town writes one town entry line with emitter and cause (death-respawn, game-start, guard action, boss portal trip, the activity why code, else an explicit unattributed:<state>); safety decision line and the boss runner calls carry emitter and cause; log lines only, no decision or key sent changes"
evidence: "go test -p 1 -count=1 -run TownEntry ./internal/bot (one line per path, Sorceress and Barbarian); go vet; gofmt"
live_check: "On an earned arm log count lines msg=\"town entry\" against area changes into a town (msg=\"zone entry\" with a town area): they must be equal, and list emitter=none cause=unattributed:* lines (target 0 of ~25 percent before); boss drinks must show emitter=boss"
owns:
  - "internal/bot/loop.go"
  - "internal/bot/observe.go"
  - "internal/bot/townentry.go"
  - "internal/bot/townentry_test.go"
  - "cmd/d2bot/d2dwire.go"
  - "cmd/d2bot/behaviors.go"
  - "cmd/d2bot/boss.go"
  - "cmd/d2bot/bossstage.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 7, Sonnet, size S. Depends on causefields-hero, filed after lanesplit (no --after yet because that card is not filed). Do not start before it exists. Owner approved the NOW set 2026-12-20. result: planned, not done.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every town entry writes one line with a cause (the 25 percent that write none today included)
- [x] #2 Offline: one line per entry path (rig test, two builds); no decision or command changes, only log lines and an intent note
- [ ] #3 LIVE: on an earned arm log, count of town entry lines equals count of town zone entries, commands-only pair identical (lane-lab)
<!-- AC:END -->
