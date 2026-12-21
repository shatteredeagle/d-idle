# C2: independent challenge of R2 (Opus, adversarial)

Round 2.5 of the architecture review (owner 2026-12-20). Reviewer: Opus, single challenger. Read-only: no commit, no game, no arms, no lane touched. Tree: `origin/main` at `5e10a3626a` (R2 read `0f75704e07`; the difference is card-sync commits only). Raw inputs re-read: `e7_rows2.json` (186 rows), 30 saved `.bot.log.zst` files (my own streaming passes; scripts in my scratchpad, not in this folder), `ARM.txt` files, `tools/provingground/scenarios/levelfresh.json`, `internal/combat/classdata/profiles.json` and `drinkrule.go` at pin `2e7fd71c3`, `internal/plandata/actgates.json`, `internal/bot/loop.go:1190-1215`, `docs/d2d-determinism.md`, `tools/lanes/lanes.tsv` on main and on `agent/lanesplit`, the handoff, E6, E7.

Tags: V = I ran or read it in this round (named). S = read in an E file or the handoff, not re-checked. U = my judgment or not checked. Units: purse and deaths come from `minute` lines; "h" is virtual game hours (`age`/60); bot.log timestamps are wall.

## 0. Verdict in five lines

1. R2's central claim ("two regimes by purse; the build is the regime switch; execution first, policy second") is not identified by the data. The purse bimodality is mostly an OUTCOME of being stuck at Andariel: before level 16 the old (failing) and current (winning) Paladins hold the same purse (V, section 1.2). The "one field" contrast between fire and lightning is at least six differences, one of which is a SUPPLY rule (the drink lines 75/65 against 55/25, V section 1.3).
2. The biggest regime flip in the data (Paladin 1/10 to 27/27, fire Sorceress deficit on 12-16 to surplus on 12-18) coincides with one day of supply and economy alignment cards plus a build-selection fix and a Paladin aura fix (V, git log). That is at least as consistent with "policy decides" as with "build decides". Neither is shown.
3. Three of R2's "neutral" mechanisms cannot be neutral as specified: the Frame changes the journal's read records; the lockstep guard is synchronous while the game.exe guard is a goroutine, so Tier A cannot see the concurrency the survival stages change; the deep pair crosses levels and depends on an open fork request (V, section 2).
4. The plan's lane map is already wrong: the pending ADR 0045 split moves `internal/combat`, `internal/town` and `internal/resource` to a new hero lane, so every survival, Lines and trip stage straddles a lane seam; and two M0 tool cards are in the lab lane, which may not write code (V, section 4).
5. Recommendation: approve S1, the D track redesigned as a factorial, the trip cause fields and the panel built on pre-boss windows; postpone S2 (Frame part), S4, S6, coverage deletion; drop S7 and S8 as stages; replace G3 and A3. Section 6.

## 1. Central claims, re-derived from the raw rows and logs

### 1.1 Arithmetic: correct, but the groups are the regimes

V, recomputed from `e7_rows2.json` with E7's EARNED filter (61 arms): whole-log median purse >= 400 holds 30 arms with 29 kills (27 current Paladins, 3 fire Sorceresses); < 160 holds 31 arms with 4 kills (10 old Paladins, 20 lightning Sorceresses, 1 fire Sorceress); none between 156 and 400. R2's numbers reproduce.

But the "regimes" are the experimental groups relabelled. No arm crosses its group's line; inside each group purse does not predict a kill (E7 says so for the recert Sorceresses, S). "Purse predicts kills at 29/30 against 4/31" is "current Paladins and fire arms kill, old Paladins and lightning arms do not" said again. It adds no information beyond group membership, and the plan builds a standing instrument (panel regime line 300) on it.

