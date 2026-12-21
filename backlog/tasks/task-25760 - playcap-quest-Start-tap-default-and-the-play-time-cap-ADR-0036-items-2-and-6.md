---
id: TASK-25760
title: "playcap: quest Start tap default and the play-time cap (ADR 0036 items 2 and 6)"
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T20:51:00Z'
updated_date: '2026-12-09T21:34:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: high
ordinal: 25628000
card: "playcap"
no_milestone: "0.1.6 feature card of ADR 0036"
branch: agent/playcap
lane: next
ship: on
evidence: "docs/probes/mac-soak-0.1.6-rc-bound-2026-12-11.md; docs/probes/park-synthetic-2026-12-10.md"
verified: live
result: "verified live in the 0.1.6 Mac bundle soak: playcap enabled=true remainingSec=0 parked=true with the playcap:parked attention id and a clean park at the cap (docs/probes/mac-soak-0.1.6-rc-bound-2026-12-11.md, owner rule C PASS); the resume path is proved by tests and the tapper (TASK-45401)."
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
Why: ADR 0036 items 2 and 6 (the choices are the player's; the hero checks in after an hour). Done when: the cap parks and resumes, the dashboard says so, tests pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Play-time cap clock with fake-clock tests (parks once, a player action resets, auto-start does not, off and lab never park)
- [x] #2 Runner parks the hero in town (idle) at the cap and resumes the stored quest on the next action; two classes
- [x] #3 Dashboard: GET /api/playcap, Resume route, Needs-you row Parked: waiting for you (launcher notifies once); DOM golden
- [x] #4 Quest Start tap is the default (quests.autoAll off) confirmed; Grind zone order listed as follow-up
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (live). verified live in the 0.1.6 Mac bundle soak: playcap enabled=true remainingSec=0 parked=true with the playcap:parked attention id and a clean park at the cap (docs/probes/mac-soak-0.1.6-rc-bound-2026-12-11.md, owner rule C PASS); the resume path is proved by tests and the tapper (TASK-45401).
