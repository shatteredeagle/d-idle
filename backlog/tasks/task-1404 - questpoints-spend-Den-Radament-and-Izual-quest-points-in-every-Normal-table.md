---
id: TASK-1404
title: 'questpoints: spend Den, Radament and Izual quest points in every Normal table'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T19:31:00Z'
updated_date: '2026-11-30T21:11:00Z'
labels:
  - bot
  - bot-fix
milestone: m-24
dependencies: []
priority: medium
ordinal: 656000
card: "questpoints"
branch: agent/questpoints
lane: next
owns:
  - "internal/plandata/"
  - "docs/plan/data/"
  - "internal/agency/testdata/"
exclusive: []
contracts: []
result: "Quest rows added per table (Den/Radament/Izual): amazon_bow Fire Arrow 1/1/2 (Exploding Arrow at cap; Maxroll Den and Izual on Fire Arrow); amazon_javelin Poison Javelin 1 (row 6), Lightning Bolt 1 (Radament, IA1), Poison Javelin 2 (U); assassin_fireblast Izual 1 Wake of Fire plus 1 Fire Blast (20 base-point cap; guides say both on Wake); barbarian_melee Izual 2 Bash (Double Swing at its 20 ceiling); paladin-normal30 Resist Fire (Den), Holy Fire (Radament), Blessed Hammer 2 (Izual); paladin-normal30-v2 and zealot-lite Izual 2 Blessed Hammer. Sorceress tables untouched (sorcstd). Sources docs/research/guides-amazon-assassin-2026-11-30.md and guides-paladin-barbarian-2026-11-30.md. go test -short of plandata, buildfile, leveler, agency, scenario, d2scenario, levelsim, plandatasync, bot Plan/Plateau/Cloister pass; goldens, skill matrix, agreement.json unchanged. Not verified live."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TestNormalTablesSpendEveryQuestPoint listed Normal tables that leave quest skill points unspent (Den 1, Radament 1, Izual 2). Done when: every clvl-30 Normal table buys all 33 points and the known-gap list is empty (the two Sorceress tables stay listed until agent/sorcstd, which owns them, merges).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every clvl-30 Normal table spends Den 1, Radament 1, Izual 2
- [x] #2 questGaps empty except the two Sorceress tables owned by sorcstd
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
