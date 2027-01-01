---
id: TASK-74864
title: 'malusgold: town.plan=3 malus-errand-gold RED 4/4, stash short of 5000 (mechanics-only, Unverified)'
status: Done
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
branch: agent/malusgold
partial: true
partial_reason: "investigation card, no code change in this branch"
lane: next
verified: offline
result: "Investigation done, fix is TASK-76159 (merged malusrow). Fix not verified live: lane-lab runs the rows. Earlier result: PARTIAL, cause named by reading code and scenario, run log not in repo (U): BOTH. Scenario: tools/provingground/scenarios/townplan.json town.plan.malus-errand-gold asserts stash_between min 5000 at the END of 30 vmin, but stage 3 keeps clvl*100+planned spend in the purse (V internal/town/stash.go goldKeep), so the first settle leaves at most 8000-2200-spend = 5800 in the stash (800 headroom, pinned by internal/town/purse_ceiling_test.go); a setup hero with 55 life at clvl 22 ping-pongs town/field (V docs/probes/town-plan-stage3-2026-11-22.md) and every visit tops the purse back up from the stash (V basicsfix.go withdraw/shopTarget), so 1794..4474 at the end is the drain, not a bug in the settle. No play change. Fix owner: lab scenario (commons path, a card to lane-lab): assert stash >= keep-line surplus right after the first settle (log_line town plan: purse ... stash=N) or lower the floor to about 1500, or give the hero real life; not verified live."
evidence: "read townplan.json, internal/town/{stash,basicsfix,chores}.go, docs/probes/town-plan-stage3-2026-11-22.md; go test -run Stage3SettleCeiling ./internal/town; run record results.json not in this repo (U)"
owns:
  - "internal/town/town.go"
  - "internal/town/purse_ceiling_test.go"
exclusive: []
contracts: []
lane_note: "bclean-todo1 2026-12-20: kept To Do; fresh lab finding of 2026-12-17 with a concrete ask (investigate before any play change)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Lab prep run 2026-12-17 09:17 on labprep@4d4e0ca5b (lab d2d line20261209-e882f88b, run record labprep/provingground-out/20261217-091734/results.json, written by lane-lab): town.plan.malus-errand-gold at town.plan=3 (in the scenario trigger, with quests.board 1, tools_of_the_trade, board-taps) is RED 4/4, label Unverified, setup CHEATED: assertion stash_between wanted stash >= 5000, got Pala/11 2128, Pala/3 4474, Sorc/11 2366, Sorc/3 1794 (30 virtual min, clvl 22 at the end). Mechanics-only evidence, not earned. Ask: investigate first (is the scenario's 5000 target reachable in 30 vmin or does the purse settle at plan=3 spend gold the assertion expects banked?), no play change before a pin. Confirms town.plan stays dark in dlgradbot. Done when the cause is named (scenario, code or both) with the log lines read.
<!-- SECTION:DESCRIPTION:END -->
