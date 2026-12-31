---
id: TASK-75794
title: 'revivemode-cell: d2d-side ResurrectMode cell for 578 MonStats2 rows'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-25T17:07:00Z'
labels:
  - d2d
  - oracle
  - lane-lab
  - fidelity
milestone: m-25
dependencies: []
priority: medium
ordinal: 69382000
card: "revivemode-cell"
branch: agent/labcards
lane: next
verified: U
owns:
  - "tools/emu/revivemode_d2d.py"
  - "tools/emu/revivemode_d2d.sh"
exclusive: []
contracts: []
result: "not started: card only"
partial: true
partial_reason: "card only, no worker briefed yet; the boxes are the work"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: game.exe starts a raised monster in its MonStats2 ResurrectMode (703 spawnable rows run natively, 578 equal the column, 0 disagree; docs/upstream/drafts/revive-mode-issue.md, docs/probes/fid/fid-revive-mode.md, tools/emu/d9_revive.py), and d2d ai.cpp sets NU for every class. The game side exists as the fork oracle; this card builds the d2d side so the evidence pack shows both columns. Consumer: docs/research/pr-revive-mode-evidence-pack.md. FIRST in the lab order. Lane note: the lab lane has no workers; the coordinator briefs a worker per card. Oracle runs only at worker-host load below 33, no game instance. Size: about 1 worker session (one script plus one run). Done when: all 578 rows x Resurrect/Resurrect2 report raised mode vs column on d2d and the counts are in the result.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Scenario built as tools/emu/revivemode_d2d.py (tests/game has no lane rule in tools/lanes/lanes.tsv, tools/emu/ is lab): for each of the 578 MonStats rows that have a MonStats2 row it raises a corpse with Resurrect and with Resurrect2 on d2d
- [ ] #2 Per row it prints the raised monster's mode and the ResurrectMode column (NU / S1 / SQ) and a verdict line; summary counts agree/disagree over 578 rows x 2 skills, no game instance
- [ ] #3 Run on the worker host at load below 33 through tools/agentrun.sh; log path and the fork commit it ran on (pushed to the private remote) named in the result
- [ ] #4 Output matches the game-side oracle d9_revive.py column (638 NU / 14 S1 / 51 SQ over 703 rows; 578 rows equal the column, 0 disagree) row for row, or the differing rows are listed
- [ ] #5 Result handed to docs/research/pr-revive-mode-evidence-pack.md (branch agent/revivemode) as the d2d-side line
<!-- AC:END -->
