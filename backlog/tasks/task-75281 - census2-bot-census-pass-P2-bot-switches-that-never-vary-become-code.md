---
id: TASK-75281
title: 'census2-bot: census pass P2 (bot): switches that never vary become code'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T16:20:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies:
  - TASK-75280
priority: medium
ordinal: 69165000
card: "census2-bot"
no_milestone: "architecture review R3 5.1 card 15, owner order 2026-12-21 (tracker fabletrack TASK-75278)"
branch: agent/census2-bot
lane: next
ship: on
evidence: "grep of key string and Go field name over the whole repo (cmd, internal, data, tools, scenarios, campaign files) for each of the 22 candidates; no code changed so no build or test run is needed; knob counts unchanged (572 total, 248 bot-lane)"
verified: U
partial: true
partial_reason: "no knob met the certain-removal test, so no code changed; the commands-only pair (box 2) and the LIVE box (3) are not needed for a no-op, kept open per the card"
live_check: "lane-lab: nothing to run for this card (no code or knob changed); if a later census removes a bot-lane knob, run tools/d2ddet/pair.sh TAG BOTBIN SEED TICKS twice then pair.sh --compare TAG-A.jnl TAG-B.jnl (exit 0)"
result: "merged, not verified live. Zero knobs removed (valid outcome): all 22 default-on bool/switch knobs in the bot-lane tuning files fail the certain test. Counts unchanged: total 572, bot-lane groups 248. Evidence per knob (setter = key set off in a preset, arm, scenario, seed, campaign file, tool or test that pins the off branch): boss.behaviour and boss.holdRings (cmd/d2scenario/bossarena.go sets 0); boss.pullHold (internal/boss/pullhold_test.go off arm), boss.restockVisit and boss.mercShare (internal/boss/restock_test.go, yield_test.go off arms); boss.andarielHold (set 0 in provingground scenarios loadout, necro, official, questdrill, stepgrounds); leveler.farmSchedule (levelfresh.sh arm D2SCEN_KNOBS=0, heldout seeds farmsched, farmmana, regress1); quests.board (questboard_test, questboard desk CodeOff tests; set 1 in scenarios and ready.json); quests.gateOverWall (actgate_test off case); quests.talkVerb (internal/talk/verbs_test.go sets 0); quests.staffNeedsRadament (levelfresh.json sets 0, staffx_test); bot.reflexDrink, bot.typedOutcome, route.earlyRoute (provingground campaigns/features-2026-11-26.json sets 0); bot.fieldPauseWatch, bot.corpseResetFirst, bot.saveAtSplit, bot.invariants (their tests run both values); bot.lootShadow (loot tests set 0, reader is hero-lane code); campaign.imbueNeedsMerc (task/route_test off case); bot.holdEngaged (engaged_test off case, and the reader at internal/bot/goal.go:1860 is the hot file). senses.tier is a tier (0 to 1) read by cmd/d2bot and watch, not a bool, and cpuprobe_test pins 0. Blocked by goal.go: bot.holdEngaged only (it would also fail the test rule). No dark-launch row exists for any of them except retired quests.boardSM. No config_hash change (knob set unchanged)."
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
  - "internal/bot/"
  - "internal/boss/"
  - "internal/nav/"
  - "internal/leveler/"
  - "cmd/d2bot/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 15, bot half, pass P2 (Sonnet, M). Starts after census1-bot is merged (same files). Owner decision A1: only certain removals. No new knob. goal.go (hot file) is not edited: list the knobs that block on it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Default-on bool switches in the bot-lane tuning files that no preset, arm, row or handicap profile ever sets off become code (the off branch is deleted); the retired knobs stay in the retired map; before and after counts printed on the card; goal.go not edited (blocked knobs listed)
- [ ] #2 Compile, go test -p 1 of the touched packages (two builds where behaviour code changes), commands-only pair identical (tools/d2ddet/pair.sh --compare on two recorded journals)
- [ ] #3 LIVE: lane-lab arm after merge: commands identical, no behaviour change (live_check line in the card)
<!-- AC:END -->
