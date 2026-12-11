---
id: TASK-25776
title: 'macswitch: character switch parks over stale files, preflight, heal'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T02:02:00Z'
updated_date: '2026-12-10T13:38:00Z'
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
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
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
