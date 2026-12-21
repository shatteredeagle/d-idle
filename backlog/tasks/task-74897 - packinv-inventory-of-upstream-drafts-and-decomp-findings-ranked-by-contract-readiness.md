---
id: TASK-74897
title: >-
  packinv: inventory of upstream drafts and decomp findings ranked by contract
  readiness
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T16:14:00Z'
updated_date: '2026-12-17T17:19:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 68966000
card: "packinv"
no_milestone: "decomp standing mode, owner decision 2026-12-17"
branch: agent/packinv
lane: now
verified: "offline"
result: "Inventory written: docs/upstream/pack-inventory-2026-12-17.md. 197 of 199 of our upstream PRs merged, #855 open (feature), almost every old draft merged. Unmerged packs ranked: 1 monster-block-r2, 2 cairn-portal-r1, 3 death-corpse-exp; lab differentials ranked. Docs only, nothing posted, not verified live. | Closed Done offline 2026-12-20 (bclean-verify8): docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D)"
evidence: "gh pr list --repo psi29a/d2decomped --state all --author @me (read only); files read named per row in the doc; tools/preflight-local.sh | closing basis: docs/research/finding card: its output is the named doc or probe, nothing runs live; tests/commits as listed above, not re-run in the cleanup"
owns:
  - "docs/upstream/pack-inventory-2026-12-17.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner standing mode 2026-12-17 (keep 3 upstream PRs open on psi29a/d2decomped). Done when: the inventory doc is on the branch; nothing posted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 every docs/upstream/drafts/* and decomp finding listed with proof size, U links left, claim count and the next missing proof
- [x] #2 ranked by readiness against docs/contracts/upstream-pr.md; best two packs and the lab differentials each needs (ranked) named
<!-- AC:END -->
