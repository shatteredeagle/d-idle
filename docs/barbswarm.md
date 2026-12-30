# Barbarian vs the Catacombs swarm: why Andariel is never killed (card barbswarm, TASK-076198)

> status: PHASE 1 (study, no code). Logs: the worker host, `exp-g1-bar-andretreat-74d6d90213` seeds 129494/96/97, `exp-g1-necro-andretreat-5abf9befd2` (Necromancer), `exp-g1-pal-2026-12-27` (Paladin). Decompressed with `zstdcat out/*.bot.log.zst`, filtered with `jq` (`fromjson?`, non-JSON lines skipped). V = read from those logs, U = inference.

## Outcomes (V: results.json per seed)
- Barbarian pin 74d6d90213: 129494, 129496, 129497 RED at the 4000 vmin cap, 0 Andariel kills. (Earlier arm exp-g1-bar-2026-12-27: 1 of 4 GREEN, at 3356 vmin.)
- Necromancer pin 5abf9befd2: 9 of 11 GREEN, 1560 to 3521 vmin (one VOID: killed by the leveler's plain clear).
- Paladin (row b-recert): GREEN 153 to 255 vmin, one death at clvl 11.

## Counts per run (V)
| | Bar 129494 | Bar 129496 | Bar 129497 | Necro 129482 | Pal 129370 |
|---|---|---|---|---|---|
| deaths (death summary lines) | 31 | 23 | 19 | 11 | 1 |
| merc died / revived | 67/67 | 46/46 | 85/85 | 8/7 | 7/6 |
| gold on merc revives | n/a | 46 380 | 66 570 | 15 450 | 2 520 |
| gold on Town Portal scrolls | n/a | 123 310 | 110 690 | 108 190 | 6 590 |
| gold on Minor Healing | n/a | 95 586 | 89 355 | 42 378 | 5 727 |
| gold on Antidote | n/a | 22 644 | 18 468 | 18 072 | 936 |
| clvl at end | 20 | 19 | 20 | 22 | 13 |
| fight idle share (idleMs/dur) | 55% | 57% | 57% | 70% | 44% |

Barbarian clvl 19 only at about 3000 vmin (129496 minute lines: clvl 15 at age 763, 16 at 1521, 19 at 3032); Necromancer reaches 19 at about 1520. maxLife at clvl 19 is 267 (Necro clvl 22: 186).

## Findings
1. **anim_lock idle is NOT the discriminator (V).** All classes idle 44 to 70% in `fight end` journals; the Necromancer, which wins, idles most. In the Andariel fights of 129496 the barbarian makes about 14 attacks per 10 s (about 1.4 per s) while 13 to 24 hostiles are adjacent; that is the swing-animation rate, not a stall. The first study's "88% idle" is the same wait inside crowded Andariel slices. Dead end: no melee-idle fix is justified by this data.
2. **The barbarian is swarmed and dies in under a second at the end (V).** Death at 12:50:15 wall in 129496 (minute age 2724, clvl 18, maxLife 245): life 73% to 53% to dead within 0.5 s with 21 hostiles adjacent, belt 0 healing. Autopsies: "7 to 27 hostiles near, belt 0 hp", versus Necro "5 and 10 hostiles near". Melee puts the hero in the middle of the Catacombs L4 crowd; minions and ranged kill from outside it (U for the reason).
3. **Minor Healing cannot keep up (V).** Shop stock in every run is `Minor Healing Potion/30` only (Necro too). The belt of 5 to 8 is drunk in 1 to 2 s at 70 to 74% life with life not rising (12:49:57 and 12:50:08 sequences), then `town-portal life-or-belt`. The drinks come from the bot-side reflex path (`internal/bot/safetylat.go`, `guard: reflex drank`) plus the `healLosing` rule in `internal/combat/fighter.go` (stack drinks while losing life faster than the working potion heals; designed, docs/potions.md). Crowd rule outcome counts for 129496: drink-life/crowd 583, crowd-retreat 440, town-portal/crowd 2 (Necro 79). The barbarian profile has crowdN 4 and crowdPortalPct 45, so with life stuck around 70% the portal line is never reached before the crowd kills.
4. **Antidote burn at the boss (V).** At the Andariel door the bot drinks `boss-antidote` in volleys (8 in 90 ms at 12:50:10, 257 total in 129496 vs 80 for Necro). 629 Antidotes bought (22.6k gold). Source is not in my owns (grep finds the rule label only outside combat); U whether the volley is useful.
5. **Gold starvation (V).** Purse is near 0 for the whole run (minute lines: gold 3 to 270). Spend: Town Portal scrolls about 110 to 123k, Minor Healing about 90k, merc revive 46 to 67k. 1368 TP scrolls means about 1600 town trips. Gear stays starter (worn list unchanged at clvl 19). The merc is revived 46 to 85 times and dies again (median revive-to-death 16 to 76 wall s, 129497 shortest), a quarter to a third of the spend. Revive policy lives in `internal/survival/revive.go` and `internal/merc` (not mine).
6. **The act gate lets Andariel start far too early (V).** `act gate met over the margin wall: the boss may start` with "no merc, short of potions, 10 levels under the recommended 11" at clvl 6 to 11 (129494 06:31 wall); the first boss run of 129496 cancelled at 10:41:45, hero died in Barracks at clvl 11. Late: `boss: aborted by a hazard rule: Andariel needs 2 potions, have 0`, `too weak ... 3 failed attempts ... parked`. This is the quest board / gate, **bot lane** (a separate gate card exists per the brief).
7. **Paladin comparison (V/U).** Kills Andariel at clvl 13 within 205 vmin with 1 death, same Minor-only stock, same merc deaths (7). So Minor-only is survivable by a class with an aura/melee that kills adds; it is not sufficient to explain the Barbarian alone. Why the Barbarian's kill speed is poor (starter weapon, Bash/plain Attack: 38 711 Bash vs 55 707 plain Attack in 129496; `planner shadow ... unsupported_points`) is U.

## Verdict
Cause is mostly NOT hero-melee idle. It is a power and economy deficit (clvl 19, 267 life, starter gear, near-zero purse) combined with a gate that sends the hero into Catacombs L4 and Andariel's adds underprepared. The levers sit mostly outside this card's `owns:`:
- bot lane: act gate override (finding 6), reflex drink policy (3), merc revive policy and revive gold priority (5), boss antidote volley (4).
- hero lane (owns): the Barbarian profile's crowd portal line (profiles.json `safety.crowdPortalPct`, `crowdN`) is the only in-scope lever with evidence (finding 3). Not yet proven to change outcomes (U).

STOP rule: the brief allows Phase 2 only if the cause is hero-side within owns. The in-scope lever is a data tweak whose effect cannot be shown offline, and the main causes are bot-lane. Phase 2 is NOT started; see the report for the proposed cards.
