---
id: TASK-74874
title: >-
  pr29fix: reword the rate<=0 point in the PR 29 review draft (reachable at fbr
  -35, unsampled)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T15:22:00Z'
updated_date: '2026-12-17T16:02:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: low
ordinal: 68958000
card: "pr29fix"
no_milestone: "community PR review, decomp lane"
branch: agent/pr29fix
lane: next
verified: "offline"
result: "reworded the rate<=0 point (reachable only at fbr -35 non-holy speed 64..99, essentially unsampled, 1 tick UNVERIFIED) and added section 6b, a ready-to-post comment; docs only, not verified live, nothing posted | Closed Done offline 2026-12-20 (bclean-verify8): docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D)"
evidence: "read gh pr diff 29; arithmetic of E(fbr) and factor by hand; tools/preflight-local.sh | closing basis: docs/research/finding card: its output is the named doc or probe, nothing runs live; tests/commits as listed above, not re-run in the cleanup"
owns:
  - "docs/research/pr29-review.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: lane-decomp verdict 2026-12-17: the draft's 'never hit' is the wrong condition (the PR's d2d_fixed returns early when product//100 == 0). Done when: the draft is reworded and nothing is posted to GitHub.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 pr29-review.md says the rate<=0 branch is reachable only at fbr -35 non-holy speed 64..99, essentially unsampled, its 1-tick result UNVERIFIED; the line-number mismatch (609 local vs 614 PR) stays an ask to the author
<!-- AC:END -->
