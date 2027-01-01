---
id: TASK-76268
title: 'pairrace: pair.sh runs of the same d2d binary diverge at command index 6 (labels status at tick 0 against step 3 at tick 3), so the pair exits 1 on any binary'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T06:36:00Z'
labels:
  - d2d
  - bug
  - lane-lab
dependencies: []
priority: high
ordinal: 69555000
card: "pairrace"
serves: "infra"
no_milestone: "lab tooling, found in d4gate4 step 3"
branch: agent/lab-cards-2027-01-01
lane: next
verified: U
result: "not started: card only (bug found in the d4gate4 lab run, evidence in the description; verified live: the divergence was seen on two pairs, the fix is not started)"
partial: true
partial_reason: "bug card filed by the lab lane; a worker fixes it, the box stays open until the same command passes on main"
owns:
  - "tools/d2ddet/pair.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Check: cd ~/d2d-lab/det; D2D_BIN=~/d2d-lab/fork/bin/d2d.lab6-d4base ./pair.sh d4b ./d2bot.det-d4 23 5000 12m 2 (bot built at origin/main 2027-01-01). Expected: A and B identical (exit 0). Got: DIFFERENT at command index 6 (identical prefix 6 commands), A: tick 0 'labels status', B: tick 3 'step 3', exit 1; same on the tip binary (d4t: A/B swapped), and one run per binary left only a 1.8 KB stub journal (d4t-A). Cross compare base-A vs tip-B was IDENTICAL over 10594 commands to tick 5001, so the bot is deterministic once running: the divergence is the harness or bot start ordering around the first command after the game is ready (the journal tick of the first labels status). Files: ~/.cache/andyrecert/d4gate4/ (d4b-A/B.jnl, d4t-A/B.jnl, pair-d4b.out, pair-d4t.out). Frequency: 2 of 2 pairs failed on this commit; last passing unknown. Suspected: tools/d2ddet/pair.sh (start of the two runs) or the bot's first command, lane lab (tooling); never a proposed fix. Acceptance: same command passes on main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 pair.sh d4b ... 5000 twice on one binary: commands-only compare reports IDENTICAL (exit 0) on 3 repeats
<!-- AC:END -->
