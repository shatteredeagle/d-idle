---
id: TASK-1325
title: >-
  sorcstall: a Sorceress in the field keeps walking the guarded road on a
  thinned mana kit
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T22:18:00Z'
updated_date: '2026-11-29T23:02:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
milestone: m-21
dependencies: []
priority: medium
ordinal: 622000
card: "sorcstall"
branch: agent/sorcstall
lane: next
ship: on
evidence: offline TestHopGuardUsesTheLeaveVerdictInTheField; V lab log 11 refusals, lab rerun pending
owns:
  - "internal/bot/geargate.go"
  - "internal/bot/routeguard.go"
  - "internal/bot/hopguard_test.go"
  - "internal/bot/outcome_routeguard_test.go"
  - "docs/levelplan3.md"
exclusive: []
result: "Cause: the guarded-hop check used the strict departure kit, so a caster at 1 of 2 mana potions was refused at Black Marsh 11 times and never entered the Catacombs (V lab logs); fix: hopGuardWhy uses the mid-route verdict in a field; offline test for two casters passes; not verified live (lab rerun pending)."
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: the Sorceress proof heroes stalled at clvl 15-16 for 700+ virtual minutes. Done when a hero with one of two mana potions left is not turned back at the next guarded hop.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Hop guard uses the mid-route verdict for a hero already in a field; regression test for two casters
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
