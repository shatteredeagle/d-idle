---
id: TASK-38101
title: 'hopwords: comments and docs name the right gating word for the Go East row'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T14:00:00Z'
updated_date: '2026-12-10T14:00:00Z'
labels:
  - ops
  - chore
  - lane-bot
dependencies: []
priority: low
ordinal: 734300
card: "hopwords"
no_milestone: "comments and docs only, decomp67 findings B1 and B3"
branch: agent/hopwords
lane: next
verified: offline
owns:
  - "internal/quest/dialog.go"
  - "cmd/d2bot/milestone.go"
  - "internal/saves/progress.go"
  - "docs/quest.md"
  - "docs/contracts/act1-campaign.md"
  - "backlog/tasks/task-38101 - hopwords-hop-row-gating-word-comments-and-docs.md"
evidence: "docs/quest.md, docs/contracts/act1-campaign.md; go test ./internal/quest ./internal/talk ok"
result: "offline-verified: comments and docs only; the row gating itself is in TASK-42300 which stays open for its live check."
exclusive: []
contracts:
  - "act1-campaign"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: decomp67 B1/B3 found comments and docs naming word 7 as the Go East gate. Done when: they cite the right word.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the five places name quest 6 bit 0 and cite the decomp67 doc
- [x] #2 no behaviour change (effcfg --app --check bfaf8094fdc6)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: comments and docs only; the row gating itself is in TASK-42300 which stays open for its live check.
