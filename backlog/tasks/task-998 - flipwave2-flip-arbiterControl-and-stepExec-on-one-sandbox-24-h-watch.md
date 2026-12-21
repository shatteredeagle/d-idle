---
id: TASK-998
title: 'flipwave2: flip arbiterControl and stepExec on one sandbox, 24 h watch'
status: Done
assignee:
  - live-agent
created_date: '2026-11-26T17:40:00Z'
labels:
  - ops
  - drill
  - lane-lab
milestone: m-12
dependencies: []
priority: high
ordinal: 482000
card: "flipwave2"
lane: next
epic: fableroadmap
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/probes/flipwave2.md"
exclusive: []
contracts: []
result: "duplicate of the Dark ledger mirror cards TASK-1253 (bot.arbiterControl) and TASK-1272 (quests.stepExec): both knobs already carry ledger status enabled on the sandboxes (since the ledger split b6d050493a, 2026-11-28), and their graduation state is tracked there and in docs/probes/graduations-2026-11-28.md (stepExec NOT YET: the Act 2 stepexec scenarios RED or BLOCKED). No run by this card."
evidence: "data/darklaunch/bot.arbiterControl.json and quests.stepExec.json (status enabled); docs/probes/graduations-2026-11-28.md rows 29-30; TASK-1253, TASK-1272"
verified: U
updated_date: '2026-12-20 23:50'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Both knobs are built dark with ledger rows and no card owns their flip (arbmig and stepexec1 own the code). Done when: both flips have a recorded 24 h outcome from tools/flip/flip.py.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 arbiterControl families survive and player: arbiter-replay verdict and incident rows green, then tools/flip/flip.py on ONE sandbox with bot.arbiterShadow 1, 24 h watch result recorded (CLOSE or REVERT line)
- [ ] #2 quests.stepExec: scenario cain.scroll.stepexec green 2 of 3, then flip on one sandbox, 24 h watch result recorded
- [ ] #3 ledger rows set by the tool (trial, enabled or dark with revert_reason); no box ticked without the tool's line
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
bclean-proposed1 2026-12-20: closed: duplicate of the Dark ledger mirror cards TASK-1253 (bot.arbiterControl) and TASK-1272 (quests.stepExec): both knobs already carry ledger status enabled on the sandboxes (since the ledger split b6d050493a, 2026-11-28), and their graduation state is tracked there and in docs/probes/graduations-2026-11-28.md (stepExec NOT YET: the Act 2 stepexec scenarios RED or BLOCKED). No run by this card.
<!-- SECTION:NOTES:END -->
