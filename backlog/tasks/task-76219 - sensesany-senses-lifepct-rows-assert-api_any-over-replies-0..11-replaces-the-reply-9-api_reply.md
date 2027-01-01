---
id: TASK-76219
title: 'sensesany: senses lifepct rows assert api_any over replies 0..11 (replaces the reply-9 api_reply)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-31T09:41:00Z'
labels:
  - bot
  - drill
  - lane-bot
dependencies: []
priority: medium
ordinal: 69545000
card: "sensesany"
serves: "infra"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/sensesany
lane: next
verified: U
controls: TODO
result: "data fix, merged not verified live: senses lifepct paladin and sorceress rows assert api_any over replies 0..11 (min 1, max 100) instead of api_reply at index 9"
partial: true
partial_reason: "data-only; needs a live rerun, and a fall of lifePct is still not proved"
evidence: "go run ./cmd/d2scenario validate (453 scenarios ok)"
owns:
  - "tools/provingground/scenarios/senses.json"
  - "tools/provingground/golden/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 senses lifepct rows use api_any; validate green
<!-- AC:END -->