R2 also mislabels one arm: its column "Lightning, all 21 earned recert arms" contains seed 6118 of `night-2026-12-17`, whose log reads `sololeveling_sorceress_leveling`, i.e. the FIRE table (V, grep of the log header). It is an earned fire arm in deficit (purse 51, 64 deaths, 0 attempts in 66.7 h). Caveat (U): the build-selection fix `buildsel` (17a635fcfe, 12-17) landed after its pin and its life at level 16 is 151 against 89 to 99 on 12-18, so the table may not have been fully applied. Either way R2's lightning column is 20 lightning plus 1 fire arm, and "the fire build is solvent" has an earned counterexample or a build-selection confound.

### 1.2 Reverse causation: the purse is measured after the outcome

Whole-log median purse is dominated by what happens after level 16. A killing arm stops 90 s after its kill (current Paladins: median 7.7 h in the log); a failing arm runs to the 66.7 h budget, mostly at Andariel, dying and paying for it. The rows already carry `purse_med_pre16`. I used it (V):

| Group (earned) | n | Kills | Purse before clvl 16, median [range] | Whole-log purse, median [range] | Log length, median |
|---|---|---|---|---|---|
| Paladin current | 27 | 27 | 652 [322..764] | 878 [400..1186] | 7.7 h |
| Paladin old | 10 | 1 | 431 [322..817] | 41 [36..156] | 66.7 h |
| Sorceress fire, pin 2e7fd71c3 | 3 | 2 | 620 [516..742] | 2344 [1014..2650] | 52.9 h |
| Sorceress lightning | 20 | 3 | 211 [126..346] | 54 [16..87] | 66.7 h |
| Sorceress fire, 12-16 (6118) | 1 | 0 | 46 | 51 | 66.7 h |

- Paladins: before level 16 the failing and winning groups are indistinguishable (ranges overlap almost fully; three old arms sit above the current median). The Paladin "deficit regime" appears AFTER the boss starts beating the hero. Half of R2's two-regime claim is reverse causation (V).
- Before 16 the bimodality disappears: 17 of 61 arms sit between 160 and 400. Thresholds on pre-16 purse: >= 300: 44 arms, 30 kills; < 300: 17 arms, 3 kills. A weaker separator that is no longer clean (V).
- The Sorceress gap survives pre-16 (fire about 3x lightning), so something real differs before the boss for the Sorceress. But it is time-confounded: the fire arms take 20.7 to 25.6 h to reach 16 against 10 to 16 h (V), so their pre-16 window is twice as long.

Fixed-age reads on the same-pin contrast (V, my pass over 11 logs; gold carried at game hour 5 and 10):

| Arm | h5 | h10 | median gold at clvl 12 / 14 / 16 | First Andariel attempt (h, clvl, gold) |
|---|---|---|---|---|
| fire 3006 | 539 | 310 | 645 / 1000 / 2819 | 46.8, 18, 3144 |
| fire 3007 | 250 | 524 | 913 / 780 / 2820 | 35.8, 18, 2727 |
| fire 3006 dmgfix | 343 | 1151 | 458 / 532 / 2818 | 45.9, 18, 1047 |
| GS1 to GS5 (lightning) | 151 to 730 | 51 to 726 | 360-501 / 41-394 / 0-60 | 8.2 to 12.8 h, clvl 14 to 16, 28 to 86 gold (3 of 5) |

At game hours 5 and 10 the lightning arms are NOT poorer than the fire arms. They diverge at clvl 13 to 15, which is also where they start attacking Andariel. So the timeline is "lightning levels twice as fast, reaches clvl 14 by about 8 h, starts boss attempts below the gate, goes broke"; fire "levels slowly, never attempts below 18, arrives with 1,000 to 3,000 gold". Which of those is cause is open, and R2's per-vh table cannot answer it: it compares GS windows of 15 to 20 h (stopped, BLOCKED, Unverified; GS1 ran with the pprof server on) with fire windows of 36 to 67 h that are mostly boss phase (V, rows and ARM.txt).

### 1.3 "Same pin, ONE field": at least six differences

The two scenario rows do differ only in `trigger.build` (V, flattened diff: id, seeds, notes, title, build). But the build key pulls in a whole profile, and the arms differ in more than the row:

