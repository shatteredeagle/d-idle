---
id: TASK-74969
title: 'sr-p0-merge: P0 merge the d2d fork line with upstream main (plan section 4 P0)'
status: Queued
assignee:
  - live-agent
created_date: '2026-12-17T17:33:00Z'
labels:
  - d2d
  - feature
  - lane-lab
dependencies: []
priority: high
ordinal: 68973000
card: "sr-p0-merge"
no_milestone: "owner order 2026-12-17 scenario runner"
branch: agent/sr-p0-merge
lane: next
epic: epic-scenariorunner
verified: U
partial: true
partial_reason: "card-only branch, work not started"
result: "card filed 2026-12-17 (owner order scenario runner), work not started; not verified live"
owns:
  - "docs/probes/sr-p0-merge.md"
exclusive:
  - "fork-branch:scenario-runner"
  - "d2d-lab-binary"
contracts: []
updated_date: '2026-12-17 19:39'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan section 4 P0, size M. Merge, do not replay; drop fidelity commits main already has; the 6 conflict files of forkmap section 5. Kill K3 (section 6): no green build and fork tests within one worker day -> stop, report; K4: check git grep -i scenario on upstream at the merge. Fork code is NOT in this repo (private d2d fork, GPL, no patch text here); this card owns only its record doc. Fork work is committed and pushed to the fork's private remote THE SAME DAY (scratch clones allowed, same-day push still applies); a doc may cite only a commit that is on that remote. Builds: nice -n 19, ninja -j4, every process through tools/agentrun.sh. Tag every claim V (verified, say how), S or U. Nothing is posted to GitHub or to the maintainer without the owner's go. Owner order 2026-12-17: build the headless scenario runner, all five asks, prove identical hashes. Plan: docs/research/scenario-runner-build-plan.md
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 fork line merged with upstream main on a new line branch, scenario-runner branched from it; fork builds and the fork's C++ tests plus tests/*_d2d.py pass; test_world_determinism passes (V, commands and fork commit named)
- [ ] #2 Tyrael door drill left as an open live-check box (K5)
- [ ] #3 record docs/probes/sr-p0-merge.md written with V/U tags, cites only commits on the fork's private remote, sha256 of outputs
<!-- AC:END -->
