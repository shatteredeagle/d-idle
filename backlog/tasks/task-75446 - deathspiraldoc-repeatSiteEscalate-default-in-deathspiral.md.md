---
id: TASK-75446
title: 'deathspiraldoc: repeatSiteEscalate default in deathspiral.md'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T20:45:00Z'
updated_date: '2026-12-22T21:55:00Z'
labels:
  - docs
  - chore
  - lane-core
dependencies: []
priority: medium
ordinal: 69244000
card: "deathspiraldoc"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/followcards
lane: next
verify: live
verified: offline
result: docs/deathspiral.md now says repeatSiteEscalate default 0 (deathrules); docs only
live_check: "none needed: docs wording only"
owns:
  - "docs/deathspiral.md"
exclusive: []
contracts: []
evidence: "tuning_bot.go Default 0, deathrule.go:74 returns base when <=0; verified offline 2026-12-25 (verifysprint): docs/deathspiral.md line 100 states repeatSiteEscalate default 0; merge c3e34072bf"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/deathspiral.md states bot.repeatSiteEscalate default 0 (V: internal/env/tuning_bot.go, internal/bot/deathrule.go:74)
- [x] #2 Live check: none needed: docs wording only (live check)
<!-- AC:END -->
