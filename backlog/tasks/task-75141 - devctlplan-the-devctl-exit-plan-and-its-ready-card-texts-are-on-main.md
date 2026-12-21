---
id: TASK-75141
title: 'devctlplan: the devctl exit plan and its ready card texts are on main'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T18:12:00Z'
updated_date: '2026-12-19T18:30:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-24
dependencies: []
priority: medium
ordinal: 69068000
card: "devctlplan"
branch: agent/dxcards
lane: next
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): plan and card-text docs on main, both ACs ticked; nothing to run. Original result: Plan and card-text docs added; 26 follow-up cards filed as Proposed (dx*, fk*, keytick, itematpin, journalsock). Docs only, not verified live (nothing to run)."
evidence: "tools/preflight-local.sh; python3 -I tools/backlog/check.py; cleanup 2026-12-20: docs/research/devctl-exit-plan-2026-12-19.md and devctl-exit-cards-2026-12-19.md present on origin/main (checked 2026-12-20); merge 7fef5d65bc (agent/dxcards)"
owns:
  - "docs/research/devctl-exit-plan-2026-12-19.md"
  - "docs/research/devctl-exit-cards-2026-12-19.md"
  - "backlog/tasks/task-751[1-4]*"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Docs-only record of the plan (owns also names the batch's own card files so ownscheck passes) for leaving the devctl control channel; this card carries branch agent/dxcards so the merge preflight's ownscheck passes for the card batch. The other dx and fk cards carry their own branches so the merge does not close them. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/devctl-exit-plan-2026-12-19.md and docs/research/devctl-exit-cards-2026-12-19.md are on main
- [x] #2 the status banner of both says current and names the filed cards (keys dx*, fk*)
<!-- AC:END -->
