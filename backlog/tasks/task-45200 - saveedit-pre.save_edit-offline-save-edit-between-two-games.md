---
id: TASK-45200
title: 'saveedit: pre.save_edit, an offline save edit between the prep game and the bot game'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T18:00:00Z'
updated_date: '2026-12-10T18:00:00Z'
labels:
  - bot
  - drill
  - lane-lab
milestone: m-18
dependencies: []
priority: medium
ordinal: 45200000
card: "saveedit"
branch: agent/saveedit
lane: next
verified: offline
controls: "free: offline test tooling, no game run"
result: "pre.save_edit (progression byte 0x25, active difficulty+act, quest words) edits the hero .d2s offline after the prep game quits (applySaveEditFile, ledger line per write, tags CHEATED+save-edit, refused with from_save or a field start); unit tests Paladin+Sorceress x Normal/Nightmare/Hell read back with raw offsets; the new tests do not compile on origin/main (no SaveEdit type), so they fail there; golden setup files unchanged (no row uses the field). Not verified live. DRILL ROW SNIPPET for drillrows (replace pre of drill.act5.baal-restart): pre = {hero_profile banked, start town, level 60, gold 20000, save_edit {progression 5, difficulty normal, act 4, quests [{difficulty normal, record 40, word 8193}]}} (drop difficulty and quests; word 8193 = 0x2001). Row stays CHEATED, mechanics only; U: live load of the edited save, game rewrite of 0x25"
owns:
  - "internal/scenario/saveedit.go"
  - "internal/scenario/saveedit_test.go"
  - "internal/scenario/scenario.go"
  - "internal/scenario/setup.go"
  - "internal/scenario/earned.go"
  - "cmd/d2scenario/run.go"
  - "cmd/d2scenario/saveedit_test.go"
  - "docs/process/proving-ground.md"
exclusive: []
contracts: []
evidence: "merged on origin/main, commit fda70dc9c (Merge agent/saveedit: Merge branch 'main' into saveedit); closed by the stale-claim sweep, nothing re-run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/research/baal-restart-drill-setup-2026-12-10.md Route A: no setup verb sets the header progression byte, so drill.act5.baal-restart cannot show the difficulty box. Done when: a pre.save_edit field edits the hero save offline (progression, active difficulty and act, quest words) with a ledger line per write, tagged CHEATED, with unit tests for two classes and three difficulties.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 pre.save_edit schema, validation, setup tag and runner step with ledger lines
- [x] #2 unit tests for Paladin and Sorceress on Normal, Nightmare and Hell; docs section and the drill row snippet
<!-- AC:END -->
