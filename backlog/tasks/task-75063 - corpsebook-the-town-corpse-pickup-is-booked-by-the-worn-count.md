---
id: TASK-75063
title: 'corpsebook: the town corpse pickup is booked by the worn count'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-18T15:00:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69014000
card: "corpsebook"
branch: agent/corpsebook
lane: now
verified: U
owns:
  - "internal/bot/corpsereset.go"
  - "internal/bot/corpsereset_test.go"
  - "cmd/d2bot/corpsewire.go"
  - "cmd/d2bot/corpsewire_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-18 15:49'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/fable-review-fbrecover-2026-12-18.md (review D, branch agent/fbrecover). Finding 1 (V, GK 6150-6152): the fresh-game town pickup returned the worn set in 192 of 192 resets, but all were logged 'not found in town, giving up' (corpsereset.go:131 needs found; the settle wait in cmd/d2bot/corpsewire.go:29-62 runs on the wall clock while lockstep stands still). So the '19 worked, 58 failed' figure is a decision split, not an outcome. Acceptance: (1) a pickup whose gear arrives one step after the click logs 'corpse: recovered in town', clears the pending state without counting a try and runs afterTownPickup; test for Sorceress and Paladin; (2) the settle wait uses the env clock, test with a stepping fake that the body is seen gone inside one call; (3) the death record of that death reads retrieved; (4) the trip queued for a failed retrieval is dropped when the pickup worked. Result says merged, not verified live, and names the log line for the lab check.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 pickup booked by worn count, env-clock settle, two-class test, death record retrieved
<!-- AC:END -->
