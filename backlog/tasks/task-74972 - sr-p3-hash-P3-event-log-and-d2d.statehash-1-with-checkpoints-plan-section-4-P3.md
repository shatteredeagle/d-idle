---
id: TASK-74972
title: 'sr-p3-hash: P3 event log and d2d.statehash/1 with checkpoints (plan section 4 P3)'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-17T17:34:00Z'
labels:
  - d2d
  - feature
  - lane-lab
dependencies:
  - TASK-74971
priority: high
ordinal: 68976000
card: "sr-p3-hash"
no_milestone: "owner order 2026-12-17 scenario runner"
branch: agent/sr-p3-hash
lane: next
epic: epic-scenariorunner
verified: U
partial: true
partial_reason: "card-only branch, work not started"
result: "card filed 2026-12-17 (owner order scenario runner), work not started; not verified live"
owns:
  - "docs/probes/sr-p3-hash.md"
exclusive:
  - "fork-branch:scenario-runner"
  - "d2d-lab-binary"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan section 4 P3 and 2.5, size M. FNV-1a 64 over canonical stream plus sha256, event lines E <tick> <seq> <kind>. Risk R1: hash says identical because it covers too little; no automatic guard for a new World field, the Opus review is the guard. Fork code is NOT in this repo (private d2d fork, GPL, no patch text here); this card owns only its record doc. Fork work is committed and pushed to the fork's private remote THE SAME DAY (scratch clones allowed, same-day push still applies); a doc may cite only a commit that is on that remote. Builds: nice -n 19, ninja -j4, every process through tools/agentrun.sh. Tag every claim V (verified, say how), S or U. Nothing is posted to GitHub or to the maintainer without the owner's go. Owner order 2026-12-17: build the headless scenario runner, all five asks, prove identical hashes. Plan: docs/research/scenario-runner-build-plan.md
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 table-driven test: changing any one hashed field changes the hash, one case per section of plan 2.5 (V)
- [ ] #2 two in-process runs alike with heap and clock origin shifted; upstream-compatible rounded hash as second column; one Opus review singly after P3 (is the hash complete)
- [ ] #3 record docs/probes/sr-p3-hash.md written with V/U tags, cites only commits on the fork's private remote, sha256 of outputs
<!-- AC:END -->