| # | Difference | Fire arms (DMGSORC, 2e7fd71c3) | GS arms (same pin) | Evidence |
|---|---|---|---|---|
| 1 | Drink lines | knob defaults 55 life / 25 mana | profile row 75 life / 65 mana (`sldrink`, a159e521fb, 12-17) | V `profiles.json@2e7fd71c3` index 2 has `drink`, index 3 (fire) has none; `drinkrule.go` applies the row over the knob |
| 2 | Buffs | Frozen Armor line | Frozen Armor line plus Energy Shield | V same file |
| 3 | Economy | none | `economy.keepPrimary` | V |
| 4 | Skills, bands, layout, stat rows | Fire Bolt/Fire Ball; life 89 to 99 at 16 | Charged Bolt; life 115 | V profiles, rows |
| 5 | Seeds | 3006 twice, 3007 once (heldout dmgunits) | 6181 to 6185 (recert seeds) | V rows; one seed gave 1/11 and 0/3 on two rows, so seed variance is large |
| 6 | Boss entry | every attempt at clvl 18 to 19 | first attempt at clvl 14 to 16; the board logs "act gate unmet ... level 18" and then "step Kill Andariel" at clvl 14 (GS3) | V log pass; why the tap passes the gate only for lightning is U |
| 7 | Run status and length | Earned, 36 to 67 h | BLOCKED/Unverified, stopped at 15 to 20 h | V rows |
| 8 | Treatment knob | one of three arms has `bot.monDmgPct` 1 | none | S R2, row notes |

Difference 1 is a supply rule. The knob's own description says raising `combat.drinkLifePct` above 60 to 65 "makes the hero drink instead of fighting at 55-71% life" (V `internal/env/tuning_combat.go:149@2e7fd71c3`). R2's headline mechanism numbers (reflex drinks 4 to 6 against 34 per h, healing potions 5 against 24 per h) are what a 75 against 55 drink line produces mechanically, before any damage-intake argument. R2's "Mana is not the binding resource, fire buys more mana" stands; "the difference is damage taken" does not follow.

Partial counter-evidence I owe R2 (V): the GK arms (pin 4a031b73d, before `sldrink`) ran lightning at the knob lines 55/25 and were still in deficit (purse 20 to 41, 0 of 3 kills). So the drink row is not the whole story either. It is a confounder, not a refutation.

### 1.4 The chronology R2 did not use

The Paladin flip and the fire Sorceress flip both happen between pin a3f2e9006 (12-16 22:56) and pins 6c033f5d1 / 2e7fd71c3 (12-17 19:06 / 12-18 14:43). The non-sync commits in that window that touch play (V `git log a3f2e9006..6c033f5d1`): sleconloot (sell junk on), sleconrevive (merc revive defaults), sleconkit (Andariel kit 6 potions to 1, torso off), sleconportal (tome before potions), beltroad (`town.beltTrigger` 1, SoloLeveling empty-belt trip), brokehero2, potpack (pack stock rows), buildsel (the desk now uses the configured build), auraA ("Paladin never had an aura"). Five of these are supply rules. R2's sentence "same rules, same pin: fire hero solvent, so supply rules are not the dominant cause" holds supply fixed only after this batch; it cannot say the batch did nothing. The data fit "the 12-17 supply batch plus two execution fixes lifted the Paladin and the fire table; the lightning profile, added the same evening with a 75/65 drink row and early boss entry, never got out" as well as R2's story. U which one; that is the point.

### 1.5 Is n enough?

- Arm level: fire 2/3 against lightning 3/20 kills, Fisher one-sided p = 0.11; fire 2/3 against GS 0/5, p = 0.11 (V, computed). Counting 6118 as fire: 2/4 against 3/20, p = 0.18. Not significant.
- Attempt level, held at equal character level: fire 2 kills in 16 attempts at clvl 18 to 19; lightning 3 kills in 447 attempts at clvl 18 to 20 (0 in 243 at clvl 18; all 3 kills at 19) (V, my per-attempt pass over all 23 earned Sorceress logs). p about 0.01 if attempts were independent; they are not (16 attempts from 2 seeds). R2's 3/818 includes 371 attempts below the gate level, which inflates the denominator but does not erase the gap.
- Wilson 95 percent for 2/16: 3.5 to 36 percent. The "12.5 percent" is consistent with anything from "slightly better than lightning" to "a third of attempts".

