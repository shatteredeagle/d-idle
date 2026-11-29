---
id: TASK-1229
title: 'loadoutwire: the hero''s loadout plays in d2bot, GET/PUT /api/loadout with undo, breaker on for own and Auto lists'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T10:28:00Z'
labels:
  - bot
  - feature
  - T0
dependencies:
  - TASK-1227
priority: medium
ordinal: 580000
card: "loadoutwire"
lane: next
ship: on
evidence: log line 'combat loadout origin=' when a hero's loadout origin changes; go test ./internal/watch -run TestLoadoutAPI and ./cmd/d2bot -run TestLoadoutDesk (Paladin and Sorceress)
owns:
  - "cmd/d2bot/loadoutwire.go"
  - "cmd/d2bot/loadoutwire_test.go"
  - "cmd/d2bot/d2dbackend.go"
  - "cmd/d2bot/live.go"
  - "cmd/d2bot/ladder.go"
  - "internal/watch/loadoutapi.go"
  - "internal/watch/loadoutapi_test.go"
  - "internal/watch/funwire.go"
  - "internal/combat/slot.go"
  - "internal/combat/slot_test.go"
  - "internal/combat/expect.go"
  - "internal/env/tuning_combat.go"
  - "docs/knobs.md"
  - "docs/loadout.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Card L2 wire part plus L4 of docs/design/combat-loadout-2026-11-28.md (amendment 2026-11-28: Q6 breaker on own or Auto).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 cmd/d2bot wires the per-hero loadout store into the Fighter on d2d and game.exe; a hero without a file follows its example (today's play)
- [ ] #2 GET /api/loadout on the viewer, PUT /api/loadout and POST /api/loadout/undo on the answer listener; version-checked (409 conflict), typed errors with code and slot
- [ ] #3 Slots by skill name; an unsupported skill is refused with the plain text 'not supported yet'; no viability or usability hints
- [ ] #4 Own and Auto loadouts get combat.deliveryExpect mode 2 whatever the knob says; heroes on the example keep the knob; the API carries a plain demotion note
- [ ] #5 Go tests with fakes for the API and the desk for two classes (Paladin, Sorceress) plus a side-loop class read-only
<!-- AC:END -->
