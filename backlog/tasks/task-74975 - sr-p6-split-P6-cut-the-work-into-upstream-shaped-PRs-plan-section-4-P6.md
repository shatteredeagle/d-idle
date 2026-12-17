---
id: TASK-74975
title: 'sr-p6-split: P6 cut the work into upstream-shaped PRs (plan section 4 P6)'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-17T17:35:00Z'
labels:
  - d2d
  - research
  - lane-lab
dependencies:
  - TASK-74974
priority: high
ordinal: 68979000
card: "sr-p6-split"
no_milestone: "owner order 2026-12-17 scenario runner"
branch: agent/sr-p6-split
lane: next
epic: epic-scenariorunner
verified: U
partial: true
partial_reason: "card-only branch, work not started"
result: "card filed 2026-12-17 (owner order scenario runner), work not started; not verified live"
owns:
  - "docs/probes/sr-p6-split.md"
exclusive:
  - "fork-branch:scenario-runner"
  - "d2d-lab-binary"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan section 4 P6, size S, docs only, only after P5. The owner decides whether anything is offered. Fork code is NOT in this repo (private d2d fork, GPL, no patch text here); this card owns only its record doc. Fork work is committed and pushed to the fork's private remote THE SAME DAY (scratch clones allowed, same-day push still applies); a doc may cite only a commit that is on that remote. Builds: nice -n 19, ninja -j4, every process through tools/agentrun.sh. Tag every claim V (verified, say how), S or U. Nothing is posted to GitHub or to the maintainer without the owner's go. Owner order 2026-12-17: build the headless scenario runner, all five asks, prove identical hashes. Plan: docs/research/scenario-runner-build-plan.md
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 doc lists upstream-shaped PRs (runner library and world tier; hash and log; scenario reader as a separate offer; build-wait change as a 1.5 item) and what stays ours
- [ ] #2 owner decision recorded on the card (nothing offered upstream without the owner's go)
- [ ] #3 record docs/probes/sr-p6-split.md written with V/U tags, cites only commits on the fork's private remote, sha256 of outputs
<!-- AC:END -->
