---
id: TASK-76192
title: 'scenpre-corpse: scenario pre.corpse (stage a corpse via deathlog record + dropped gear)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-30T14:44:00Z'
labels:
  - bot
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 69533000
card: "scenprecorpse"
serves: "infra"
no_milestone: "scenario runner epic TASK-74968"
branch: agent/scenprecorpse
lane: next
verified: U
partial: true
partial_reason: "card only, not started"
result: 'not started: card only'
owns:
  - "internal/scenario/"
  - "cmd/d2scenario/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Asked by lane-bot 2026-12-30 (savepointlog TASK-76191 unblocks the TASK-1597 row).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 scenario pre.corpse stages a corpse (deathlog record plus dropped gear) or loads a corpse-bearing earned save
- [ ] #2 TASK-1597 row can assert 'save point: deferred.*corpse' min 1 and 'saving and re-entering' max 0
<!-- AC:END -->
