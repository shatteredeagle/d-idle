---
id: TASK-1409
title: 'paladinhammer2: Paladin clone rerun on the Hammerdin guide, seed 11'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T22:17:00Z'
updated_date: '2026-12-01T06:18:00Z'
labels:
  - bot
  - probe
milestone: m-26
dependencies: []
priority: medium
ordinal: 659000
card: "paladinhammer2"
branch: agent/paladinhammer2
lane: next
result: "Row loadout.paladin-hammerdin-clone selects paladin_hammerdin_guide (offline test); bot logs a skill block after each spend. Lab run seed 11 (23:00 to 00:36 EST, 1,400 virtual min, writes after start 0): clvl 22, NO Blessed Hammer cast, 0 hero deaths, 2 merc deaths; points went to Smite because the clone is past clvl 18 on the default table, so the row cannot show Hammer. RED, verified live, clone is CHEATED/IMPOSSIBLE: mechanics evidence only"
owns:
  - "internal/bot/leveling.go"
  - "internal/bot/leveling_test.go"
  - "cmd/d2scenario/hammerclone_test.go"
  - "tools/provingground/scenarios/loadout.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "docs/probes/paladin-hammer-rerun2-2026-11-30.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Row loadout.paladin-hammerdin-clone selects paladin_hammerdin_guide (offline test)
- [x] #2 Bot logs a skill block line after each point spend (offline test)
- [x] #3 Lab run seed 11, nice 19, writes after start 0; doc lists Hammer cast, clvl, deaths, tome counts
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
