---
id: TASK-983
title: 'bsmdef: boardSM flip: quests.boardSM default 1, then remove old paths and the du'
status: Done
assignee:
  - live-agent
created_date: '2026-11-26T03:57:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-16
dependencies:
  - TASK-955
priority: high
ordinal: 471000
card: "bsmdef"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/design/boardsm-flip.md"
  - "docs/questboard.md"
  - "internal/questboard"
  - "internal/task"
  - "internal/env/tuning_quests.go"
  - "internal/env/tuning_quests_legacy_test.go"
  - "internal/bot/questboard.go"
  - "internal/bot/task.go"
  - "internal/bot/routeguard.go"
  - "tools/provingground/scenarios/board.json"
exclusive: []
contracts: []
result: "obsolete: superseded by gradwave-quests (b91c59b86e, 2026-11-29): quests.boardSM graduated default-on and the knob was deleted (internal/env/retired_quests_boardSM.go, data/darklaunch/quests.boardSM.json status default-on). AC 1 (restart drill with boardSM 1 on the quest sandbox) was never recorded and is not claimed. Closed by bclean-todo1 2026-12-20."
verified: U
evidence: "git show b91c59b86e; data/darklaunch/quests.boardSM.json"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Recommendation of the quest-board review (section 5 card 10) and ADR 0025 item 11: knob default 1 after the scenario set is green on a determinism pair; one release later remove the old paths and the plan file dual-write. Cards bsm1 to bsm9 built the machine, store, exec, holds, API and panel; nothing flipped it. Steps: (1) set quests.boardSM 1 on the quest sandbox; restart drill: a park survives a restart; (2) 24 h invariant-monitor watch with auto-revert on a hard breach; (3) default 1, ledger row status default-on; (4) cleanup card after one release. Cause classes: A, B, K for quests (per-quest patch branches, 76 on one quest). Depends on P1 counts. Risk: medium. Enable criteria (data/darklaunch.json): quest sandbox drill green with boardSM 1 across a restart; 24 h invariant-monitor watch with auto-revert on a hard breach.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 boardSM 1 on the quest sandbox with the restart drill recorded (obsolete: superseded by gradwave-quests (b91c59b86e, 2026-11-29): quests.boardSM graduated default-on and the knob was deleted (internal/env/retired_quests_boardSM.go, data/darklaunch/quests.boardSM.json status default-on))
- [x] #2 Default flipped; ledger row updated; cleanup scheduled
<!-- AC:END -->

remaining: boardSM 1 on the quest sandbox with the restart drill recorded; Default flipped; ledger row updated; cleanup scheduled. (To Do 2026-11-29 by tools/backlog/reap_stale.py: partially merged, no unmerged branch commit for 3 days (limit 3), not in the merge queue; set In Progress when work restarts.)
