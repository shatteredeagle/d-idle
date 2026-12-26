---
id: TASK-75871
title: 'decompq: oracle queue rows for portal cast under attack, arrows/quiver, monster crit'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T04:36:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69401000
card: "decompq"
no_milestone: "decomp lane queue upkeep"
branch: agent/decompq
lane: next
verified: U
owns:
  - "docs/decomp-queue.md"
exclusive: []
contracts: []
result: "queue rows 25-27 added (portal cast under attack, arrows and quiver, monster crit) plus the skipped Charge line; docs only, nothing run"
evidence: "git diff docs/decomp-queue.md; python3 -I tools/backlog/check.py"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-26 via coordinator: aim the decomp oracle at open bot/Verify questions by bot need; skip held/unsupported skill (Paladin Charge).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/decomp-queue.md has rows for portal cast under attack, arrows/quiver, monster crit (8bcc0825a vs game.exe), each with trigger and evidence
<!-- AC:END -->