Conclusion (V for the numbers, U for the reading): there is a real Sorceress difference at the boss at equal level, and a real pre-boss economy gap. Neither is attributed to build execution, drink policy, early boss entry, seed or the 12-17 batch. Crux 1 is undecided, and G1 as designed (3 fire against 3 lightning, no arm knobs) cannot decide it because it keeps all six differences bundled.

## 2. Stage order and the neutrality claims

1. S2 cannot be byte-identical as specified (V). The d2d journal records every verb, reads included (`state`, `dump ...`, `docs/d2d-determinism.md:22-28, 148-153`); the compare classifies "a different REPLY ... under identical commands". R2 sells the Frame as taking reads per step "from about 1.4 toward 1" and deleting 12 per-consumer memos: that changes the read records by design. Fix: Tier A for read-shape changes is a commands-only compare (`d2ddet compare -ignore` with the read verbs, which exists), stated in the card. Worse, a consumer that today reads fresh memory after a drink inside the same step will see the pre-drink Frame value: that is a decision change (U, needs the frame2 audit), so `frame2` is B, not N.
2. R2 also lists "dedupe by frame id ends the same-reading double actions" as a Frame benefit (section 3.1) while typing S2 N. Dedupe is a behaviour change; it belongs only in S4 (B). Same plan, two typings (V, R2 lines 211 and 303).
3. Tier A cannot see the concurrency the survival stages change (V `internal/bot/loop.go:1198-1202`): under lockstep the guard runs on the acting goroutine after a step; "Game.exe keeps the loop in guard", i.e. a real goroutine. S4 removes the fight loop's own safety ask and S1's `cancelaudit` changes cancellation: both act on the game.exe concurrency that a d2d pair serialises away. A deep pair proves equivalence on the lab engine only. A2 has to say so, and S4 needs a game.exe-mode test (race build plus a rig with a concurrent guard) before it is called safe.
4. The deep pair depends on an open fork request (S). A Catacombs start that reaches deaths, trips and the boss crosses levels; neighbour levels are installed by a wall-time thread pool (`docs/d2d-determinism.md` 4.1), and the one-line lockstep fix is still listed as an open fork request (`docs/forknext.md`, S). Deaths and link waits are the untested paths (E6, S). G2's "two weeks" has a dependency on the private fork, its same-day push rule and the `d2d-lab-binary` resource that the plan does not list.
5. Line numbers that will not hold: R2 gives the lightning Lines golden as "75 and 55", the profile is 75/65; and the Paladin as "55 and 55" in one place, "55 and 25" in another (V, R2 lines 83 and 293). A golden written from R2's text fails on day one.
6. Seven-day deletion. A B stage needs its switch, a gate night (S1: six lightning arms to 40 h plus four Paladins, about 270 virtual hours or 18 arm-wall-hours at 15x), the reading, a deletion card and the queue (S, the handoff shows the queue failing on hygiene ratchets and 2 to 5 minute adds under load). Seven days is feasible for one stage at a time with no host contention. G3 then stops every stage when any one slips. With the lab lane also running other-class recerts (seeds 6210 to 6284 reserved) and a Paladin Act 2 arm (S handoff), a slip is likely. Recommend: "no more than two open stage switches; a switch past 14 days is reverted, not deleted".
7. Which stages change behaviour while typed N: `frame2` (fresh reads), S3-N if the gateway applies "one admission rule" before the B half (keep today's per-reason gates verbatim in N), S6-N (deleting older judges "that agree on every recorded Frame" is only as good as the recorded Frames: three arms, U).

## 3. Ways the plan could be worse than doing nothing

1. A measured-run regression hidden as "neutral": per 2.1 to 2.3, an N stage on survival can pass Tier A and still change game.exe behaviour. The shipped product is the one exposed.
2. The panel can misfire by design (V): read at level 16, as section 6.1 specifies, the regime line 300 classifies all 10 old Paladins as SURPLUS (their pre-16 purse is 322 to 817). G6 ("old Paladins must read deficit") fails at the panel's own read point. The M0 gate ("classifies all 61 arms") passes only because whole-log purse contains the outcome. Gating B stages on this panel would accept or reject on the wrong signal.
3. Coverage-based deletion (P4, P5) from 3 coverage arms deletes rare but vital branches: chicken lines, merc-death paths, hardcore rows fire rarely by design. "Under once per 10 h in every arm" turns them into constants or deletes them. With other classes and Act 2 opening now, that is code they need next week.
4. Lane churn (V): `agent/lanesplit` (ADR 0045, queued) moves `internal/combat/`, `internal/town/`, `internal/resource/` and the loot packages to a new hero lane. Survival (guard in bot, `decideBase` in hero), Lines (`resource.FromEnv` callers in bot, `drinkrule.go` in hero) and the trip gateway (callers in bot and boss, `town/trip.go` in hero) all straddle the new seam: each "one owner" stage becomes two linked cards per stage, each leaving main green alone. R2 did not read 0045 (it says so). The seam the plan wants to erase is the seam the owner just drew between two lanes.
5. Lane assignment errors (V `tools/lanes/check.py --lane-of`): `rowmetrics.py` and `tools/d2ddet/pair.sh` are lab paths; R2 gives them to "ops". The lab lane's rule is that its lead has no workers and writes only cards and run results. `panel1` and `detpair` as written cannot be owned by anyone without a lane decision.
6. Opportunity cost. The "just fix the measured failures" alternative is: crowd stall (S1), the portal over-estimate (S5 as a data fix), the drink lines (D3), the mana trip gate and pack buffer (D3), the arbiter shadow out of the tick. R2 already contains all of it, in about 15 of its 50 cards. The other 35 (S2-Frame, S4, S6, S7, S8, P4/P5, covarm, knobhits, deeppair) are the architecture, and none of them has a measured failure attached except S4's 13 percent double drinks.
7. Freeze friction: rule 2 (no default-0 play knob) and rule 1 (net zero) apply to lane-bot's ongoing measured-failure fixes (the crowdtrip card already carries a knob, `bot.castGuardStallMin`, S handoff). Fine as policy; the plan should say failure fixes are exempt from the census order, or they queue behind it.
8. Hot file: AGENTS lists `internal/bot/goal.go` (not `loop.go`) as hot; S7 and S8 rewrite `goal.go`. One integrator per day for five to six weeks of S7/S8 blocks every other `goal.go` change.

## 4. What R2 did not consider

1. Worker-host capacity (S handoff, U for the arithmetic): a full verdict arm is 40 to 67 virtual hours, 3 to 4.5 wall hours at 15x; three RT arms waited on a 5-minute load of 30 against a gate of 20; load reached 88 from parallel preflights. Week one of R2 asks for P1 (6 arms), 4 Paladins, 3 coverage arms, then S1's gate (6 + 4). Plus the other-class recerts and Act 2 arms the owner just opened. That is 25 to 30 arms in the first ten days, before any S3/S4/S5 gate. The plan needs an arm budget per week, not just card counts.
2. Agent and owner time: six owner assumptions, an ADR amendment, a perf install, a lane decision for the M0 tool cards, and a hero-lane coordination per stage. The owner's own rule "bot work wins ties" means the architecture cards lose every tie to failure fixes; R2 says so (risk 6) but still schedules five to seven weeks.
3. Act 2 and other classes are starting now (S handoff: "Paladin green Act 1 => Act 1 open for all classes; Barbarian follows SoloLeveling"). A1 ("Act 1, two classes is the live scope for pruning") contradicts that direction. AGENTS.md on main still says "No third class"; the plan should not settle that conflict by deleting code.
4. The Paladin envelope (V from rows): 27 earned arms on 5 pins from 12-17 to 12-18, none on 58da71a73, 169d67da8 or later. Kills 27/27 at mostly attempt 1, life 250 constant, purse 400 to 1186. It is stable but stale (no reading on the last two days of main), and it is a first-attempt kill: retreat ladders, retries, deficit paths and the lightning profile are barely exercised. It cannot detect a Sorceress-path regression. Use it as a "did not break the easy case" control, and add a fixed-seed Sorceress control.
5. Unsafe assumptions: A1 (above); A2 (lab engine only, section 2.3); A3 "promote the arm knobs": the arm-baseline knobs (`autoRetryNoCap`, `brokeWaiveMin`, `deathPauseResumeMin`, `castGuardMode`) were carried by the deficit groups (Nova, RG3, RT, controls), were never B-gated, and promoting them is a behaviour change to the shipped default without a panel reading, against R2's own crux 7. Drop them from arms instead; promote only one at a time through a B card.

## 5. Scorecard

| Item | Verdict | Replacement or change | Evidence |
|---|---|---|---|
| Crux 1 execution first | DISAGREE | Undecided; run a factorial that separates build, drink row and boss-entry level | 1.2 to 1.5 |
| Crux 2 one survival owner | AGREE WITH CHANGES | S1 ladder now; one decider only after a game.exe-mode concurrency test | 2.3 |
| Crux 3 arbiter out of tick | AGREE | Shadow out of the tick now; the table form postponed | R2 3, E9 (S) |
| Crux 4 freeze and census | AGREE WITH CHANGES | Freeze and P1 to P3 now; P4/P5 postponed; failure fixes exempt from ordering | 3.3, 3.7 |
| Crux 5 three tiers | AGREE WITH CHANGES | Tier A commands-only; Tier B read pre-boss and at fixed age, never whole-log | 2.1, 3.2 |
| Crux 6 one reference config | AGREE WITH CHANGES | Drop arm knobs, do not promote | 4.5 |
| Crux 7 N/B typing | AGREE | Retype `frame2` and dedupe as B | 2.1, 2.2 |
| Crux 8 Paladin control | AGREE WITH CHANGES | Refresh on tip; add a Sorceress control | 4.4 |
| M0 | AGREE WITH CHANGES | panel1 (pre-boss metrics), causefields, detpair (commands-only), cfg3way now; deeppair after the fork fix; covarm/knobhits postponed; fix lane owners | 2.4, 3.5 |
| S1 | AGREE | Highest value; keep its B gate | R2 1.4 |
| S2 | AGREE WITH CHANGES | Lines (offline golden, true values) now as N; Frame postponed and typed B | 2.1, 2.5 |
| S3 | AGREE WITH CHANGES | N half (cause on every trip) now; B half is D3 data; 6 arms are underpowered for a 25 percent shift by R2's own formula (11 per side) | R2 6.1 |
| S4 | POSTPONE | After deep pair plus concurrency test | 2.3, 2.4 |
| S5 | AGREE WITH CHANGES | Run now as a measured-failure data fix (observed-damage estimate), not behind S4 | R2 1.4 (30x over-estimate, S) |
| S6 | POSTPONE | | 2.7 |
| S7 | DROP as a stage | Keep only "shadow out of the tick" | 3.6, 3.8 |
| S8 | DROP | | 3.6 |
| L P1 to P3 | AGREE | | |
| L P4, P5 | POSTPONE | Never delete survival branches on coverage alone | 3.3 |
| D track | AGREE WITH CHANGES | Factorial design (section 6) | 1.3 |
| G1 | DISAGREE | P1 as designed cannot attribute; use the factorial | 1.5 |
| G2 | AGREE WITH CHANGES | Add the fork dependency | 2.4 |
| G3 | DISAGREE | At most two open switches; revert past 14 days | 2.6 |
| G4 | AGREE WITH CHANGES | Fresh envelope first | 4.4 |
| G5, G7 | AGREE | | |
| G6 | AGREE WITH CHANGES | It fails at the L16 read point today; fix the panel first | 3.2 |
| A1 | DISAGREE (unsafe) | Scope by owner after the class/act opening | 4.3 |
| A2 | AGREE WITH CHANGES | "lab engine, commands-only"; game.exe separately | 2.3 |
| A3 | DISAGREE | Drop, do not promote | 4.5 |
| A4, A5 | AGREE | | |
| A6 | AGREE WITH CHANGES | Only after the factorial | 1.5 |

Counts over 31 rows: AGREE 6, AGREE WITH CHANGES 15, DISAGREE 5, POSTPONE 3, DROP 2.

## 6. Ranked recommendation

Approve now:
1. S1 (`leavefall`, `cancelaudit`, `stallinv`, `pprofdump`) with its B gate. Measured, structural, small.
2. S5 as a data fix for the portal estimate, and D3 (mana trip gate, pack buffer), each a B card judged on pre-boss and fixed-age metrics.
3. M0-lite: `causefields`, `panel1` rebuilt on pre-boss and fixed-age windows, `detpair` with a declared commands-only compare, `cfg3way`. Owners fixed by a lane decision.
4. Lever freeze rules 1 to 5 and census passes P1 to P3. Arbiter shadow out of the tick (needs the owner's ADR amendment).
5. Lines resolver as an offline golden (true values: lightning 75/65, others the knobs).

Postpone: the Frame, S4, S6, deeppair (until the fork's lockstep level install lands), covarm/knobhits/P4/P5 (until the owner states the scope after the class/act opening).

Drop: S7 and S8 as stages; G3 as written; A3 as written.

Do not make kills a claim of the architecture plan at all (R2 already half-concedes this); make it a claim of the D track.

## 7. The three cheapest probes for round 3

1. Pre-boss trajectory panel over all 186 logs (read-only, about 2 hours, Sonnet or a script): purse, healing and mana potions bought, deaths and safety exits at fixed game hours (5, 10, 15) and per clvl band, plus Andariel attempts by clvl and gold at each attempt. Answers: does the deficit precede the first boss attempt or follow it, for each group. My 11-log slice says it follows for Paladins and starts at clvl 13 to 15 for lightning. Decides whether the panel and the "regime" framing survive.
2. Drink-row swap, 3 arms (no code): fire build with `combat.drinkLifePct` 75 and `combat.drinkManaPct` 65 as arm knobs (the fire profile has no row, so the knobs apply), current tip, row `level.fresh-andariel-sorc-b`, fresh registered seeds, read at clvl 16. If they go deficit, the "build execution" story collapses into a supply rule; if they stay solvent, R2's crux 1 gains its first real control. Pair it with the existing GK arms (lightning at 55/25, deficit) as the other off-diagonal cell, re-run on tip only if the first result is ambiguous.
3. Boss-entry read (read-only, about 1 hour): in 5 lightning and 3 fire logs, the sequence "act gate unmet ... level 18" followed by "step Kill Andariel" below 18; which path starts the attempt (tap, autoRetry, wall rule) and why it does not happen on fire. Plus, for 6118, which plan table the desk applied (the `buildsel` question). Explains 371 sub-gate lightning attempts and whether 6118 is a valid fire counterexample.

## 8. Where R2 is strongest

- The stall analysis and S1: a liveness defect with a measured cost (2 of 3 killing arms labelled RED), a concrete rig acceptance, and the correct observation that an action that ignores cancellation is outside every watchdog (V `loop.go:1190-1215`).
- The N/B typing rule and "never both in one stage"; the stop gates as a concept; the honest limits section, which names the 3-against-5 weakness I attacked.
- Correcting R1: mana is not the binding resource (V, fire buys more mana); the two drink-threshold sources; the knob count via knobdump.
- Arbiter: shadow disagreement is a different policy, not a refactor; do not flip it.
- Safety casts are about half of scroll spend (E8, S): a damage-intake problem drives supply cost. True whatever the root cause turns out to be.
