---
id: TASK-973
title: >-
  arbmig: P6 arbiter migration: outcome exit rule, TEMPORARY intents,
  lost-control
status: To Do
assignee:
  - live-agent
created_date: '2026-11-26T03:54:00Z'
updated_date: '2026-11-27T18:49:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-21
dependencies:
  - TASK-74799
priority: medium
ordinal: 461000
card: "arbmig"
owns:
  - "docs/design/arbiter-migration-p6.md"
  - "docs/arbiter.md"
  - "internal/arbiter/"
  - "cmd/d2scenario/"
  - "tools/provingground/arbiter-outcomes/"
  - "internal/bot/arbiter_control.go"
  - "internal/bot/arbiter_control_test.go"
  - "internal/bot/shadow.go"
  - "internal/bot/loop.go"
  - "internal/env/tuning_bot.go"
  - "data/darklaunch.json"
  - "docs/knobs.md"
exclusive: []
contracts: []
result: "Stages 1 to 4 built, NOT verified live. Stage 4: the outcome verdict over a whole recorded session (d2scenario arbiter-replay -session on the bot tick lines), a hit counted once per episode, two builds and a must-fail case tested offline. Stages 1 to 3: outcome harness on the Questy cases, temporary intents, lost-control hook, control path behind bot.arbiterControl with all eight families wired and a ledger row. Criterion 2 waits for a confirmed sandbox night; no real night scored yet. Remaining (live): AC 2, first family acting on one sandbox behind its knob. Stale dependency on TASK-981 removed (ticklog is merged). Remaining (live): AC 2 first arbiter family (survive, player) acting on one sandbox behind its knob with a ledger row."
lane: later
lane_note: "bclean-todo1 2026-12-20: kept To Do. AC 2 (first family acting on a sandbox) is decided by dlgradbot (TASK-74799, owner decision 2026-12-16: graduate bot.arbiterControl or make it by_design); the 2026-12-08 dark-launch review row 4 says mask 3 is not proven (docs/research/darklaunch-review-2026-12-08.md). Dependency added."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Cause classes killed: A (deciders undo each other, 29) and E (stale state after preemption). Roadmap row P6 (docs/research/fable-logic-review-2026-11-25.md 7.1, 7.3; ADR 0020 item 3). The owner approved the changed exit rule on 2026-11-26: a family moves by OUTCOME, not agreement: on recorded sessions (ticklog, d2arbiter -follow) and incident scenarios (incident1) the arbiter-led run has fewer P1 monitor hits than the chain-led run and no new ones; then the family moves behind its knob on one sandbox. This card rewrites the docs/arbiter.md migration table accordingly (it is a doc, not an ADR). Also: TEMPORARY intents and a lost-control hook (Baritone idea; two fields on Intent, one method on Source); sources read P2 refusals instead of re-deriving facts (also covers the quest-board intent source, boardsm 9 of the 2026-11-21 review, and town10 town.plan as source). Order of families unchanged: survive and player, chores and claim, gold farm and recovery, quest, level. Deletes after 14 days of no firing: five loop guards, chores cooldown family, forceTrip, claimSkipUntil. Depends on P2 (outcome1) and T4 (ticklog); soft on incident1. Risk: medium to high, the core. Enable criteria per family: outcome rule met on replays and incident scenarios, flip on one sandbox, 24 h watch with auto-revert, owner go; bot.arbiterShadow stays 1 meanwhile. Will split into several cards at start (one per family).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/arbiter.md migration table rewritten to the outcome rule
- [ ] #2 First family (survive, player) acting on one sandbox behind its own knob with a ledger row
<!-- AC:END -->

remaining: First family (survive, player) acting on one sandbox behind its own knob with a ledger row. (To Do 2026-11-29 by tools/backlog/reap_stale.py: partially merged, no unmerged branch commit for 3 days (limit 3), not in the merge queue; set In Progress when work restarts.)
