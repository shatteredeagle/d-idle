---
id: TASK-75734
title: >-
  townnpcretry: re-resolve a town NPC after the level presets load instead of
  failing the same lookup for hours (Lut Gholein chicken entry)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-24T10:48:00Z'
updated_date: '2026-12-24T11:21:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: high
ordinal: 69358000
card: "townnpcretry"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/townnpcretry
lane: next
verify: live
verified: U
result: "merged, not verified live: openNPC waits (8 s, polled 0.5 s, logged) for the level presets and re-resolves; on d2d the town now reads presets through the navigator (RefetchMap/RefreshMap) because Env.World is nil there and Source.Presets is unset, so the preset fallback never worked on d2d; typed ErrNoNPCPreset when they never come"
evidence: "the worker host: go vet and go test -short -p 1 ./internal/town ./internal/bot ./cmd/d2bot ok; TestHealWaitsForPresetsAfterEntry (areas 40 and 75), TestHealGivesUpWithTypedCause"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lane-lab reruns an Act 2 R1 row (Druid 6725) and the town chores complete after a chicken entry to Lut Gholein"
started: 2026-12-24
owns:
  - "internal/town/npc.go"
  - "internal/town/npcpreset.go"
  - "internal/town/npc_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Evidence: docs/research/sl-resupply-stall-2026-12-24.md (TASK-75733) and lane-lab 05:5x read of arms X26722/X26721/D26724: every failing Lut Gholein arrival is 'town entry area 40 emitter guard cause chicken'; the NPC walk starts 7-10 ms after 'Entered Lut Gholein', BEFORE 'd2dworld: levelmap level 40: N object presets' is logged (successful arrivals log it within 0.1-2 s; the failing ones never do), so every lookup fails with 'npc not found: not in the unit table and no preset position' (internal/town/npcpreset.go:12, internal/town/npc.go openNPC) 3 times per try for hours (D26724 10729 fails, X26721 7917, X26722 5419). The hero never leaves town, so no area change re-triggers the map load. Hypothesis U: town NPC lookup runs before d2dworld loads the level presets after a chicken entry. Task: confirm from code where presets are loaded and why a chicken entry skips or delays it, then make openNPC (or the narrowest town-side seam) wait a bounded time for the presets and re-resolve; log each wait; return a typed error when it still fails. If the trigger lives outside internal/town (internal/d2dworld, internal/bot), STOP and report the exact path: the coordinator asks the owner to widen owns. No class literals; unknown town returns an error naming it. Do not touch internal/bot/goal.go (hot file).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 After an entry where the NPC is neither in the unit table nor in the presets, openNPC waits for the level presets and re-resolves (bounded, logged), two-act test (Lut Gholein and one other town); a failed heal no longer reads as chores done
- [ ] #2 Live check: lane-lab reruns an Act 2 R1 row (Druid 6725) and the town chores complete after a chicken entry to Lut Gholein (live check)
<!-- AC:END -->
