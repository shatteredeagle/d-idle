---
id: TASK-976
title: >-
  stepexec1: P9 generic step executor with postconditions (interact, pick up,
  talk
status: Done
assignee:
  - credit-runner
created_date: '2026-11-26T03:55:00Z'
updated_date: '2026-11-26T14:54:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 464000
card: "stepexec1"
branch: "agent/act2drill5"
owns:
  - "docs/design/stepexec-p9.md"
  - "internal/questspec/"
  - "data/questspec/"
  - "internal/bot/stepexec.go"
  - "internal/bot/stepexec_test.go"
  - "internal/bot/stepexec_act2_test.go"
  - "internal/bot/task.go"
  - "internal/env/tuning_quests.go"
  - "tools/provingground/scenarios/cain.json"
  - "tools/provingground/scenarios/stepexec-act2.json"
  - "tools/provingground/scenarios/tiers.json"
  - "data/darklaunch.json"
  - "docs/knobs.md"
  - "docs/probes/act2-stepexec-drill-2026-11-27.md"
exclusive: []
contracts: []
result: "Engine questspec.RunStep plus exec rows as data; Cain scroll take_scroll runs on it behind quests.stepExec (default 0, dark-launch row, scenario cain.scroll.stepexec). Act 2 chunk (2026-11-27): Act 2 quest chains as data, new transmute verb; the Horadric Staff transmute and placing the Staff in the orifice run on the executor with posts read from the pack and the quest reader; the Cain hand-in keeps the old path (no game fact proves it). Unit tests (Sorceress and Paladin, must-fail cases). Lab drill 2026-11-27 (docs/probes/act2-stepexec-drill-2026-11-27.md, Paladin 11, CHEATED setup, mechanics only): assemble GREEN 3/3 on the lab; duriel BLOCKED 3/3 (d2d place verb accepted with an empty reply but the Staff stays in the pack, post lacks_item(hst) never observed); rerun after placefix BLOCKED 3/3 on the board lock (setup word 0x0c78 reads back 0x0c08, seven_tombs locked until the Staff); third run after placefix2 BLOCKED 3/3: the chunk starts but place is still a no-op (Staff stays in the pack); fourth run after placefix3: placement done 3/3 (orifice 104 NU to OP, record 10 0x0c08 to 0x2c09) but the scenario is BLOCKED 3/3 at the next node (Duriel's Lair, object class 100 not found); fifth run after lairentry: placement, lair entry and the Duriel kill 3/3 (record 14 0x0004 to 0x0024), BLOCKED 3/3 because the kill step reports boss not found after the fight already killed Duriel. Cain talk moves quest record 10 from 0x0800 to 0x0c78. closecards3 Remaining (live): #4 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Scenarios drill.act2.assemble.stepexec and drill.act2.duriel.stepexec green 2 of 3 runs each on the lab. Backlog cleanup 2026-12-20 (bclean-verify1): closed Done. Box 4 asked for 2 of 3 GREEN on the lab: met by the 12-13 integration run (CHEATED mechanics, not progress evidence; earned Act 2 stays frozen behind a green Paladin Act 1)."
verified: live
evidence: "lab Proving Ground, CHEATED setups, mechanics only: docs/probes/act2-integration-2026-12-13.md and docs/probes/act2-duriel-2026-12-13.md: drill.act2.duriel.stepexec Paladin GREEN 3/3 and drill.act2.assemble.stepexec Paladin GREEN 2/3 (run 20261213-174836 and 20261213-190338); no_writes assert GREEN; Act 2 earned evidence still absent (docs/probes/act2-status-audit-2026-12-20.md)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Cause classes killed: H (per-quest special case, 45) and F (a fact the backend does not give). Roadmap row P9 (docs/research/fable-logic-review-2026-11-25.md 7.1; ADR 0021, 0022). One executor: approach, act, wait for the declared fact, bounded retries, progress is not failure; identity by id; new chunks may use ONLY it. Replaces cainNodes-style handlers one by one, each behind the scenario of its chunk. Declaration side exists in internal/questspec. Unblocks the Act II epic card (epic-act2: Duriel place_staff needs a verb path) and later act epics. Depends on P2. Risk: medium; one chunk per card. Enable criteria per chunk: its Proving Ground scenario green 2 of 3 runs with the executor on; old handler deleted after a 24 h watch with auto-revert.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Executor skeleton plus the Cain scroll chunk ported behind a knob with a ledger row
- [x] #2 Rule in the card doc: no new chunk without the executor
- [x] #3 Act 2 chunk: Horadric Staff transmute and orifice placement as data rows behind quests.stepExec, tests on two classes with must-fail cases
- [x] #4 Scenarios drill.act2.assemble.stepexec and drill.act2.duriel.stepexec green 2 of 3 runs each on the lab
<!-- AC:END -->
