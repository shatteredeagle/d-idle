---
id: TASK-75128
title: 'fkline: one fork line with upstream main, the runner and its two fixes'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T18:09:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-lab
milestone: m-8
dependencies:
  - TASK-75127
priority: medium
ordinal: 69055000
card: "fkline"
branch: agent/fkline
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/dx-fkline.md"
exclusive:
  - "fork-branch:didle/line-20261219"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 11, NOW, 8 to 12 h. FORK WORK: done in the private d2d fork checkout on the exclusive branch; every commit is pushed to the fork's private remote the same day; no fork code or patch text enters this repo (this card owns only the record doc, which cites a commit only after git ls-remote shows it). Nothing posted to GitHub. Sonnet; Opus singly if no green build after one worker day (build plan K3). Lane label lab is the card filer's choice; the coordinator may change it. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 a new line branch (never rewritten) = current runner line merged with upstream main of the day plus scenario-runner, sr-sessiontick (63100bb9e) and sr-r3-levels (b7887427d); merge, not replay
- [ ] #2 dropped at the merge and listed: the fork's own itemgen commits and save writer copy that main now has (forkmap B1, B2); the Tyrael door takes main's version; its lab drill is a live box
- [ ] #3 builds; the fork's ctest set passes with test_world_determinism, the sr_* tests and the verb tests named in the record with results
- [ ] #4 scenario-run reproduces the recorded world-tier digests of sr-p5-proof for both proof scenarios, or the record says which upstream change moved them (bisected)
- [ ] #5 dxwirelive passes on the build
- [ ] #6 the four trigger greps of the plan (scenario runner, devctl option, --mod or -direct, new Event kinds) are run on upstream main and their results are in the record
- [ ] #7 same-day push to the fork's private remote; tip hash in the record after git ls-remote
<!-- AC:END -->
