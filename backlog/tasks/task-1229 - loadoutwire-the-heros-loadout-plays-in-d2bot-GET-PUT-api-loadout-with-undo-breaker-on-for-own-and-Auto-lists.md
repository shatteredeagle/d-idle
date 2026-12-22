---
id: TASK-1229
title: >-
  loadoutwire: the hero's loadout plays in d2bot, GET/PUT /api/loadout with
  undo, breaker on for own and Auto lists
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T10:28:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - bot
  - feature
  - T0
  - merged-not-verified
milestone: m-6
dependencies:
  - TASK-1227
priority: medium
ordinal: 580000
card: "loadoutwire"
lane: next
ship: on
evidence: log line 'combat loadout origin=' when a hero's loadout origin changes; go test ./internal/watch -run TestLoadoutAPI and ./cmd/d2bot -run TestLoadoutDesk (Paladin and Sorceress)
result: "Offline only, not verified live. cmd/d2bot wires the per-hero file loadout-<hero>.json into the Fighter on d2d and game.exe (no file = the class example, today's play); Auto comes from the planner (at most once a minute). GET /api/loadout (viewer), PUT /api/loadout and POST /api/loadout/undo (answer listener): version-checked by rev (409 conflict), typed codes invalid (problems with code and slot), no-undo, ceiling, not-ready, off; an unsupported skill says only '<skill>: not supported yet'; no viability or damage hints. Own and Auto loadouts always run combat.deliveryExpect mode 2 (knob text and docs/knobs.md updated); the view carries the plain demotion note from Fighter.DemotedSkills. Nothing build-specific in Go: lanes and the default 'when' come from the capability and tactics tables, the read-only ceiling from the profile's side-loop blocks (Necromancer, Druid, Assassin today), the sealed words from delivery.When fields. Tests: internal/watch TestLoadoutAPI (Paladin and Sorceress, gates, ceiling), cmd/d2bot TestLoadoutDesk* (Paladin and Sorceress through the real desk, Necromancer read-only, broken file, undo, Auto), internal/combat TestLoadoutBreakerOnlyForOwnAndAuto, TestDemotedSkillsForTheLoadoutPage. Doc docs/loadout.md."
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
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Card L2 wire part plus L4 of docs/design/combat-loadout-2026-11-28.md (amendment 2026-11-28: Q6 breaker on own or Auto).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 cmd/d2bot wires the per-hero loadout store into the Fighter on d2d and game.exe; a hero without a file follows its example (today's play)
- [x] #2 GET /api/loadout on the viewer, PUT /api/loadout and POST /api/loadout/undo on the answer listener; version-checked (409 conflict), typed errors with code and slot
- [x] #3 Slots by skill name; an unsupported skill is refused with the plain text 'not supported yet'; no viability or usability hints
- [x] #4 Own and Auto loadouts get combat.deliveryExpect mode 2 whatever the knob says; heroes on the example keep the knob; the API carries a plain demotion note
- [x] #5 Go tests with fakes for the API and the desk for two classes (Paladin, Sorceress) plus a side-loop class read-only
<!-- AC:END -->
