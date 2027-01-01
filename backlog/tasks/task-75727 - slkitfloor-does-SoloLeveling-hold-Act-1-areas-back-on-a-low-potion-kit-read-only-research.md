---
id: TASK-75727
title: >-
  slkitfloor: does SoloLeveling hold Act 1 areas back on a low potion kit?
  (read-only research)
status: Verify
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
verify: live
verified: offline
result: "merged, not verified live: open box needs a live or lab run (Live check: owner reads the doc and decides keep, align or remove the kit self-heal road floor); closed by board-drift-1229d after a git check of the merge. Earlier result: doc docs/research/sl-kit-floor-2026-12-24.md: SL trips to town on an empty belt only and never holds an area; our self-heal floor is bypassed when town.beltTrigger 1 (default) so only its log runs; recommendation NEEDS OWNER (align). Not verified live; arm config not read."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
evidence: "merge 432af082db on origin/main changed files under the card owns (git diff --name-only 432af082db^1 432af082db); drift.py code D before; board-drift-1229d"
live_check: "owner reads the doc and decides keep, align or remove the kit self-heal road floor"
started: 2026-12-24
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
owns:
  - "docs/research/sl-kit-floor-2026-12-24.md"
exclusive: []
contracts: []
lane_note: "owner decision 2026-12-28 (drift triage Q16): remove the kit self-heal road floor; work card kitfloor (TASK-76111)"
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
