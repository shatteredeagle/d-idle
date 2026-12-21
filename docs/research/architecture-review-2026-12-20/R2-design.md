# R2: the design and the staged migration plan for d2lod-bot

Round 2 of 3 of the architecture review (owner request 2026-12-20). Reviewer: Fable. Read-only: nothing committed, no game, no arms, no lane or window touched. Tree: `origin/main` at `0f75704e07`. Inputs: MANDATE, R1, E1 to E11, both 12-20 handoffs, AGENTS.md, the "Current truth" block, ADR 0044. ADR 0045 is not on `origin/main` (it sits on the unmerged `agent/lanesplit`), so it was not read (U).

Tags: V = I ran or read it in this round (file, command or saved record named). S = read in an evidence file, not re-checked. U = not checked, or my judgment. Units: bot.log timestamps are WALL; every rate below is per VIRTUAL hour ("vh", from the `minute` line's `age`).

New work of mine in this round (all V): (1) read the two scenario rows and the two build tables behind the early Sorceress kills; (2) re-cut E7's parsed rows (`e7_rows2.json`) by build, with healing and mana potions per vh, net gold per vh and per-attempt kill rate; (3) one streaming pass over four saved logs (two fire arms, RN6180, GS4) for safety decisions, reflex drinks and portal refusals per vh; (4) resolved the two knob counts in the code; (5) read the guard, the fight loop's survival step, the trip reason list and the two drink-threshold paths at the tip.

## 0. Bottom line

1. Round 1 named the wrong first cause. The Sorceress does not fail because of supply rules alone, and "supply spiral" does not explain who kills. What separates every winning group from every failing group, across both classes, is the REGIME the hero is in: 30 earned arms with a median purse of 400 gold or more killed Andariel 29 times; 31 earned arms with a median purse under 160 killed 4 times; no earned arm sits between 160 and 400 (V, section 1.1). The regime is set by damage taken per fight and by kill speed, which come from build data and combat execution. The supply rules decide what happens once a hero is in deficit, and there they lock the deficit in.
2. On the same pin and the same supply code, a Sorceress on the fire build (Fire Bolt, Warmth, Fire Ball) is solvent and kills at attempt 2 and 11; a Sorceress on the lightning start build (Charged Bolt, Nova) is broke and needs 19 to 84 attempts or never kills. The fire arms buy as many mana potions as the lightning arms. They buy a quarter of the healing potions, open a tenth of the safety portals and are refused a portal about sixty times less often (V, section 1.1). So for the Sorceress the first-order problem is execution of one build, the second-order problem is policy.
3. That demotes the claim that an architecture change will produce Sorceress kills. It does not remove the case for the structural work, which now rests on four things that are measured: a liveness failure in the survival layer that turned 2 of 4 killing arms RED (stalls of 6,542 and 7,764 virtual seconds); two askers for one survival decision (654 cross-emitter pairs inside one virtual second per arm, 13 percent double drinks in both classes); 20 callers of the town-trip seam with 43 percent of scroll trips returning less than the scroll cost; and 575 knobs against a capacity of a few lever decisions per week.
4. Direction: no rewrite, no arbiter flip. Build the two instruments first (a mechanism panel and a deeper equivalence pair). Then make each contested quantity have one owner, in small stages that are either provably neutral (byte-identical journal) or measured on the panel, never both in one stage, and each stage DELETES the path it replaces within seven days. In parallel, and outside the architecture stages, settle the Sorceress build question with one cheap probe, because that is where kills come from.
5. The plan stops itself. Section 7 lists seven gates; the two that matter most: if the deeper equivalence pair cannot be built in two weeks, the stages that touch survival and the boss do not start; and if any stage leaves its old path alive past seven days, no new stage starts.

## 1. R1 corrections

### 1.1 (a) The Paladin flip, the Sorceress recert arms, and the early Sorceress kills

What E7 shows and I accept (S, re-cut V):

- The Paladin result is not a class property. Ten earned Paladin arms on code before arm F killed once; 27 on arm F and later killed 27 times. Purse (63 against 879, disjoint), life at level 16 (217 against 250), income (2.1k against 4.7k sold per vh) and hours to level 16 (14.8 against 5.5) moved with the code. Back-offs (0 and 0) and scrolls (8.2 against 6.7 per vh) did not.
- Within the 21 Sorceress recert arms no supply metric predicts a kill; the three killers have MORE scrolls and back-offs. Group and kill are confounded, and the kills (attempts 19, 59, 84) look like draws from a per-attempt rate under 1 percent.

What the two early kills did differently (V). DMGSORC 3006 and 3007 ran the row `level.fresh-andariel-sorc-b`; the recert arms ran `level.fresh-andariel-sorc-b-recert`. I diffed the two rows in `tools/provingground/scenarios/levelfresh.json`: knobs, taps, driver, budget and asserts are identical. The only difference is `trigger.build`:

| | `sorc-b` (the early kills) | `sorc-b-recert` since 12-17 |
|---|---|---|
| Build table | `sololeveling_sorceress_leveling` | `sololeveling_sorceress_start` |
| Combat profile (`combat` key of the table) | `fire` | `lightning_nova` |
| Skills | Fire Bolt, Warmth, Frost line, Fire Ball | Charged Bolt, Static Field, Nova |
| Stat rows | Energy first (life 89 to 99 at level 16, mana about 100) | Vitality sooner (life 115, mana about 120) |
| What it is in SoloLeveling | their build AFTER the level 28 respec, used here from level 2 | their build BEFORE the respec: the faithful one |
| Arm knobs | none (row defaults) | four (`castGuardMode=0`, `brokeWaiveMin=30`, `deathPauseResumeMin=30`, `autoRetryNoCap=1`) |

The pin matters, so I used a same-pin control: the five GS arms ran the recert row on pin `2e7fd71c3`, the same pin as the three fire arms.

| Per virtual hour (V, `e7_rows2.json` and my log pass) | Fire build, pin 2e7fd71c3 (3 arms) | Lightning build, same pin (GS1 to GS5) | Lightning, all 21 earned recert arms | Paladin before arm F (10) | Paladin current (27) |
|---|---|---|---|---|---|
| Kills / arms | 2 / 3 | 0 / 5 (stopped early) | 3 / 21 | 1 / 10 | 27 / 27 |
| Kills per Andariel attempt | 2 / 16 = 12.5 percent | 0 / 19 | 3 / 818 = 0.4 percent | 1 / 173 = 0.6 percent | 27 / 40 = 67 percent |
| Median purse | 1,014 to 2,650 | 41 to 244 | 16 to 87 | 36 to 156 | 400 to 1,186 |
| Healing potions bought | 5.0 [1.8 to 7.9] | 23.7 [18.7 to 30.8] | 21.3 [11.8 to 34.7] | 21.2 [16.9 to 24.1] | 11.1 [4.7 to 25.5] |
| Mana potions bought | 20.7 [18.4 to 23.3] | 16.8 [11.6 to 24.1] | 11.4 [5.6 to 17.8] | 3.0 | 1.4 |
| Portal scrolls bought | 8.2 [6.8 to 9.8] | 17.3 [13.4 to 20.1] | 13.9 [8.4 to 19.9] | 8.2 | 6.7 |
| Sold minus spent in shops | +2,170 | +330 | +540 | +354 | +3,490 |
| Deaths | 0.43 [0.20 to 0.62] | 1.04 [0.73 to 1.37] | 1.15 | 0.64 | 0.30 |
| Guard reflex life drinks | 4.2 and 6.5 (3007, 3006) | 34.2 (GS4) | 25.1 (RN6180) | not parsed | not parsed |
| Safety town-portal decisions | 0.3 and 0.9 | 5.2 | 3.7 | | |
| Crowd-abandon decisions | 0.1 and 0.2 | 3.6 | 6.7 | | |
| "portal cast refused" lines | 0.1 and 0.2 | 7.1 | 12.4 | | |
| Fights | 211 and 195 | 166 | 184 | | |
| Game hours to level 16 | 20.7 to 25.6 | 10 to 15 | 16.6 mean | 14.8 | 5.5 |

Reading (V for the numbers, U for the causal words):

1. Same class, same pin, same supply code, same knobs except the arm baseline: the fire hero is in surplus and the lightning hero is in deficit. Healing potions, scrolls and deaths are disjoint between the 3 fire arms and the 5 same-pin lightning arms. Mana potions are not lower for fire; they are higher. So R1's "mana is the binding resource" is wrong as an explanation of the difference. Mana back-offs (36 against 85 per vh) are a lightning-profile signal, not the cause.
2. The difference is damage taken. The fire hero fights as often (about 200 fights per vh) and needs a fifth of the reflex drinks and a tenth of the safety exits. Fire Bolt and Fire Ball are cast from range; Nova is cast at arm's length and Charged Bolt from close. Whether that is inherent in the build or is our positioning for the `lightning_nova` profile is U; it is the most valuable open question about the Sorceress.
3. Every deficit group buys about 21 healing potions per vh (lightning Sorceress 21.3, old Paladin 21.2). Surplus groups buy 5 to 11. The purse is bimodal over all 61 earned arms: 31 arms under 160 gold median (4 kills), 30 arms at 400 or more (29 kills), none between. A two-regime system, not a continuum.
4. The fire build is slower to level 16 (21 to 26 game hours against 11 to 17) and has lower life, and still wins. So neither life at 16 nor levelling speed is the gate for the Sorceress. Solvency is.
5. Limits: n is 3 fire arms. The one that failed (3 attempts in 66.7 vh) is the `-dmgfix` treatment row (`bot.monDmgPct` 1); the two plain control rows both killed. A fourth and fifth fire arm (seed 3008, both rows) were stopped for host load before they produced a log (V `STOPPED.txt`: "not a result"); the fire arms ran with no arm knobs while every recert arm since 12-18 carries four, so the arm baseline is a second difference for the Nova, RG3 and RT groups. It is NOT a difference for GS1 to GS5: their `ARM.txt` reads `knobs none (defaults)` on the same pin (V), so the fire against GS contrast differs in the build table and the seed only. The fire arms are on an older pin than the Nova arms.

So, is "supply spiral" (H6) still my reading?

| Part of H6 | Verdict now | Evidence |
|---|---|---|
| The failing hero lives in a stable poverty state: trips at the cooldown edge, scroll cost about equal to payload | SURVIVES as a description of the deficit regime | E8: median payload 120 gold for a 100 gold scroll, 41 to 43 percent of scroll trips return less than a scroll, 51 to 55 percent start under 100 gold (S) |
| Our supply rules are the dominant cause of failure | DOES NOT SURVIVE | same rules, same pin: fire hero solvent (V); no supply metric predicts a kill within recert (S E7) |
| Mana is the binding resource | DOES NOT SURVIVE | fire buys 20.7 mana potions per vh and is solvent (V) |
| "Same architecture, opposite outcome" as a class contrast | DOES NOT SURVIVE as stated; survives as a code and data contrast | old Paladins fail on the same class (S E7) |
| No component owns "is this hero supplied and strong enough" | SURVIVES, and is sharper | the regime is visible in one number (purse) that no rule reads as a regime; the arbiter shadow flags it ("needs gold") in the minutes that hold 41 to 53 percent of deaths (S E9) |
| The rules convert a deficit into a trap | SURVIVES as the amplifier | mana trip with a 60 gold gate against SoloLeveling's 500 (S E10); 47 percent of portal casts are the hero's own safety (S E8) |

Restated H6: the dominant variable is the hero's power per unit of supply (damage taken and kill speed), set mostly by build data and by how the combat profile executes it. Above a threshold the economy is in surplus and almost any rule set works: that is the current Paladin and the fire Sorceress. Below it the supply rules do not degrade gracefully, they lock the hero in. Round 1 saw the trap and called it the cause.

What this implies for the plan: (i) the cheapest route to Sorceress kills is a build and profile decision plus the positioning question, not a refactor; (ii) supply-rule alignment (the mana trip gate, the pack buffer) is worth doing but should be judged by "does a deficit hero recover", not by kills; (iii) the panel's job is to say which regime an arm is in, early.

### 1.2 (b) E10: the supply sheet

Accepted in full (S, with my code reads V):

- The drink threshold has two sources for one quantity. The profile row (75 life, 65 mana) is applied only in `Fighter.tune()` (`internal/combat/fighter.go:216`); the guard inherits it because it calls `r.d.Fighter.Safety(snap)` (`internal/bot/loop.go:1262`, V). The Runner-side resource decisions (rest, heal hold, kit, poverty, invariants, autopsy) read the knob 55 and 25 through `resource.FromEnv(*r.e.Tune)` (I count 12 call sites in `internal/bot`, V grep). R1's "ours 55" was half true. The Paladin has no row and runs 55 and 25 everywhere against SoloLeveling's 75 and 55, and wins anyway.
- R1's belt column point was wrong for the Andariel window: columns match SoloLeveling to level 30. The missing piece is the pack buffer (6 mana and 2 healing spare potions; our Sorceress class row has none).
- The mana TRIP rule is the largest policy difference: ours fires under 2 mana potions with a 60 gold gate (`internal/town/chores.go:99-108`, V read), SoloLeveling's at zero mana in the belt AND more than 500 gold AND a tome. The healing trip received that gate on 12-17; the mana trip did not.
- My addition: the fire arms run the same mana trip rule and are solvent, so this rule is an amplifier in deficit, not a cause of deficit. It still should be aligned (owner rule), judged on a deficit hero.

### 1.3 (c) E11: knob count and d2d

- The plan uses 575. `docs/knobs.md` has 575 knob rows between the knobdump markers (V `grep -cE`), generated from `env.Knobs()`, which concatenates 18 group functions (V `internal/env/tuning.go:76`). E11's 276 counts only one declaration style (`{Key: "..."}` literals, V 276); older groups declare knobs differently. E11's weekly table (adds, flips, dark rows) is valid for that subset only. Growth as R1 gave it (342 on 11-10, 458 on 12-01, 575 now) stands. The census in section 5 counts with knobdump.
- d2d is about 1.1 times d2bot in instantaneous samples, not 1.9. The 1.9 was a lifetime average over processes that live 3 to 70 seconds; one fresh d2d per game is the likely reason (S, U). R1's H2 verdict gets stronger: the read pattern cannot be worth a third of arm CPU. What is new and open is a per-game process start cost, which nobody has measured. Probe in section 10.

### 1.4 (d) Results since round 1

| Group (pin) | Arms with a kill / started | First-kill attempt | Label |
|---|---|---|---|
| Controls (58da71a73) | 0 / 3 | none | RED |
| Nova, `castGuardMode=0` (169d67da8) | 2 / 7 | 19, 59 | RN6180 GREEN; RN6181 RED by stall |
| RG3, `castGuardMode=3` (169d67da8) | 1 / 3 | 84 | RG3-6198 RED by the same stall |
| RT, all fixes (fb48b7cfa6) | 1 / 3 | 23 | RT6187, results pending |
| Fire build (2e7fd71c3), for comparison | 2 / 3 | 2, 11 | both GREEN |

- Four lightning kills now, all late. Per attempt the lightning Sorceress is still at about 0.4 percent on earned recert arms (V) and a few percent at best on the newest groups (1 of 23 on RT6187). No group on the lightning build is near the fire build's 12.5 percent, and that figure itself rests on 16 attempts.
- The stall is the most important new structural fact. Two of the first three killing arms were labelled RED because the hero stood "Going to town (crowd abandon)" for 6,542 and 7,764 virtual seconds. The sequence (S lane-bot, consistent with E9 episodes A and B which I read): a crowd-abandon verdict; the portal cast refused by an estimate about 30 times the observed damage (316 expected against 10 seen), even in `castGuardMode=3`; the potion rule declining "because chose crowd-abandon first"; no progress; the 240 second stuck watchdog not ending it. Root cause is open (lane-bot: an action that ignores cancellation, U).
- I read the guard to see why a watchdog could miss this (V `internal/bot/loop.go:1196-1284`): under the lockstep clock the guard runs on the acting goroutine after a step, and once it has cancelled an action it only calls `forceIfLate`. The step-level watchdogs (`stuckCheck` and the rest of the 20 pre-action gates) run between actions. An action that does not return is therefore outside every watchdog except the hard force. That is a design property, not only a bug: liveness of the hero depends on every blocking call honouring one context.
- This failure is not a missing rule. It is three correct-looking rules (leave on a crowd, do not cast into damage, do not drink when leaving) that together have no executable action, plus a scheduler with no rung below them. It is the clearest evidence so far for one owner of the survival decision.

### 1.5 Corrected honest state, in five lines

1. Bloat is real in three kinds (code breadth, 575 levers, process volume) and is not why the Sorceress fails; R1 stands.
2. Heroes are in one of two regimes, readable from the purse; build data and combat execution choose the regime; the supply rules trap a deficit hero. R1's "supply spiral as cause" is withdrawn.
3. The Sorceress on the fire build is in surplus on old code with 2 kills in 3 arms; on the SoloLeveling-faithful lightning build she is in deficit on every pin, with 4 late kills in 16 arms started since Nova.
4. The structure has a measured liveness defect in survival (stalls turning kills RED), two askers per survival decision, 20 callers of the trip seam, and three unfinished consolidations; none of these needs a rewrite to fix.
5. The project can now tell a surplus arm from a deficit arm with 2 to 3 arms per side in about one wall hour; it still cannot prove a refactor of survival, trips or the boss runner neutral past level 4.

## 2. The cruxes, decided

Each crux: the decision, the evidence, how sure I am, and what would change it.

### Crux 1. Sorceress: policy or execution?

Decision: execution first (build data and the lightning profile's damage intake), policy second (the deficit trap). Treat them as two tracks. Neither is an architecture stage.

Evidence: section 1.1 (same pin, build is the only difference: purse 1,014 to 2,650 against 41 to 244; safety exits about ten times fewer). On the policy side E8 (S): casts by cause on RN6180 are resupply 29 percent, the hero's own safety 47 percent (safety portal 29, retry after a cancelled cast 10, crowd 6, others 2), no-cause quest and goal trips 21 percent. Nearly half the scroll spend is a consequence of taking damage. Removing all resupply waste would cut scrolls by under a third; removing the damage removes the safety half AND most of the healing purchases.

What follows:
- Track D1 (data, lane-bot, allowed under the freeze as a measured-failure fix): decide the Sorceress Act 1 build. The owner's rule is "follow SoloLeveling unless proven bad"; the lightning start is the faithful one and it is the one in deficit. The fire result is on an old pin with n = 3, so it is not yet "proven". Probe P1 in section 10 settles it with three arms.
- Track D2 (execution): find out why the lightning profile takes five times the reflex drinks per vh. Candidates: Nova's cast distance against melee packs, Charged Bolt's range, the back-off rule walking the hero into contact (85 to 185 back-offs per vh), a dead mercenary. Probe P2.
- Track D3 (policy by data): the SoloLeveling mana trip gate, the pack buffer, one drink line per class. Judged on a deficit hero by "does the purse leave the under-160 mode", not by kills.

Confidence: medium-high that the build decides the regime (disjoint on three metrics, clean same-pin control, but n = 3 against 5). Low on why. I would change my mind if three fire arms on the current tip land in deficit.

### Crux 2. One survival owner, or the guard plus the fight loop?

Decision: one decider and one executor. The decider is the existing pure function behind `Fighter.Safety` (`decideBase` in `internal/combat/safety.go`); the guard is its only caller that may act; the fight loop keeps its tick but asks the same per-snapshot verdict instead of deciding again; the boss runner stops being an emitter and hands its stage lines to the decider as inputs.

Evidence (S E9, code V): the guard already executes 87 to 89 percent of life potions (73 percent for the Paladin). Both ask in about 30 percent of safety fights; 654 and 617 cross-emitter pairs inside one virtual second; 13 percent of life potions follow another within one virtual second in all three arms, the Paladin included, and about 60 percent of the sub-0.1 s pairs logged the same life reading (two readers of one stale snapshot). About 151 drink-against-leave disagreements per Sorceress arm. The boss runner's stage retreat fired at 19 percent for a 40 percent line and at 4 percent for a 60 percent line: a ladder that only looks when its own loop gets a turn is late by construction. And the stall of section 1.4 is the same family.

Why not "keep both, tune the timers": the de-duplication is already by timers (`drinkTooSoon` 1000 ms, `safetyDue` 800 ms, `safetyBusy`) and it leaves 13 percent doubles. SoloLeveling has two threads and one owner (the attack code never drinks). The requirement that made a guard necessary here (the hero never waits, actions are cancellable) is met by one owner.

What must be preserved: reaction latency (the guard polls every 50 ms of virtual time and reacts after `bot.reactionMs`), the reflex lane that drinks without cancelling the action (owner decision 2026-11-25), `noTP` constraints, hardcore mode rows.

Confidence: high on one decider and executor; medium on folding the boss ladder in without a deep equivalence pair (gate G2).

### Crux 3. Arbiter or layered vetoes?

Decision: neither as they stand. Do not switch `bot.arbiterControl` on. Stop treating the arbiter as the future controller. Keep its one good idea, a single pure function from facts to intent with a reason, and get there by turning the existing goal chain into an explicit ordered table that the guard's trip and re-plan causes read too. Remove the shadow from the tick once two facts are extracted from it (below). This amends ADR 0020 and needs the owner.

Evidence: the shadow agrees with the chain on 36 to 37 percent of Sorceress decisions and 91 percent of the Paladin's; quest family 0 percent in every arm; it has no survival verdict of its own (S E9). So it is a different POLICY (farm gold before the quest when poor), not a restructuring of the same policy, and switching it on is a behaviour experiment with no equivalence story. Its exit rule (owner, 2026-11-25) is "by outcome on replay and incident scenarios"; no such outcome instrument was built in 25 days, the dark row's review date passed on 12-17, and it costs a shadow evaluation on every tick.

What to keep from it: (i) its disagreement is informative. "Needs gold" minutes are 22 to 24 percent of time and hold 41 to 53 percent of deaths. That is the regime detector of section 1.1 seen from inside the bot. One rule, "when in deficit, farm gold in a safe area before a quest step", matches SoloLeveling's Countess-when-poor and can be tested as ONE arm with existing recovery knobs. (ii) Its replay golden is the only recorded-log replay in the repo; the harness moves to the decision-trace golden of stage M0.

Confidence: high that flipping it is wrong now; medium that the table form is worth the work (it is stage S7, late, and droppable).

### Crux 4. Delete or freeze levers?

Decision: freeze now, delete by a five-pass census, and move what remains tunable into one per-class sheet. Method and first list are in section 5. A knob is load-bearing only if it passes a test that can be run: its guarded branch executes in an earned Act 1 run of either class at a meaningful rate, AND its value differs from "off" in the measured configuration, AND either SoloLeveling has a counterpart or a panel reading exists.

Evidence: 575 knobs, 376 with no evidence trail, 42 with a SoloLeveling basis, 96 default 0, 28 "default-on" rows that are graduated switches still registered, 22 `by_design` rows outside the dark cap (S E3). Capacity is a few lever decisions per week (R1 H3).

Confidence: high on freeze and on the passes that delete dead, graduated and duplicate knobs. The 30 to 50 estimate for the tunable sheet is still U until the coverage census.

### Crux 5. The unit of evidence

Decision: three tiers, each with its own question, never substituted for one another.

| Tier | Question | Instrument | Cost | Power |
|---|---|---|---|---|
| A. Equivalence | did this change alter any decision | `d2ddet` journal pair (shallow now, deep after M0) plus a decision-trace golden on the touched layer | about 1 worker-host hour | exact, inside its coverage |
| B. Mechanism | which regime is the hero in; did a rate move | the panel (section 6), read at level 16 and at 20 vh | 2 to 3 arms per side for a regime change, about 11 for a 30 percent shift | validated on 37 Paladin arms (old against current) and on fire against lightning |
| C. Outcome | does it kill Andariel | earned arms, per-attempt kill rate with a Wilson interval, and lowest boss life per attempt as a continuous outcome | days | arm-level kill rate needs about 349 arms per side for 10 points (S E6); per-attempt boss damage is powered at 20 to 90 attempts per arm |

Honest limit: the panel does not predict which deficit arm gets a lucky kill (E7). It predicts regime, and regime predicts kills at 29 of 30 against 4 of 31. That is what it is for.

### Crux 6. Which configuration is "the bot"?

Decision: the MEASURED-RUN configuration is the reference, and the shipped default is moved onto it. Concretely: code defaults, plus the scenario row's own knobs, plus nothing else. The arm baseline (`route.brokeWaiveMin=30`, `bot.deathPauseResumeMin=30`, `quests.autoRetryNoCap=1`, and `castGuardMode`) either becomes the code default or is dropped from the arms; the app preset may differ only on a declared list of player-agency keys (points, gear, merc decisions), which a lab run replaces with the stand-in the agency contract already names.

Evidence: three of the four arm-baseline knobs differ from the shipped default in every Nova, RG3 and RT arm (V `ARM.txt`); the fire arms and the GS arms ran with none. `tools/provingground/knobs3way.sh` exists (V `ls`), so the three-way difference can be a check rather than a document.

What the migration must preserve: ASSUMPTION for the owner: a neutral stage preserves the measured-run configuration's journal. The app preset's player-agency keys are preserved by unit tests of the precedence ladder, which exist.

Confidence: high that one reference is needed before stage S2; the choice between "promote the arm knobs" and "drop them" is the owner's (section 11).

### Crux 7. The safety net: cheapest proof per stage

Decision: a stage is typed N (neutral) or B (behaviour). N stages merge on Tier A only. B stages merge on Tier B with a pre-registered metric, direction and threshold. A stage is never both; a consolidation is split into "N: route everything through the new owner with today's values" and "B: change the values".

Tier A today (S E6): six full-bot runs byte-identical for about 383k journal records on one seed, levels 1 to 4, no deaths, no boss, red only at the final tick from a known race (`ToTown > Hand.Wait` at freeze). Not a gate; the repo `pair.sh` is behind the private copy.

The blind spot past level 4 is closed by a setup-written start, which the rules already allow for this purpose: a hero from the declared gate profile is mechanics evidence only (AGENTS.md, provenance rule), and equivalence is a mechanics question. A pair on a level 16 to 18 hero standing at the Catacombs waypoint, 15,000 to 30,000 ticks, exercises fights, reflex drinks, safety portals, trips, deaths and the boss runner. The lockstep fork gives identical monsters for an identical command stream, so two builds either match byte for byte or the first differing record names the changed decision. This "deep pair" does not exist; building it is the core of M0 and the precondition of S4 and S5.

Second instrument, cheap and offline: the decision-trace golden. Once every decider reads one per-snapshot `Frame` (section 3), recording `(frame facts, verdict)` for a run and replaying the facts through a candidate build is a pure-function test in `go test`. E6 noted the journal lacks the facts a decision read; the Frame is exactly that record.

Confidence: high on the typing rule; medium that the deep pair is deterministic at the first try (deaths and link waits are the untested paths; stretch 5 took five rounds).

### Crux 8. The Paladin as regression control

Decision: every B stage runs four Paladin arms on the recert row (about 7 vh each, about 30 to 40 wall minutes, in parallel) and must stay inside the current-code envelope from 27 earned arms (S E7): kills 4 of 4; hours to level 16 at most 7.5 in at least three (mean 5.48, sd 0.99); median purse at least 520 in at least three (mean 879, sd 180); life at 16 equal to 250. Deaths per vh is reported, not gated: its spread (0.30, sd 0.17) is too wide for four arms. The ten old-code Paladins are the panel's negative control: the panel must keep classifying them as deficit, or the panel is broken.

The Paladin is also the positive control for stage S4: it shows the same 13 percent double drinks, so the stage must move that number on the Paladin too.

## 3. Target architecture, stated as changes to what exists

Principle: one owner per contested quantity, one snapshot per step, and a ladder under every decision so that some action is always executable. No new framework. Five existing things are promoted to owners and their rivals are deleted.

### 3.1 The Frame: one snapshot per step with shared derived state

Change: `Runner.pollWith` (`internal/bot/observe.go:216`) already produces the snapshot the guard uses and caches it. It gains one immutable value per snapshot, the Frame: the snapshot, a monotonic id, the virtual time, and the derived facts every decider recomputes today: life and mana percent, belt and pack potion counts by kind, purse and stash gold, town portal stock and "can a portal open here" (one answer replacing the six of E2), hostiles near and adjacent, observed damage per second over the last few seconds, in-town, area, mercenary alive. It lives in a small package that `combat`, `town`, `boss` and `bot` can all import.

Why it is the keystone: (i) dedupe by frame id ends the same-reading double actions (about 60 percent of the sub-0.1 s double drinks); (ii) `(Frame facts, verdict)` is the record the decision-trace golden needs; (iii) it replaces the 12 local per-snapshot memos that the CPU work added (S E5) and takes reads per step from about 1.4 toward 1; (iv) every log line of a decision can carry `frame` and `emitter`, which is what E8 and E9 had to reconstruct by time proximity.

State: the Frame is immutable. The three mutable stores stay for now; each owner below takes its fields out of `Runner`, `loopState` and `observer` into its own struct when its stage lands (S8 finishes the split).

### 3.2 Decision ownership

| Decision | Owner after migration | What exists today | What is deleted or demoted |
|---|---|---|---|
| Survival: drink, rejuvenate, leave by portal, leave the game, step away | One decider (`decideBase`, `internal/combat/safety.go`) evaluated once per Frame; one executor behind the guard; a ladder: if the chosen action is refused or unavailable, the decider is asked again in the same Frame with that action masked, down to a rung that can always run | guard goroutine, fight loop step 1, boss runner ladder; about 14 rewrite points; timers for de-duplication | the fight loop's own `safetyFor` then `Act` block (`internal/combat/fight.go:303-337`) becomes a read of the Frame's verdict; the boss runner's `stageRetreat` becomes an input line; "chose X first, not drinking" disappears because the mask does it |
| Hero lines (drink, rejuvenate, mana, town, chicken, stage lines) | One `Lines` value resolved once at character load from class, build profile and mode; every consumer reads it | knob 55 and 25 through `resource.FromEnv` (12 Runner call sites); profile row 75 and 65 through `Fighter.tune()`; boss lines; 25 or more life lines in 6 layers | the second path to each number; the knob text that explains why 55 cannot be raised |
| Supply and trips: when to go to town, and whether it is worth it | One trip gateway: every caller submits a request with a cause; the gateway applies one admission rule (cause class, purse, expected payload, cooldown) and writes one journal line | 20 callers of `Town.ToTown`; 15 sites that build `l.trip`; `tripReasons` with 11 reasons each with its own gate; two filter stacks (`tripState`, `needChores`); 25 percent of trips never logged as a trip | direct `ToTown` calls; the second filter stack; per-reason gold gates replaced by the gateway rule |
| Threat: expected damage for "may I cast a portal", "is this a crowd" | One estimate in the Frame, based on observed damage, with the static estimate only as a prior before any hit is seen | 4 live and 2 dark estimators; the live default over-predicts by 30 to 600 times (S E2, handoff) | `castGuardMode` 0, 2, 3 as a mode switch; `dangerScore`, `leaveTime` as parallel estimators |
| Area admission: may the hero enter | `internal/admit` rows only | 8 to 9 judges and about 14 picker filters, older judges in front of `admit` | the older judges; the five places that hold the Andariel start level collapse to the act gate row |
| Boss run | `internal/boss` keeps staging, pull and phases. It no longer decides survival: it publishes stage lines and "boss nearly dead" to the survival decider | own ladder with own lines; "nearly dead" defined twice (10 and 25) | the second ladder |
| Intent: what to do next | The goal chain, rewritten as one ordered table of (condition, intent, reason) evaluated by one pure function; the guard's trip-due and re-plan causes read the same table | `runGoal` chain of about 40 hooks, `step()` with about 20 gates, guard with 13 cancel sites; arbiter shadow | the arbiter shadow in the tick; hooks that only exist to restate a gate |
| Quest board | unchanged owner (`internal/questboard`), the best-pinned layer (S E6). It consumes intent and admission, it does not define floors | about 13 sources of a level floor | floors outside `admit` |

### 3.3 Interfaces between the owners

- Survival reads Frame and Lines, returns a verdict with a reason and the masked alternatives. It never creates a trip. A leave verdict becomes a trip REQUEST with cause `safety`.
- The trip gateway reads Frame and Lines, returns go, hold or refuse with a reason. Cause `safety` and `death` bypass the worth test; resupply causes do not.
- The boss runner and the quest board are callers: they submit trip requests and publish lines; they never call `ToTown` or drink.
- Every emitted action carries `frame`, `owner` and `cause` in the journal. One line per decision, complete by construction.

### 3.4 What deliberately does not change

The engine and lockstep, the journal and `d2why`, the earned label and ledger, lanes and the queue, builds as data, the quest board, the reflex lane, the product layer. `internal/bot` stays one package until S8; splitting it earlier would only move the coupling.

## 4. Staged migration

Type N = neutral (Tier A proof). Type B = behaviour (Tier B gate plus the Paladin control). Sizes are cards of the usual size (about 400 lines of Go plus tests). Every stage: the old path is deleted in the stage's last card; a temporary switch may exist for at most seven days and is never a `by_design` row.

| # | Stage | Type | What it does | Lane | Cards | Depends on | Unblocks |
|---|---|---|---|---|---|---|---|
| M0 | Instruments | tools | panel as a standing tool; cause, owner and frame fields on trip and safety lines; coverage arms; `d2ddet` pair in the repo and green at run end; the deep pair | ops, lab, bot | 7 | none | everything |
| S1 | Leave verdicts always land | B | survival ladder with fallthrough; cancellation audit; the stall invariant | bot (api for the dump route) | 4 | M0 fields only | honest labels on killing arms; S4 |
| S2 | Frame and Lines | N | one Frame per snapshot; one Lines resolver returning today's values under purpose names; consumers converted; local memos deleted | bot (core rides along) | 5 | M0 pair | S3, S4, S5, the golden |
| S3 | Trip gateway | N then B | N: all 20 callers through one gateway with a cause, one journal line. B: one admission rule (SoloLeveling mana gate, payload test), per-reason gold gates deleted | bot | 5 | S2 | supply policy as data; scroll accounting |
| S4 | One survival decider | B (small) | frame-id dedupe; fight loop reads the verdict; boss stage lines become inputs | bot | 4 | S2, deep pair, S1 | S5, boss work |
| S5 | One threat estimate | B | observed-damage estimate in the Frame; portal guard and crowd rules read it; `castGuardMode` retired | bot | 3 | S4 | fewer refused portals; lever deletions |
| S6 | One admission | N then B | older judges deleted behind `admit`; Andariel gate in one row | bot | 4 | S2 | route and campaign lever deletions |
| S7 | Intent table | N | chain as a table; arbiter shadow out of the tick | bot | 5 | S3, S6, owner decision on ADR 0020 | S8 |
| S8 | Runner state split | N | fields move to their owners; `goal.go`, `loop.go` shrink | bot | 6 | S7 | package split later, if wanted |
| L | Lever census and prune | N mostly | section 5; runs beside every stage | ops, bot | 6 to 8 | M0 coverage | |
| D | Sorceress data track | B | build decision, positioning, mana trip gate, pack buffer | bot, lab | 3 to 5 | panel | G1 |

About 50 cards. At two architecture cards in flight (the hot-file rule limits `goal.go` to one integrator a day) that is five to seven weeks of calendar time, with M0 to S3 in the first three.

Order by value and risk: M0 is free of behaviour risk and everything needs it. S1 fixes the only structural failure that is measured in earned results today. S2 is neutral and makes the remaining stages provable. S3's neutral half pays at once in observability. S4 and S5 carry the real behaviour risk and wait for the deep pair. S6 to S8 are the long tail and can be dropped without loss of the earlier gains.

### 4.1 Stage M0, to card level

| Card | Lane | Owns (paths) | Acceptance | Proof |
|---|---|---|---|---|
| `panel1`: mechanism panel as a tool | ops | `tools/provingground/rowmetrics.py` and its test | one command over a run or night folder prints the section 6 metrics per arm in virtual time, reads `.zst` by stream, and prints the regime (surplus, deficit, unclear); reproduces E7 for RN6180, 6140, DMGSORC 3007 within 1 percent | golden test on the existing `testdata/rowmetrics` row plus three recorded summaries |
| `causefields`: owner, cause, frame on every safety and trip line | bot | `internal/bot/loop.go` (hot: one integrator), `internal/combat/fighter.go`, `cmd/d2bot/d2dwire.go`, `internal/town/trip.go` | every `safety decision`, `combat potion`, trip decision and portal cast line carries `emitter` and `cause`; no decision changes | `d2ddet` pair identical with the new tokens masked; unit test per emitter |
| `detpair`: the pair in the repo, green at the end | ops (bot rides along for the freeze fix) | `tools/d2ddet/pair.sh`, the `Hand.Wait` abort at freeze in `internal/town` | repo `pair.sh` has the switches of the private copy; six runs on seed 23 identical to the LAST tick; exit code 0 | the stretch-5 record repeated on main |
| `deeppair`: a deterministic start at level 16 to 18 | lab (scenario row), ops (script) | a new row under `tools/provingground/scenarios/`, `tools/d2ddet/deep.sh` | a declared gate-profile Sorceress and Paladin at the Catacombs waypoint; 20,000 ticks; the trace contains at least one reflex drink, one safety portal, one resupply trip, one death and one boss stage; two runs of the same build identical; labelled mechanics-only, never progress evidence | two same-build pairs per class identical; one deliberate one-line change detected |
| `covarm`: coverage-instrumented arms | lab | arm launcher outside the repo; a short doc of the method | one Sorceress lightning, one Sorceress fire, one Paladin arm to level 16 on a `-cover -covermode=atomic` binary with `GOCOVERDIR`; block counts for `internal/{bot,combat,town,resource,boss,admit}` | one `d2ddet` pair instrumented against plain: identical, or the difference is reported |
| `knobhits`: knob read census | ops | `tools/knobdump` (a new mode) | joins the coverage counts to knob readers: per knob, blocks guarded, hits per vh per class | table checked by hand for 10 knobs |
| `cfg3way`: one reference configuration | ops | `tools/provingground/knobs3way.sh`, a check in `tools/ci` | prints code default against app preset against arm baseline; fails when they differ outside the declared player-agency list | run on main: lists today's differences |

Measured gate for M0: the panel classifies all 61 earned arms into the regimes of section 1.1 with no arm unclear; the deep pair is identical twice per class. Rollback: none needed (tools and log fields). Size: 7 cards, about one week with three workers.

### 4.2 Stage S1, to card level: leave verdicts always land

Scope: the survival ladder has a guaranteed bottom, and an action that does not answer a cancel is seen and ended.

| Card | Owns | Change | Acceptance |
|---|---|---|---|
| `leavefall` | `internal/combat/safety.go`, `internal/combat/fighter.go`, tests | `decideBase` takes a mask of actions that were refused or unavailable in this Frame window; when the portal guard refuses or no scroll exists, the decider is asked again with the leave action masked and returns the next rung (drink if the belt has one, else keep fighting or step away, else leave the game at the chicken line). The rule "not drinking because chose crowd-abandon first" is removed | rig test of the RG3-6198 state (14 hostiles, life 64 to 70 percent, belt 0 healing and 2 mana, portal refused): the hero acts within 5 virtual seconds and never repeats one verdict more than twice; written against the Sorceress and the Paladin |
| `cancelaudit` | `internal/bot/loop.go` (hot), `internal/town/trip.go`, `cmd/d2bot/d2dwire.go` | every blocking wait inside an action selects on the action's context; a test rig with a `ToTown` that ignores cancellation (lane-bot's pass 2) proves the guard escalates: cancel, then force after `bot.reflexDeadlineMs`, then end the action at a hard limit | the rig stall ends inside 60 virtual seconds; a static check lists waits without a context and the list is empty or justified |
| `stallinv` | `internal/bot/invariants.go` | invariant: an action outlives its cancel by more than 30 virtual seconds, or one safety verdict repeats 3 times with no executed action: journal `stall` with owner and cause | fires in the rig; appears in the panel as a count |
| `pprofdump` (already briefed by lane-lab) | api: `internal/watch/pprofapi.go` | goroutine, heap and allocs routes behind the same gate | a stalled arm yields a goroutine dump |

Type B. Gate: on six Sorceress lightning arms run to 40 vh, zero `mode-no-exit` stalls (today 2 of the first 3 killing arms), undelivered leave verdicts (verdict with no executed action inside 5 virtual seconds) down by at least 80 percent from the RN6180 baseline, deaths per vh not above the Nova group's 0.86 plus one sd (1.13). Paladin control per crux 8. Rollback: revert `leavefall`; the audit and the invariant stay. Size 4 cards. Unblocks: every later kill is labelled by what happened, and S4 has a ladder to plug into.

### 4.3 Stage S2, to card level: Frame and Lines

| Card | Owns | Change | Acceptance and proof |
|---|---|---|---|
| `frame1` | a new small package (core rides along in the card's `owns:`), `internal/bot/observe.go` | the Frame type and its build inside `pollWith`; the guard reads it; nothing else changes | deep and shallow pair identical; allocation per step not above today's |
| `lines1` | `internal/combat/drinkrule.go`, `internal/resource/tuning.go`, new resolver | one `Lines` value resolved at character load; fields named by purpose (`FightDrinkLife`, `RestHealLife`, `FightDrinkMana`, `RestMana`, `Chicken`, `PortalEarly`, stage lines); each returns exactly what its consumers read today (75 and 55 for the lightning Sorceress, 55 and 55 for the Paladin) | golden table: 31 profiles by 2 modes, old path against new, equal; unknown class or profile is an error, never a Sorceress fallback |
| `lines2` | the 12 `resource.FromEnv` call sites in `internal/bot`, `Fighter.tune()`, `invariants.go:582`, `autopsy.go:246` | consumers read `Lines`; the two old paths are deleted | both pairs identical; grep shows one reader path |
| `frame2` | `internal/combat`, `internal/town`, `internal/boss` readers | belt counts, portal availability, hostiles and gold come from the Frame; the 12 local memos are deleted | both pairs identical; `Source.Read` share of CPU not above today's 18 to 22 percent |
| `tracegold` | `internal/bot` testdata (the first), a recorder | record `(Frame facts, survival verdict, trip verdict)` on the deep pair; replay through the build in `go test` | a golden per class; a deliberate threshold change fails it |

Type N. Gate: Tier A only, on both pairs. The stage makes the 75 against 55 duality visible by name and does NOT resolve it: resolving it (one drink line per class, SoloLeveling's 75 and 65 for the Sorceress, 75 and 55 for the Paladin) is a one-line B card of track D afterwards, gated on the panel. Rollback: per card, each is a pure revert. Size 5 cards. Unblocks S3 to S6 and gives `internal/bot` its first decision golden.

### 4.4 Stages S3 to S8 in brief

- S3 Trip gateway. N half: the 13 `ToTown` call sites in `internal/bot`, 3 in `internal/boss`, 2 in `quest` and `task`, 1 in `cmd/d2bot/bossstage.go` (S E8) submit a request with a cause; one journal line per trip. Proof: both pairs. B half: resupply causes pass one rule, SoloLeveling's (no healing or no mana potion in the belt, purse above 500, a tome, level above 2), plus a payload test (expected purchase at least twice the scroll cost unless the cause is safety, death or a full pack). Gate on six deficit arms: scroll trips with payload under 100 gold from 43 percent to under 15; scrolls per vh down at least 25 percent; purse median not lower; deaths per vh not higher than baseline plus one sd. Per-reason gates (`tripMinGold`, `tripBeltColumnPct`, `tripMinMPPotions`, `futileMinutes` and the rest) are deleted in the last card. Also resolves the 190 to 270 unaccounted scrolls per arm, since every cast then has a cause.
- S4 One survival decider. Frame-id dedupe at the executor; the fight loop reads the Frame's verdict; boss stage lines are inputs. Gate: life potions inside one virtual second of another from 13 percent to under 3 in both classes; cross-emitter pairs from about 650 per arm to 0 by construction; stage retreat fires within 5 points of its line; healing potions per vh not higher. Needs the deep pair to show nothing else moved.
- S5 One threat estimate. Gate: "portal cast refused" from 7 to 12 per vh to under 2 on lightning arms; deaths during a portal cast not higher (today 16 and 23 per arm); `castGuardMode`, `dangerScore` and `leaveTime` deleted.
- S6 One admission. N: older judges that agree with `admit` rows on every recorded Frame are deleted. B: the ones that disagree are listed and decided one by one on the panel (hold:not_ready fired 7,355 times in RN6180; nobody has measured whether it is right).
- S7 Intent table. Proof: the trace golden extended to intent; both pairs. The arbiter packages leave the tick; the replay harness stays as a test.
- S8 Runner state split. Mechanical; both pairs.

Why this ends differently from the three consolidations that stalled (R1 section 1.5): each of those was a new mechanism with new behaviour, switched by a default-0 knob, with no instrument to say "equal or better". Here the instrument is built first; a stage is neutral or measured, not both; nothing is a new mechanism (the owners are code that already runs); and deletion is part of the stage, enforced by gate G3.

## 5. Lever plan

### 5.1 Freeze rules, from today

1. Net zero: a card that adds a knob deletes one in the same family, counted by knobdump.
2. No new default-0 knob for play behaviour. The one exception is a stage switch: review date at most seven days out, never `by_design`, deleted by the stage's last card.
3. A number that SoloLeveling also has goes in the per-class sheet (data), with their value and file line beside ours. It is not a knob.
4. A fix for a measured failure names the panel metric it moves and the reading before.
5. The dark cap of 5 counts `dark`, `enabled` and `by_design` play rows together. Today that is 35 against a cap of 5 (S E3); the census below is how it comes down, not a new status.

### 5.2 The pruning method (five passes, each a card or two)

| Pass | Rule | Proof before deletion | First candidates (S E3 unless marked) |
|---|---|---|---|
| P1 Dead | no reader, or reader unreachable | compile plus the shallow pair | the 5 unread knobs; `combat.BandedTuning` (no non-test caller); `combat.crowdAbandonQuestN` (unread); `resource.brAttempts`, `brLevelGap`; the 14 retired stub files folded into the one `RetiredKnobs` map |
| P2 Graduated | default is "on", no preset, arm, mode row or handicap profile ever sets it off | both pairs (inlining a constant is neutral) | the 28 `default-on` rows; then switches whose default is 1, such as `town.tomeFirst`, `town.potionsFirst`, `merc.enabled`, `combat.kiteEnabled`, `resource.recoveryOn` (candidates only: U until the "never set off" check runs over presets, mode rows and handicap profiles) |
| P3 Duplicate | two holders of one quantity | the Lines golden, both pairs | drink lines (2 paths); Andariel start level (5 places: `boss_levels.go`, `actgates.json`, `quests.andarielGateLevel`, `boss.andarielMinLevel*`, admission `kitFloor`); "boss nearly dead" (10 and 25); portal availability (6 answers); `resource.tripMinGold` against `potionTripMinGold` against `mpPriceEstimate` (U: I read the names, not every reader) |
| P4 Cold | the guarded block has zero hits in the coverage arms of both classes and both Sorceress builds, and the knob sits at its "off" value in the reference configuration | owner's scope answer (assumption A1); then delete the knob AND the branch | expected: most of the 96 default-0 knobs; the `den*` family beyond what fires; `savePoint*`; `danger*` (10 knobs behind `dangerScore` 0); `leaveTime`; route floors already switched off by `roadFloorsOff` |
| P5 Rank the rest | hits per vh from `knobhits`; a knob whose branch fires under once per 10 vh in every arm becomes a code constant with a comment | both pairs | decided by the census |

Handicap profiles move about 373 knobs (S E3). A knob that survives only because a handicap profile moves it is kept only if handicap profiles are in the live scope: question for the owner (A4).

### 5.3 Target and what stays tunable

Targets, as gates on the knobdump count: at most 450 after P1 and P2 (two weeks), at most 300 after P3 and P4 (six weeks), and a per-class sheet of at most 60 play values. The first two are U until the census runs; the sheet size comes from SoloLeveling's class and build files, which set about that many play values.

The sheet, first list (about 40 lines; each gets SoloLeveling's value, ours, the source line and the last panel reading). Survival: fight drink life, rejuvenation, mana drink, potion gap, rejuvenation gap, town-at-low-life line, leave-game line, mercenary drink line, boss stage lines. Belt and pack: belt columns by level band, minimum per column, healing buffer, mana buffer, rejuvenation buffer. Trips: the trip rule's three conditions (empty kind in belt, purse above N, tome), the payload factor, tome target, tome minimum gold, stash gold per level. Economy: low-gold line and what it switches (the gold run), repair percent. Mercenary: revive condition and reserve, hire rule. Combat profile: attack skill by band (the Nova band), cast distance, kite distance and line, static casts, crowd size and its action, low-mana skill, back-off limit. Progress: area sequence conditions (Tristram below level 15, Countess when poor), the Andariel act gate row, Blood Raven row.

Everything else is a constant in code or a feature switch owned by the product (vault, ladder, respec, input), not a play lever.

## 6. Measurement plan

### 6.1 The panel as a standing tool (`rowmetrics.py`, card `panel1`)

Read points: level 16 (about one wall hour for a Sorceress), 20 vh, and run end. All rates per virtual hour.

| Metric | Deficit (earned arms) | Surplus (earned arms) | Regime line | Spread inside a group |
|---|---|---|---|---|
| Median purse | 16 to 156 | 400 to 2,650 | 300 | 16 to 20 percent |
| Healing potions bought per vh | 11.8 to 34.7 | 1.8 to 25.5 | 12 (soft: Paladins overlap) | about 25 percent |
| Portal scrolls bought per vh | 8.4 to 19.9 (Sorceress) | 4.4 to 9.8 (one Paladin arm at 14.2) | 10 for a Sorceress | 19 percent |
| Sold minus spent per vh | 90 to 1,350 | 840 to 4,590 | 1,500 | wide |
| Deaths per vh | 0.4 to 2.6 | 0 to 0.74 | reported | 32 to 57 percent |
| Game hours to level 16 | class-specific | class-specific | Paladin 7.5 | 18 to 32 percent |
| Safety exits per vh (portal, crowd, chicken) | about 9 to 10 (2 arms) | about 0.4 to 1.1 (2 arms) | 3 | U |
| Guard reflex drinks per vh | 25 to 34 | 4 to 6.5 | 12 | U |
| Portal casts refused per vh | 7 to 12 | 0.1 to 0.2 | 2 | U |
| Per attempt at the boss: lowest boss life, duration, end cause, potions at the start | | | continuous outcome | to be measured |
| Structure counters: life potions within 1 virtual second of another, cross-emitter pairs, undelivered leave verdicts, stalls, trips with payload under the scroll cost, trips by cause | 13 percent, about 650, U, 0 to 1, 43 percent | | stage gates | |

A regime is called when purse and at least two of the next three agree. "Unclear" is a result and is reported.

Sample sizes (same formula as E6, alpha 0.05, power 0.8): for a regime change (a factor of 2 or more on a metric with 20 to 25 percent spread) 2 to 3 arms per side; for a 30 percent shift about 11 per side at 25 percent spread; deaths per vh is not usable under 30 arms per side. Kill rate per arm is reported with its interval and never used to accept or reject a stage.

Validation the panel has already passed (V on saved arms): old against current Paladins (10 against 27, purse and income disjoint) and fire against lightning on one pin (3 against 5, healing potions, scrolls and deaths disjoint). Validation it has not passed: predicting anything inside the deficit regime.

### 6.2 Coverage arms

Three arms to level 16 on an instrumented binary (lightning Sorceress, fire Sorceress, Paladin), block counts for the six play packages, joined to knob readers by `knobhits`. First check that instrumentation does not perturb the run: one shallow pair, instrumented against plain. Under lockstep it should not (virtual time is stepped by the bot), U until run. Output: the P4 and P5 lists, and the true size of the live rule set for Act 1.

### 6.3 The d2d ask

Owner action already drafted by lane-lab: install `perf` and lower `perf_event_paranoid` to 1, then 30 seconds of `perf record` on one d2d. Before that, a read-only probe answers the cheaper question, is the cost per process start or steady: for about 50 d2d processes, CPU seconds at exit against lifetime; the intercept is the start cost (probe P6). If a fresh process per game costs seconds of CPU, reusing the process is worth more than any read-pattern work, and it is fork work, not bot structure.

## 7. Gates that stop the plan

| Gate | Trigger | Consequence |
|---|---|---|
| G1 Build first | probe P1: three fire arms on the current tip are in surplus with at least 2 kills, while lightning stays in deficit | Sorceress G1 becomes a build and positioning decision for the owner; the architecture plan continues only on its own four reasons (section 0 point 3) and stops claiming kills |
| G2 Deep pair | no identical deep pair per class within two weeks of M0 starting | S4 and S5 do not start; S1, S2, S3 and the lever passes P1 to P3 continue on the shallow pair and the goldens |
| G3 Delete or stop | a stage's old path or switch is alive seven days after its switch | no new stage starts until it is deleted or the stage is reverted |
| G4 Paladin | a B stage breaks the envelope of crux 8 | revert that stage; no retry without a written cause |
| G5 Counts must fall | after S4: double drinks not under 3 percent, or knob count not under 450, or trip callers outside the gateway above 0 | stop and review; the plan is not reducing what it set out to reduce |
| G6 Panel validity | three arms in surplus by the panel that fail Andariel in 10 or more attempts each, or the old Paladins no longer read as deficit | no B stage is accepted until the panel is repaired |
| G7 Cost | more than two architecture cards in flight on a hot file, or the stage cards exceed twice their estimate | re-plan the stage, smaller |

## 8. Risks, and what would change my direction

1. The regime finding rests on 3 fire arms on an old pin. If P1 shows fire in deficit on the tip, section 1.1 falls back to "unknown build effect" and policy (track D3) moves up. Nothing in stages M0 to S3 depends on it.
2. The deep pair may not be deterministic through deaths and trips. Then survival changes stay unprovable and I would do S1 only as rig-tested fixes and stop before S4 (gate G2).
3. One decider could slow the reaction inside a cast loop. Guarded by keeping the guard's 50 ms poll and measuring verdict-to-input latency (a per-class test exists, S E6).
4. Deleting cold code removes paths for Acts 2 to 5 and five other classes that are frozen but wanted. Mitigation: P4 needs the owner's scope answer; deleted knobs keep their history in git; the sheet is per class.
5. Aligning to SoloLeveling values assumes they suit our executor. The lightning result is a warning: their faithful build is the one that fails here. Every alignment is a B card with a panel gate, not an article of faith.
6. Process: 50 cards on five hot files can collide with the measured-failure fixes lane-bot is making. Mitigation: one integrator per hot file per day stays; architecture cards yield to failure fixes.
7. I would change direction to something closer to R1's option D (a SoloLeveling-shaped play core) only if S1 to S4 land, the counters fall, the Paladin holds, and a lightning hero that the panel calls surplus still cannot kill. That would mean execution in the fight itself is the limit, and the combat loop, not the supply and survival seams, is what needs replacing.

## 9. The next seven days (small and concrete)

- Coordinator: file the seven M0 cards and the four S1 cards (lane labels per the tables); file one decision card for the owner with assumptions A1 to A5; tell the lanes the freeze rules of 5.1; keep architecture cards to two in flight.
- lane-lab: run probe P1 (three fire arms on the current tip, seeds 3009 to 3011 are registered in `data/seeds/heldout.d/dmgunits.json` and have no run folder; 3008 was started once and stopped for load, so ask before reusing it; row `level.fresh-andariel-sorc-b`, no arm knobs) beside three lightning arms with no arm knobs; run four Paladin arms as the fresh control; start the coverage arms when `covarm` lands; report every arm through the panel, not by hand tables.
- lane-bot: finish `leavefall`, `cancelaudit`, `stallinv` (the crowdtrip worker is already on the rig test); land `causefields`; no new knob (rule 2). Probe P2 as a read of the two profiles.
- lane-ops: `panel1`, `detpair`, `cfg3way`, `knobhits`.
- lane-api: `pprofdump`.
- Owner: answer A1 to A5; decide whether to install `perf`.

## 10. Probes for round 3 (all read-only unless marked)

| # | Probe | Answers | Cost |
|---|---|---|---|
| P1 | (arms, lane-lab) 3 fire and 3 lightning Sorceress arms on the current tip, no arm knobs, panel at level 16 and at 20 vh | is the build the regime switch on today's code | 6 arms, about 1 wall hour to the first read |
| P2 | Read `profiles.json` rows `fire` and `lightning_nova` and the positioning code they drive; from two saved logs, hero-to-target distance at cast and hits taken per fight | is the damage intake inherent in Nova or our positioning | half a day, Sonnet |
| P3 | From RN6180 and DMGSORC 3007: purse time series around level 12 to 16 | when does a hero enter deficit, and does any leave it | 2 hours |
| P4 | Run `arbiter.Replay` on two saved logs; list the top 5 quest-against-recovery divergences with the hero state | whether "farm gold when in deficit" is the one rule worth an arm | half a day |
| P5 | Parse the 27 current Paladin logs for double drinks, cross-emitter pairs and stage retreat lateness | the S4 baseline on the control class (E9 had one short Paladin arm) | 2 hours |
| P6 | d2d CPU seconds against lifetime for about 50 processes from `/proc` at exit | per-game start cost | 1 hour |
| P7 | Count blocking waits without a context in `internal/bot`, `internal/town`, `cmd/d2bot` (grep and read) | size of `cancelaudit` | 2 hours |
| P8 | An Opus challenger reads section 1.1 against the raw logs and tries to break the same-pin contrast | whether I over-read 3 arms | one agent |

## 11. Assumptions the owner must confirm

- A1 (ASSUMPTION): Act 1 on two classes, with both Sorceress builds, is the live scope for pruning. Code that never executes there and sits at "off" may be deleted, history kept in git.
- A2 (ASSUMPTION): a neutral refactor must preserve the MEASURED-RUN configuration's behaviour; the app preset differs only on a declared list of player-agency keys.
- A3: the arm baseline (three knobs) is either promoted to the shipped default or dropped from the arms, so that what is measured is what ships. My recommendation: promote, since every recent result was earned with them.
- A4: are handicap profiles in the live scope? If not, about 373 knobs lose their second reason to exist.
- A5: ADR 0020's "the intent arbiter replaces the goal chain" is amended to "the goal chain becomes one ordered table; the arbiter shadow leaves the tick". Coordinator or grill session writes it; I only propose it.
- A6: which Sorceress build is the Act 1 reference if P1 confirms the fire result: the SoloLeveling-faithful lightning start, or their post-respec fire build used from level 2. The owner's rule says "unless proven bad"; P1 is the proof or its absence.

## 12. Method and limits of this round

- Read in full: R1, E7 to E11, E6, the current handoff's addenda, the "Current truth" block, ADR 0044, the four scenario rows, the two build tables, the guard, the fight loop's survival step, the trip reason list. Read in part: E2, E3, both handoffs. Not read: ADR 0045 (not on main), the project review of 12-18, SoloLeveling beyond the Sorceress start build header.
- Ran: the re-cut of `e7_rows2.json`; one streaming pass over four logs; counts in `internal/env` and `docs/knobs.md`; greps for call sites. No helper agents.
- Weakest points: the regime claim's Sorceress half is 3 arms against 5 on one pin; safety exits and reflex drinks per vh are from 4 logs; the stall's root cause is lane-bot's hypothesis; card counts and the knob targets are estimates; the deep pair is a design, not a demonstrated tool; I did not verify that a gate-profile start exists for the Sorceress at level 16 to 18 (U).
