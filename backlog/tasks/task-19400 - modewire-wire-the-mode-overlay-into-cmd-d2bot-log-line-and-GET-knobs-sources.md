---
id: TASK-19400
title: >-
  modewire: wire the mode overlay into cmd/d2bot, start log line and GET /knobs
  sources
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T13:30:00Z'
updated_date: '2026-12-10T13:36:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 15004200
card: "modewire"
no_milestone: "follows modevars (TASK-18101)"
branch: agent/modewire
lane: next
verified: U
result: "Offline only, not verified live: cmd/d2bot (live and d2d backends) builds the tuning with BuildTuningWith from bot.StartOverlay (mode from the operator field, softcore reads no overlay, hardcore reads the embedded data/modevars/hardcore.json after the resource knobs are registered), logs one 'mode ...' line with the overlay values, and Tuner.SetMode keeps the overlay across dashboard edits. GET /knobs now carries mode and a per-knob source (default, profile, overlay, override). The hardcore flag is not read in cmd/d2bot. Class rows apply only once the class is known (Tuner.SetMode(mode, ov.Values(class)) at character load, not wired here); start uses the shared rows."
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "cmd/d2bot/d2dbackend.go"
  - "cmd/d2bot/live.go"
  - "internal/bot/mode.go"
  - "internal/bot/tuner.go"
  - "internal/bot/modewire_test.go"
  - "internal/modevars/modevars.go"
  - "internal/api/tuning.go"
  - "data/modevars/embed.go"
  - "docs/modevars.md"
  - "data/modevars/hardcore.json"
  - "internal/bot/config.go"
  - "backlog/tasks/task-18101 - modevars-mode-overlay-file-loader-and-validation.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: follow-up of modevars (ADR 0035 item 3). Done when: cmd/d2bot applies the overlay at start, logs the mode and values, and GET /knobs shows value source.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 cmd/d2bot builds the tuning with BuildTuningWith after resource knob registration; no hardcore flag read outside bot.StartOverlay
- [x] #2 start log line names the mode and the overlay values
- [x] #3 GET /knobs shows mode and each knob's source (default, profile, overlay, override); tests with two classes
- [x] #4 per-package tests on the worker host
<!-- AC:END -->
