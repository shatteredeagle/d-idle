# R3: final design and plan for d2lod-bot (round 3 of 3)

Reviewer: Fable. Read-only round: nothing committed, no game, no arms started, no lane or window touched. Tree: `origin/main` at `02d7c2dc29` (pprofroutes merged). Inputs: MANDATE, R1, R2, C2, E1 to E12, the handoff addenda to 20:25, two coordinator addenda received during the round (d2d restarts, first CPU profile), ADR 0045 on `agent/lanesplit`, the `agent/crowdtrip` branch.

Tags: V = I ran or read it in this round (file, command or record named). S = read in an evidence file or relayed, not re-checked. U = not checked, or my judgment. Units: "vh" is a virtual game hour (`age`/60 on the `minute` line); bot.log timestamps are wall time.

New work of mine in this round (all V; scripts in `~/.cache/tick/archreview/scratch/r3/`):
1. Re-derived C2's group table from `e7_rows2.json` (61 earned arms).
2. A new streaming pass over 68 logs (61 earned plus 7 GS arms), `pre.py` to `pre.json`: cumulative snapshots at game hour 5, 10, 15, at clvl 12/14/16/18 and at the first Andariel attempt, with purse, deaths, potions and scrolls bought, monster kills and life lost.
3. Dated every arm pin and checked which 12-17 commits sit before each (`git merge-base --is-ancestor`).
4. Read `profiles.json` at pin `2e7fd71c3` and on main, `actgates.json`, the build header and cast counts of arm 6118, the boss-entry lines of GS3 and fire 3007.
5. Read the RN6181 stall window line by line (the 7,764 s episode) and the virtual-time jumps inside it.
6. `go tool pprof -peek` on the first live CPU profile (RT6189).
7. Board, branches and lane manifest: `plan.py`, `agent/crowdtrip`, `agent/lanesplit`, the cards of drinkgate, bossgoldgate, tpbuyfirst, novaband, packbuffer, sorcattack.

---

## 0. Executive summary (one page)

**The answer to the owner's question.** Yes, the bot is bloated (575 levers, three half-finished consolidations, 20 callers of the town trip), and no, the bloat is not why the Sorceress fails. Do not start a refactor programme now. Fix the four measured failures, freeze new levers, and run one 11-arm experiment that decides the Sorceress build. Re-open the architecture question only when a named trigger fires (section 4.2).

**What the evidence now says, in four lines.**
1. The lightning Sorceress takes about six times the damage per monster killed that the fire Sorceress takes, and this shows by game hour 5 to 10, before any boss attempt and before she is poor: 3.5 life lost per kill [2.1 to 4.8, 23 arms] against 0.56 [0.35 to 0.59, 3 arms], no overlap (V). The purse does not show it yet at hour 5 (V). So the problem starts in the fight, not in the shop.
2. That is still only 3 fire arms on 2 seeds on one old pin, and one earlier "fire" arm (6118) was not really the fire build (V). Kills are not attributed to the build (p = 0.11). It must be re-run on today's code before anyone decides.
3. The "stall" that turned two kills RED is not a blocked call. For 7,748 virtual seconds the bot stepped the game about 620 ms at a time with almost no state reads and no log lines, most likely with the hero already dead (V, RN6181). The guard was alive the whole time. The goroutine dump will name the loop.
4. R2's "two regimes readable from the purse" was wrong as an instrument, and R2's 50-card migration was too big. C2 is right on both.

**The five decisions (popup text in section 8).**
1. Approve the NOW set: 10 items, 16 small cards, all measured-failure fixes, instruments or hygiene (sections 4.1 and 5.1). Nothing else from R2 starts.
2. Approve the freeze rule for levers as written in section 5.5, effective today, for lane-bot, lane-hero and lane-lab.
3. Approve the Sorceress experiment: 11 arms, fixed seeds, decision rule fixed in advance (section 7).
4. Approve taking the arbiter shadow out of the tick (ADR 0020 amendment), and nothing more about the arbiter.
5. Decide the arm baseline: drop the four arm knobs from new arms (my recommendation), do not promote them.

**The first action.** The coordinator files the decision card with A1 to A6 and asks lane-lab for the two goroutine dumps of the next stall on RT6189 to RT6191 (the sidecar is already armed). Only three things wait for the owner: `shadowout` (A5), `cfg3way` (A3) and the experiment arms (A6).

**Where R2 was wrong (short list; detail in section 1).** Purse as a regime detector. "One field differs" between the fire and lightning arms. "Supply rules are not the dominant cause" stated as shown. The Frame and several stages typed neutral. The lane map. The stall's root cause. Promoting the arm knobs. The pack buffer as a fix (it was tried and withdrawn: deaths rose, S card `packbuffer`).

**What we still do not know.** Whether fire stays cheap on today's code. Why lightning's damage per kill doubles between clvl 11 and 15. Which loop holds the bot in the stall. What made the Paladin level three times faster after 12-17 (aura, build selection or route gates). Whether any of the 12-20 fixes work live (all "merged, not verified live").

---

## 1. C2's five objections, checked against the raw evidence

### Objection 1: the purse regime is mostly an outcome. Verdict: CONCEDE on the instrument, PARTLY on what it implies

Re-derived (V, `e7_rows2.json`, 61 earned arms):

| Group | n | Kills | Purse before clvl 16, median [range] | Whole-log purse | Hours to clvl 16 | Life at 16 |
|---|---|---|---|---|---|---|
| Paladin current | 27 | 27 | 652 [322 to 764] | 878 [400 to 1186] | 5.3 [4.65 to 10.1] | 250 |
| Paladin old | 10 | 1 | 431 [322 to 817] | 41 [36 to 156] | 13.4 [9.5 to 28.5] | 217 |
| Sorceress fire, pin 2e7fd71c3 | 3 | 2 | 620 [516 to 742] | 2344 [1014 to 2650] | 24.8 | 89 to 99 |
| Sorceress lightning | 20 | 3 | 211 [126 to 346] | 54 [16 to 87] | 14.2 | 115 |
| Sorceress 6118 ("fire" table, old pin) | 1 | 0 | 46 | 51 | 53.1 | 151 |

C2's numbers reproduce exactly: 431 against 652 with overlapping ranges; 44 arms at or above 300 before clvl 16 with 30 kills, 17 below with 3; 23 arms between 160 and 400. The clean bimodality exists only in the whole-log median, which is dominated by the 60 hours a failing arm spends at the boss. R2's "regime readable from the purse" and the panel's regime line 300 are withdrawn. At R2's own read point (clvl 16) the panel would call all ten old Paladins surplus.

Two refinements from my fixed-age pass that neither R2 nor C2 had (V, `pre.json`):

- At game hour 5 the purse is the same in every group: fire 406, lightning 360 to 395, old Paladin 498, current Paladin 584 (medians of the running median). E12's P3 agrees for clvl 8 to 12. So purse is not an early detector at all. It turns only at clvl 13 to 15 for lightning (E12) and between clvl 16 and 18 for the old Paladins.
- C2's sentence "the Paladin deficit appears after the boss starts beating the hero" is also not right. The old Paladins' running purse median up to their FIRST Andariel attempt is 160 [56 to 344], against 431 before clvl 16. Their first attempt came at 36 vh [23 to 59] at clvl 18. They went poor during the 20 or more hours it took them to grind from 16 to 18, before the boss ever touched them. What separates old from current Paladins before the boss is pace, not money: clvl at hour 5 is 11 [10 to 12] against 15 [13 to 16], no overlap; monster kills per vh 476 against 574; life lost per vh 1,364 against 1,601 (the same); healing potions bought 14.2 against 12.9 per vh (the same).

What survives: there is a pre-boss, fixed-age difference in every contrast, but it is a different metric per contrast (pace for the Paladin, damage per kill for the Sorceress). There is no single regime number.

### Objection 2: "same pin, one field" is at least six differences. Verdict: CONCEDE the claim as written; REJECT the drink row as the explanation of the damage gap

Checked (V):

