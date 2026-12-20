---
id: TASK-75179
title: 'novaband: Nova band from clvl 12 for the sololeveling_sorceress_start table (SoloLeveling Sorceress.Start.js)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T17:48:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 69097000
card: "novaband"
branch: agent/board-1220d
lane: next
ship: on
evidence: "Andariel lowest lifePct per attempt (baseline RK6172C: 100 in about 20 of 44 runs, best 66) and 'combat out of mana: backing off' per attempt (baseline 0-221)"
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/combat/classdata/profiles.json"
  - "internal/plandata/build-sololeveling_sorceress_start.json"
  - "internal/combat/testdata/tablerotations.golden.txt"
  - "internal/combat/novaband_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
RK6172C finding (lane-bot 2026-12-20): 44 Andariel attempts dealt under 5% each because our profile has no Nova band; SoloLeveling Sorceress.Start.js attacks with Nova (skill 48) from clvl 12 and precasts Static Field/Frost Nova; clvl 2-11 Charged Bolt. Planner shadow plan=Nova/7 vs profile=Charged Bolt agree=false, mana_starved on every clvl 14-18 tick. Align with SoloLeveling (owner rule 2026-12-08). Nova (lightning, id 48) is not Frost Nova (crowd row, combat.novaManaFloor): do not confuse. Not touched, unmeasured: stage line (40-45% life, 3 trips), pull-hold, restock-visit, hazard abort 'needs 3 potions' (our inventions). Risk U: Nova at 1-4 points is mana heavy at maxMana ~117. A read-only d2-sme check (Nova vs Charged Bolt, Nova points by clvl 12 in SoloLeveling's Start build) runs first; its answer goes in the card before work.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Data only: a Nova band active from clvl 12 for this table, skill resolved BY NAME from the character, no skill id or class check in Go
- [ ] #2 Two-build test: the band works for sololeveling_sorceress_start and one other class/build unchanged; a table without a Nova band is not affected; unknown class returns an error naming it (no silent Sorceress fallback)
- [ ] #3 Planner shadow reads agree=true for plan=Nova on clvl 14-18 ticks; mana_starved checked and the result stated
- [ ] #4 Result says the stage line, pull-hold, restock-visit and hazard abort were not touched (unmeasured)
- [ ] #5 go vet + go test -p 1 for internal/combat, internal/plandata and each changed package; GOOS=windows vet line from AGENTS.md; tools/preflight-local.sh clean
- [ ] #6 LIVE (lane-lab, U until read): seeds 6178+ on the branch binary, fresh sololeveling_sorceress_start, zero writes after start; success Andariel lowest lifePct < 66 in most attempts and 'combat out of mana: backing off' per attempt below the RK6172C baseline
<!-- AC:END -->
