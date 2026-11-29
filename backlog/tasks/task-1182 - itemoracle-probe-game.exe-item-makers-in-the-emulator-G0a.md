---
id: TASK-1182
title: 'itemoracle-probe: game.exe item makers in the emulator (G0a)'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T01:17:00Z'
updated_date: '2026-11-29T01:37:00Z'
labels:
  - d2d
  - probe
  - d2d-items
  - fidelity
milestone: m-7
dependencies: []
priority: high
ordinal: 559000
card: "itemoracle-probe"
branch: agent/itemgen-fix1
lane: next
ship: on
evidence: tools/emu/igo_probe.py prints game.exe's own rare, crafted and magic items (affix ids, rare names, stats) for given seeds on the worker host
owns:
  - "tools/emu/igo_*"
  - "backlog/tasks/task-118[3-5] - *"
  - "docs/research/itemgen-oracle.md"
exclusive: []
contracts: []
result: "igo_probe.py runs game.exe's own magic, rare and crafted rolls in the emulator, deterministic, 140 items/s; R1, R8 and C1 now V (docs/research/itemgen-oracle.md). Not live (emulator only)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S
The equality oracle for the item generator fix cards (gap doc docs/research/d2d-item-generator-gaps-2026-11-28.md section 3.1 step 1).
Done when: the emulator makes rare, crafted and magic items with game.exe's own code for chosen seeds and the line format is written down.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 igo_probe.py runs game.exe's quality roll on a prepared item for a seed, base, ilvl and quality (magic, rare, crafted) and prints affix ids, rare name ids, mods, defence, durability, sockets, ethereal
- [x] #2 the probe's output for one seed is stable across two runs (deterministic)
- [x] #3 docs/research/itemgen-oracle.md says what works, what is hooked, the line format the twin (G0b) must print, and the speed per item
<!-- AC:END -->
