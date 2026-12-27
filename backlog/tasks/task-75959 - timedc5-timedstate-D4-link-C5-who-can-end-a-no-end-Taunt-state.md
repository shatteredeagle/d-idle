---
id: TASK-75959
title: 'timedc5: timedstate D4 link C5, who can end a no-end Taunt state'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T13:50:00Z'
updated_date: '2026-12-27T14:21:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69435000
card: "timedc5"
no_milestone: "decomp lane docs, no milestone"
branch: agent/timedc5
lane: next
verified: U
owns:
  - "docs/research/timedstate-d4-c5-trace.md"
exclusive: []
contracts: []
result: "C5 holds for a hostile monster: no remover names state 27 (V read of the 40 node removers, D tables, I closure); one conditional end for curse nodes (FUN_005cec90, Cleansing stat 110) found, enemies are never its target. Not verified live, no emulator differential run."
evidence: "docs/research/timedstate-d4-c5-trace.md; disasm.py reads on the worker host, States.txt/Skills.txt scans via Emu.mpq_file"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: gate-2 link C5 of the timedstate D4 pack said nothing else ends a no-end Taunt state; the Taunt one-frame event handler and the state removers were not read. Done when: the trace doc answers it with tags.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 read FUN_005417d0 type-2 event handler and every state remover, decide C5
- [x] #2 trace doc written with tags
- [x] #3 preflight clean
<!-- AC:END -->
