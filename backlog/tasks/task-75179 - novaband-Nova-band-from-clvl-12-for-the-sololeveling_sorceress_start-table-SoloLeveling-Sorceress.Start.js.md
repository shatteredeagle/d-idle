---
id: TASK-75179
title: >-
  novaband: Nova band from clvl 12 for the sololeveling_sorceress_start table
  (SoloLeveling Sorceress.Start.js)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-20T17:48:00Z'
updated_date: '2026-12-20T18:47:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 69097000
card: "novaband"
branch: agent/novaband
lane: next
ship: on
evidence: "go test -count=1 -p 1 ./internal/combat ./internal/plandata ./internal/agency ./internal/bot ok; Andariel lowest lifePct per attempt (baseline RK6172C: 100 in about 20 of 44 runs, best 66) and 'combat out of mana: backing off' per attempt (baseline 0-221); cleanup 2026-12-20: kept Verify, arms exist: kills 2 of 5 Nova arms (RN6180 GREEN, RN6181 boss killed, others RED at 4000 min) vs 0 of 3 completed baseline arms (V results.json); \"out of mana\" lines are not lower (RN6178 7648, RN6180 7734 vs RK6172C 7252 total), lifePct not scanned."
verified: U
result: "merged, not verified live (live arm = seeds 6178+, lane-lab, AC 6). New profile sorceress/lightning_nova (copy of lightning, Nova band from clvl 12 requires Nova, Nova on f5 instead of Chain Lightning, economy.keepPrimary kept so the only behaviour change is the Nova band; owns widened by the coordinator to internal/combat/economy_test.go (one line: lightning_nova in the keepPrimary pin) and release/gates.json (config_hash 385db08577b8 to fc669978a298, via effcfg --app)); the table points combat at it. Golden diff: only sololeveling_sorceress_start rows clvl 12-30 changed (Nova first). Planner shadow (ad-hoc test, not committed): agree=true plan=profile=Nova at clvl 12/14/16/18; mana_starved still raised (Nova 28.8-40.4 mana/s against sustain 4.7-5.3 at 25 energy): expected, the out-of-mana backoff is the guard. Stage line, pull-hold, restock-visit and hazard abort not touched. d2-sme: V SoloLeveling Start spends CB 4, TK 1, Frost Nova 1, Static 4, Nova 7 (cum Nova clvl12=1, 14=3, 16=5, 18=7); V our arena 0 of 8 at clvl 18 ran WITHOUT the Nova band; V their merc is an Act 2 Holy Freeze merc; J Nova 1-3 points ~10-40 dmg, 15-21 mana, ~6 casts from 117 mana (mana-starved); U Static Field floor on Normal bosses, Andariel Normal resists."
owns:
  - "internal/combat/classdata/profiles.json"
  - "internal/plandata/build-sololeveling_sorceress_start.json"
  - "internal/combat/testdata/tablerotations.golden.txt"
  - "internal/combat/novaband_test.go"
  - "internal/combat/economy_test.go"
  - "release/gates.json"
exclusive: []
contracts: []
lane_note: "needs-triage: kills improved but out-of-mana did not; does the owner accept the kills criterion? Per-attempt lifePct still to be read."
live_check: "Nova arms RN6178-RN6182 (pin 169d67da8) vs baseline RK6172C-RK6177C: Andariel lowest lifePct < 66 in most attempts and \"combat out of mana\" per attempt below baseline."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
RK6172C finding (lane-bot 2026-12-20): 44 Andariel attempts dealt under 5% each because our profile has no Nova band; SoloLeveling Sorceress.Start.js attacks with Nova (skill 48) from clvl 12 and precasts Static Field/Frost Nova; clvl 2-11 Charged Bolt. Planner shadow plan=Nova/7 vs profile=Charged Bolt agree=false, mana_starved on every clvl 14-18 tick. Align with SoloLeveling (owner rule 2026-12-08). Nova (lightning, id 48) is not Frost Nova (crowd row, combat.novaManaFloor): do not confuse. Not touched, unmeasured: stage line (40-45% life, 3 trips), pull-hold, restock-visit, hazard abort 'needs 3 potions' (our inventions). Risk U: Nova at 1-4 points is mana heavy at maxMana ~117. A read-only d2-sme check (Nova vs Charged Bolt, Nova points by clvl 12 in SoloLeveling's Start build) runs first; its answer goes in the card before work.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Data only: a Nova band active from clvl 12 for this table, skill resolved BY NAME from the character, no skill id or class check in Go
- [x] #2 Two-build test: the band works for sololeveling_sorceress_start and one other class/build unchanged; a table without a Nova band is not affected; unknown class returns an error naming it (no silent Sorceress fallback)
- [x] #3 Planner shadow reads agree=true for plan=Nova on clvl 14-18 ticks; mana_starved checked and the result stated
- [x] #4 Result says the stage line, pull-hold, restock-visit and hazard abort were not touched (unmeasured)
- [x] #5 go vet + go test -p 1 for internal/combat, internal/plandata and each changed package; GOOS=windows vet line from AGENTS.md; tools/preflight-local.sh clean
- [ ] #6 LIVE (lane-lab, U until read): seeds 6178+ on the branch binary, fresh sololeveling_sorceress_start, zero writes after start; success Andariel lowest lifePct < 66 in most attempts and 'combat out of mana: backing off' per attempt below the RK6172C baseline
<!-- AC:END -->