| C2's difference | My check | Result |
|---|---|---|
| Drink row 75/65 on the lightning profile only | `git show 2e7fd71c3:internal/combat/classdata/profiles.json`: profile index 2 carries `drink {lifePct 75, manaPct 65}`, the fire profile has none | Confirmed |
| Energy Shield buff, `economy.keepPrimary` | same file | Confirmed (Energy Shield is a level 24 skill, so it is inert before Andariel; U for keepPrimary's effect) |
| Seed 3006 counted twice | rows: 3006 plain, 3007 plain, 3006 dmgfix | Confirmed: 3 fire arms are 2 seeds |
| GS arms BLOCKED and Unverified, 15 to 20 vh | rows: GS1 to GS5 `BLOCKED`, `Unverified`, 15.1 to 19.7 vh; fire 35.8 to 66.7 vh | Confirmed |
| Boss entry at clvl 14 to 16 against 18 | rows: lightning first attempt clvl 14 median [12 to 18]; fire 18 in all three. GS3 log: the quest task step `to-catacombs` "ran" and the board logged "step Kill Andariel" at `p.level 14`, 13 "act gate unmet" lines before it | Confirmed. Both rows carry `quests.andarielGateLevel: 0` (V `levelfresh.json`), so the row itself switches the quest's level gate off; lightning simply arrives sooner. Since 12-18 20:28 the board gate is also "none" by owner decision (`actgates.json`, card slecongate18), so sub-18 attempts are now policy for both builds |
| Arm 6118 is a fire-table arm inside R2's lightning column | log header `levelerBuild: sololeveling_sorceress_leveling` | Confirmed. R2's column was 20 lightning plus 1 fire-table arm |

So "only `trigger.build` differs" was true of the scenario row and false of the run. R2 over-claimed.

But the conclusion C2 draws from difference 1 ("R2's mechanism numbers are what a 75 against 55 drink line produces mechanically; 'the difference is damage taken' does not follow") does not hold against the fixed-age data (V, `pre.json`, window game hour 5 to 10, all arms that reached hour 10):

| Window h5 to h10 | Fire (3 arms, 2 seeds) | Lightning (23 arms) | Old Paladin (8) |
|---|---|---|---|
| Life lost per monster killed | 0.56 [0.35 to 0.59] | 3.50 [2.11 to 4.77] | 4.87 [3.27 to 7.04] |
| Healing potions bought per vh | 1.6 [0.2 to 2.2] | 36.6 [7.8 to 52.2] | 27.1 |
| Deaths in the window | 1 [0 to 1] | 8 [2 to 12] | 6.5 |
| Scrolls bought per vh | 7.4 [5.0 to 7.8] | 23.8 [4.8 to 35.8] | 10.8 |
| clvl at hour 10 | 13 | 15 [13 to 16] | 15 |

- Life lost is damage taken, not a drinking decision. A higher drink line buys more potions; it does not make monsters hit more.
- The three GK arms ran lightning at the knob lines 55/25 (pin `4a031b73d`, before `sldrink`; V ancestry check). Their cumulative life lost per kill at hour 10 is 1.38, 2.32 and 2.33, inside the lightning range and far above fire's 0.53 to 0.66. The drink row is not what separates the builds.
- At equal level instead of equal age (cumulative to clvl 16): fire 174 life lost per vh and 1.3 healing potions per vh; lightning 1,020 to 1,190 and 17 to 23. Same answer.
- The gap is not there from the start. At hour 5, four lightning arms (GS1, GS5, GQ4, GS 6130) have a life lost per kill of 0.74 to 0.93, the same as fire's 0.75 to 0.78. By hour 10 every lightning arm is at 1.4 to 2.9 while fire falls to 0.5 to 0.7. Lightning's damage per kill roughly doubles between clvl 11 and 15. That is where to look. It is not Nova: these arms predate the Nova band (`novaband`, 12-20), so they cast Charged Bolt only (V `profiles.json` bands).

One more correction to both documents: fire is not safer early. By hour 5 the fire arms have 6 deaths [3 to 7] against 2 for lightning. Fire dies early at clvl 1 to 10 (life 89 to 99), then almost stops dying (1 death in hours 5 to 10). Lightning starts clean and degrades.

Arm 6118 (V): the "fire table" on pin `a3f2e9006` cast 35,781 Fire Bolts, 2,165 plain melee attacks and no Fire Ball in its first 600,000 log lines; life at 16 was 151, not 89 to 99; life lost per kill was 2.9 to 3.4. Fire 3007 on the later pin cast 22,470 Fire Bolts and 6,547 Fire Balls with 180 melee attacks. The build-selection fix (`buildsel`, 12-17 12:15) is not an ancestor of 6118's pin (V). So 6118 is not a valid fire counterexample, and it proves a second point: a table name is not evidence of which build ran. Every arm in the experiment must be checked by its cast counts.

Net: R2's "one field" is withdrawn. R2's "the difference is damage taken" stands, now on a better footing (fixed age, pre-boss, 23 against 3, both drink lines). "The build is the cause of the kills" is not shown.

### Objection 3: the flips follow the 12-17 batch; "supply is not the cause" is not shown. Verdict: CONCEDE

Checked (V, `git log` and ancestry): `potpack`, `brokehero2`, `buildsel`, `sleconportal`, `beltroad` and `auraA` are all not ancestors of `a3f2e9006` (12-16 22:56) and all ancestors of `6c033f5d1` (12-17 19:06, the first current-Paladin pin). The sell-junk, revive, kit and tome-first changes carry dates of 12-17 11:37 to 18:07 inside the same window. `sldrink` (12-17 22:56) is in `2e7fd71c3` and not in `4a031b73d`. So the Paladin flip, and the difference between 6118 and the later fire arms, coincide with one day that changed supply rules, build selection and the Paladin aura together. R2 held supply "fixed" only after that day. R2's row "our supply rules are the dominant cause: DOES NOT SURVIVE" is changed to "NOT DECIDED".

What the fixed-age data adds (V): for the Paladin the pre-boss change is pace (clvl 11 to 15 at hour 5) with unchanged purse, damage and potion purchases. A supply-rule change would be expected to move purchases or purse first; an aura or a route change moves pace first. That leans toward execution or route for the Paladin, but it is a lean, not a finding (U): `sleconkit` also changed the Blood Raven gate, which changes the route.

Statistics (V, recomputed): Fisher one-sided, fire 2/3 against lightning 3/20, p = 0.107; against GS 0/5, p = 0.107; with 6118 counted as fire, p = 0.179. C2's figures reproduce. A simulation I ran for arm-level kill rates of 0.67 against 0.15: 4 arms per side give 9 percent power, 8 per side 48 percent. Arm-level kills cannot be the decision metric of any affordable experiment. The attempt-level counts (2/16 against 3/447 at clvl 18 to 20) are C2's (S); they are clustered in 2 seeds and I do not lean on them.

### Objection 4: three "neutral" stages are not neutral; the deep pair depends on the fork. Verdict: CONCEDE

- The journal records read verbs (S `docs/d2d-determinism.md`, C2's read). The Frame changes reads by design. R2 typed `frame2` N and also listed "dedupe by frame id" under the same stage: two typings of one change. Withdrawn.
- Under lockstep the guard runs on the acting goroutine after a step; on Game.exe it is a real goroutine (R2 read the same lines, `internal/bot/loop.go` around 1196 to 1284, and missed the consequence). A lab-engine pair cannot show a concurrency change. Accepted.
- My stall read (section 2.4) sharpens this: the failure that matters most this week lives exactly in the lockstep arrangement (the guard keeps looking while the acting side loops), so "neutral under lockstep" would not have caught it either.
- The deep pair needs the fork's lockstep level install (S). I did not check `docs/forknext.md`; I accept C2's read as S.

Consequence: the Frame, S4 and the deep pair leave the plan (section 4.2). The typing rule survives as a rule for any future stage: neutral means "commands-only compare, lab engine"; it never certifies Game.exe behaviour.

### Objection 5: lanes, capacity, A1 and A3. Verdict: CONCEDE

- Lanes (V, `agent/lanesplit:tools/lanes/lanes.tsv`, longest prefix): `internal/combat`, `internal/town`, `internal/resource` and their knob files (`tuning_combat.go`, `tuning_town.go`, `tuning_resource.go`) go to hero; `internal/bot`, `internal/boss`, `internal/admit`, `internal/arbiter`, `internal/plandata`, `cmd/d2bot`, `tools/knobdump` stay bot; `tools/provingground/rowmetrics.py`, `knobs3way.sh` and `tools/d2ddet/pair.sh` are lab on main and after the split; `tools/ci` is ops; scenario and seed files are commons. R2's "ops" owner for three tool cards was wrong.
- Capacity: section 5.4 sets a budget.
- A1 and A3: rewritten in section 8.

---

## 2. Reconciling E12 and the two addenda

### 2.1 P3, purse by clvl

Accepted and extended by my pass: the purse does not separate killers from non-killers at any level, and it does not separate builds or code generations at hour 5. It is dropped as a detector. It stays on the panel as a reported number only.

### 2.2 P4, the arbiter replay

The 756-line top divergence is the arbiter not seeing a quest objective (`objectiveArea` empty in the tick line, V E12; I saw the same empty field in the RN6181 tick lines). So R2's "36 to 37 percent agreement means a different policy" was partly an unwired input. The useful part stands: 360 lines ask for a resupply and 182 for a gold farm, from the first minute. Neither is evidence that farming would help. Decision unchanged: shadow out of the tick, no flip, no table rewrite.

### 2.3 P5, double drinks

The rates changed with the method: same-kind pairs under one virtual second per 100 potion lines are 14.1 on the 27 current Paladins (8.4 to 18.3), 6.8 on RN6180 and 4.5 on RT6187; on E9's life-only cut 21.4, 14.2 and 10.6 percent. Three things follow:
1. R2's "13 percent in both classes" was one cut on three arms. The Paladin is the worse case, and it kills 27 of 27 anyway. Double drinks are waste, not a cause of failure.
2. A fix is already merged: `drinkgate` (status Verify, "merged, not verified live") found that the one drink path had no spacing and added it (S card). RT6187 runs it and has the lowest rate. The Paladin logs all predate it.
3. So R2's stage S4 (one survival decider) has lost its only measured failure. The right next step is to re-measure on the tip with the four Paladin control arms, not to restructure. The log line still has no `emitter` field (V E12), which is why nobody can say one emitter or two: that is the `causefields` card.

### 2.4 P7 and the stall: what the evidence says now

P7 (V E12): no unbounded wait and no minutes-long single wait exists in the four directories; 7 short sleeps sit in functions without a context; `Clock.Sleep` takes no context. So lane-bot's hypothesis "one call ignores cancellation and never returns" is not supported by the code, and R2 repeated it with too much confidence (I tagged it U but built the `cancelaudit` card on it).

My read of the RN6181 episode (V, lines 16:10:29 to 16:12:00 of the saved log):

| Fact | Value |
|---|---|
| Wall duration of the episode | 90 s (16:10:30.0 to 16:12:00.0) |
| Virtual time that passed | 7,748 s (journal `vtMs` 116,267,280 to 124,015,560), a ratio near 86 against the run's normal 21 (`pace` line) |
| Lockstep steps in a 60 s slice of it | 8,696 steps for 5,391 virtual s: about 620 ms per step, against about 130 ms normally (3.3 ticks per step before, about 15 during) |
| State reads (`dump` verb) during the episode | about 409, against several per step normally |
| Log lines during the episode | only `route waive fire` every 10 virtual minutes (its own rate limit; the source comment says "the guard is asked every poll"), plus periodic `d2dtrace`, `pace`, `gcfacts` |
| Just before | belt empty, tome empty ("no portal source (empty)"), 13 to 14 hostiles, life 66 percent, three passes of "crowd-retreat, step away" in 0.6 wall s, `potion: not drinking because chose crowd-retreat first` |
| At the end | `combat move failed: nav: character is dead`; autopsy `life10s 66, life5s 66, life1s 66`, life trail empty; "last safety action left 7,746,080 ms after its verdict" |

Reading (V for the numbers, U for the cause):
1. It is not a blocked call. The game was stepped the whole time, in steps of about 600 ms, by code that almost never read state and never logged. That is a loop of short sleeps, not one long wait. P7 is consistent with this.
2. The guard was running (the waive check is called from the guard's poll and its rate-limited line kept appearing). So "the watchdog did not fire" is not because nothing looked; whatever looked did not act.
3. The hero was very probably dead for most of it. A Sorceress with 127 life, no potion and 13 Brutes and Carvers at distance 3 does not live two hours; the life readings at 10 s, 5 s and 1 s before the logged death are identical (stale), and the first action after the gap failed with "character is dead". So the true defect may be "a dead hero is not noticed and not respawned while some loop keeps sleeping", which is a different bug from "a leave verdict cannot be carried out".
4. Candidates for a 600 ms cadence in the code (V grep): `internal/nav/gatedoor.go:151` (door-open poll, 600 ms, bounded at 4.8 s per call), `internal/nav/walk.go:704` (600 ms after a door interact), `internal/bot/stepexec.go:222` (approach pause, 6 retries), `internal/combat/fighter.go:1091` (hold skill, 600 ms per tick). Each is bounded per call; an outer caller that retries without logging is what is missing from the picture.

What the goroutine dump settles, exactly: (a) which function the acting goroutine is in, taken twice 30 wall seconds apart: the same stack twice names the loop, a changing stack means a retry chain and names its top frame; (b) whether the guard hook is on the same stack (lockstep) and which branch it takes (only `forceIfLate` after a cancel, as R2 read); (c) whether the hero is dead at dump time (add one `status` read to the sidecar). Until then, no "cancellation audit" card: its premise is unproven.

Consequences for S1: the `agent/crowdtrip` breaker (card TASK-75242, branch ready, V) acts from the guard after 10 virtual minutes without a kill or xp: it casts a portal when a scroll or tome is carried, else takes the chicken exit. In this episode the tome was empty and the hero probably dead, so only the chicken exit would apply, and a save-and-exit of a dead hero is U. The card's live box must include this case, and the invariant must include "hero dead and no respawn started within 60 virtual seconds" (the respawn limit is `RecoverTimeoutSec` 60, S E12).

### 2.5 P6 and the coordinator's addendum: d2d restarts

Relayed by the coordinator from lane-lab (S, RT6188 bot.log, 297 exits over 20,220 ticks): the restart cadence is by design. Every exit is a bot-requested Save and Exit: savepoint 170 (57 percent), newgame 75, chicken or leave game 51, failsafe restart 1; no crash lines. E12's question "normal or fault" is answered: normal. It is not the cause of the stall (in RN6181 `restarts` stayed at 60 through the episode, V).

What it means for cost (V E12 for the CPU figures, U for the product): a steady d2d runs about 0.67 core; the first 5 s of a process cost about 1.14 cores; in E12's sample the first 5 s of all processes were 22.5 percent of d2d CPU. If savepoints are 57 percent of exits, fewer savepoints would remove up to about 13 percent of d2d CPU (0.225 times 0.57), less the Wine start cost that nobody measured. That is a lab-capacity lever, not a bot-structure issue. The three pending owner cards (TASK-1598 to 1600, `bot.savePoint*`) are the place to decide it; I recommend one measured arm pair before changing a default, because a savepoint is also what bounds the xp lost on a death.

### 2.6 The first live CPU profile

Relayed (S): RT6189 at 60 virtual minutes uses 0.30 core; `runAction` 73.6 percent cumulative, nav walk 52 percent. My own read (V, `go tool pprof -peek 'runtime.Callers$'` on `cpu-t60-201222.pprof`): `runtime.Callers` is 1.04 s of 8.99 s (11.6 percent), and 97 percent of it is called from `d2dctl.site` (`internal/d2dctl/journal.go:27`), which resolves the caller's file and line for every control command so the journal can name the call site. That is 11 percent of d2bot CPU spent on a debugging label. d2bot is about a third of an arm's CPU, so the gain is about 3 to 4 percent of an arm. It is cheap (cache the site per program counter, or resolve only when a journal is being written) and worth one small card, not a priority.

R1's performance verdict stands and is firmer: the bot process is 0.30 core and the engine 0.67; nothing in the bot's structure is a first-order CPU cost.

---

## 3. Honest state

### 3.1 The state, with confidence

| # | Statement | Confidence | Basis |
|---|---|---|---|
| 1 | The Paladin clears Andariel on current code: 27 of 27 earned arms, mostly first attempt | High, but stale: no arm on the last two days of main | V rows |
| 2 | The lightning Sorceress (the SoloLeveling-faithful start) fails: 3 kills in 20 earned arms, 4 in the newer groups, all at attempt 19 or later; two of the kills are RED by the stall | High | V rows, S handoff |
| 3 | Her damage taken per kill is about six times the fire build's in game hours 5 to 10, and doubles between clvl 11 and 15 | High for lightning (23 arms); medium for the contrast (3 fire arms, 2 seeds, one pin) | V `pre.json` |
| 4 | The drink row 75/65 does not explain that gap | Medium-high | V GK arms at 55/25 |
| 5 | Whether the build, the pace through the areas, or the 12-17 code decides it is open | Open | sections 1.2, 1.3 |
| 6 | Poverty follows the damage for lightning (purse equal at hour 5, collapses at clvl 13 to 15) and follows the slow grind for the old Paladins | Medium-high | V `pre.json`, E12 P3 |
| 7 | The supply rules do not let a poor hero recover (43 percent of scroll trips return less than the scroll costs) | Medium | S E8 |
| 8 | The stall is a silent loop of about 600 ms sleeps, probably around a dead hero, with the guard alive; cause unknown | Medium on the description, low on the cause | V RN6181 |
| 9 | Bloat is real: 575 knobs (V count in `docs/knobs.md`), 96 default 0, 35 dark-type play rows against a cap of 5 (S E3), 20 trip callers (S E8) | High | |
| 10 | Bloat is not a first-order cause of the Sorceress result or of CPU cost | Medium-high | no measured failure traces to it; profile V |
| 11 | Seven fixes merged on 12-20 (drinkgate, bossgoldgate, tpbuyfirst, bosstriplog, novaband, and others) are all "merged, not verified live" | High | V cards |
| 12 | The project cannot prove a refactor of survival, trips or the boss neutral past level 4, and cannot on Game.exe at all | High | S E6, C2 |

### 3.2 What changed since R1 and since R2

- R1 said "supply spiral" was the cause. R2 withdrew that and said "execution first, readable from the purse". R3: the damage gap is real and early; the purse reading and the causal ordering were over-claimed; supply as a cause is undecided, not refuted.
- R2 proposed about 50 cards in nine stages. R3 keeps 16 small cards now and a list of postponed items with triggers. The reasons are C2's (neutrality cannot be proven, lanes split the seams, no measured failure behind most stages) and one of mine: the only S4 failure already has a fix on the tip.
- The stall was "an action ignores cancellation" in R2. It is now "a silent sleep loop, hero probably dead".
- New since R2 (S handoff): RT6187 is the first GREEN kill on the RT tip (attempt 23); kills are GREEN RN6180 and RT6187, RED-with-kill RN6181 and RG3-6198. pprof routes merged. Lane split queued.

### 3.3 What we do not know

1. Fire on today's code. 2. Why lightning's damage per kill doubles at clvl 11 to 15 (areas reached sooner with 115 life, Charged Bolt's working distance, the low-mana fallback to a level 1 Fire Bolt that card `sorcattack` found, a dead mercenary). 3. The loop behind the stall. 4. Which 12-17 change made the Paladin fast. 5. Whether the Paladin still holds on the tip. 6. Whether a poor hero can recover under any rule set we have. 7. The live effect of each 12-20 fix.

---

## 4. The decision list

### 4.1 Approve NOW (smallest valuable set)

Every item has a measured failure or is an instrument another item needs. Card detail is in section 5.1.

| # | Item | Why now | Type |
|---|---|---|---|
| 1 | Stall: merge `crowdtrip`, take the goroutine dumps, add the stall invariants, then fix the loop the dump names | 2 of 4 killing arms RED; root cause unknown; 7,748 virtual seconds of silent stepping (V) | failure fix |
| 2 | Survival fallthrough (`leavefall`): a leave verdict that cannot be carried out falls to the next rung | the hero chose "crowd-retreat" and "crowd-abandon" with an empty tome and an empty belt and repeated it (V RN6181); 151 drink-against-leave disagreements per arm (S E9) | failure fix, behaviour |
| 3 | Portal guard estimate from observed damage (R2's S5, as a data fix) | "expected damage 17,691 over 6.0 s" for a hero with 127 life (V RN6181 log line); 7 to 12 refused casts per vh on lightning against 0.1 to 0.2 on fire (R2 pass, 4 logs) | failure fix, behaviour |
| 4 | Mana trip rule aligned to SoloLeveling (zero mana potions in the belt, purse above 500, a tome) | ours fires under 2 potions with a 60 gold gate (S E10, R2 read `internal/town/chores.go:99-108`); 43 percent of scroll trips return less than a scroll (S E8); owner rule "follow SoloLeveling unless proven bad" | failure fix, behaviour |
| 5 | Drink threshold: one source, starting with an offline golden of what every consumer reads today (lightning 75/65 in the fighter and guard, the knobs 55/25 in the 12 Runner call sites) | two sources for one quantity (V R2 code read); the golden is the proof any later change needs | instrument, then behaviour |
| 6 | `emitter` and `cause` on every potion, safety and trip line | E8, E9, E12 all had to guess emitters from time proximity; 25 percent of trips never write a trip line (S E8) | instrument |
| 7 | Panel on fixed-age, pre-boss windows (section 6) | the old panel read an outcome; every behaviour card above needs a valid reading | instrument |
| 8 | Lever freeze (section 5.5) and census passes P1 (dead), P2 (graduated), P3 (duplicate) | 575 knobs; these three passes delete only what has no reader, never varies, or is held twice | hygiene |
| 9 | Arbiter shadow out of the tick | costs a shadow evaluation per tick; its quest input is unwired; the dark row's review date passed on 12-17 (S) | hygiene, needs A5 |
| 10 | One reference configuration check (`cfg3way`) and the repo determinism pair with a commands-only compare (`detpair`) | P1 to P3 deletions need the pair; arms must stop carrying undeclared knobs | instrument |

Two items from C2's list are changed:
- Pack buffer: NOT approved. It was built, measured and withdrawn: on 24 pooled seeds deaths rose from 8 to 15 with the buffer on, and the caster rows were set to none (S card `packbuffer`, status Done). R2 and C2 both listed it as a fix without reading that card. It returns only with a new reading on the new panel.
- Rejuvenation line (Sorceress 40 against SoloLeveling's 50, S E10): a copy error, irrelevant before rejuvenation potions exist in the belt (clvl 31 by our belt table, S E10). Fold it into item 5's per-class row as a value, no card of its own.

### 4.2 POSTPONE, with the exact trigger that un-postpones

| Item (R2 name) | Trigger to start | Why not now |
|---|---|---|
| One survival decider (S4) | On the tip, with `drinkgate` and `causefields` in, same-kind life-potion pairs inside 1 virtual second are still above 8 percent of life potions in at least 3 of 4 Paladin control arms AND the `emitter` field shows two emitters in more than half of the pairs | its one measured failure has a merged fix; a lab-engine pair cannot prove it safe on Game.exe |
| The Frame (S2 first half) | Two different owners need the same derived fact in the same week and a card would otherwise add a 13th local memo; or S4 is triggered | changes read records, so it is a behaviour change with no measured failure behind it |
| Trip gateway (S3) | After item 6 lands: more than 15 percent of town entries still carry no cause, or item 4's reading shows per-reason gates fighting each other | the neutral half is mostly item 6; the behaviour half is item 4 |
| One admission (S6) | An earned arm is held by `hold:not_ready` for more than 2 vh in total while the act gate row says go (the count was 7,355 refusals on RN6180, S; nobody has shown one is wrong) | no measured failure |
| Deep determinism pair | The fork's lockstep level install is on the fork's private remote, AND a stage that needs it has been triggered | depends on fork work; nothing in the NOW set needs it |
| Coverage arms, knob-hit census, passes P4 (cold) and P5 (rank) | The owner answers A1 after the class and act opening settles, and P1 to P3 are done | deleting cold branches now deletes what Act 2 and the other classes need next week; survival branches are never deleted on coverage alone |
| Per-class tunable sheet of about 60 values | P3 done and the drink-source card merged: then the sheet has its first real rows | premature as a target |
| Farm gold when poor (one arm) | The Sorceress experiment shows the tip's reference build still goes poor before clvl 16 | the arbiter replay cannot say whether it helps (E12 P4) |
| d2d process reuse or fewer savepoints | One measured arm pair shows more than 10 percent arm CPU saved with xp lost per death not worse | lab-capacity lever; owner cards TASK-1598 to 1600 already hold it |

### 4.3 DROP, and why

| Item | Why |
|---|---|
| Intent table rewrite of the goal chain (S7) | no measured failure; rewrites the hot file `internal/bot/goal.go` for weeks; the arbiter's disagreement was mostly an unwired input (E12 P4) |
| Runner state split (S8) | mechanical, unprovable on Game.exe, no failure attached |
| Gate G3 "no new stage while an old path is alive 7 days" | replaced: at most two open switches; a switch older than 14 days is reverted, not waited on |
| A3 "promote the arm knobs to the shipped default" | changes shipped behaviour with no reading, on knobs carried only by deficit arms (C2 4.5); replaced by "drop them from new arms" |
| "Regime from purse" and the regime line 300; gate G6 as written | the purse is the same at hour 5 and reflects the outcome later (section 1.1) |
| "Kills" as a claim of any architecture card | arm-level kills need hundreds of arms; the claim moves to the Sorceress experiment and is still not a kill-rate claim |
| `cancelaudit` as R2 wrote it | premise (a call that ignores its context) not supported by the code read (E12 P7) or the log (section 2.4); replaced by "fix the loop the dump names" |
| Pack buffer for casters | measured worse (section 4.1) |

---

## 5. The first 7 days

### 5.1 Cards, in order

Model: Sonnet unless marked. Size S = under 150 lines of Go plus tests, M = up to 400. "Lane" is the owner AFTER the lane split (section 5.3). B = behaviour card (needs a panel reading), N = no behaviour change.

| # | Card | Lane | Owns | Model, size | Depends on | Acceptance | Proof |
|---|---|---|---|---|---|---|---|
| 1 | `crowdtrip` (TASK-75242, branch `agent/crowdtrip` at `f5483024d4`, ready) | bot | as on the card | done | none | as on the card, plus one added live box: the breaker's behaviour when the hero is dead and the tome is empty is observed and written down | queue it today; live box on the RT6189 to 6191 group |
| 2 | `stalldump` (probe, no code) | lab | run results only | Haiku for the collection, the lab lead reads | pprof routes (merged) | on the next episode over 1,216 s: two goroutine dumps 30 wall seconds apart, one `status` read (is the hero dead), the `d2dtrace` step and dump counters before and after; the acting goroutine's top 10 frames pasted on the card | the dump files under `<arm>/pprof/` |
| 3 | `stallroot` | bot or hero, by the frame the dump names | the file of that loop and its test | Sonnet, S to M | 2 | a rig test reproduces the silent loop (hero dead or pinned, empty tome, empty belt, 13 hostiles) and ends inside 60 virtual seconds with a logged action; written for the Sorceress and the Paladin | the rig test fails before and passes after; B card: zero `mode-no-exit` over 1,216 s in the next 6 lightning arms |
| 4 | `stallinv` | bot | `internal/bot/invariants.go`, test | Sonnet, S | none | three journal invariants: hero dead with no respawn action for 60 virtual s; one safety verdict repeated 3 times with no executed action; more than 30 virtual s in the field with no state read. Each writes `stall` with the step name. No new knob (constants) | fires on the recorded RN6181 window replayed through a rig; count appears on the panel |
| 5 | `leavefall` | hero | `internal/combat/safety.go`, `internal/combat/fighter.go`, tests | Sonnet, M | none (file after the lane split merges) | when a leave action cannot run (no scroll and tome empty, or the portal guard refuses), the decider returns the next rung in the same look: drink if the belt has a potion, else step away or keep fighting, else leave the game at the chicken line; "not drinking because chose crowd-X first" is gone when the leave cannot run; tests on the Sorceress and the Paladin | rig of the RN6181 state (life 66 percent, belt 0, tome 0, 13 hostiles): an action inside 5 virtual s, no verdict repeated more than twice. B gate in section 6.3 |
| 6 | `causefields-hero` | hero | `internal/combat/fighter.go` and the potion and safety log sites | Sonnet, S | none | every `combat potion`, `safety decision` and portal cast line carries `emitter` (guard, fight, boss) and `cause`; no decision changes | unit test per emitter; N: commands-only pair identical |
| 7 | `causefields-bot` | bot | `internal/bot/loop.go` (not a hot file), `cmd/d2bot/d2dwire.go` | Sonnet, S | 6 | every town entry writes one line with a cause (the 25 percent that write none today included) | count of town entries equals count of cause lines on one saved-seed run |
| 8 | `panel2` | lab path, worker briefed by the coordinator (section 5.3) | `tools/provingground/rowmetrics.py`, its test | Sonnet, M | none | one command over a run or night folder prints, per arm: the build actually cast (top 3 skills by count), and for the window game hour 5 to 10 and cumulative to hour 5: life lost per kill, healing and mana potions bought per vh, scrolls per vh, deaths, clvl at hour 5 and 10, purse at hour 10; per Andariel attempt: clvl, gold, lowest boss life. Reads `.zst` by stream | reproduces my `pre.json` numbers for fire 3007, GS4, RN6180 and Paladin 6140 within 2 percent |
| 9 | `threatobs` | hero | `internal/combat/fighter.go` (portal cast guard), test | Sonnet, M | 8 for the reading | the cast guard's expected damage is bounded by the damage observed over the last seconds (the static estimate is only a prior before the first hit); tested against two builds; no new knob; `castGuardMode` values keep working until a reading says which to delete | rig: the RN6181 line (17,691 expected, life 127) no longer refuses when observed damage is under the life left. B gate in section 6.3 |
| 10 | `shadowout` | bot | `internal/bot/shadow.go`, `internal/env/tuning_bot.go`, `data/darklaunch` row | Sonnet, S | A5 answered | the shadow is not evaluated on the tick in measured runs or the app; the replay test stays; the dark row is closed | commands-only pair identical; CPU profile shows the shadow frames gone |
| 11 | `manatripgate` | hero | `internal/town/chores.go`, test, contract `town-basics` if it names the rule | Sonnet, S | 8 | the mana trip fires on SoloLeveling's three conditions; the old 60 gold gate is deleted in the same card (net minus one lever) | two-build unit test. B gate in section 6.3 |
| 12 | `linesgold` | hero | `internal/combat/drinkrule.go`, `internal/resource/tuning.go`, a golden under testdata | Sonnet, M | none | an offline golden table: for every profile and both modes, the value each consumer reads today, under a purpose name; lightning 75/65 on the fighter and guard path, the knobs on the Runner path; unknown class or profile is an error | `go test`; a deliberate one-value change fails it. N |
| 13 | `cfg3way` | lab path plus ops | `tools/provingground/knobs3way.sh`, a check under `tools/ci` | Sonnet, S | A3 answered | prints code default against app preset against arm baseline; fails when an arm carries a knob outside the row and a declared list | run on main: lists today's differences |
| 14 | `detpair` | lab path | `tools/d2ddet/pair.sh` | Sonnet, S | none | the repo script has the private copy's switches; compare is commands-only (read verbs ignored) and says so in its output; six runs on seed 23 identical to the last tick or the known freeze race is listed | the stretch-5 record repeated on main |
| 15 | `census1` (dead) and `census2` (graduated) | bot and hero, one card per lane per pass | the knob files of that lane, `docs/knobs.md` | Sonnet, M each | 14 | P1: knobs with no reader deleted. P2: switches whose default is on and that no preset, arm, mode row or handicap profile ever sets off become code. The knob count falls and is printed on the card | compile, tests, commands-only pair |
| 16 | `ctlsite` (optional, last) | bot | `internal/d2dctl/journal.go` | Sonnet, S | none | the call-site label is resolved once per program counter (cache), or only when a journal is written | CPU profile: `runtime.Callers` under 2 percent (11.6 percent today, V) |

Order by day (two to three workers, bot work wins ties): day 1: 1, 2, 4, 8 and the decision card. Day 2 to 3: 5, 6, 12. Day 3 to 4: 3 (when a dump exists), 7, 9. Day 4 to 6: 10 and 13 (when answered), 11, 14. Day 6 to 7: 15, then 16. P3 (duplicates) starts in week 2 on top of `linesgold`.

### 5.2 Already running or merged (V unless marked)

| Thing | State |
|---|---|
| pprof goroutine, heap and allocs routes (TASK-75243) | merged, `37260e60c7` on main |
| `crowdtrip` breaker (TASK-75242) | branch ready, not queued; adds `bot.crowdTripBreakMin` (default 10, on) |
| RT6189 to RT6191 with the pprof sidecar and a stall trigger at 1,216 s | running (S handoff 20:10); this is card 2's data source |
| `drinkgate`, `bossgoldgate`, `tpbuyfirst`, `bosstriplog`, `novaband` | merged, status Verify, all "merged, not verified live" |
| Lane split (`agent/lanesplit`, ADR 0045) | queued behind the cleanup shards (S handoff) |
| `packbuffer` | Done; caster rows carry no buffer after the lab reading |
| Nothing named `leavefall`, `stallinv`, `manatrip`, `cancelaudit` exists on main | V grep of `backlog/tasks` |

### 5.3 Lanes after the split, and whether to wait for it

- The split is a manifest and label change; no code moves (ADR 0045, Rollback section). It is queued today. File the hero-side cards (5, 6, 9, 11, 12 and the hero half of 15) AFTER it merges so they are born with `lane-hero` and clean `owns:`; a card filed before would be relabelled by the script anyway, but a card whose `owns:` crosses the seam becomes "mixed" and stalls. Cards 1, 2, 4, 7, 10, 16 are bot or lab and do not wait.
- Do not wait for a hero lane SESSION. During the pilot the coordinator briefs one worker per card for non-ui lanes; a hero session starts "when the owner or coordinator decides" (ADR 0045). The stage does not need it.
- Each card above stays inside one lane on purpose. The two real seams are `leavefall` (hero) with the guard that calls it (bot, `internal/bot/loop.go`), and `causefields` (split into 6 and 7). Per ADR 0045 item 5 the hero card lands first with main green alone, then the bot card.
- Three tool cards (8, 13, 14) sit on lab paths, and the lab lead may not write code. Two ways out, coordinator's choice, no owner decision needed (ADR 0045: "the owner or the coordinator may move a package later with one manifest line"): the coordinator briefs a worker on a `lane-lab` card while the lab lead only consumes the tool (my recommendation, no manifest change), or a manifest line moves `tools/provingground/rowmetrics.py`, `knobs3way.sh` and `tools/d2ddet/` to ops.
- `internal/bot/goal.go` (the one hot file on the bot side) is touched by no card in this list.

### 5.4 Lab capacity: a budget

Facts: the worker host has 16 cores; 8 arms were alive at load 17 to 22; new arms start only when the 5-minute load is under 20 (S handoff). A steady arm is about 1 core (d2d 0.67, V E12; d2bot 0.30, S profile), more while it restarts. A full verdict arm runs 40 to 67 vh, about 2 to 4.5 wall hours. Parallel preflights pushed the load to 88 once (S).

Budget for this plan (U for the arithmetic; lane-lab owns the real schedule):

| Use | Arms in week 1 | Length | Arm wall hours |
|---|---|---|---|
| Sorceress experiment (section 7) | 11 | first read at 10 vh, then on to the row budget | about 35 |
| Paladin control on the tip, once | 4 | about 8 vh each | about 3 |
| Stall and behaviour gates (cards 3, 5, 9, 11) | 0 new: read on lane-lab's own lightning groups (6 arms per group, already planned) | | 0 |
| Total new starts | 15 | | about 38 |

Rules: at most 4 of the host's concurrent arm slots belong to this plan at any time; the rest stay with lane-lab's recert, Act 2 and other-class work. No behaviour card gets its own arm group in week 1: cards 3, 5, 9 and 11 ride on consecutive lightning groups, ONE card per group, so a reading has one cause. That caps the plan at about two behaviour readings per day and is the real speed limit, not the card count. R2's week 1 (25 to 30 arms) is withdrawn.

### 5.5 The freeze rule lane-bot, lane-hero and lane-lab get today

Text to send as it stands:

1. No new knob for play behaviour, default on or off, unless the same card deletes one in the same knob file. The count in `docs/knobs.md` (575 today) may not rise.
2. A fix for a measured failure is exempt from rule 1 for ONE knob, if the card names the failure (arm, log line, count), names the panel metric it should move and the reading before, and carries a removal date at most 14 days out. On that date the knob becomes a constant or the card is reverted. `bot.crowdTripBreakMin` on `crowdtrip` is accepted under this rule; its date is 14 days after merge.
3. A value SoloLeveling also has goes into the class or profile data with their value and file line beside it. It is not a knob.
4. An arm runs the scenario row and nothing else. A treatment knob is one knob, declared in `ARM.txt`, with its control arm on the same pin and seed set. The four baseline knobs (`bot.castGuardMode`, `route.brokeWaiveMin`, `bot.deathPauseResumeMin`, `quests.autoRetryNoCap`) are not carried by new arms once A3 is answered.
5. One behaviour change per arm group. Two fixes that land the same day are read on two consecutive groups, or the reading is recorded as "bundle, not attributed".
6. No default flips without a reading on the new panel. "Merged, not verified live" cards are not counted as fixed in any state summary.
7. Nothing in this freeze blocks a revert.

---

## 6. Measurement plan (corrected)

### 6.1 The panel: fixed age, before the boss

Rule: a mechanism is read in a window every arm passes through at the same age and before any boss attempt. Whole-log medians and "at clvl 16" reads are not used to accept or reject anything.

| Metric | Unit | Window | Baseline today (V `pre.json`) | Use |
|---|---|---|---|---|
| Life lost per monster killed | life points per kill | game hour 5 to 10 | Sorceress fire 0.56 [0.35 to 0.59] n=3; lightning 3.50 [2.11 to 4.77] n=23; old Paladin 4.87 [3.27 to 7.04] n=8 | primary for the Sorceress; compare within a class only (a melee class takes hits by design) |
| Healing potions bought | per vh | hour 5 to 10 | fire 1.6; lightning 36.6 [7.8 to 52.2] | secondary |
| Deaths | count | hour 5 to 10 | fire 1 [0 to 1]; lightning 8 [2 to 12] | secondary |
| Pace | clvl at hour 5 | cumulative | current Paladin 15 [13 to 16] n=26; old Paladin 11 [10 to 12] n=10; lightning 12; fire 10 | primary for the Paladin control |
| Scrolls bought | per vh | hour 5 to 10 | fire 7.4; lightning 23.8 | supply cards |
| Purse | gold, median | hour 5 to 10 and at the first attempt | reported only | not a detector |
| Build executed | top 3 attack skills by cast count | whole log | fire: Fire Bolt, Fire Ball; 6118: Fire Bolt, melee | validity check of every arm |
| Per Andariel attempt | clvl, gold at entry, lowest boss life, end cause | each attempt | 371 lightning attempts were below clvl 18 (S C2) | the only boss metric; kills are reported with a Wilson interval and decide nothing |
| Structure counters | same-kind life-potion pairs under 1 virtual s per 100 life potions; `stall` invariant count; town entries without a cause; portal casts refused per vh; scroll trips returning less than a scroll costs | whole log | 21.4 Paladin, 14.2 RN6180, 10.6 RT6187 (E12); 2 of 4 killing arms; 25 percent (S E8); 7 to 12 (4 logs); 43 percent (S E8) | card gates |

Sample sizes. For an effect the size of fire against lightning (a factor of 6 with no overlap) 3 to 4 arms per side are enough. For a 30 percent shift in lightning's life lost per kill (spread about 20 percent of the mean, from the range 2.1 to 4.8 around 3.5) about 8 arms per side at alpha 0.05 and power 0.8; with 6 arms a card can only be judged on a shift of about 40 percent. Deaths need 30 or more arms per side and are reported, not gated. Arm-level kills: 8 arms per side give 48 percent power for 0.67 against 0.15 (V simulation); never a gate.

Validation the new panel has passed on saved arms: fire against lightning (disjoint, 3 against 23, both drink lines); old against current Paladin by pace (disjoint, 10 against 26). Not passed: any prediction of which lightning arm gets a kill; anything on the tip.

### 6.2 C2's three probes: order and what each result changes

| Order | Probe | Status | A result that changes something |
|---|---|---|---|
| 1 | Pre-boss trajectory panel over the saved logs | DONE in this round for the 68 earned and GS logs (`pre.py`); card `panel2` makes it a tool and extends it to all 186 | It already changed the plan: purse dropped, damage per kill adopted, the drink-row explanation rejected, 6118 invalidated |
| 2 | Boss-entry read: why lightning attempts at clvl 14 to 16; which table 6118 applied | Half done (V): the row sets `quests.andarielGateLevel 0`, the quest step ran at clvl 14 on GS3, 6118 cast no Fire Ball. Left: whether the tap or the board started it, 1 hour, Haiku | If sub-18 attempts cost more than they teach (gold at entry 28 to 86 on GS arms, S C2), the owner's 12-18 "no level gate" decision deserves one arm pair with `quests.andarielGateLevel 18`; put it on the decision card, do not change it silently |
| 3 | Drink-row swap on fire (3 arms with the knobs 75/65) | Folded into the experiment as cell C (section 7) | If fire's healing purchases jump above 15 per vh with the row, the row is a cost lever worth a card; if its life lost per kill also rises above 1.8, my section 1.2 rejection is wrong and supply policy moves to the front |

### 6.3 Gates for the four behaviour cards (fixed before the arms run)

Each is read on one lightning group of 6 arms against the previous group on the same row, window hour 5 to 10 unless stated.

| Card | Must move | Must not get worse |
|---|---|---|
| `stallroot` (with `crowdtrip`) | zero `mode-no-exit` episodes over 1,216 s; `stall` invariant count reported | deaths in the window not above the previous group's maximum |
| `leavefall` | safety verdicts repeated 3 times with no action: down by at least 80 percent | life lost per kill not above the previous group's median plus 20 percent |
| `threatobs` | portal casts refused per vh under 2 (7 to 12 today) | deaths during a portal cast not above the previous group (16 and 23 per arm on two arms, S R2) |
| `manatripgate` | scroll trips returning less than a scroll costs under 25 percent (43 today); scrolls bought per vh down at least 25 percent | mana back-offs per vh and life lost per kill not above the previous median plus 20 percent |

Paladin control: 4 arms on the tip once this week, then 4 after every second behaviour card. Envelope: 4 of 4 kills; clvl at hour 5 at least 13 in all four; life at 16 equal to 250. It only says "the easy case did not break"; it cannot see a Sorceress regression (C2 4.4, accepted).

---

## 7. The Sorceress question

### 7.1 What the evidence says about fire against lightning

1. Lightning (`sololeveling_sorceress_start`, SoloLeveling's build before their level 28 respec) is the faithful build and the one that fails here: 23 arms on 8 pins, life lost per kill 2.1 to 4.8 in hours 5 to 10, healing purchases 8 to 52 per vh, poor from clvl 13 to 15, kills only at attempt 19 or later (V).
2. Fire (`sololeveling_sorceress_leveling`, their post-respec build used from level 2) on pin `2e7fd71c3`: 3 arms, 2 seeds, life lost per kill 0.35 to 0.59, healing purchases under 2.2 per vh, 2 kills at attempts 2 and 11 (V). It levels half as fast (clvl 13 against 15 at hour 10; first attempt at 36 to 47 vh) and dies more in the first five hours.
3. The gap is not the drink row (GK arms) and not the boss (it precedes it). It is not Nova (the arms predate the Nova band).
4. It could still be: the 12-17 code rather than the build (6118 shows the same table name behaving like lightning before `buildsel`); pace (lightning is two levels ahead at hour 10 with about the same life, in harder areas); the seeds (2 fire seeds).
5. Nothing on fire exists on today's tip, where the Nova band, the drink gate and three supply fixes are new.

### 7.2 The smallest decisive experiment

| | |
|---|---|
| Pin | one commit of main for all arms, chosen by lane-lab when the slots are free; must contain `crowdtrip` so a stall does not eat an arm |
| Cells | A: fire, row `level.fresh-andariel-sorc-b`, 4 arms. B: lightning (the tip's `lightning_nova` profile), row `level.fresh-andariel-sorc-b-recert`, 4 arms. C: fire plus the arm knobs `combat.drinkLifePct 75` and `combat.drinkManaPct 65`, 3 arms |
| Seeds | the same 4 fresh seeds in A and B and 3 of them in C, registered for both rows before the start so the runs label Earned (3009 to 3011 are registered for the fire row and unused, S R2; lane-lab says whether the same numbers can be registered on the recert row; if not, 4 new numbers on both) |
| Knobs | none beyond the row, except cell C's two. No arm baseline knobs. `D2BOT_PPROF_HTTP=1` allowed on all or none |
| Validity check per arm | top attack skills by count: A and C must show Fire Bolt and Fire Ball with melee under 2 percent of attacks; B must show Charged Bolt and, from clvl 12, Nova. An arm that fails is void and replaced once |
| Read 1 (the decision) | at game hour 10 of every arm, about 30 to 40 wall minutes after start: life lost per kill in hours 5 to 10 (primary), healing potions bought per vh (secondary) |
| Read 2 (information) | arms run on to the row budget: per attempt at clvl 18 or more, lowest boss life and end cause; kills with intervals |
| Cost | 11 arms; about 8 arm wall hours to read 1, about 35 to the end; at most 4 slots at once, so two waves |

Decision rule, fixed now:
- BUILD CONFIRMED: at least 3 of 4 arms in A at or under 1.0 life lost per kill AND at least 3 of 4 in B at or above 1.8. (Historic values: 0.35 to 0.59 and 2.11 to 4.77; the lines sit in the empty gap.)
- NOT THE BUILD: at least 3 of 4 in A at or above 1.8. Then the old fire result was the pin or the seeds; the build question closes and the pace and supply questions open.
- LIGHTNING FIXED ON THE TIP: at least 3 of 4 in B at or under 1.0. Then the 12-20 fixes did it; keep lightning and run a recert group.
- Anything else is "unclear", reported as such, and the only permitted follow-up is 4 more arms in the unclear cell.
- Cell C: drink row is a cost lever if C's healing purchases are at least 15 per vh while A's stay under 5; it is a damage cause only if C's life lost per kill is at or above 1.8.

What it cannot decide: kills (underpowered by design), and why lightning degrades at clvl 11 to 15. That second question gets one read-only probe only if the owner keeps lightning (A6): for 4 saved lightning logs, life lost per kill by area and by clvl band, hero-to-target distance at cast, share of level 1 Fire Bolt fallback casts, mercenary alive share. Half a day, Sonnet.

### 7.3 What the owner must decide (A6)

If BUILD CONFIRMED: which build is the Act 1 Sorceress reference. The owner's rule is "follow SoloLeveling unless proven bad". The experiment would be that proof for OUR executor, not for the build as such. Options and consequences are in section 8, A6. My recommendation: make fire the measured reference for the Act 1 recert now, and keep lightning as a non-reference build with the one read-only probe, because the recert and everything that waits on a green Sorceress (Act 1 open for the class, Act 2) is blocked on kills, and fire is the only Sorceress configuration that has produced early ones.

---

## 8. Owner questions, popup-ready

Each: the question, the choices, my recommendation (marked R), and what each answer sets in motion.

**A1. What may the lever census delete?**
- (a) R: Only knobs with no reader, switches that never vary, and duplicates of one quantity (passes P1 to P3). Nothing is deleted because it is "unused in Act 1". Consequence: the count falls by a modest, safe amount (U: perhaps 50 to 100); no path for Act 2 or another class is touched; P4 and P5 wait.
- (b) Also delete code that never runs in Act 1 on two classes. Consequence: a much lower count, and a real risk of deleting what the Act 2 and other-class work opened this week needs. C2 called this unsafe; I agree.
- (c) No deletions, freeze only. Consequence: 575 stays; the freeze still stops growth.

**A2. What does "a neutral change" have to prove?**
- (a) R: Identical COMMANDS on the lab engine for the same seed (reads ignored), plus unit tests; and it is never called safe for Game.exe on that basis. A change to survival timing or cancellation is always a behaviour card. Consequence: small refactors stay cheap; survival restructuring needs a panel reading.
- (b) Byte-identical journal including reads. Consequence: almost no refactor can pass; R2's Frame could not.
- (c) Unit tests only. Consequence: cheaper, and the three stalled consolidations show where that leads.

**A3. The four arm baseline knobs (`castGuardMode`, `brokeWaiveMin 30`, `deathPauseResumeMin 30`, `autoRetryNoCap 1`).**
- (a) R: Drop them from all new arms; arms run the row only. Any of them that someone wants as a default goes through one behaviour card with a reading. Consequence: new groups are not directly comparable with the Nova, RG3 and RT groups; one bridging group (4 arms with, 4 without) can be bought if wanted.
- (b) Keep them on arms as they are. Consequence: what is measured keeps differing from what ships; `cfg3way` will list it forever.
- (c) Promote them to the shipped default (R2's recommendation, withdrawn). Consequence: shipped behaviour changes on knobs that only deficit arms carried, without a reading.

**A4. Handicap profiles (they move about 373 knobs, S E3).**
- (a) R: Decide later; the census passes P1 to P3 do not need the answer. Consequence: none this week.
- (b) Out of scope. Consequence: P2 can treat "only a handicap profile sets it off" as "never varies" and delete more.
- (c) In scope. Consequence: those knobs are protected from P2.

**A5. The intent arbiter (ADR 0020).**
- (a) R: Take the shadow out of the tick; keep the replay test; ADR 0020 gets a status line "shadow retired 2026-12; the goal chain stays the controller; no flip planned". Consequence: card `shadowout`; the dark row closes; nobody plans work on the arbiter as a controller.
- (b) Keep the shadow running. Consequence: a cost per tick and a dark row past its review date, for a signal whose main disagreement is an unwired input.
- (c) Wire its quest input and re-evaluate. Consequence: two or more cards on a mechanism with no measured failure behind it; I do not recommend it under the freeze.

**A6. The Sorceress Act 1 reference build (asked again only after the experiment reads).**
- Now: approve the 11-arm experiment, yes or no. R: yes.
- If BUILD CONFIRMED: (a) R: fire is the reference for the recert and for Act 1 green; lightning stays available, with one read-only probe into why it takes damage. Consequence: a deliberate, documented deviation from SoloLeveling's order of builds, justified by a reading on our executor. (b) Keep lightning as the reference and fund the execution probe first. Consequence: the recert stays red for at least another week; faithful to SoloLeveling. (c) Both builds must be green before Act 1 counts as open for the class. Consequence: the slowest path.
- If NOT THE BUILD or LIGHTNING FIXED: no build decision is needed; lightning stays.

---

## 9. Stop gates, and what would change my direction

| Gate | Trigger | Consequence |
|---|---|---|
| H1 Stall | after `crowdtrip` and `stallroot`, any `mode-no-exit` episode over 1,216 s in 6 arms | no other behaviour card is read until it is understood; a stalled arm's metrics are void from the stall on |
| H2 Attribution | two behaviour changes land in one arm group | the reading is recorded as "bundle"; neither card is marked verified |
| H3 Paladin | the control breaks its envelope (section 6.3) | revert the last behaviour card; no retry without a written cause |
| H4 Open switches | more than two temporary switches or exempt knobs open, or one older than 14 days | the oldest is reverted before a new one merges |
| H5 Lever count | `docs/knobs.md` above 575 at any merge, outside rule 2 of the freeze | the merge is held |
| H6 Panel | the fixed-age panel fails to separate cell A from cell B when their outcomes differ clearly (for example A kills at attempts under 12 and B does not, with overlapping life lost per kill) | the panel is not used as a gate until repaired; behaviour cards wait |
| H7 Capacity | this plan holds more than 4 concurrent arm slots, or a preflight storm pushes the 5-minute load over 30 | the plan's arms yield first |

What would change the direction:
1. If the experiment says BUILD CONFIRMED and fire then kills at a useful rate on the tip, the Sorceress problem is a data decision, and the structural work stays at the NOW set indefinitely.
2. If fire also fails on the tip, the 12-17 to 12-20 code is the suspect; the next step is a bisect on the fire row between `2e7fd71c3` and the tip with the hour-10 read (about 5 pins, 2 arms each), not architecture.
3. If the NOW fixes land, the stall is gone, lightning's damage per kill is unchanged and the probe finds the cause inside the fight loop's positioning, then the combat loop for casters is what needs redesign, and R1's option D (a SoloLeveling-shaped play core) becomes a live question for that one loop.
4. If two postponed triggers of section 4.2 fire in the same month (for example S4 and the trip gateway), that is evidence the seams themselves cost failures, and a staged consolidation should be planned again, starting from R2's section 3 with C2's corrections.
5. I would return to something like R2's programme only with (4). Bloat alone, without a failure traced to it, does not justify it.

---

## 10. Method and limits of this round

- Verified by me: sections 1 and 2 as tagged; the 68-log pass; pins and ancestry; profiles at the pin; the stall window of RN6181 (one of the two stalled arms; RG3-6198 not read); the CPU profile peek; the board, the two branches, ADR 0045.
- Taken from others (S): E8 scroll accounting, E9 emitter counts, E3 lever classes, E6 determinism state, C2's attempt-level counts and its read of `docs/d2d-determinism.md` and `docs/forknext.md`, lane-lab's exit census and profile summary, the content of the 12-20 fix cards.
- Weak points: fire is 3 arms on 2 seeds; "hero probably dead during the stall" is an inference from stale life readings and the first error after the gap; `lifeLost` is the `minute` line's per-minute field and I did not read how it is accumulated (a death or a potion inside the minute could distort it, U); the life-lost baseline for lightning mixes 8 pins; capacity arithmetic is rough; the census yield (50 to 100) is a guess.
- Process note: my log pass ran once as a plain background process at nice 19 with a 40-minute limit (it finished in under two minutes and has exited); it was not started through `tools/agentrun.sh`. Nothing else was started. No helper agents were used.
- Files: this document; `~/.cache/tick/archreview/scratch/r3/pre.py` and `pre.json` (per-arm snapshots, reusable as the `panel2` golden).

---

## Annex A. C2's scorecard rows marked disagree, postpone or drop: my verdict on each

| C2 row | C2 said | R3 verdict | Evidence |
|---|---|---|---|
| Crux 1 "execution first" | DISAGREE: undecided | PARTLY. "Damage taken differs by build before the boss" is supported (section 1.2). "Execution first, policy second" as a causal order, and any kill claim, are withdrawn | `pre.json`; p = 0.107 |
| G1 (3 fire against 3 lightning, no knobs) | DISAGREE: cannot attribute | CONCEDE. Replaced by the 11-arm experiment with a third cell and a pre-set rule (section 7) | section 1.2 |
| G3 "delete in 7 days or stop" | DISAGREE | CONCEDE. Replaced by gate H4 (two open switches, revert at 14 days) | queue and capacity facts, S handoff |
| A1 "Act 1, two classes is the pruning scope" | DISAGREE, unsafe | CONCEDE. Rewritten: P1 to P3 only (section 8) | Act 2 and other-class cards are on the board today (V `plan.py`: act2*, amazon*, barb*, druid*, necro* cards) |
| A3 "promote the arm knobs" | DISAGREE | CONCEDE. Drop them from arms | they were carried only by deficit groups (V `ARM.txt` knobs in rows) |
| S4 one survival decider | POSTPONE | CONCEDE, with a numeric trigger (section 4.2) | `drinkgate` merged; E12 P5 |
| S6 one admission | POSTPONE | CONCEDE, with a trigger | no measured failure |
| P4 and P5 coverage deletion | POSTPONE | CONCEDE | section 4.2 |
| S7 intent table | DROP | CONCEDE; keep only `shadowout` | E12 P4: unwired quest input |
| S8 Runner state split | DROP | CONCEDE | no failure attached |

Where I do not follow C2: (i) its reading that the drink row could explain the fire against lightning mechanism numbers (rejected, section 1.2); (ii) "the Paladin deficit appears after the boss starts beating the hero" (it appears during the grind from clvl 16 to 18, before the first attempt, section 1.1); (iii) the pack buffer as an approve-now fix (measured worse, section 4.1); (iv) `detpair` and `cfg3way` are kept but placed after the failure fixes, not beside them.
