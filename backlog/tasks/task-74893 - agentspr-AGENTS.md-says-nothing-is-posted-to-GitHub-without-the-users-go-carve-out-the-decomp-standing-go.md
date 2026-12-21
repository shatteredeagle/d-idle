---
id: TASK-74893
title: >-
  agentspr: AGENTS.md says nothing is posted to GitHub without the user's go;
  carve out the decomp standing go
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T16:01:00Z'
updated_date: '2026-12-17T16:46:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 68968000
card: "agentspr"
no_milestone: "owner decision 2026-12-17"
branch: agent/agentspr
lane: now
verified: "offline"
result: "AGENTS.md private-fork section: one sentence carves out the decomp lane standing go for contract-passing upstream PRs (cap 3 open); the lane answers and fixes CodeRabbit comments on those PRs, never replies to a human (alerts the coordinator); new issues and other comments still need the go; queue wording kept. Doc only, merged, not verified live. | Closed Done offline 2026-12-20 (bclean-verify8): docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D)"
evidence: "owner popup 2026-12-17 | closing basis: docs/research/finding card: its output is the named doc or probe, nothing runs live; tests/commits as listed above, not re-run in the cleanup"
owns:
  - "AGENTS.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decided 2026-12-17: standing go for contract-passing upstream PRs from the decomp lane. One short sentence, no other change.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 AGENTS.md private-fork section: the nothing-posted rule keeps for issues and comments and everyone except the decomp lane's contract-passing upstream PRs (cap 3 open, docs/contracts/upstream-pr.md)
<!-- AC:END -->
