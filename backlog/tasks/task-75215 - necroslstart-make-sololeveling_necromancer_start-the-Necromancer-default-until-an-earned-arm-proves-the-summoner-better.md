---
id: TASK-75215
title: 'necroslstart: make sololeveling_necromancer_start the Necromancer default until an earned arm proves the summoner better'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T23:15:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 69128000
card: "necroslstart"
branch: agent/board-1220h
lane: next
ship: on
evidence: go test -count=1 -p 1 ./internal/gear ./internal/plandata
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/gear/gear.go"
  - "internal/plandata/build-necromancer_summoner_normal30.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/act1-ready-necromancer-2026-12-20.md card 3 (V: the shipping default is ours, not SoloLeveling's; the only comparison was CHEATED arena, 0 of 8 for all arms). Owner rule 2026-12-08 and 2026-12-20: align with SoloLeveling unless proven bad in our earned run. No measured failure of the SoloLeveling table in an earned run exists, so the invented default yields. Flip only the default pointer and the table tag text; keep the summoner as the named opt-in arm (necro-c). Needs necrorecert to measure the two arms. Supersedes the pin of TASK-74539 (necrodefault) on the SoloLeveling-alignment rule; say so in the result.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Unit: the default Necromancer table resolves to sololeveling_necromancer_start; summoner still selectable by name
- [ ] #2 Two-build test: Necromancer default and Paladin default unchanged
- [ ] #3 Doc line in the table tag: V-source and 'no measured failure of SoloLeveling'
<!-- AC:END -->
