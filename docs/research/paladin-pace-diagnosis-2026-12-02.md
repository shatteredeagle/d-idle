# Why the default Paladin reaches only clvl 17 to 19 in 1200 minutes (pace diagnosis from the three palproof1 logs)

Author: Claude (internal research run, card palpace). Date: 2026-12-02. Docs only: no Go change, no data change, no live game; logs read-only.

Tags: V = read in a log, doc or file (named); S = counted or derived from V lines by a small script (not committed; every figure is reproducible from the line types named); I = my inference from V; U = unverified or from memory. Classic 1.14d offline lab d2d, not D2R. Three seeds (11, 12, 13), one row (`loadout.paladin-example-fresh`), bot `4c7b93c49`, 1200 virtual minutes each, writes after start 0 ([probe](../probes/paladin-uncheated-proof-2026-12-02.md)). Logs: `<lab dir>/palproof1/s11|s12|s13/*.bot.log` (JSON lines; types `minute`, `zone entry`, `area summary`, `town trip`, `town budget`, `merc:`, `wp:`, `level plan`, `planner`, `zone choice`, `route guard`, `shop:`). The minute lines say `table: paladin-normal30` (V); I take that to be a label of the active table family, not proof the legacy table ran (U; the skill counts match the v2 plan: Zeal from clvl 11 to 12, Holy Fire from 15 to 16).

Follows [sorceress-stall-diagnosis-2026-12-02.md](sorceress-stall-diagnosis-2026-12-02.md), [../sme/paladin-default-review-2026-12-02.md](../sme/paladin-default-review-2026-12-02.md) and [merc-revive-economics-2026-12-02.md](merc-revive-economics-2026-12-02.md).

## Short answer

The Paladin does not stall on damage, mana, gold or revive cost; it stalls because it never leaves Act 1 and spends 40 to 60 percent of its clvl 15+ minutes in fields that pay 60 to 165 xp per minute while the Catacombs, which the same logs show paying 800 to 1,100, are 3 to 14 percent of the minutes. Four facts carry it:

1. **No merc at all, ever.** `merc: none ... free rogue pending` 120 times per seed; the `merc` field of 911 / 866 / 964 `zone entry` lines at clvl 12 and up (seeds 12 / 11 / 13) is `none` on every one (V, S). No Blood Raven line exists in any log (V grep), the free Rogue is never claimed. So the Sorceress's gold problem (revive 1080) does not exist here: stash gold is 16k to 28k (seed 12), 32k to 65k (seed 11), 26k to 48k (seed 13) at clvl 15 and up and is never spent (V `minute` lines).
2. **Act 1 only, Minor potions only.** The shop stock line reads `healing: Minor Healing Potion/30, mana: Minor Mana Potion/60` on every `shop: potion stock` line (about 410 to 460 per seed) in all three seeds (V). Seeds 11 and 12 bought 449 and 540 Minor Healing; each seed drank 640 to 720 healing potions per run, 0.6 to 1.1 per minute (S). Andariel (area 37) was never entered in any seed (V: no `area summary` for 37; no `boss: held` line either, so the hold knob is not the reason, U what is). Act 2 (Lysander, Light Healing per `docs/sme/economy-data.md` line 36, S; Desert merc) is never reached.
3. **Fall-through to the low fields.** At clvl 15 and up the picker logs `level plan: clvl N -> area 6 Black Marsh (past every window, last eligible (leaves at 11))` after the Catacombs and Tower Cellars are cleared, and the hero then fights Black Marsh, Dark Wood and Stony Field: 40 / 36 / 50 percent of the minutes at clvl 15+ in seeds 11 / 12 / 13 for 25 / 25 / 16 percent of the xp (S, section 2).
4. **Seed 12 never got through the Monastery.** 263 minutes in Outer Cloister, state `traveling`, step `Walking to Catacombs Level 2/3` (V `minute`), 98 zone entries, death in the Barracks (minute 884). Seeds 11 and 13 activated the Inner Cloister waypoint (area 32) at minutes 799 and 587; seed 12 never did (V `wp: activated`). After that waypoint the walk is short.

Best single change is not a Paladin skill choice: it is to give the picker something to do after the Catacombs are cleared (candidate 1) and to get the hero to Andariel and Act 2 at the human clvl 14 to 17 (candidate 2). None of the three diffs already on `agent/paldiffs` touches pace in the clvl 15 to 20 window (section 6).

