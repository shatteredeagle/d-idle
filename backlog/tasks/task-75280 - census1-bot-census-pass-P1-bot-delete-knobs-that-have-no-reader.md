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
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 15 and 4.1 item 8, bot half (Sonnet, M). Owner decision A1: certain removals only. tools/knobdump 'reader 0' is unreliable (census1-hero found all 15 such hero knobs had readers via accessors, mirrors and local copies): verify each by grep of non-test code plus presets, arm files, plan rows and handicap profiles. goal.go is a hot file: list the knobs only it reads, do not edit it. No new knob. Freeze: removal only; removal line n/a, this card is the removal.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Knobs in the bot-lane tuning files with no reader in non-test code AND set by no preset, arm, row or handicap profile are deleted (retired knobs stay in the retired map); before and after counts printed on the card; blocked goal.go knobs listed
- [ ] #2 Compile, go test -p 1 of the touched packages, commands-only pair identical (tools/d2ddet/pair.sh --compare on two recorded journals)
- [ ] #3 LIVE: lane-lab arm after merge shows no unknown-knob or missing-reader warning and an identical command stream (live_check line in the card)
<!-- AC:END -->
