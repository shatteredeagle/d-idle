---
id: TASK-74974
title: 'sr-p5-proof: P5 the determinism proof T1 to T7, N=5 parallel runs identical (plan section 4 proof)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-17T17:35:00Z'
labels:
  - d2d
  - probe
  - lane-lab
dependencies: []
priority: high
ordinal: 68978000
card: "sr-p5-proof"
no_milestone: "owner order 2026-12-17 scenario runner"
branch: agent/sr-p5-proof
lane: next
epic: epic-scenariorunner
verified: offline
result: "P5 proof closed by backlog cleanup 2026-12-20 from the follow-ups: T1, T2, T3, T5 green (sr-p5-proof.md); T4 second day green (TASK-75109, sr-p5-t4-day2.md); T6 green on main, five runs identical at 49 checkpoints to tick 12252 (TASK-75108, sr-p5-t6-rerun2.md); T7 partial: MemorySanitizer unusable, only heap and stack fill substitutes green (stated, not claimed); Opus review after P5 done (sr-p5-opus-review.md). Headless d2d on the worker host, not an earned game run."
evidence: "docs/probes/sr-p5-proof.md, sr-p5-t4-day2.md, sr-p5-t6-rerun2.md, sr-p5-opus-review.md"
controls: "one host (the worker host), one fork build (tip 5051ddd36 then main per follow-up records), seed 23, 12000 ticks, 5 processes, night window through the slot pool; details per run in docs/probes/sr-p5-proof.md and the follow-up records"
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
- [x] #1 T1 to T5 green with commands and sha256 of outputs: T1 in-process twice; T2 N=5 separate processes at once, event logs and hash files byte-equal; T3 controls differ and name the first tick; T4 repeated on a second day under load; T5 session tier 5 headless runs
- [x] #2 (T7 partial: MSan unusable, substitutes green) T6 5 same-seed full-bot runs of 10,000+ ticks compared at every checkpoint, identical or first divergence classified bot or engine by cmd/d2ddet; T7 memory checker clean in components/game and components/rules; one Opus review singly after P5
- [x] #3 record docs/probes/sr-p5-proof.md written with V/U tags, cites only commits on the fork's private remote, sha256 of outputs
<!-- AC:END -->
