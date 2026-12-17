---
id: TASK-74867
title: >-
  pr29review: review community PR 29 (player block recovery differential), draft
  only
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T14:44:00Z'
updated_date: '2026-12-17T15:11:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: low
ordinal: 68956000
card: "pr29review"
no_milestone: "community PR review, decomp lane"
branch: agent/pr29review
lane: next
verified: U
result: "Draft review in docs/research/pr29-review.md: approve with small asks; nothing posted to GitHub; partial: the emulator run was not reproduced and the d4533c915 line numbers could not be matched (U)."
evidence: "gh pr view 29 / gh pr diff 29 read only; local d2d tree read for combat.cpp, combat.hpp, setup.cpp; no run"
owns:
  - "docs/research/pr29-review.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: community PR 29 (docs/research/playerdef-diff-block.md + tools/emu/playerdef_blk.py, public repo). Read the PR diff with gh pr diff 29, check its claims (combat.cpp:614 negative FBR, d4533c915 pin, 0 diffs standard FBR) against the repo, and draft the review text. Tag every claim V/U. Nothing is posted to GitHub (owner go needed). Done when: the draft doc exists.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/pr29-review.md lists claims checked against the repo, with file reads and a recommended review text; nothing is posted to GitHub
<!-- AC:END -->
