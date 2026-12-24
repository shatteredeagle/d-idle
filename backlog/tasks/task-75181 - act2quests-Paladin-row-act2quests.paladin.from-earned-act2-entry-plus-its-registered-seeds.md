---
id: TASK-75181
title: >-
  act2quests: Paladin row act2quests.paladin.from-earned-act2-entry plus its
  registered seeds
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-20T19:09:00Z'
updated_date: '2026-12-24T13:55:00Z'
labels:
  - bot
  - drill
  - lane-lab
milestone: m-14
dependencies: []
priority: high
ordinal: 69099000
card: "act2quests"
branch: agent/board-1220f
lane: next
verify: live
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
controls: TODO
owns:
  - "tools/provingground/scenarios/act2quests.json"
  - "data/seeds/heldout.d/act2quests.json"
  - "tools/provingground/golden"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Paladin Act 2 (owner 2026-12-20). Start state: pal-earned-act2-entry (hero corpus; earned, Andariel killed, writes 0, sha256 set 1d1599da9b10; byte copy by the runner, never edited in place). No scenario row continues it through Radament, cube/staff, Summoner and Duriel; existing rows end at the Lut Gholein hop or are cheated drills. Row: class Paladin, expect_label Earned, build sololeveling_paladin_start, trigger.acts [1,2], driver board-taps, tap_quest in board order from Act2Order in internal/task/act2.go (do not retype the ids), knobs as act2entry.paladin.from-earned-save (quests.board 1, resource.pointsDecisions 1, resource.gearDecisions 1, boss.retreat 1, leveler.gearScore 1, quests.autoRetryNoCap 1), budget 3000 vmin / 420 wall min, no setup write. Seeds 6300-6307 (unused, verified by grep data/seeds), registered in the SAME branch before any run. Success wording UNVERIFIED until the first run. Source: lane-lab plan 2026-12-20.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Row id act2quests.paladin.from-earned-act2-entry exists with pre.from_save pal-earned-act2-entry (sha256 set 1d1599da9b10 recorded), class Paladin, expect_label Earned, build sololeveling_paladin_start, acts [1,2], board-taps, tap_quest from Act2Order, knobs as act2entry.paladin.from-earned-save, budget 3000 vmin / 420 wall min, no setup write
- [ ] #2 Success asserts as bot-log lines: farm gate cleared:radament=done, cleared:horadric_cube=done, cleared:horadric_staff=cleared|done, boss run Summoner killed:true, boss run Duriel killed:true; the row states the wording is UNVERIFIED until the first run
- [ ] #3 Seeds 6300-6307 registered in data/seeds/heldout.d/act2quests.json (class paladin-act2) in the same branch; tools/contracts/check.py and tools/backlog/check.py pass
- [ ] #4 tools/preflight-local.sh clean; Proving Ground setup golden files regenerated when the tool says so
- [ ] #5 LIVE (lane-lab, U until read): earned run of the row on 3 seeds, writes after start 0, per seed quests done, deaths by area, vmin used
<!-- AC:END -->
