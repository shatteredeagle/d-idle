---
id: TASK-25776
title: 'macswitch: character switch parks over stale files, preflight, heal'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-10T02:02:00Z'
labels:
  - bot
  - bug
dependencies: []
priority: high
ordinal: 25636000
card: "macswitch"
no_milestone: "urgent bug"
branch: agent/macswitch
lane: next
verified: U
result: "Fixed offline (not verified live): parking keeps both copies, preflight, active-char last, Heal, exitSwitch=7. Root cause from the owner Mac logs."
owns:
  - internal/watch/web/characters.json
  - "internal/charsel"
  - "cmd/d2bot/charwire.go"
  - "cmd/d2bot/charwire_test.go"
  - "cmd/d2bot/charswitch_state_test.go"
  - "cmd/d2bot/supervise.go"
  - "docs/probes/mac-character-switch-2026-12-09.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 stale parked files kept aside, switch goes through
- [x] #2 preflight before leaving the game; active-char last; startup heal
- [x] #3 exitSwitch distinct from exitStartup
<!-- AC:END -->
