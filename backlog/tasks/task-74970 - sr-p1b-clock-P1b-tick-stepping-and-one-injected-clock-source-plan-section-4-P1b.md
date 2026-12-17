---
id: TASK-74970
title: 'sr-p1b-clock: P1b tick stepping and one injected clock source (plan section 4 P1b)'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-17T17:33:00Z'
labels:
  - d2d
  - feature
  - lane-lab
dependencies:
  - TASK-74969
priority: high
ordinal: 68974000
card: "sr-p1b-clock"
no_milestone: "owner order 2026-12-17 scenario runner"
branch: agent/sr-p1b-clock
lane: next
epic: epic-scenariorunner
verified: U
partial: true
partial_reason: "card-only branch, work not started"
result: "card filed 2026-12-17 (owner order scenario runner), work not started; not verified live"
owns:
  - "docs/probes/sr-p1b-clock.md"
exclusive:
  - "fork-branch:scenario-runner"
  - "d2d-lab-binary"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan section 4 P1b and 2.2, size M. One time source in main.cpp, stepping source runs one tick per requested frame, builds waited in id order, lockstep.cpp shrinks to verbs. Kill K2 (section 6): a wall read outside main.cpp that feeds a command or World field -> finish world tier (P2, P3, world rows of P5), hold P4 for an owner decision. Fork code is NOT in this repo (private d2d fork, GPL, no patch text here); this card owns only its record doc. Fork work is committed and pushed to the fork's private remote THE SAME DAY (scratch clones allowed, same-day push still applies); a doc may cite only a commit that is on that remote. Builds: nice -n 19, ninja -j4, every process through tools/agentrun.sh. Tag every claim V (verified, say how), S or U. Nothing is posted to GitHub or to the maintainer without the owner's go. Owner order 2026-12-17: build the headless scenario runner, all five asks, prove identical hashes. Plan: docs/research/scenario-runner-build-plan.md
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 existing lockstep tests pass unchanged; new test: N steps give N ticks and frame == tick (V, fork commit)
- [ ] #2 the Go client Step/Clock work unchanged against the binary (V, run named)
- [ ] #3 record docs/probes/sr-p1b-clock.md written with V/U tags, cites only commits on the fork's private remote, sha256 of outputs
<!-- AC:END -->
