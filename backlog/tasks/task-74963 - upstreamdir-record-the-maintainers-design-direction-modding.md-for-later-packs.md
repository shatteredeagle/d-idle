---
id: TASK-74963
title: >-
  upstreamdir: record the maintainer's design direction (modding.md) for later
  packs
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T16:46:00Z'
updated_date: '2026-12-17T17:04:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 68970000
card: "upstreamdir"
no_milestone: "decomp standing mode, owner decision 2026-12-17"
branch: agent/upstreamdirection
lane: now
verified: "offline"
result: "note written: maintainer routes lockstep, lab verbs, frame feed to the scenario runner, devctl dev-only, time to the World tick (1.5); rules for packs listed; read only, not verified live | Closed Done offline 2026-12-20 (bclean-verify8): docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D)"
evidence: "gh api GET of docs/design/modding.md (sections 1.5, Dev tooling, #849 items) and of the #855 comment; tools/preflight-local.sh | closing basis: docs/research/finding card: its output is the named doc or probe, nothing runs live; tests/commits as listed above, not re-run in the cleanup"
owns:
  - "docs/research/priorart/upstream-design-direction.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner 2026-12-17, PR #855 is left to close; later packs must respect the plan. Done when: note on branch.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 note says where the maintainer routes lockstep, debug setters, lab verbs and devctl verbs, with the source section
- [x] #2 rule for packs: tooling and fork-only items are not upstream PRs; a fidelity claim never adds devctl verbs
<!-- AC:END -->
