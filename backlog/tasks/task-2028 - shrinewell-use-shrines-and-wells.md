---
id: TASK-2028
title: 'shrinewell: use shrines and wells met on the walk, by rule'
status: To Do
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
lane: later
evidence: docs/research/priorart/kolbot-ecosystem-deep-read-2026-12-05.md
verified: U
result: "Rule table and pure decision with two-class test landed (shrine.go, shrinerules.json); the lab count of shrines per game (AC 1) and the id map are NOT done and the walk does not call it yet. Offline only (U live)."
partial: true
partial_reason: "lab count of shrines per game needs a live read, not done"
owns:
  - "internal/bot/shrine.go"
  - "internal/bot/shrine_test.go"
  - "docs/probes/shrinewell-2026-12.md"
  - "internal/bot/shrinerules.json"
exclusive: []
contracts: []
lane_note: "bclean-todo1 2026-12-20: kept To Do (partial). Rule table and decision on main; AC 1 lab count and the walk wiring open. Kolbot idea, not on the earned Act 1 path."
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
