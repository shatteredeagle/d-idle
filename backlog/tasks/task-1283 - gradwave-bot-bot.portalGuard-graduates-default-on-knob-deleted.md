---
id: TASK-1283
title: 'gradwave-bot: bot.portalGuard graduates default-on, knob deleted'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T17:56:00Z'
updated_date: '2026-11-29T20:08:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
milestone: m-9
dependencies:
  - TASK-1281
priority: medium
ordinal: 592000
card: "gradwave-bot"
branch: agent/gradwave-bot
lane: now
ship: on
evidence: TestPortalGuardTwoBuilds (Sorceress, Paladin), TestPortalGuardNeverLooserWithoutTerms, TestPortalGuardEvidenceTwoBuilds; evid.portal-guard GREEN both classes (lab 28c); sandbox Doofer 66 h at 1, no revert (docs/probes/gradwave-2026-11-29.md)
result: "Knob deleted (internal/env/retired_bot_portalGuard.go), combat's castGuard always builds the expected-damage guard (Mode 1); resource.CastGuard keeps Mode, its zero value is still the count rule and the fallback for a missing damage term. Ledger default-on, knobs.md and setup golden regenerated (evid.portal-guard sha only). Not build-specific: no class data. Proof synthetic (two-class unit tests, lab evid.portal-guard both classes); not verified live in this card."
owns:
  - "internal/env/tuning_bot.go"
  - "internal/env/retired_bot_portalGuard.go"
  - "internal/combat/castguard.go"
  - "internal/combat/castguard_test.go"
  - "internal/combat/decide_prop_test.go"
  - "internal/combat/safety.go"
  - "internal/resource/castguard.go"
  - "tools/knobdump/main.go"
  - "tools/provingground/"
  - "data/darklaunch/bot.portalGuard.json"
  - "backlog/tasks/task-1258 - dark-bot.portalGuard-ledger-mirror.md"
exclusive: []
contracts: []
knob:
  - "bot.portalGuard"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Stacked on agent/gradwave (merge after it). The expected-damage portal guard is always on; a missing damage term still falls back to the count rule. Done when the knob is gone.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 knob deleted, retired_bot_portalGuard.go, ledger default-on, knobs.md regenerated
- [x] #2 scenario trigger dropped, setup golden regenerated (2 rows, sha only)
- [x] #3 portal guard tests still cover the expected-damage rule and the count-rule fallback for two classes
<!-- AC:END -->
