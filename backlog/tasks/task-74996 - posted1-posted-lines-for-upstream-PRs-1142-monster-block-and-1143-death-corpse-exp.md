---
id: TASK-74996
title: >-
  posted1: posted lines for upstream PRs 1142 (monster-block) and 1143
  (death-corpse-exp)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-17T22:51:00Z'
updated_date: '2026-12-18T01:32:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 68987000
card: "posted1"
no_milestone: "decomp standing mode, owner decision 2026-12-17"
branch: agent/posted1
lane: now
verified: U
result: "posted lines for #1142 and #1143 added to both packs; read-only on GitHub, not verified live beyond gh pr view"
evidence: "gh pr list --repo psi29a/d2decomped --author @me --state open; gh pr view 1142 / 1143; tools/preflight-local.sh"
owns:
  - "docs/research/pr-monster-block-evidence-pack.md"
  - "docs/research/pr-death-corpse-evidence-pack.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: contract 'Every upstream post is logged'. Done when: lines in both packs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 each pack has a posted: line with date, what, URL and the go reference (standing go, owner popup 2026-12-17 for #1143)
- [x] #2 pack heads say the PR number and state open
<!-- AC:END -->
