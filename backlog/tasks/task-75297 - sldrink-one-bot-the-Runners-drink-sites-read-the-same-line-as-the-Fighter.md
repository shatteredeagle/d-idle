---
id: TASK-75297
title: 'sldrink-one-bot: the Runner''s drink sites read the same line as the Fighter'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-21T18:08:00Z'
updated_date: '2026-12-21T22:12:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 69170000
card: "sldrink-one-bot"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/sldrinkonebot
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
verified: offline
result: "merged, not verified live: owned Runner drink sites (resource.go safety/resource-need via resTuning, invariants, autopsy) read combat.ResolveDrink; goal.go sites handed over as a patch; no row = knob value, config hash unchanged"
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: metric of the card read on the next arm group"
owns:
  - "internal/bot/resource.go"
  - "internal/bot/autopsy.go"
  - "internal/bot/invariants.go"
  - "internal/bot/resource_drink_test.go"
exclusive: []
contracts: []
evidence: go test -short ./internal/bot ./internal/combat ./cmd/d2bot green on the worker host; TestRunnerDrinkLinesFollowTheResolver (Sorceress row, Paladin no row); effcfg --app = release/gates.json config_hash edf2daca81f6
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 5 (bot half); row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: The ten Runner sites read the knob (55 life, 25 mana, E10 correction 1) while the Fighter reads the profile row; a profile row alone makes half the change inert (synthesis conflict 2). Wire them to the resolver of sldrink-one-hero; with no profile row the value stays the knob, so the behaviour is unchanged until card sldrink-rows.

Metric: `linesgold` golden: every consumer reads one value per profile; no diff in the journal for a profile without a `drink` row (replay neutral, archdec A2).

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Behaviour change: the test runs against two builds (the default Sorceress and one other class), per AGENTS.md build flexibility; builds are data (profile or class rows), no class check in Go.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Done when: the change merged with its test, metric read on the next arm group; the card is filed only, work not started.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The change is made as described in the description (data row or code, no new knob) and its test passes for two builds
- [ ] #2 Live check (lane-lab): metric of the card read on the next arm group
<!-- AC:END -->
