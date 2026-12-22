---
id: TASK-1365
title: 'manakit: shop buys the mana the road guard demands'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T14:10:00Z'
updated_date: '2026-11-30T15:30:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 644000
card: "manakit"
no_milestone: "follow-up of the sorcplateau diagnosis"
branch: agent/manakit
lane: next
owns:
  - "internal/bot/task.go"
  - "internal/bot/loop.go"
  - "internal/bot/beltfill_test.go"
  - "internal/task/route.go"
exclusive: []
contracts: []
result: "Offline only, not verified live. The guard (supply profile monastery_road, mana min 2) and the shop share the plan data, but the shop bought mana only to that exact minimum (no buffer, unlike healing +2) and, when no plan answered, nothing beyond the belt plan while the guard still asked 2 of a caster. kitManaFor now buys the demand plus 1, with a caster fallback of task.RouteKitMana. Sorceress and Paladin tests. If the hero is simply gold-starved the fix does not help (stash held 4000+ gold in the logs, so S: not the cause)."
evidence: "docs/research/sorc-clvl16-plateau.md section 6; internal/bot/beltfill_test.go TestKitManaFor"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Shop kit mana equals what the guard demands plus a buffer, plan or no plan
- [x] #2 Tests for Sorceress and Paladin
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
