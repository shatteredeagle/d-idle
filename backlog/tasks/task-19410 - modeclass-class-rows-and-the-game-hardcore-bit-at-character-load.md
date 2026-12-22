---
id: TASK-19410
title: 'modeclass: class rows and the game hardcore bit at character load'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T14:00:00Z'
updated_date: '2026-12-10T13:36:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 15004300
card: "modeclass"
no_milestone: "follows modewire (TASK-19400)"
branch: agent/modeclass
lane: next
verified: U
result: "Offline only, not verified live: at character load the runner resolves the mode from the game's own hardcore bit (ResolveMode, already allowlisted; operator field still wins) and calls the hook cmd/d2bot installs (bot.NewModeApply via Runner.SetModeApply), which re-runs Tuner.SetMode with the shared plus the loaded class's rows; the log line and GET /knobs show them with source overlay. Class names come from the loaded character (ClassKey, lowercase classdata name); a class outside the table is an error naming it and the start overlay stays. Tests: Sorceress and Barbarian rows, softcore characters change nothing, unknown class. No numbers added."
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "cmd/d2bot/d2dbackend.go"
  - "cmd/d2bot/live.go"
  - "internal/bot/mode.go"
  - "internal/bot/runner.go"
  - "internal/bot/modeclass_test.go"
  - "docs/modevars.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: follow-up of modewire (ADR 0035). Done when: class rows apply at character load and the mode comes from the game's hardcore bit.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 class rows applied at character load; log line and GET /knobs show them with their source
- [x] #2 mode derived from the game's hardcore bit through the allowlisted place only; modeguard test green
- [x] #3 two classes plus a softcore character proving zero change; unknown class is an error
- [x] #4 per-package tests on the worker host
<!-- AC:END -->
