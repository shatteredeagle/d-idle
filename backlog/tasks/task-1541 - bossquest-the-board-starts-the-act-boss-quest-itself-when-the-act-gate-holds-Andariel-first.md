---
id: TASK-1541
title: >-
  bossquest: the board starts the act boss quest itself when the act gate holds
  (Andariel first)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T04:37:00Z'
updated_date: '2026-12-03T05:32:00Z'
labels:
  - bot
  - feature
  - unverified-live
  - lane-bot
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 709000
card: "bossquest"
no_milestone: "follow-up of the act progression design"
branch: agent/bossquest
owns:
  - "internal/plandata/actgates.go"
  - "internal/plandata/actgates.json"
  - "internal/plandata/actgates_test.go"
  - "internal/questboard/"
  - "internal/bot/actgate.go"
  - "internal/bot/actgate_test.go"
  - "internal/bot/questboard.go"
  - "internal/bot/routeguard.go"
  - "internal/bot/loop.go"
  - "internal/bot/kitplan_test.go"
  - "internal/task/andariel_board_test.go"
  - "internal/watch/questsapi_test.go"
  - "internal/watch/testdata/quests/"
  - "internal/task/gate.go"
  - "internal/env/tuning_boss.go"
  - "data/questboard/act1.json"
  - "tools/provingground/scenarios/loadout.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "docs/questboard.md"
  - "docs/knobs.md"
  - "docs/contracts/soak-gates.md"
exclusive: []
contracts:
  - "docs/contracts/soak-gates.md"
result: "With quests.board on and the act gate holding, the board starts sisters_to_the_slaughter (Andariel, Normal) itself: autoStart ready, gate data internal/plandata/actgates.json (melee 15/14, caster 16/15, 6 potions, torso filled), retry ledger (2 levels or armour or merc, 3 attempts, then boss_failed), boss.andarielHold only on the board-off path, knob text fixed, PG row loadout.paladin-andariel-board with boss_killed. Unit-tested on Paladin and Sorceress (questboard, plandata, bot, task); NOT verified live. [bclean-verify2 2026-12-20] Verified live: the board started the act boss quest itself when the act gate held: 'act gate unmet: the board holds the boss back' then the Andariel chunk ran through the board and killed her in andyrecert night 2026-12-18 row F run level.fresh-andariel-b-recert-6140 (Paladin seed 6140, bot tip 6c033f5d1 on main, engine e882f88b, run_label Earned, writes_after_start 0, GREEN)."
evidence: "andyrecert night 2026-12-18 row F run level.fresh-andariel-b-recert-6140 (Paladin seed 6140, bot tip 6c033f5d1 on main, engine e882f88b, run_label Earned, writes_after_start 0, GREEN): 'act gate unmet: the board holds the boss back', 'boss run' Andariel killed=true path=board"
verified: "live"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: user decision 2026-12-02, no separate boss gate: every act boss is a quest, so the existing auto-questing toggle (quests.board) must lead to the boss fight when the build is ready (docs/research/act-progression-design-2026-12-02.md slice 1). Done when: the board starts Andariel by itself above the act gate, retries only in a changed state, and the Proving Ground row has run in the lab.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Act gate data (actgates.json) with Paladin and Sorceress rows above the 11/10 boss floor
- [x] #2 Board starts the Andariel quest itself with quests.board on and the gate holding; retry rule capped
- [x] #3 Proving Ground row loadout.paladin-andariel-board with boss_killed assert
- [x] #4 Live check: the row run in the lab (not done offline)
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

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
