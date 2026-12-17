---
id: TASK-74974
title: 'sr-p5-proof: P5 the determinism proof T1 to T7, N=5 parallel runs identical (plan section 4 proof)'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-17T17:35:00Z'
labels:
  - d2d
  - probe
  - lane-lab
dependencies:
  - TASK-74973
priority: high
ordinal: 68978000
card: "sr-p5-proof"
no_milestone: "owner order 2026-12-17 scenario runner"
branch: agent/sr-p5-proof
lane: next
epic: epic-scenariorunner
verified: U
partial: true
partial_reason: "card-only branch, work not started"
result: "card filed 2026-12-17 (owner order scenario runner), work not started; not verified live"
controls: TODO
owns:
  - "docs/probes/sr-p5-proof.md"
exclusive:
  - "fork-branch:scenario-runner"
  - "d2d-lab-binary"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan section 4 proof table, size M, one night window; T5 and T6 only in the night window through the slot pool after capacity check (R7). Scenario for T1 to T5: the maintainer's content plus a level change and return, at least 3,000 ticks, checkpoints every 25 ticks. R4: no cross-host identity claimed. Fork code is NOT in this repo (private d2d fork, GPL, no patch text here); this card owns only its record doc. Fork work is committed and pushed to the fork's private remote THE SAME DAY (scratch clones allowed, same-day push still applies); a doc may cite only a commit that is on that remote. Builds: nice -n 19, ninja -j4, every process through tools/agentrun.sh. Tag every claim V (verified, say how), S or U. Nothing is posted to GitHub or to the maintainer without the owner's go. Owner order 2026-12-17: build the headless scenario runner, all five asks, prove identical hashes. Plan: docs/research/scenario-runner-build-plan.md
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 T1 to T5 green with commands and sha256 of outputs: T1 in-process twice; T2 N=5 separate processes at once, event logs and hash files byte-equal; T3 controls differ and name the first tick; T4 repeated on a second day under load; T5 session tier 5 headless runs
- [ ] #2 T6 5 same-seed full-bot runs of 10,000+ ticks compared at every checkpoint, identical or first divergence classified bot or engine by cmd/d2ddet; T7 memory checker clean in components/game and components/rules; one Opus review singly after P5
- [ ] #3 record docs/probes/sr-p5-proof.md written with V/U tags, cites only commits on the fork's private remote, sha256 of outputs
<!-- AC:END -->
