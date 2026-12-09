---
id: TASK-25757
title: >-
  unlock: auto-equip and quest auto-start are earned unlocks (hero and account
  scope)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T20:47:00Z'
updated_date: '2026-12-09T21:38:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 25628000
card: "unlock"
no_milestone: "ADR 0036 follow-up"
branch: agent/unlock
lane: next
ship: on
evidence: "tests: internal/automation, cmd/d2bot TestAutomation*, internal/effcfg"
verified: U
result: "Auto-equip (Baal on Nightmare) and quest auto-start (Baal on Normal) are locked in the app preset and unlock per hero or for the account at 3 heroes; ledger data-dir/account-feats.jsonl; hardcore counts like softcore; unit tests only, not live (Baal feat detection U)"
owns:
  - "internal/automation"
  - "data/unlocks/automations.json"
  - "data/unlocks/unlocks.go"
  - "internal/apppreset"
  - "cmd/d2bot"
  - "internal/watch"
  - "internal/effcfg"
  - "release/features.json"
  - "tools/provingground/scenarios/apppreset.json"
  - "docs/automation-unlocks.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 App preset drops gearDecisions, gearScore, quests.autoAll; lab unchanged
- [x] #2 Unlock data, ledger, hero and account scope, DIDLE_DEV override
- [x] #3 Options Automation section with locked progress and per-hero switch
- [x] #4 features.json unlock state, effcfg dump shows locked
- [x] #5 Tests: two classes, locked, hero, account, switch, lab golden
<!-- AC:END -->
