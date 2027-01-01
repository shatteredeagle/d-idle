---
id: TASK-75731
title: >-
  slretreat: why Sorc/Necro/Barb retreat at the Andariel door at 45-54% life 20k
  times (read-only research)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-24T09:36:00Z'
updated_date: '2026-12-24T09:51:00Z'
labels:
  - docs
  - research
  - lane-bot
dependencies: []
priority: high
ordinal: 69356000
card: "slretreat"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slretreat
lane: parked
verify: live
verified: offline
result: "merged, not verified live: open box needs a live or lab run (Live check: owner reads the doc and decides the retreat rule change); closed by board-drift-1229d after a git check of the merge. Earlier result: doc written, read-only research: retreat rule is ours (encounters.json rows, encounter.go retreatLine), SoloLeveling has none; 20k lines is a log-grep artifact; cause is no potions/TP at the door, stale portal return and no damage; not verified live"
evidence: "merge 14052d3d5d on origin/main changed files under the card owns (git diff --name-only 14052d3d5d^1 14052d3d5d); drift.py code D before; board-drift-1229d"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "owner reads the doc and decides the retreat rule change"
started: 2026-12-24
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
owns:
  - "docs/research/sl-andariel-retreat-2026-12-24.md"
exclusive: []
contracts: []
lane_note: "owner decision 2026-12-28 (drift triage Q15): align Andariel retreat with SoloLeveling (no percent retreat, fix the potion/TP cause); work card andretreat (TASK-76110)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Evidence (lane-lab, Act 2 R1 arms ended RED at the 6000 vmin cap, main 2493e3510a): Sorc 6704 18 Andariel runs 0 kills 149 deaths (Tainted, Afflicted, Blade Razor in Cathedral/Catacombs L3); Necro 6708 11 runs 0 kills; Barb 6712 50 runs 0 kills; 20-23k retreat log lines per arm, 'retreat 1/4 at 45% life: back to the staging portal', phases stage,outer-clear,hold-ring,locate,attack,hazard:adds,stage-retreat; same loop as the Act 1 Barbarian 6271 RED. Assassin 6720 GREEN killed Andariel by the board path. Questions: which rule fires the retreat (file:line, threshold, knob), is it SoloLeveling's rule or ours, what do SoloLeveling's Andariel scripts do at low life (potions, town, hold), why do Sorc/Necro/Barb loop while Assassin does not. Read the repo and the SoloLeveling source cited by docs/research/sololeveling-alignment-audit-2026-12-23.md; logs are under the lane-lab arm dirs named in docs/probes if present. No code changes. Done when: doc with V/S/U tags and a recommendation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc answers: what our retreat rule is (threshold, source file:line), what SoloLeveling does at the Andariel door, the difference, and a ranked change list tagged NEEDS OWNER
- [ ] #2 Live check: owner reads the doc and decides the retreat rule change (live check)
<!-- AC:END -->
