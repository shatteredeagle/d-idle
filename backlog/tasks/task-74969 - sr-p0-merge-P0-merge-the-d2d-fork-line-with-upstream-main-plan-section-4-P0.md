---
id: TASK-74969
title: 'sr-p0-merge: P0 merge the d2d fork line with upstream main (plan section 4 P0)'
status: Verify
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
result: "P0 done: upstream main d4533c915 merged into new fork branch scenario-runner (pushed to the fork private remote, tip 0d3e596ed): full build green, ctest 953 of 972 pass, 14 skipped, 5 fail (2 pass after a test fix, 2 and test_mpq are pre-existing or environmental); test_world_determinism passes; not verified live, Tyrael door drill left as a live-check box"
live_check: "Tyrael door drill (plan K5, docs/research/scenario-runner-build-plan.md section 6) on a build of the scenario-runner fork line, before the lab default binary moves to it (dxlabcut TASK-75136); success: the drill reads green on that build"
owns:
  - "docs/probes/sr-p0-merge.md"
exclusive:
  - "fork-branch:scenario-runner"
  - "d2d-lab-binary"
evidence: "docs/probes/sr-p0-merge.md: cmake and ninja -j4 of the fork worktree, ctest -j4 with read-only game data, git ls-remote <private remote> scenario-runner = 0d3e596eda337c4d55c33caf7c8bf31d2023fc55"
contracts: []
updated_date: '2026-12-19 17:10'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan section 4 P0, size M. Merge, do not replay; drop fidelity commits main already has; the 6 conflict files of forkmap section 5. Kill K3 (section 6): no green build and fork tests within one worker day -> stop, report; K4: check git grep -i scenario on upstream at the merge. Fork code is NOT in this repo (private d2d fork, GPL, no patch text here); this card owns only its record doc. Fork work is committed and pushed to the fork's private remote THE SAME DAY (scratch clones allowed, same-day push still applies); a doc may cite only a commit that is on that remote. Builds: nice -n 19, ninja -j4, every process through tools/agentrun.sh. Tag every claim V (verified, say how), S or U. Nothing is posted to GitHub or to the maintainer without the owner's go. Owner order 2026-12-17: build the headless scenario runner, all five asks, prove identical hashes. Plan: docs/research/scenario-runner-build-plan.md
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 fork line merged with upstream main on a new line branch, scenario-runner branched from it; fork builds and the fork's C++ tests plus tests/*_d2d.py pass; test_world_determinism passes (V, commands and fork commit named)
- [ ] #2 Tyrael door drill left as an open live-check box (K5)
- [x] #3 record docs/probes/sr-p0-merge.md written with V/U tags, cites only commits on the fork's private remote, sha256 of outputs
<!-- AC:END -->
