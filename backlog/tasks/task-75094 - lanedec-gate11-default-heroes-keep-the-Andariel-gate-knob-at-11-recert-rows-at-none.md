---
id: TASK-75094
title: 'lanedec-gate11: default heroes keep the Andariel gate knob at 11, recert rows at none'
status: Done
assignee:
  - user
created_date: '2026-12-18T21:52:00Z'
labels:
  - docs
  - readonly
  - lane-ops
milestone: m-22
dependencies: []
priority: medium
ordinal: 69031000
card: "lanedecgate11"
branch: agent/board-1218t
lane: next
evidence: owner answer 'Stay at 11 for Andarial' in the coordinator session 2026-12-18
verified: U
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
result: "DECIDED by the owner 2026-12-18: default heroes keep quests.andarielGateLevel at 11; the recert rows pin it to 0 (none). Decision only, nothing run."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-18, refining lanedec-gate18 (TASK-75092): the Andariel level gate drops to none in the plan data and in the recert rows (quests.andarielGateLevel pinned to 0), but the knob quests.andarielGateLevel stays at its default 11 (card deathrules) for default heroes. Implementation: slecongate18 (TASK-75091). The docs/decisions.md line is the coordinator's to file on a card with allow-adr.
<!-- SECTION:DESCRIPTION:END -->
