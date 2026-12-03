---
id: TASK-1193
title: >-
  itemgen-fix3: crafted roll, forced affixes and creation flags in the fork,
  proved by a cube oracle (G2, G3, G4 box 4)
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T02:28:00Z'
updated_date: '2026-11-29T03:01:00Z'
labels:
  - d2d
  - feature
  - d2d-items
  - fidelity
milestone: m-7
dependencies:
  - TASK-1185
  - TASK-1184
priority: high
ordinal: 566000
card: "itemgen-fix3"
lane: next
evidence: drops.py cube runs game.exe's FUN_00565ab0 on its compiled cubemain rows in the emulator; drop-dump cube runs the fork's cube_make; equal line for line
owns:
  - "docs/research/itemgen-oracle.md"
  - "backlog/tasks/task-1184 - itemgen-cubemods-cube-output-mods-on-the-item-and-its-own-seed-G4.md"
  - "backlog/tasks/task-1190 - itemoracle-twin-the-forks-item-oracle-twin-drop-dump-igo-vs-game.exe-in-the-emulator-G0b.md"
  - "backlog/tasks/task-1192 - itemgen-upgrade-a-cube-base-upgrade-redraws-the-new-bases-stats-in-the-fork-G5b.md"
exclusive:
  - "fork-branch:itemgen-fix3"
contracts: []
result: "fork branch itemgen-fix3 3f26aaede (pushed): crafted roll, forced rows and creation flags (ItemRequest) in generate_item; cube passes them; drops.py cube (FUN_00565ab0 in the emulator) vs drop-dump cube equal on socket rows 55000, forced rows 16000, crafted rows 43200 outputs; direct crafted 48000; regression rare/magic/unique/set equal, items 9994/9995 (elixir, unchanged). Found: game.exe re-applies ethereal x1.5 per cube mod (ported, defence only). Build-specific: none. Not verified live."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Gap doc 2.1, 2.2, 2.5, 2.6: crafted items were rares relabelled, forced rows and creation flags never reached the item maker, and the cube itself had no oracle. Done when: the fork's cube outputs equal game.exe's in the emulator on those rows.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 a cube oracle: FUN_00565ab0 on game.exe's compiled rows in the emulator and its fork twin, equal on the 7 socket rows (G4 box 4)
- [x] #2 crafted (quality 8) is game.exe's FUN_005c21d0 in generate_item; equal on the 36 crafted rows at four item-level bands and on direct crafted asks (G2)
- [x] #3 forced pre= / suf= and the creation flags (never / always ethereal, no / sure sockets) reach generate_item; equal on the 8 forced rows (G3)
- [x] #4 the earlier rare, magic, unique / set and items cells still equal (no regression)
- [x] #5 committed and pushed on the fork's private remote the same day (fork branch itemgen-fix3)
<!-- AC:END -->
