---
id: TASK-75332
title: 'census2bb: graduate the switches that only a test turns off: bot (12)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T20:18:00Z'
updated_date: '2026-12-21T22:04:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies: []
priority: medium
ordinal: 69201000
card: "census2bb"
no_milestone: "board follow-up cards of the process wave 2026-12-21; no initiative of its own"
branch: agent/census2bb
lane: next
lane_note: "Owner answer 2026-12-21 (popup): YES, rewrite the off-branch tests and remove the switches that only a test turns off, both lanes."
verify: live
verified: offline
result: "merged, not verified live. 10 of 12 switches removed (on branch is code, off branch and knob deleted, retired_*.go added): boss.pullHold, boss.restockVisit, boss.mercShare, quests.gateOverWall, quests.talkVerb, bot.fieldPauseWatch, bot.corpseResetFirst, bot.saveAtSplit, bot.invariants, campaign.imbueNeedsMerc. Kept: quests.board (set 0 in tools/provingground/scenarios/loadout-atk.json:134 and :216), bot.lootShadow (readers are hero-lane: internal/loot/lootshadow.go:318 and hero tests). Knobs 572 to 562 (bot group 119 to 115 rows). Tests that exercised only the off branch deleted or rewritten onto the on branch; boss fixtures use a full kit/harder hit because the arrival restock visit is now always on (it was on in production). config_hash 63982604183e to 7441e16bd7e4."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "the commands-only pair (tools/d2ddet/pair.sh --compare) is identical before and after, and the next soak shows no change"
owns:
  - "internal/env/tuning_bot.go"
  - "internal/env/tuning_boss.go"
  - "internal/env/tuning_quests.go"
  - "internal/env/tuning_route.go"
  - "internal/env/retired_boss_pullHold.go"
  - "internal/env/retired_boss_restockVisit.go"
  - "internal/env/retired_boss_mercShare.go"
  - "internal/env/retired_quests_gateOverWall.go"
  - "internal/env/retired_quests_talkVerb.go"
  - "internal/env/retired_bot_fieldPauseWatch.go"
  - "internal/env/retired_bot_corpseResetFirst.go"
  - "internal/env/retired_bot_saveAtSplit.go"
  - "internal/env/retired_bot_invariants.go"
  - "internal/env/retired_campaign_imbueNeedsMerc.go"
  - "internal/boss/"
  - "internal/bot/"
  - "internal/task/"
  - "internal/talk/"
  - "cmd/d2bot/"
  - "tools/knobdump/"
  - "docs/knobs.md"
  - "release/gates.json"
exclusive: []
contracts: []
evidence: "go vet ./internal/... ./cmd/... ./tools/...; on the worker host: go test -count=1 -p 1 -short ./internal/bot (ok 234s) and -p 2 ./internal/env ./internal/boss ./internal/task ./internal/talk ./internal/watch ./internal/plandata ./cmd/d2bot ./internal/loot ./internal/town ./internal/questboard ./tools/knobdump ok; go run ./tools/knobdump -write; effcfg --app hash 7441e16bd7e4"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Census pass 2b, bot half. TASK-75281 result found zero knobs removable because each off branch is pinned only by a test or arm; this card removes the 12 switches only a test turns off. holdEngaged is left out (goal.go hot file, one integrator per day). Metric: knob count down by 12 (bot), config hash changes. Review at 14 days. Owns widen to the readers (internal/boss, internal/bot, internal/quests); confirm with lane-of. QUESTION to the owner: A1 says never-varying knobs qualify; rewrite the off-branch tests to remove 18 more switches: OK?
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Remove the switch and its off branch for boss.pullHold, restockVisit, mercShare, quests.board, gateOverWall, talkVerb, bot.fieldPauseWatch, corpseResetFirst, saveAtSplit, invariants, lootShadow, campaign.imbueNeedsMerc; NOT holdEngaged (internal/bot/goal.go is a hot file); rewrite the off-branch-only tests
- [x] #2 Proof: pair.sh --compare identical before/after; release/gates.json config_hash recomputed
- [ ] #3 Live check: the commands-only pair (tools/d2ddet/pair.sh --compare) is identical before and after, and the next soak shows no change (live check)
<!-- AC:END -->
