# Fable review C: the safety layer as a whole (2026-12-18)

> status: review, docs only (card fbsafety, TASK-75049; owner go 2026-12-18, review C of five). Read-only: no run, no game, no Go, no knob changed. Tags: V = verified (how is said), U = unverified judgment. Proposed cards are text only; nobody has filed them.

Scope: town portal, potion, chicken line, crowd retreat, merc, cast-exposure guard, route danger, as one design. Not covered: loops and CPU (A, B), recovery flows (D), lab logging (E).

## Short answer

1. The ladder is ordered by life percent, and the cost in time of each action runs the other way. The fastest action (a potion) is asked first, the slowest (a town portal, 6 s by the guard's own number) last. On the Sorceress the life left at the portal lines is 3 to 5 s of the damage she takes, so the portal is asked when it can no longer finish.
2. The cast-exposure guard as shipped means "no monster within 8 subtiles", and it is applied upside down: strict above the chicken line, waived at and below it. Four other paths cast a portal without asking it.
3. A hero with no potion in the belt and one monster near has no defence at all between the drink line and the chicken line.
4. The potion rung cannot hold on this character: a Minor Healing potion gives 3.9 life per second, the hero loses a median 10.8 in the last 5 s before a death, and a second potion does not raise the rate.
5. Several rules cannot fire at the default knobs (crowd portal, merc-down leave, arrival row, danger score), and prevention (do not open that door) has no rule in this layer at all for Act 1.

Flipping `bot.monDmgPct` alone will not fix 1 to 3; the Paladin pairs already show that (deaths 15 vs 15).

## 1. What was read

- Docs: `docs/probes/sorceress-deaths-2026-12-18.md`, `docs/probes/dmgunits-paladin-2026-12-18.md`, card TASK-75036 (castguard analysis), `docs/research/monster-damage-units-2026-12-08.md`, `docs/probes/project-review-2026-12-18.md` Q2.
- Code (V = read at branch base `e7640e9e1`): `internal/combat/safety.go`, `crowd.go`, `castguard.go`, `danger.go`, `dangerwire.go`, `arrival.go`, `drinkrule.go`, `safetyrule.go`, `reflex.go`, `potioneffect.go`, `mercfield.go`, `escapelog.go`, `bandhealth.go`, `fighter.go` (Safety, Act, openPortal), `fight.go` (survival step); `internal/resource/castguard.go`; `internal/bot/loop.go` (guardOnce, handleSafety, fail), `failfight.go`, `earlyexit.go`, `safetylat.go`, `routeguard.go`; `internal/env/tuning_combat.go`, `tuning_bot.go`; `internal/combat/classdata/profiles.json`, `internal/plandata/admission.json`, `data/darklaunch/*.json`.
- Logs: the night cache `night-2026-12-18/<arm>/level.fresh-andariel-sorc-b-recert-<seed>/out/*.bot.log`, arms GK (6150 to 6152), GK2 to GK4, GS (6130, 6131), GL1, GL2: ten Sorceress runs. Marker lines were extracted with `grep -n` (`character died`, `safety decision`, `combat escape blocked`, `guard: reflex drank`, `crowd: stepping away`, `failed step with hostiles near`, `zone entry`, `click without a portal`, `death autopsy`) and counted by a scratch script (not in the repo).
- The log files are later than the sordeath snapshot: 445 deaths here against its 230. Counts below are mine and are not comparable one to one.
- Pin of the GK arm: `4a031b73d`. It contains portalearly (`5c23fc8a0`). It does not contain portalfix (`0bab66938`), portalclick (`ae6b0b208`), sldrink (`a159e521f`) or portalgate (`c8557393a`) (V: `git merge-base --is-ancestor`). So the logs show the layer before those four.
- Limits: every count is over deaths or over decisions that were logged; there is no record of fights the hero survived without a safety line. The `combat escape blocked` line is rate limited to one per 3 s per kind (`escapelog.go:16`), so its counts are lower bounds. No Paladin log was read.

## 2. The ladder as written, and as it runs

### As written (V, code read)

`Fighter.Safety` (`fighter.go:282`) fills the input and calls `Decide` (`safety.go:151`). Order inside `decideBase` (`safety.go:217`), softcore, default knobs (`tuning_combat.go:132` to 134):

| # | Rule | Fires when | Action |
|---|---|---|---|
| 1 | arrival row (`safety.go:221`) | area has a row, crowd at arrival | crowd abandon, else retreat |
| 2 | chicken line (`safety.go:237`, `softcoreReflex` 203) | life at or under `combat.chickenPct` (25) | ready potion, else portal, else fight on; leave the game only with neither |
| 3 | early portal (`safety.go:258`) | in a fight, scroll, life under `combat.portalEarlyPct` (40), cast not blocked | town portal |
| 4 | danger score (`dangerwire.go:65`) | `combat.dangerScore` (0): off | drink, portal, retreat |
| 5 | crowd (`crowd.go:38`) | `combat.crowdN` (8) hostiles within 8 subtiles | abandon at 15 on a walk; portal at or under 70 if not blocked; drink under 65; retreat |
| 6 | far crowd (`crowd.go:102`) | 5 hostiles within 14, life at or under 55 | portal if not blocked, else drink |
| 7 | rejuvenation, healing (`safety.go:272` to 286) | life under 40, under `combat.drinkLifePct` (55; 75 for the lightning profile since sldrink) | drink; no potion at all and a scroll: portal |
| 8 | `meleeCastGuard` (`safety.go:162`) | the result is a portal, in a fight, cast blocked, life above the chicken line | ready potion, else nothing |

After `Decide`: pack drink and refill overrides (`fighter.go:353` to 361), merc-down leave (`mercfield.go:42`), curse retreat (`fighter.go:373`), mana policy. In the bot: the guard polls and cancels the running action (`loop.go:1249` to 1270), drinks by reflex without a cancel (`safetylat.go:101`), forces a hard action after `bot.reflexDeadlineMs` (1000), turns a sixth drink in 20 s into a portal (`earlyexit.go:45`), and a failed step fights in place (`failfight.go:17`).

### As it runs against a melee pack (V for each step by code read; U for the timing, which uses the median loss below)

The cast is "blocked" whenever one monster stands within `combat.crowdAdjacent` (8) subtiles (section 3, finding 2). So rules 3, 5 (portal branch), 6 (portal branch) and the potionless portal of rule 7 are all off as soon as anything is in melee reach. What is left:

| Game time | Life (of 115) | What the layer does |
|---|---|---|
| 0 s | 60% (69) | Under the lightning drink line already: one Minor Healing potion is working (3.9 life/s). At the knob default 55 nothing yet. |
| 1.4 s | 46% | Still above the early portal line. `healAllowed` (`potioneffect.go:72`) refuses a second potion of the same tier while the first works and life is at or above `combat.potionEmergencyPct` (30). Action: none. |
| 2.1 s | 40% | Early portal wanted, cast blocked, the rule says nothing (`safety.go:259`). The old lines decide: drink, refused as above. Action: none. |
| 3.2 s | 30% | Emergency: a second Minor potion is allowed. By the game's rule it joins the first and does not raise the rate (`potioneffect.go:10` to 12, V read there). |
| 3.7 s | 25% (29) | Chicken line. Softcore: potion if the 1 s gap has passed, else the portal, now without the guard (`safety.go:169`). 29 life is 2.7 s of the median loss; the guard's own exposure is 6 s. |
| about 6.4 s | 0 | Dead, often during the cast or the walk. |

Against a ranged pack that stays outside 8 subtiles the early portal does fire at 40%; then 46 life must last the cast and the walk.

### Numbers behind the table (V, scripted over the ten logs; all conditional on a death)

- 445 deaths. Median max life 115. Life lost per second over the last 5 s before death: p25 7.4, median 10.8, p75 14.6, p90 17.6 (net of potions, so the gross is higher).
- Life 5 s before death: 75% or more in 51, 60 to 74% in 77, 40 to 59% in 150, 26 to 39% in 100, 25% or less in 67. So 278 of 445 (62%) were still at or above the early portal line 5 s before they died.
- Last second at or above 40%: median 5 s before death, 4 s or less in 183. Last second above the chicken line: median 4 s, 3 s or less in 220.
- Town portal decisions: 1415. At 25% or less: 699, of which 332 (47%) were followed by a death before the next zone entry. Above 25%: 716, of which 19 (2.7%). The second group is selected (it means no monster was within 8 subtiles), so this is not a counterfactual for a cast under melee (U); it does say the portal itself works when it starts early.
- Potions: Minor Healing 30 life over 192 ticks of 40 ms = 7.68 s = 3.9 life/s for a Sorceress; Light Healing 60 over 6.4 s = 9.4 life/s (`potioneffect.go:17`, class factor 100 at line 22).
- 7037 reflex drinks, 743 crowd-retreat decisions (114 followed by a death before the next zone entry, 15%), 342 leave-game decisions.

## 3. Ranked design critique (top 5)

### 1. The ladder is keyed on life percent; the actions differ in time, not in life (high)

Evidence: section 2. The lines 75 or 55, 40 and 25 of a 115-life hero are 86 or 63, 46 and 29 life. At 10.8 life/s they are 8.0 or 5.9 s, 4.3 s and 2.7 s from dead. The only action that removes the hero from the fight takes 6 s by `bot.portalCastMs` (3000) plus `bot.portalWalkMs` (3000) (U: drill R3 never measured them). It is asked at 4.3 s (and then mostly refused) and forced at 2.7 s. Half of all portal decisions are made at or under the chicken line, and 47% of those end in a death.

A percent line cannot be right for two builds: 40% of a 244-life Paladin under 5 Ghouls losing about 6 life/s (TASK-75036, V there) is 16 s; 40% of this Sorceress is 4 s. `PortalEarlyPct` 40 is the same literal for both.

Change: decide the leave on time left, not on percent. Time left = current life divided by the life loss rate the fighter already samples every poll (`f.sampleLife`, `fight.go:277`; the death line prints the same trail as `lifeTrail10s`). Leave (portal) when time left is under the exposure plus a margin; drink when a potion's rate covers the loss; neither: retreat. This needs no monster table and no class check, so the unit bug cannot affect it. The exposure and margin are fields of the profile `safety` block with today's knobs as defaults.

Expected effect (U): moves portal decisions from the 25% group (47% die) toward the early group; touches the 278 deaths that were at or above 40% five seconds before. Risk: more town trips and scroll cost on a hero that is already poor (a third of the sordeath deaths under 100 gold); a single spike can trigger a leave (smooth over 2 to 3 s, floor on hostiles in reach); slower progress, as the Paladin dmgfix arm hints (game minutes 2417 vs 2887 with fewer portals, n=6). It is a safety line: dark knob with a paired arm (`docs/process/fast-lane.md` item 5).

### 2. The cast guard is "nobody within 8 subtiles", applied upside down, with four ungated ways around it (high)

Evidence (V, code read unless said):
- Units: `MonsterDps` reads the peak damage column as points (`castguard.go:22`) while `bot.monDmgPct` is 0. One adjacent monster gives a median 2314 expected damage against life 57 (TASK-75036, V there; one line read here: "expected damage 2314 over 6.0 s reaches 14 (50% of life 29), 1 adjacent").
- Reach: "adjacent" is `combat.crowdAdjacent` (8) subtiles (`castguard.go:69`), the same number as the crowd radius (`crowd.go:17`). The input comment says 3 (`safety.go:118`) and the danger score uses `dangerMeleeReach` (3).
- Even with the unit fixed the model stacks peak hit, every swing lands, 0.7 s per hit, x3 for an elite (`castguard.go:12`) and reach 8: the Sorceress median stays about 8x life (TASK-75036).
- Direction: the guard compares with current life, so it is strictest when life is high, and softcore waives it at the chicken line (`safety.go:169`). The cast it forbids at 60 life it allows at 29.
- Ways around it that never ask it: the chicken-line portal (`safety.go:209` with 169), the potion burst rule (`earlyexit.go:45` to 50), crowd abandon (`crowd.go:68`, which walks 20 subtiles first), the curse retreat (`fighter.go:379`).
- A second, better estimator exists and is dark: `HitDamage` and `DangerScore` (`danger.go:72`, 117) use the percent units, the mean hit, a hit chance, the hero's resists, the area monster level and a walk-in time. `combat.dangerScore` stays 0 by user decision (`data/darklaunch/combat.dangerScore.json`). So the shipped guard runs on the estimator known to be wrong and the correct one is switched off.

| Term | Cast guard (shipped) | Danger score (dark) |
|---|---|---|
| Units | points (wrong) unless `bot.monDmgPct` 1 | percent of the monlvl row |
| Hit | peak of the columns | mean, plus elemental through resists |
| Lands | always | `combat.dangerHitChance` (80) |
| Interval | `bot.portalHitMs` (700) | `combat.dangerHitMs` (1500) |
| Elite | x3 | `combat.dangerEliteMult` (150) |
| Melee reach | 8 subtiles | 3 subtiles |

Change: one estimator. The guard takes its incoming damage from `HitDamage` with the danger parameters; the same exposure test is asked by every path that casts (the four above) with one waiver rule; the reach comes from one field. Then calibrate the estimate against the observed loss (section 5, M1) before any default flips. Do not flip `bot.monDmgPct` alone: it only moves the Sorceress from "always blocked" to "blocked at 8x".

Expected effect (U): the early portal and the crowd portal start to fire against one or two adjacent monsters. Risk: a cast under real melee with no data that it gets out (TASK-75036 section 4: no such case in any log); the first arm must count deaths during the cast.

### 3. No potion in the belt and one monster near: nothing happens from the drink line to the chicken line (high)

Evidence: `safety.go:283` answers "no healing, no rejuvenation, a scroll" with a portal; `meleeCastGuard` then finds no ready potion and returns nothing (`safety.go:178`). V count: 693 `combat escape blocked guard=meleeCastGuard` lines, final action none in 636, of them 465 at 40% life or more; the other 57 are the pack-drink override. By the code this line is logged only for this potionless path (the early portal at `safety.go:259` never returns a blocked portal, so `EscapeBlocked` at `escapelog.go:35` does not see it). That corrects one reading in TASK-75036, which took these Sorceress lines for early-portal blocks. 116 of 445 deaths had no healing potion in the belt.

Nothing else covers the gap: retreat is offered only inside the crowd rule (8 hostiles) or with the danger score on; the comment at `safety.go:159` to 160 rules a step away out on an inference marked UNVERIFIED.

Change: in this one case (portal wanted, blocked, nothing to drink) use the mechanism crowd abandon already has: step away up to `crowdRetreatDist`, then cast (`crowd.go:161` to 193). Small and local. Expected effect (U): some of the 116 empty-belt deaths; the hero also stops standing in melee at 55% with nothing to do. Risk: runners follow (the `RunnerGuard` test at `mercfield.go:57` already answers that for the merc rule; reuse it).

### 4. The potion rung cannot hold this character, and two rules spend potions for no rate (medium)

Evidence: 3.9 life/s against a median 10.8 lost (section 2). A second potion of the same tier does not heal faster (`potioneffect.go:10` to 12); `healAllowed` knows that above 30% life, but below 30% the emergency exception allows it (`potioneffect.go:74`), so the potions drunk in the last seconds bank healing for a hero that will not live to use it. Those same drinks feed the potion burst counter (`earlyexit.go`, six drinks in 20 s), which then casts the portal at the lowest life. The lightning drink line 75 (sldrink) starts the first potion earlier, which also means `healAllowed` refuses the next one for 7.7 s through the whole 60 to 30% band.

This is mostly supply (potion tier against life pool, gold), which the sordeath doc lists as N6; the design point for this layer is that the drink decision never compares potion rate with loss rate.

Change: (a) the drink rule reads the potion's rate from the potion table and the loss rate from the life trail; when the best potion in the belt does not cover the loss, drinking is not counted as an answer and the next rung is asked at once. (b) the emergency exception counts only when a higher tier or a rejuvenation is drunk. Expected effect (U): fewer wasted potions (median 4 in the last minute), earlier hand-over to the leave rule of finding 1. Risk: none alone; it only matters together with 1.

### 5. Rules that cannot fire, and no prevention in this layer (medium)

Evidence (V, code read and counts on the three GK logs):
- Crowd portal (`crowd.go:75`): a crowd is 8 hostiles within 8 subtiles; adjacent is hostiles within 8 subtiles; so a crowd always has 8 adjacent and the cast is always blocked, by the damage rule or by the count rule (3). The branch is unreachable at the defaults. "Surrounded" (`crowd.go:43`) is always true in a crowd for the same reason, and the knob text "fewer than 3 monsters adjacent" (`tuning_combat.go:161`) describes a state that cannot occur. The Barbarian profile's "portal first" lever (`safety` block, crowdN 4, crowdPortalPct 45, source tagged U) rides the same branch and is equally dead (U live).
- Merc-down leave (`mercfield.go:42`): needs an owned, dead merc and a crowd of 8; the portal arm is blocked as above. 0 lines in the GK logs. A hero that never hired a merc is not "down", so the rule is silent in half of the deaths (merc none at 232 of 445).
- Arrival row (`arrival.go:40`): one row in `admission.json`, the Claw Viper Temple. No row for the Cathedral or Jail 1 doors where the sordeath doc finds the repeats. 0 lines.
- Danger score: off by decision. 0 lines.
- `BandedTuning` (`bandhealth.go:118` to 119): the clvl and difficulty life-line table exists with one default row and no caller.
- Softcore still leaves the game: 342 leave-game decisions in ten runs, 282 of them at 25% or less with a tome and no healing potion. `softcoreReflex` leaves when there is no potion and no usable portal; the portal is unusable when no hostile is within the fight radius or when the 30 s back-off after three failed tries hides the tome (`fighter.go:344`, 674). The split is U. `fight.go:306` to 312 also leaves the game after a failed cast without asking the softcore flag (0 lines in GK, so unexercised there).
- `failFight` (`failfight.go:17`) starts a sweep with no look at life or at a pending safety verdict; portalfix covers the opened-portal case only. The sordeath N2 is still open (V: no life test in the function).

Prevention: the layer reacts inside a fight. The two things that keep a 115-life hero out of a fight it cannot win are outside it (route guard floors by clvl and merc, `routeguard.go`) or missing (door rows). The route guard said `open` at 171 of 173 road deaths (sordeath, V there).

Change: fix the reach so the crowd portal can fire (one field, finding 2); give the merc rule the "no merc" case as a lower crowd size from data; add door rows only with earned evidence; wire the band table or delete it; one softcore rule for a failed cast.

## 4. Per-build data instead of literals

Today a profile can override two things: `drink` (life and mana line) and `safety` (crowdN, crowdPortalPct). Everything else in the ladder is a global knob or a Go literal, the same for a 115-life caster and a 244-life shield carrier.

| What | Where now | Proposed home |
|---|---|---|
| early portal line, chicken line | `combat.portalEarlyPct`, `combat.chickenPct` (global) | profile `safety` block, zero keeps the knob; per clvl band through the existing `bandhealth.json` once `BandedTuning` is wired |
| leave rule inputs (exposure, margin, smoothing) | `bot.portalCastMs`, `bot.portalWalkMs`, `bot.portalLifePct` (global) | profile `safety` block (a Teleport build walks differently from a walker) |
| melee reach for "adjacent" | `combat.crowdAdjacent` (8), comment 3, `combat.dangerMeleeReach` (3) | one field; later per monster from the tables |
| crowd radius, abandon distance and steps | `crowd.go:17` to 20 (Go constants, tagged U) | combat knobs or the profile block |
| elite multiplier | `castguard.go:12` (3) and `combat.dangerEliteMult` (150) | one value |
| portal tries, back-off | `fighter.go:584`, 674 | knobs |
| healing potion table | `potioneffect.go:17`, a Go literal copy of misc.txt | read from the data tables like every other row |
| class factor on potions | `potioneffect.go:22`, a Go map keyed by class | class traits table; an unknown class must be an error, today it silently has no rate |
| caster floors of the route guard | `routeguard.go:60` (`class.Caster()`), line 26 (three classes named) | rows per class in plan data, as the unmerged routedanger branch proposes |
| retreat allowed for the build | not a field; the guard comment forbids it for all | profile `safety` block |

A time-left rule (finding 1) needs fewer per-build numbers than percent lines do, because the hero's own loss rate already carries the build, the gear and the pack.

## 5. What to measure next

- M1, offline, no run: replay the ten logs. For each death take the life trail and report at which second a rule "time left under 6 s" would have fired and with how much life; and for the 716 early portal decisions, the time from decision to zone change. That gives the real exposure (R3) from data that already exists, if the portal cast duration in the death autopsy is enough (U).
- M2, offline: for fights with a life trail, observed loss per second against what `HitDamage` predicts for the hostiles in reach. This calibrates the one estimator of finding 2 before any flip.
- M3, earned pairs (needs the owner's long-run go): the leave rule of finding 1 on and off, Sorceress and Paladin, six seeds each. Metrics: deaths per 100 game minutes in the Monastery and Catacombs, portal decisions by life band, deaths during a cast, game minutes to Andariel, gold at each death.
- M4: one rate-limited line per decision that names the rung reached and the rule that refused each higher rung. portalgate did this for the early portal only. It belongs to review E; it is listed here because findings 3 and 5 were only found by reading the code against counts of zero.
- Not worth a run now: the Sorceress half of the dmgunits pairs as a flip test. With the unit fixed the guard still blocks at about 8x; the arm would measure a guard that is still closed.

## 6. Proposed cards (text only)

| Card | Lane | Owns | Acceptance |
|---|---|---|---|
| safereplay: offline replay of the night logs (M1, M2) | ops (docs) | `docs/probes/safereplay-<date>.md`, a script under `tools/` | table of time left at each line for every death; measured cast-to-zone time; predicted against observed loss per fight; no run |
| leavetime: leave on time left, not on life percent (finding 1) | bot | `internal/combat/safety.go`, `safety_test.go`, `safetyrule.go`, `fighter.go`, `classdata/profiles.json`, `internal/env/tuning_combat.go`, `data/darklaunch/<knob>.json` | pure rule with a fake clock; profile fields with today's values as defaults; test on the Sorceress and one other build; dark knob with enable criteria; result says "merged, not verified live" until the M3 pair |
| guardone: one damage estimator and one reach for every portal path (finding 2, reach part of 5) | bot | `internal/combat/castguard.go`, `danger.go`, `crowd.go`, `internal/resource/castguard.go`, tests, `internal/bot/earlyexit.go` | the guard reads `HitDamage`; chicken-line, burst, abandon and curse portals ask the same test with one stated waiver; a test shows the crowd portal reachable with 8 in the crowd and 2 in reach, for two builds; zero diff with the knob off |
| nopotion: retreat then cast when the portal is blocked and nothing is left to drink (finding 3) | bot | `internal/combat/safety.go`, `safety_test.go`, `crowd.go` | the potionless case returns the retreat-then-portal action; runner guard respected; two-build test; the escape-blocked line names the new outcome |
| potionrate: drink only when the potion covers the loss; emergency re-drink only for a higher tier (finding 4) | bot | `internal/combat/potioneffect.go`, `drinkrule.go`, tests, the data table reader | potion rows and class factor come from tables, an unknown class is an error; two-build test; depends on leavetime |
| softleave: one softcore rule after a failed cast; failed-step sweep asks the safety state first (finding 5, sordeath N2) | bot | `internal/combat/fight.go`, `fighter.go`, `internal/bot/failfight.go`, tests | softcore does not leave the game while a tome is in the pack unless the owner says so; no sweep under the leave line; needs the owner's word on the first point because it restates the 2026-12-14 rule |
| safetybands: wire `BandedTuning` and the profile `safety` fields, move the literals of section 4 to data | bot | `internal/combat/bandhealth.go`, `bandhealth.json`, `safetyrule.go`, `fighter.go`, `classdata/profiles.json` | default row changes nothing (golden test); a profile row changes one line for one build only; literals listed in section 4 have one home each |

Order: safereplay first (it costs no run and sizes the rest), then nopotion and softleave (small, local), then guardone, then leavetime with potionrate, then safetybands. guardone and leavetime both touch `safety.go`: one after the other, not in parallel.

## 7. Not checked

- No run of any kind; every expected effect is a judgment (U).
- The Paladin logs and the dmgunits run files were not read; the Paladin numbers are quoted from the two docs.
- Whether a cast under melee gets out: no log has one above the chicken line.
- The real cast and walk time (R3), and whether the dropped portal click (portalclick, merged after the pin) was part of the 47%.
- The split of the 342 leave-game decisions between "no hostile in the fight radius" and "portal back-off".
- The far-crowd rule and the kite rule were read but not counted.
- Deaths were matched to events by the last `zone entry` line, which can span a long visit; the per-visit flags are loose and are not used for any number above.
