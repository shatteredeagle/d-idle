---
id: TASK-1284
title: 'gradwave-combat: combat.threatDodge graduates default-on, knob deleted'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T17:59:00Z'
updated_date: '2026-11-29T19:26:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
milestone: m-9
dependencies:
  - TASK-1283
priority: medium
ordinal: 593000
card: "gradwave-combat"
branch: agent/gradwave-combat
lane: now
ship: on
evidence: evid.threat-dodge GREEN on Paladin 11 and Sorceress 11 (lab 28c), TestThreatDodgeEvidence, threat_test.go, new TestThreatModelOnByDefaultTwoBuilds; sandbox Doofer 66 h at 1, no revert (docs/probes/gradwave-2026-11-29.md)
result: "Knob deleted (internal/env/retired_combat_threatDodge.go); the fight loop always ranks missiles with the threat table (a class missing from the table is still dodged) and the hostile context always carries dodgeReactMs, so owners of too-fast missiles are fought first. The radius-only branch is gone. Ledger default-on, knobs.md and setup golden regenerated (evid.threat-dodge sha only). New TestThreatModelOnByDefaultTwoBuilds (Sorceress, Paladin). Not build-specific: the threat table is game data. Proof synthetic; not verified live in this card."
owns:
  - "internal/env/tuning_combat.go"
  - "internal/env/retired_combat_threatDodge.go"
  - "internal/combat/fight.go"
  - "internal/combat/fighter.go"
  - "internal/combat/threat_test.go"
  - "tools/provingground/"
  - "data/darklaunch/combat.threatDodge.json"
  - "backlog/tasks/task-1263 - dark-combat.threatDodge-ledger-mirror.md"
exclusive: []
contracts: []
knob:
  - "combat.threatDodge"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Stacked on agent/gradwave-bot (merge after it). Done when the knob is gone.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 knob deleted, retired_combat_threatDodge.go, ledger default-on, knobs.md regenerated
- [x] #2 the radius-only dodge branch is deleted; the threat model ranks every missile on top of the hero
- [x] #3 scenario trigger dropped, setup golden regenerated (2 rows, sha only); a two-build test pins the default
<!-- AC:END -->
