---
id: TASK-74971
title: 'sr-p2-loader: P2 runner library, WorldSession, JSON scenario reader, setup operations and seal (plan section 4 P2)'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-17T17:34:00Z'
labels:
  - d2d
  - feature
  - lane-lab
dependencies:
  - TASK-74970
priority: high
ordinal: 68975000
card: "sr-p2-loader"
no_milestone: "owner order 2026-12-17 scenario runner"
branch: agent/sr-p2-loader
lane: next
epic: epic-scenariorunner
verified: U
partial: true
partial_reason: "card-only branch, work not started"
result: "card filed 2026-12-17 (owner order scenario runner), work not started; not verified live"
owns:
  - "docs/probes/sr-p2-loader.md"
exclusive:
  - "fork-branch:scenario-runner"
  - "d2d-lab-binary"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan section 4 P2 and 2.1, 2.3, 2.4, size L. New components/scenario/, tools/scenario-run/, one line each in two CMakeLists.txt. Risk R6: setup operations must not leak into play. Fork code is NOT in this repo (private d2d fork, GPL, no patch text here); this card owns only its record doc. Fork work is committed and pushed to the fork's private remote THE SAME DAY (scratch clones allowed, same-day push still applies); a doc may cite only a commit that is on that remote. Builds: nice -n 19, ninja -j4, every process through tools/agentrun.sh. Tag every claim V (verified, say how), S or U. Nothing is posted to GitHub or to the maintainer without the owner's go. Owner order 2026-12-17: build the headless scenario runner, all five asks, prove identical hashes. Plan: docs/research/scenario-runner-build-plan.md
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 reader tests pass (bad key names the path); each setup operation has a test that reads the state back; a sealed setup call is refused (V, fork commit)
- [ ] #2 include check of plan 2.1 (no socket, thread, clock or SDL in the runner) enforced and the plain app target cannot reach a setup operation without --scenario (R6)
- [ ] #3 record docs/probes/sr-p2-loader.md written with V/U tags, cites only commits on the fork's private remote, sha256 of outputs
<!-- AC:END -->