## 1. Where the minutes go (S from `minute` lines, three seeds)

Per clvl band: minutes / xp per minute / kills per minute / xp per kill.

| band | seed 11 | seed 12 | seed 13 |
|---|---|---|---|
| up to 14 | 452 / 389 / 11.7 / 33 | 547 / 322 / 11.5 / 28 | 445 / 396 / 11.3 / 35 |
| 15 | 161 / 280 / 12.5 / 22 | 239 / 185 / 14.5 / 13 | 107 / 414 / 10.7 / 39 |
| 16 | 188 / 288 / 11.3 / 25 | 342 / 159 / 5.1 / 31 | 104 / 525 / 10.8 / 48 |
| 17 | 221 / 316 / 9.8 / 32 | 63 / 98 / 3.9 / 25 | 135 / 539 / 9.8 / 55 |
| 18 | 172 / 252 / 8.4 / 30 | - | 232 / 356 / 10.0 / 35 |
| 19 | - | - | 172 / 569 / 8.9 / 64 |

Reading: kills per minute are 9 to 15 in the fields and stay 8 to 11 in Catacombs-class areas; they are not what falls. What changes is xp per kill and which area the kills happen in. Seed 12 is the outlier (5 kills per minute at clvl 16: the Cloister walk, section 3). The Sorceress pattern (xp per kill falling by two thirds at flat kill rate) is the same, but here the good areas exist and are reached by seeds 11 and 13.

Time by state: town chores are 5 to 12 percent of the minutes per band (`state` = `town chores`, S), `traveling` is the Cloister walk in seed 12 only. Deaths: 1 / 1 / 0 (V probe), none inside Catacombs. Waypoint use (`wp: used`, seeds 11 and 13 together): Black Marsh (6) 92, Dark Wood (5) 42, Inner Cloister (32) 63, Catacombs 2 (35) 26 (S); seed 12 used 27 (Outer Cloister) 40 times and never 32 or 35.

## 2. Areas at clvl 15 and up (S)

Minutes at clvl 15+ / share of minutes / share of xp / xp per minute:

| seed | field fall-through (areas 4, 5, 6) | Catacombs, Cathedral, Cellars (21-23, 33-36) | Outer Cloister + Barracks (27, 28) | town (1) |
|---|---|---|---|---|
| 11 (743 min) | 470 / 63 / 27 / 100 to 120 | 140 / 19 / 49 / 590 to 970 | 0 | 80 / 11 / 14 / 362 |
| 12 (645 min) | 231 / 36 / 25 / 75 to 265 | 0 | 295 / 46 / 32 / 110 to 165 | 57 / 9 / 10 / 191 |
| 13 (751 min) | 371 / 49 / 16 / 120 to 165 | 270 / 36 / 70 / 640 to 1470 | 0 | 68 / 9 / 11 / 552 |

