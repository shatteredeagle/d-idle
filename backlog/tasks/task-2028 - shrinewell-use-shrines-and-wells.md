---
id: TASK-2028
title: 'shrinewell: use shrines and wells met on the walk, by rule'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-16
dependencies: []
priority: low
ordinal: 2028000
card: "shrinewell"
branch: agent/kolbotlane2
lane: parked
evidence: "merge 5d0543fb84 on origin/main changed files under the card owns (git diff --name-only 5d0543fb84^1 5d0543fb84); drift.py code D before; board-drift-1229d"
verified: offline
result: "merged, not verified live: open box needs a live or lab run (lab read first: count shrines and wells per Act 1 game from the existing area metrics before any code); closed by board-drift-1229d after a git check of the merge. Earlier result: Rule table and pure decision with two-class test landed (shrine.go, shrinerules.json); the lab count of shrines per game (AC 1) and the id map are NOT done and the walk does not call it yet. Offline only (U live)."
partial: true
partial_reason: "lab count of shrines per game needs a live read, not done"
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
live_check: "lab read first: count shrines and wells per Act 1 game from the existing area metrics before any code"
owns:
  - "internal/bot/shrine.go"
  - "internal/bot/shrine_test.go"
  - "docs/probes/shrinewell-2026-12.md"
  - "internal/bot/shrinerules.json"
exclusive: []
contracts: []
lane_note: "owner-approved defer 2026-12-27 (ready-queue re-rank: player-facing work first)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Kolbot takes health, mana, refilling and experience shrines and wells by rule while walking (core/Misc.js:560-835); ours uses none, so free healing and experience are left on the road. Done when: a rule table exists, the walk count per game is measured, and a Fake test takes a shrine only when the rule says so.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 lab read first: count shrines and wells per Act 1 game from the existing area metrics before any code
- [x] #2 rule table test with shrine ids, two classes
<!-- AC:END -->

remaining: lab read first: count shrines and wells per Act 1 game from the existing area metrics before any cod. (To Do 2026-12-17 by tools/backlog/reap_stale.py: partially merged, no unmerged branch commit for 11 days (limit 3), not in the merge queue; set In Progress when work restarts.)
