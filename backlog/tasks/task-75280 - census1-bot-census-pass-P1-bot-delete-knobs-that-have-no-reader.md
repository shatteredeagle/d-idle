---
id: TASK-75280
title: 'census1-bot: census pass P1 (bot): delete knobs that have no reader'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T16:20:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies:
  - TASK-75270
priority: medium
ordinal: 69164000
card: "census1-bot"
no_milestone: "architecture review R3 5.1 card 15, owner order 2026-12-21 (tracker fabletrack TASK-75278)"
branch: agent/census1-bot
lane: next
ship: on
evidence: "go build ./...; go test -p 1 ./internal/env ./internal/bot; tools/d2ddet/pair.sh --compare on two recorded journals identical; knob count before/after; live_check: lane-lab arm shows no unknown-knob warning and commands identical"
verified: U
partial: true
partial_reason: "compile and tests done; the commands-only pair (box 2) and the LIVE read (box 3) need a fresh two-run pair on the worker host, see live_check"
result: "merged, not verified live. Deleted 4 knobs certain to be dead: bot.corpseMinValue (BotTuning.CorpseMinValue, desc 'No longer read'), campaign.journeyAskWaitMin, campaign.journeyFarmBudgetMin, campaign.journeyGoAtFloor (CampaignTuning fields, desc 'RETIRED, no effect'); each now has internal/env/retired_<group>_<name>.go so old saved overrides still load. Evidence per candidate: grep of key string and field name over the whole repo (Go, data, tools, cmd, presets, arms, scenarios) finds only the tuning definition, docs prose, backlog cards and one description string in internal/decide/default_rules.json (a text note, not a lookup). Counts (knob rows in docs/knobs.md): total 576 before, 572 after; bot-lane groups (bot, boss, ladder, leveler, nav, quests, respec, route, campaign, senses) 252 before, 248 after. The other 55 knobdump 'reader 0' knobs in bot-lane groups are KEPT: bot.castGuardMode (read as bt.CastGuardMode in internal/combat/castguard.go; also named in the A3 dropped list), bot.yield* (internal/d2dcombat/rig.go, cmd/d2bot/behaviors.go), boss.br* (internal/bot/task.go:382 into task.BRKnobs), route.barracks*/fresh* (internal/bot/routeguard.go, task.go), respec.* (cmd/d2bot/autoallocwire.go). Blocked by goal.go: none found. release/gates.json config_hash bumped e328955b7c52 -> 347b1234c5b8 (cfgpin check; effcfg --app diff before/after is exactly the 4 removed keys, nothing else). docs/knobs.md regenerated with go run ./tools/knobdump -write (only the 4 rows removed)."
live_check: "lane-lab: build d2bot from the merge, run tools/d2ddet/pair.sh TAG BOTBIN SEED TICKS twice-run set on the worker host and then pair.sh --compare TAG-A.jnl TAG-B.jnl (must exit 0, commands identical); the old recorded journals in the det dir pre-date this change and differ on their own, so they cannot prove it; arm log shows no unknown-knob warning"
owns:
  - "internal/env/tuning.go"
  - "internal/env/tuning_boss.go"
  - "internal/env/tuning_bot.go"
  - "internal/env/tuning_ladder.go"
  - "internal/env/tuning_leveler.go"
  - "internal/env/tuning_nav.go"
  - "internal/env/tuning_quests.go"
  - "internal/env/tuning_respec.go"
  - "internal/env/tuning_route.go"
  - "internal/env/tuning_senses.go"
  - "docs/knobs.md"
  - "internal/env/retired_campaign_journeyAskWaitMin.go"
  - "internal/env/retired_campaign_journeyFarmBudgetMin.go"
  - "internal/env/retired_campaign_journeyGoAtFloor.go"
  - "internal/env/retired_bot_corpseMinValue.go"
  - "release/gates.json"
  - "backlog/tasks/task-75281 - census2-bot-census-pass-P2-bot-switches-that-never-vary-become-code.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 15 and 4.1 item 8, bot half (Sonnet, M). Owner decision A1: certain removals only. tools/knobdump 'reader 0' is unreliable (census1-hero found all 15 such hero knobs had readers via accessors, mirrors and local copies): verify each by grep of non-test code plus presets, arm files, plan rows and handicap profiles. goal.go is a hot file: list the knobs only it reads, do not edit it. No new knob. Freeze: removal only; removal line n/a, this card is the removal.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Knobs in the bot-lane tuning files with no reader in non-test code AND set by no preset, arm, row or handicap profile are deleted (retired knobs stay in the retired map); before and after counts printed on the card; blocked goal.go knobs listed
- [ ] #2 Compile, go test -p 1 of the touched packages, commands-only pair identical (tools/d2ddet/pair.sh --compare on two recorded journals)
- [ ] #3 LIVE: lane-lab arm after merge shows no unknown-knob or missing-reader warning and an identical command stream (live_check line in the card)
<!-- AC:END -->
