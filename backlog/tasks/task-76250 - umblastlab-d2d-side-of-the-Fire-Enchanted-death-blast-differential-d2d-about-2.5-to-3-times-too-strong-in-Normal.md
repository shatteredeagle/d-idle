---
id: TASK-76250
title: 'umblastlab: d2d side of the Fire Enchanted death blast differential (d2d about 2.5 to 3 times too strong in Normal)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-31T21:10:00Z'
labels:
  - d2d
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 69552000
card: "umblastlab"
serves: "upstream"
no_milestone: "decomp umoddeath TASK-76249 lead D1; moves bot deaths (Fire Enchanted packs are an Act 1 killer)"
branch: agent/coord-1231c
lane: next
verified: U
result: "card only: not started; not verified live"
partial: true
partial_reason: "card filed from decomp umoddeath; work not started"
owns:
  - "backlog/tasks/"
  - "tools/emu/um50_blast.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: decomp umoddeath (TASK-76249, docs/research/unique-mods-thief-bossdeath-trace.md) found the Fire Enchanted death blast is about 2.5 to 3 times too strong in d2d in Normal (game side V run earlier, ratio is I); no d2d differential exists yet. Oracle plan um50_blast.py is in the trace. Best fidelity-PR candidate we have and it moves bot deaths. Ranked above critd1lab and the corpse D2 differential. Done when: differential run with numbers on the card; nothing posted upstream without the owner's go.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 d2d-side differential of the Fire Enchanted death blast over at least 100k cases, before-fix count above 0; a fix candidate (or PR draft, local only) shows 0 after
<!-- AC:END -->
