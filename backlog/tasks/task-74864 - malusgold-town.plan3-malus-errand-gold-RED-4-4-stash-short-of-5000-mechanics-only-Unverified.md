---
id: TASK-74864
title: 'malusgold: town.plan=3 malus-errand-gold RED 4/4, stash short of 5000 (mechanics-only, Unverified)'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-17T14:42:00Z'
labels:
  - bot
  - bug
  - lane-hero
dependencies: []
priority: medium
ordinal: 68955000
card: "malusgold"
no_milestone: "town plan investigation"
branch: agent/lab-cards-2026-12-17d
result: "card only: investigation card from a lab prep run, nothing fixed"
partial: true
partial_reason: "investigation card, no code change in this branch"
lane: next
verified: U
owns:
  - "internal/town/town.go"
exclusive: []
contracts: []
lane_note: "bclean-todo1 2026-12-20: kept To Do; fresh lab finding of 2026-12-17 with a concrete ask (investigate before any play change)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Lab prep run 2026-12-17 09:17 on labprep@4d4e0ca5b (lab d2d line20261209-e882f88b, run record labprep/provingground-out/20261217-091734/results.json, written by lane-lab): town.plan.malus-errand-gold at town.plan=3 (in the scenario trigger, with quests.board 1, tools_of_the_trade, board-taps) is RED 4/4, label Unverified, setup CHEATED: assertion stash_between wanted stash >= 5000, got Pala/11 2128, Pala/3 4474, Sorc/11 2366, Sorc/3 1794 (30 virtual min, clvl 22 at the end). Mechanics-only evidence, not earned. Ask: investigate first (is the scenario's 5000 target reachable in 30 vmin or does the purse settle at plan=3 spend gold the assertion expects banked?), no play change before a pin. Confirms town.plan stays dark in dlgradbot. Done when the cause is named (scenario, code or both) with the log lines read.
<!-- SECTION:DESCRIPTION:END -->
