---
id: TASK-75727
title: >-
  slkitfloor: does SoloLeveling hold Act 1 areas back on a low potion kit?
  (read-only research)
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-24T07:33:00Z'
updated_date: '2026-12-24T07:50:00Z'
labels:
  - docs
  - research
  - lane-bot
dependencies: []
priority: high
ordinal: 69353000
card: "slkitfloor"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slkitfloor
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; owner-read: reopen when the owner reads the doc or diff and gives a go"
verify: live
verified: U
result: "doc docs/research/sl-kit-floor-2026-12-24.md: SL trips to town on an empty belt only and never holds an area; our self-heal floor is bypassed when town.beltTrigger 1 (default) so only its log runs; recommendation NEEDS OWNER (align). Not verified live; arm config not read."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
evidence: "read of kitrelax.go, route.go, admit.go, SoloLeveling MiscOverrides.js/TownChicken.js; tools/preflight-local.sh"
live_check: "owner reads the doc and decides keep, align or remove the kit self-heal road floor"
started: 2026-12-24
owns:
  - "docs/research/sl-kit-floor-2026-12-24.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Evidence: lane-lab read of Necromancer arm SXN26708 (night-2026-12-23-AB): 135 log lines 'route guard: kit self-heal: N healing potions < 3 for 5 game minutes, the road floor is now 2' (internal/bot/kitrelax.go:49), 414 'step refused', 143 'quest auto-start held back', 14 hold too_weak refusals on Catacombs L2/L3, Jail L2, Tower Cellar; admission.json row act1_cathedral_catacombs minLevel 11. Owner decision 2026-12-23: remaining admission/road floors OFF by default (SoloLeveling alignment). Question: is the kit self-heal floor a surviving floor that should be OFF, a SoloLeveling behaviour, or a safety rule to keep? Read SoloLeveling source (see docs/research/sololeveling-alignment-audit-2026-12-23.md) and kitrelax.go; no code changes. Done when: doc with V/S/U tags and a recommendation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc answers: what SoloLeveling does with a low potion kit (town trip vs hold back), what kitrelax.go does, the difference, and a recommendation tagged NEEDS OWNER
- [ ] #2 Live check: owner reads the doc and decides keep, align or remove the kit self-heal road floor (live check)
<!-- AC:END -->
