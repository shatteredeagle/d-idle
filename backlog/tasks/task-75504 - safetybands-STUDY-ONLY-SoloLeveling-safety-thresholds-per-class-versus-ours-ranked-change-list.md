---
id: TASK-75504
title: >-
  safetybands: STUDY ONLY, SoloLeveling safety thresholds per class versus ours,
  ranked change list
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-23T05:50:00Z'
updated_date: '2026-12-23T06:10:00Z'
labels:
  - docs
  - research
  - lane-bot
dependencies: []
priority: medium
ordinal: 69273000
card: "safetybands"
no_milestone: "study first, fbsafety S-6; no code or data edits"
branch: agent/safetybands
lane: parked
verify: live
verified: offline
result: "merged, not verified live: open box needs a live or lab run (Live check: n/a: doc only; the owner decides adopt-or-not after reading it); closed by board-drift-1229d after a git check of the merge. Earlier result: doc only; not verified live"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "n/a: doc only; the owner decides adopt-or-not after reading it"
started: 2026-12-23
evidence: "merge 93fb4470fe on origin/main changed files under the card owns (git diff --name-only 93fb4470fe^1 93fb4470fe); drift.py code D before; board-drift-1229d"
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
owns:
  - "docs/probes/safetybands-sl-vs-ours-2026-12-23.md"
exclusive: []
contracts: []
lane_note: "owner 2026-12-28 (drift triage Q17): adopt the top-ranked SoloLeveling safety-band items as cards; work card slsafety (TASK-76112)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator order 2026-12-23, Fable gap S-6 (docs/probes/fable-gaps-2026-12-22.md). The 2026-12-22 SoloLeveling decision covers gear weights and builds, NOT combat safety bands; recent potion-not-drunk reds (card 75477) sit in that area. Sources: ~/d2d-lab/priorart/Kolbot-SoloPlay (read-only, ideas and data facts only, no code copied, GPL). Ours: internal/combat/classdata profiles, internal/combat/safety.go tuning, internal/env tuning knobs (docs/knobs.md). Doc only; adopting is a later owner-level decision.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 doc lists SoloLeveling's safety values (chicken, potion, retreat thresholds per class, with file and line in the prior-art checkout) next to ours (profile and tuning data, with file and line), each tagged V or U
- [x] #2 doc says which differences would move config_hash or behaviour and gives a ranked change list; no code or data edited
- [ ] #3 Live check: n/a: doc only; the owner decides adopt-or-not after reading it (live check)
<!-- AC:END -->
