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
evidence: "go build ./...; go test -p 1 per changed package, two builds where behaviour code changes; tools/d2ddet/pair.sh --compare identical; knob count before/after; live_check: lane-lab arm commands identical"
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
- [ ] #1 Default-on bool switches in the bot-lane tuning files that no preset, arm, row or handicap profile ever sets off become code (the off branch is deleted); the retired knobs stay in the retired map; before and after counts printed on the card; goal.go not edited (blocked knobs listed)
- [ ] #2 Compile, go test -p 1 of the touched packages (two builds where behaviour code changes), commands-only pair identical (tools/d2ddet/pair.sh --compare on two recorded journals)
- [ ] #3 LIVE: lane-lab arm after merge: commands identical, no behaviour change (live_check line in the card)
<!-- AC:END -->
