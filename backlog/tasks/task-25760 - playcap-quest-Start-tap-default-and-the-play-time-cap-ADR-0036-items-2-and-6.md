---
id: TASK-25760
title: 'playcap: quest Start tap default and the play-time cap (ADR 0036 items 2 and 6)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-09T20:51:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: high
ordinal: 25628000
card: "playcap"
no_milestone: "0.1.6 feature card of ADR 0036"
branch: agent/playcap
lane: next
ship: on
evidence: "log line 'play-time cap: N min without a player action' and GET /api/playcap in the app"
verified: U
owns:
  - "internal/playcap"
  - "data/playcap"
  - "internal/watch/playcapapi.go"
  - "internal/watch/playcapapi_test.go"
  - "internal/watch/funwire.go"
  - "internal/watch/testdata/glancepanels"
  - "internal/bot/playcap.go"
  - "internal/bot/playcap_test.go"
  - "internal/bot/goal.go"
  - "internal/bot/runner.go"
  - "cmd/d2bot/playcapwire.go"
  - "cmd/d2bot/playcapwire_test.go"
  - "cmd/d2bot/glancewire.go"
  - "cmd/d2bot/behaviors.go"
  - "cmd/d2bot/d2dbackend.go"
  - "cmd/d2bot/ladder.go"
  - "docs/playcap.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Play-time cap clock with fake-clock tests (parks once, a player action resets, auto-start does not, off and lab never park)
- [ ] #2 Runner parks the hero in town (idle) at the cap and resumes the stored quest on the next action; two classes
- [ ] #3 Dashboard: GET /api/playcap, Resume route, Needs-you row Parked: waiting for you (launcher notifies once); DOM golden
- [ ] #4 Quest Start tap is the default (quests.autoAll off) confirmed; Grind zone order listed as follow-up
<!-- AC:END -->
