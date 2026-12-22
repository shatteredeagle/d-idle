---
id: TASK-75036
title: >-
  castguard: is the cast-exposure guard too strict for the early portal at
  26-39% life
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T08:50:00Z'
updated_date: '2026-12-18T09:12:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
milestone: m-21
dependencies: []
priority: high
ordinal: 69007000
card: "castguard"
branch: agent/castguard
lane: next
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): analysis-only card (no behaviour change); its recommendation was taken up by guardone 75087 (castGuardMode knob, merged) and arms GA/GB/GC 6186-6191 ran on it. Original result: analysis only, no behaviour change: the guard is degenerate (blocks every logged case, damage read 12x to 150x the hero's life) because bot.monDmgPct is still dark; recommendation below. Merged, not verified live."
evidence: "scripted parses of night-2026-12-18 GK 6150-6152 (Sorceress) and GQP3 6165 (Paladin) bot.logs, code reads of resource/castguard.go, combat/castguard.go, safety.go; go test ./internal/combat unchanged (no code change); cleanup 2026-12-20: analysis in the card; TASK-75087; arms GA6186, GB6186, GC6186 in night-2026-12-18-L; merge 4bd401a327 (agent/castguard)"
owns:
  - "internal/combat/safety.go"
  - "internal/combat/safety_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From portalgate (TASK-75034) live: Paladin 6165 on pin 0ecc4857b: 'combat early portal skipped' 20 times, gate=cast-blocked 18, no-portal-scroll 1, not-in-fight 1; action none 17, crowd-retreat 2, chicken 1. So the early portal (combat.portalEarlyPct 40) is blocked almost always by the exposure guard (CastGuard) when adjacent monsters stand next to the hero, by design of the fixportalmelee/portalguard cards (a portal cast can be interrupted by a hit). Question: at life below 40% is a blocked cast with action 'none' (no potion either) the right outcome? Analyse the 18+ cases and the Sorceress deaths (docs/probes/sorceress-deaths-2026-12-18.md; GK logs): what did the hero do instead, did it die within N s; options: drink/retreat first when the portal is cast-blocked, a lower guard threshold below the early line, or a profile field per build. Data in a profile/table field with today's value as default, test for Sorceress and Paladin. Start as a read-only analysis in the card doc docs/probes/castguard-2026-12-18.md before changing behaviour.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 analysis of cast-blocked cases with counts
- [x] #2 proposal or change as a profile field, two-build test
<!-- AC:END -->

## Analysis (2026-12-18; V = scripted parse of the bot.logs, U = inference)

Sources: Paladin 6165 (pin 0ecc4857b, defaults) `combat early portal skipped` and `character died`; Sorceress GK 6150-6152 `combat escape blocked guard=meleeCastGuard` (the Sorceress logs carry no `early portal skipped` line, that line came later), `character died`, `safety decision`.

### 1. What the guard does and why it exists
`castBlocked` = `resource.CastGuard.Blocked` (mode 1): block when `sum(adjacent monster peak hit / bot.portalHitMs 700) x (portalCastMs 3000 + portalWalkMs 3000 = 6 s)` reaches `bot.portalLifePct` (50) of CURRENT life. History: fixportalmelee (soak 2 death: scroll spent, hero died during the cast and walk), portalguard (cast is not interrupted by a hit, V decomp28 Q5; the risk is damage during cast plus walk). Exposure 6 s is U (drill R3 never run).

### 2. The guard blocks every case, it is not a threshold (V)
- Every logged block has expected damage at least 12.6x the hero's current life (Sorceress 267 of 267, median 105x; Paladin 5 of 5 with reason text, median 153x). One adjacent monster alone gives a median 2314 expected damage against life 57.
- Cause: `bot.monDmgPct` is still 0 (dark-launch, data/darklaunch/bot.monDmgPct.json): the damage columns are read as points, not percent of the monlvl DM row, 12.5x too high at monster level 12 (docs/research/monster-damage-units-2026-12-08.md). The elite x3, every-swing-lands, max-hit-not-average and 0.7 s hit interval stack on top (U). Even with the unit fixed, the Sorceress median would still be about 8x life, so the model needs a retune too, not only the flip.
- So today the guard equals "any adjacent monster blocks". Real damage is far lower: Paladin 6165 death fight (5 Ghouls, 244 max life): 153 damage in 27 s, the last 10 s trail 54 to 10 percent (V `lifeTrail10s`).

### 3. What the hero did instead (V counts, U where said)
- Paladin 6165: 20 skips, 18 cast-blocked (life 25 to 39), 1 no-portal-scroll, 1 not-in-fight. Of the 18: the hero kept fighting and drinking in 15 (at least one `combat potion` line within the next 4000 log lines, window U); `action none` is the potion gap (`potionGapMs` 1000) between two drinks, not a missing potion: belt had 2 to 7 healing potions in every case (U: a drink followed within 1 s in the death case, V). The fight ended without a portal in 14 (cleared 4, timeout 5, error 5), with a portal in 4 (life 14 to 20 percent, softcore chicken line lets the blocked cast through). 1 of 18 died: the 03:40:04 Ghoul fight, skip at 32 percent, died about 2.8 game seconds later (vtMs 12399240 to 12402080), the portal cast was asked at 19 and 27 percent, the 5 adjacent Ghouls took it from 54 to 0 in 10 s with 6 potions left. So N = 3 game s: 1 of 18; no other cast-blocked case died in the window.
- Sorceress GK 6150-6152: 93 blocks in the 26-39 band: final action none 81, drink-life 12. A death followed the block within 2 wall seconds (about 16 game s at pace 8, mixed fights so game seconds are U) in 12 of 93 (13 percent), within 10 wall s in 17, within 60 wall s in 41. Same-fight game-second deaths known for 9: 8 within 5 game s. Adjacent count at the block: 1 in 8, 2 in 25, 3 in 13, 4 in 12, 5+ in 35. Nobody walked away: the softcore rule drinks or fights on, retreat is not offered by `meleeCastGuard`.

### 4. Is casting better? No clean counterfactual (U)
- `safety decision town-portal` in the GK logs: 26-39 percent, 129 decisions, 124 reached a new zone, 2 died, 3 unknown; at or under 25 percent, 304 decisions, 162 reached a new zone, 142 died (47 percent). The 26-39 casts were unblocked, which today means no adjacent monster, so they say nothing about a cast under melee; the at-or-under-25 casts include blocked ones forced through at the chicken line (they die almost half the time, but at lower life and likely more adjacent).
- No log has a cast tried at 26-39 percent with an adjacent pack, so nothing says whether it would have got out. The guard was never calibrated (R3 not run).

### 5. Decision and recommendation
Nothing implemented. Reasons: no counterfactual for a cast under melee at 26-39 percent; a profile field with today's value as default would change nothing, and a lower exposure line would just reproduce the block (every ratio is far above 1). The real defect is the unit and the unrun calibration, in `internal/env` and `data/darklaunch`, outside this card's owns.
Proposal for a follow-up card (owns internal/env/tuning_bot.go, data/darklaunch/bot.monDmgPct.json, docs/research):
1. Run the paired earned arms already registered for dmgunits (`level.fresh-andariel-b-dmgfix`, `level.fresh-andariel-sorc-b-dmgfix`, enable criteria in the darklaunch row) and the drill R3 (measure real cast ms and walk ms with adjacent attackers; this is the missing number).
2. Retune `bot.portalHitMs` (and use mean not max hit, a hit chance) so the estimate sits near the observed life loss (Paladin: about 6 life per second under 5 adjacent Ghouls), then flip `bot.monDmgPct`.
3. Only then judge a profile field per build; the Sorceress arm (112 to 116 life) and Paladin arm need different `portalLifePct`.
The doc path named in the card description (docs/probes/castguard-2026-12-18.md) is not in `owns:`; the analysis lives in this section.
