---
id: TASK-1650
title: 'engagefix: melee fights finish: fight completion, no mid-fight cancels, target stickiness, melee back-off'
status: In Progress
assignee:
  - live-agent
created_date: '2026-12-04T20:00:00Z'
labels:
  - bot
  - bug
dependencies: []
priority: high
ordinal: 738000
card: "engagefix"
milestone: m-17
branch: agent/engagefix
lane: now
evidence: docs/probes/engagement-fix-2026-12-04.md
verified: offline
result: "TODO"
controls: "TODO"
owns:
  - "internal/bot/yield.go"
  - "internal/bot/yield_test.go"
  - "internal/bot/engaged.go"
  - "internal/bot/engaged_test.go"
  - "internal/bot/loop.go"
  - "internal/bot/goal.go"
  - "internal/combat/target.go"
  - "internal/combat/fight.go"
  - "internal/combat/commit.go"
  - "internal/combat/commit_test.go"
  - "internal/combat/palprobe_test.go"
  - "internal/combat/classdata.go"
  - "internal/combat/classdata/profiles.json"
  - "internal/env/tuning_bot.go"
  - "cmd/d2bot/behaviors.go"
  - "internal/d2dcombat/rig.go"
  - "internal/bot/runner.go"
  - "internal/combat/fighter.go"
  - "internal/combat/reach.go"
  - "tools/provingground/golden/setup-played.tsv"
  - "data/seeds/heldout.json"
  - "tools/provingground/scenarios/engagement.json"
  - "tools/provingground/engagement_stats.py"
  - "tools/provingground/scenarios/tiers.json"
  - "docs/probes/engagement-fix-2026-12-04.md"
  - "docs/contracts/combat-loop.md"
exclusive: []
contracts:
  - "combat-loop"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner observation 2026-12-04 (confirmed by docs/research/combat-flow-review-2026-12-04.md): the Paladin is not aggressive, is distracted mid-combat and ignores enemies. Fix by data and profile fields first. Done when each gap has a failing-first test for Paladin and Sorceress and the before/after arena numbers are in the probe doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A walking fight ends on kill, unreachable or threat-cleared, bounded by stale rounds and a hard cap (knobs)
- [ ] #2 Non-emergency re-plans and routine trips do not cancel an engagement (allow-list as data)
- [ ] #3 Target stickiness: commit, adjacent first for melee, blocked swings requeue, unreachable requeued
- [ ] #4 Melee back-off breaks contact or is not issued
- [ ] #5 Before/after arena metrics on seeds 800-807
<!-- AC:END -->