(Area 1's xp is fights at the portal; read as artefact, as in the Sorceress doc.)

Why the fall-through, from the logs: of the minutes at clvl 16+ in areas 4, 5, 6, 263 of 346 (seed 11) and 248 of 302 (seed 13) have the Monastery road OPEN and the last `level plan` line reading `past every window` (S); the potion-kit block (`blocked monastery (3 healing potions < 4)`) explains only 54 and 27 of them (S). So the main driver is not the route guard: the plan runs out of fresh Act 1 fields after the Catacombs 2/3 and Cellars loop (`planner` lines at clvl 19 in seed 13 go Catacombs 2, 3, Cellars 3, 2, 1, 4, Catacombs 2, Black Marsh, V). Mechanism U: the cleared state resets only on a fresh game (`why: fresh_game` appears 14 / 14 / 7 times in `zone choice`; `restarts` 29 / 10 / 18 at the end, V) and the picker prefers walking to Black Marsh to restarting.

In the good areas the cost is life: life lost per minute 64 to 143 in Catacombs/Cathedral at clvl 16 to 19 against a 229 to 271 life bar (S), with Minor Healing at 30 gold; town trips total 253 / 244 / 296 per run, of which `heal below the resume line` 64 to 77 and potion counts 100+ (S, `town trip` reasons); mana is only 16 to 21 per run (7 percent).

## 3. Seed 12: the Monastery walk (V, S)

At clvl 16 the hero walked Outer Cloister for 263 minutes at 3.3 kills per minute and 35 xp per kill (S), repeatedly: `relaunchBy` rises chicken 31 to 44, leave 18 to 43 between minutes 800 and 1190 (V), `field gate: stale pack, first field instead` 24 times, `safety decision` 31 (V counts). Seeds 11 and 13 crossed in one pass and activated Inner Cloister; seed 12 died in the Barracks (V `death autopsy: walking through Barracks, killed by Black Rogue; 20 hostiles near; mana 100%; belt 4 hp 0 mp`, mlvl 9, clvl 16). The Sorceress doc saw the same Barracks bursts (140 to 260 life in one minute). It is a route and survival problem on one seed, not a Paladin damage problem.

## 4. Damage, mana, route, merc, gold: which one binds

| lever | evidence | verdict |
|---|---|---|
| Damage | 9 to 15 kills per minute in fields, 7 to 10 in Catacombs; Zeal is the kill skill on 8,269 / 10,354 / 10,441 kills against 5,061 / 3,829 / 3,248 for Attack (V `combat kill last_skill`); xp per kill is 130 to 300 in the Catacombs (S) | not binding; the kill rate holds where it is allowed to stand |
| Mana | max mana 36 to 42 at clvl 15 to 19 (no Energy, V `minute`); mana belt column empty in 6 to 33 percent of minutes; mana potions drunk 147 to 175 per run (V) against 641 to 722 healing; mana is 7 percent of town trips | not binding for the Zeal kit; it WILL bind for Hammer (U, 8 casts of a 43 mana pool per the SME review) |
| Route | 36 to 63 percent of clvl 15+ minutes in 60 to 165 xp per minute fields; Catacombs rates 800 to 1,470; Andariel and Act 2 never reached | binding (main) |
| Merc | none ever; plan says free Rogue after Blood Raven; route guard text `no merc, clvl N < 15` blocks the Forgotten Tower at clvl 13 to 14 (V) | binding through potions tier, damage taken and route floors (I); never measured as such |
| Gold | stash 16k to 65k, hand gold 270 to 1,250, never short (V `minute`) | not binding; idle capital |
| Life/potions | Minor potions only, 3 hp slots in a 4-slot belt (`shop: potion plan slots=4` on 398 of 408 lines, V), 64 to 77 heal trips | binding inside the good areas |

The merc economics doc ([merc-revive-economics-2026-12-02.md](merc-revive-economics-2026-12-02.md)) is not the issue here: its section 4 break-even (rehire cheaper than revive above merc level 6) never comes up because no merc exists. What it does confirm is the cost side of the fix: a Desert merc hire is a flat 350 in Normal (V there), against 16k to 65k of idle stash gold in these runs. So once a merc exists the gold is there to keep it alive, and the revive-versus-rehire rule matters from clvl 14 up.

## 5. What the plan tables say against a veteran

Plan side (V): `levelplan-normal.json` classes.paladin slices end `catacombs` (areas 35, 36, entry 12, exit 18), `forgotten_cellars` (24, 21, 22, 23, entry 15, exit 24), `catacombs_late` (36, 35, entry 15, exit 24), then `andariel` as a quest slice with no entry or exit. Black Marsh and Dark Wood slices end at 11. `progression-normal.json`: Outer Cloister and Jail 1 `enter_clvl` 18 (`melee_enter_clvl` 12 and 13), Catacombs 2/3/4 `enter_clvl` 13/14/14, Lut Gholein 18, Sewers 2 (Radament) 18, Dry Hills 19, Halls of the Dead 2 20. Boss floors (V `docs/knobs.md`): Andariel Paladin 16 recommended 17 without a merc, 14/15 with (V `docs/knobs.md` `boss.andarielMinLevel`).

Veteran side ([pace-tables.md](../sme/pace-tables.md) and the [Paladin review](../sme/paladin-default-review-2026-12-02.md) section 3.4, U numbers): Andariel at clvl 14 to 17 with antidotes, Act 2 and Radament next, Duriel at 20 to 22, Mephisto 24 to 27, Diablo 27 to 30; the soak clvl floor table (5.2) says 11 at 4 h, 16 at 8 h, 20 at 12 h, 26 at 24 h; good 12 to 14 / 18 to 22 / 24 to 26 / 30 to 34 (U, soak hours taken as virtual hours, I).

Observed against that floor (first minute at clvl): seed 11: 12 at 220, 16 at 614; seed 13: 12 at 240, 16 at 553, 19 at 1024; seed 12: 12 at 250, 16 at 787. So the Paladin meets the 4 h floor (11) and misses 8 h (16 at 480 min: 14 to 15), 12 h (20 at 720: 15 to 17) and the 20 h interpolation (about 24, I: 17 to 19). The pace starts to fall behind after clvl 14 exactly where the plan leaves its Act 1 progression and keeps the hero in Act 1 until clvl 24 (the cellars and `catacombs_late` exits) while the veteran moves on at 14 to 17.

The plan's own xp claims are optimistic: `catacombs` cites 1,268 and 1,629 xp per minute at clvl 12 (V, from areamon, I); measured 800 to 1,100 at clvl 16 to 19 (seed 13: Catacombs 2 886, Catacombs 3 785, Cathedral 1,039, S).

## 6. The three data diffs on `agent/paldiffs`: what they do and do not address

(V docs/sme/paladin-default-review section 5; I judge them against this evidence.)

| diff | addresses | does not address |
|---|---|---|
| 1. Hammer band `minLevel` 18 to 23 (`profiles.json` default paladin entry) | nothing in these runs: Hammer is learned at clvl 21 in the v2 plan and no seed reached 21, so the band never fired (0 Hammer casts, V). It removes a risk after clvl 21 only. It also moves the `Blessed Hammer` kill assertion further out (clvl 23 = about 1.05M xp, twice what the best seed reached, U table values from `pace-tables.md` line 21 and the standard xp table) | pace; the RED asserts will stay RED at 1200 min |
| 2. Holy Fire instead of Smite (clvl 10) and Charge (clvl 16) (`build-paladin-normal30-v2.json`) | Holy Fire 4 by clvl 17 instead of 2; Smite and Charge are never cast in these runs (kills show only Attack and Zeal, V), so two points are free to move; may help clearing in Catacombs (life lost 64 to 143 per minute); removes two RED asserts for skills the bot cannot use (Charge has no driver) | pace outside the good areas; plan fall-through; no merc; potions tier |
| 3. Belt `hp hp mp mp` from clvl 18 (`potions-belt.json`) | would help Hammer mana, but Hammer is not cast before clvl 21, and mana is 7 percent of town trips here | it cuts healing slots from 3 to 2 of the 4-slot belt; the route guard counts belt plus pack healing potions against 4 (V `route.go`, `kitWhyAt`), and 641 to 722 healing against 147 to 175 mana potions were drunk. As written it is likely to raise the potion blocks and `heal below resume line` trips. Move it to clvl 23 to match diff 1, keep `hp hp mp hp` before that |

So: diff 1 and 3 are insurance for a Hammer that is not reached; diff 2 is a mild damage gain; none addresses what costs the minutes.

## 7. Candidate data diffs (ranked), with the one-seed test

All data; the user approves plan data. None applied. Seed 13 (best, 19) and seed 12 (worst, 17) are the pair to run; baselines from the probe.

### Candidate 1: give the picker more fresh Act 1 field before it falls to Black Marsh

`internal/plandata/levelplan-normal.json`, classes.paladin.slices: `catacombs_late.areas` `[36, 35]` to `[36, 35, 34, 33]` (Catacombs 1, Cathedral) and `forgotten_cellars.exit` 24 to 22. Rationale: the logs show 33 and 34 paying 600 to 1,470 xp per minute when the hero walked through them (S) and the fall-through to areas 4, 5, 6 at 60 to 165 is 36 to 63 percent of the minutes. Mechanism U: the picker may need rows for 33 and 34 in `progression-normal.json` (it has none; the first check is whether the `level plan` line can name them). Risk: more life lost per minute (80 to 140 at 33 to 35); deaths. 
- Test: seed 13 and seed 12, same row, uncheated. Flip: share of clvl 15+ minutes in areas 4, 5, 6 at or below 20 percent (baseline 49 / 36); clvl 19 by minute 800 on seed 13 (baseline 1024); deaths at most 2; writes after start 0.

### Candidate 2: leave Act 1 at the human level (Andariel, then Act 2)

`levelplan-normal.json` classes.paladin: `forgotten_cellars.exit` 24 to 19 and `catacombs_late.exit` 24 to 19; and `boss.andarielMinLevel` stays at the class row (16, recommended 17, V knobs), no knob change. Rationale: the human timetable (section 5) goes to Act 2 at clvl 14 to 17; Act 2 sells Light Healing, offers the Desert merc (flat hire 350, V merc doc) and 100 to 300 xp per kill (pace-tables, U). Check first that a slice after `andariel` exists in the paladin list: it does not (V, the list ends at `andariel`), so Act 2 progress then falls to `progression-normal.json` rows 40 to 48 (enter 18 to 19), which is untested for this row. Risk: Andariel without a merc (a Paladin has no poison resist, V review 3.4: antidotes), the largest failure variance of the three; `boss.andarielHold` 1 may stop it (V knobs.md; no log line seen, U).
- Test: seed 13 only, same row. Flip: first `area summary` for area 37 or any area 40 to 48 before minute 1000 (baseline never); deaths at most 2; if Andariel is held, the log has `boss: held for andariel` and the test turns into a knob question for the coordinator.

### Candidate 3: Holy Fire for the dead Smite and Charge points (diff 2, kept as the cheap third)

As in the review; independent of the first two and safe. Expected effect small (U). Test: one seed, assert `aura up` lines for Holy Fire from clvl 10 and Holy Fire level 4 by clvl 17 in the skill log; xp per minute at clvl 15 to 16 at or above the baseline band (seed 13: 414 / 525).

Not data, for the coordinator (listed because they bind harder than any table): (a) claim the free Rogue (Blood Raven never fought, `boss.brMeleeLevel` 8, potions 4: one more case of the 4-potion kit counting a 3-hp-slot belt, V); (b) a rule that activates the Jail 1 and Inner Cloister waypoints on the first Barracks crossing and stops walking the Cloister for 260 minutes (seed 12); (c) restart the game when the Catacombs are cleared instead of falling to Black Marsh (U mechanism).

## 8. The 1200-minute budget

Is 1200 virtual minutes too short to judge a clvl 30 Normal build? As a pace check it is long enough; as a clvl 30 assertion it is too short, and no data diff above can change that.

- xp needed (U, standard table in `docs/sme/pace-tables.md` line 21): clvl 15 176k, 20 538k, 24 1.31M (U, recalled), 26 2.05M, 30 4.66M to 5.0M. Best seed at 1200 min: 528k, 10 percent of clvl 30.
- Needed average from the floor table (5.2, U): clvl 24 at about 1200 min is 1.31M xp, about 1,100 xp per minute over the whole run and 1,500 or more per minute from clvl 15 on; measured whole-run averages 234 / 324 / 440 (S). Clvl 30 by 1440 (the 24 h row, good 30 to 34) needs about 5M xp, 3,500 per minute; that is Act 3 to 5 Normal at 10 kills a minute and 300 to 500 xp per kill, not Act 1.
- Clvl-by-minute curve a runnable Normal-30 hero would need (floor, I from the table): 11 by 240, 16 by 480, 20 by 720, 24 by 1100, 26 by 1440; good: 13, 20, 25, 28, 31. Measured best: 12, 15, 17, 19 at 1200.
- Consequence for the row's asserts: Blessed Hammer kills need clvl 21 (23 after diff 1); at the best seed's pace that is minute 1500 or later (clvl 19 at 1024, about 150 to 250 minutes per level, I). So do not extend the budget to chase Hammer on the current route: first fix the pace (candidates 1 and 2), then re-run at 1440 and judge against the floor row, not clvl 30. If pace reaches the floor (clvl 20 at 720), a 1800 minute budget is the honest test for Hammer and Concentration.

## 9. What I could not establish

- Why the Blood Raven quest is never fought (no log line either way) and why Andariel is not tried at clvl 17 to 19 although the floor line says 11 (`route guard: andariel floor=11 (merc=none)`) and the recommended level is 17.
- Why the picker falls to Black Marsh instead of a fresh game when the road is open (mechanism U; needs the `levelplan` picker source, not read).
- Whether the Minor-only stock is a lab d2d shop artefact or the real Act 1 Normal stock (U; the SME note says Akara sells Minor and Light).
- Barracks death count across the two proof docs (U).
- Potion heal amounts per tier (not in the logs; 45 and 90 are U, `docs/sme/mechanics-combat.md`).
- One seed per arm for every proposed test; seeds differ by 2 clvl in the baseline alone.
