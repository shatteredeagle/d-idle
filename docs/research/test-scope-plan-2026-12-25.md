# Test scope plan: four scope tiers, a long-run recipe, and the Verify backlog mapped onto them (2026-12-25)

> status: current, 2026-12-25 (coordinator brief, owner request for a planner on 2026-12-25). Docs only: nothing was run, built or changed; logs and ledgers were only read. Sibling: [pg-focus-plan-2026-12-25.md](pg-focus-plan-2026-12-25.md) (branch agent/pgfocus; the Proving Ground row-level plan, not repeated here). Consumer: the coordinator, to cut cards. This doc needs a card that owns it (`ownscheck`); the coordinator cuts it.

Tags: **V** = read or computed by me this session (file or command named), **S** = read in a named doc, not recomputed, **U** = estimate or not verified. Tier judgments of cards are mine from the card's `live_check` text (text V, judgment S).

Sources read (V): the pgfocus plan, `docs/process/run-labels.md`, AGENTS.md "The live games", `docs/research/class-survival-2026-12-24.md`, `docs/research/architecture-review-2026-12-20/R3-final.md` sections 5.4 to 6.1, `docs/research/act2-verification-plan-2026-12-23.md` section 6, headers of `tools/provingground/{rowmetrics.py,stopread.sh,stallwatch.sh,knobs3way.sh,arms.txt}`, `internal/scenario/scenario.go` (pre fields), the arm ledgers under `~/.cache/andyrecert/night-2026-12-2{3,4}-*`, one Barbarian and one Amazon arm log of night AF, the lane-ops triage `~/.cache/tick/verify-plan-2026-12-25.md` and `lane-lab-verify-arms-2026-12-25.md`, and the 396 cards in status Verify on `origin/main` f1164d9450. Read only in outline: `docs/contracts/soak-gates.md`, `upstream-1-5-scenario-runner-plan.md` (section 0), `docs/process/proving-ground.md` (tier table). Not found: `docs/research/sr-*.md` (the `sr-*` records are under `docs/probes/`; S via pgfocus). Not read: `docs/contracts/upstream-pr.md`, `cmd/d2scenario` Go code, `andyrecert.sh`.

## 0. Answers in short

- **Two days of long arms cost 356.7 arm-hours and 26 percent of that produced a GREEN verdict (V).** 103 ledger lines of nights 2026-12-23 and 12-24: GREEN 92.7 h, RED 168.1 h, VOID 95.9 h. 37 non-GREEN arms ran to 3,800 virtual minutes or more and cost 242.5 h, of which 213.8 h came after virtual minute 600 (the existing decision read of `stopread.sh`).
- **The slots are half used (V).** At most 12 arms ran at once, the mean over the 64 h span was 5.6. Night AF alone carried six different bot pins across 32 arms (`ARM.txt` pin lines), so cells of that night cannot be compared with each other.
- **The Barbarian supply question cost 61.1 arm-hours in one night (6 arms, 9.1 to 11.1 h each) and returned 4 RED and 2 VOID, none of them a reading of the rule itself (V).** A focused scenario answers "does the rule fire from that state" in minutes; the long arm is needed only for "does it lower deaths in play".
- **Most Verify cards do not need their own run.** Of the 213 cards in Verify created since 2026-12-18, 67 need no game at all, 63 can be read off any long arm that carries a fixed signal set and an assert table, 27 fit a focused scenario or a segment run, and 41 name a comparison (section 7).
- **Recommendation:** one night pin, one control group per class shared by all dark-knob groups, a `SIGNALS.json` per arm, and a card-to-assert table evaluated on every arm. The pilot for the Barbarian go-home rule is a scope-tier 1 row (section 4).

## 1. Tier model

Name clash (V `docs/process/proving-ground.md`, `pg-ops-pgnightly.md`): the Proving Ground already uses `fast/full/nightly` and T0 to T4. To avoid a second meaning I call the tiers of this plan **scope tiers S0 to S3**. Mapping: S0 = `go test` and the PG smoke (T0, T1, no game); S1 = PG fast/full rows and the world-tier ScenarioRunner; S2 = `*.from-earned-save` rows and the door bench; S3 = the earned fresh arms (T4 act runs, the Andariel recert, `act2v.*.fresh`).

| | S0 offline rig | S1 focused scenario | S2 segment run | S3 long earned arm |
|---|---|---|---|---|
| What it is | Go tests with `mem.Fake`, fixtures, `httptest`; `d2scenario smoke`; launcher dry-runs; reads of stored logs | (a) world-tier ScenarioRunner: fixed commands, checkpoint hash and event log; (b) a short bot row from a declared `pre` state | one act, one boss or one door from an earned milestone save (`pre.from_save`; milestones `den-done`, `clvl-12`, `cain-freed`, `before-andariel`, V `earned/milestones.json`) | a fresh hero played to a boss or level on the shipping engine |
| May prove | a decision function returns X for input Y; wiring; data tables; two-build rule; a log or panel tool reads a stored arm correctly | (a) an engine fact; (b) "from this state the bot does X" (rule fires, order of actions, no loop) | "a played hero at this milestone clears the segment"; boss tactics; a comparison where the earlier game is not the subject | pace, deaths per run, economy over hours, class reaches the boss by play, release and gate claims |
| May NOT prove | anything about the game or timing | that play reaches that state; rates; balance | fresh-start pace; G1 "8 of 10 from a fresh hero" (owner question, pgfocus Q4) | a single mechanism, unless the arm logs it |
| Evidence label (run-labels.md) | none (`verified: offline`) | (a) none: hash equality, an engine claim. (b) Unverified when `pre` writes anything beyond a gear tier or a gate profile (`life_pct`, items, position, skills: CHEATED); Verified with a gear tier only; Verified from gate with a `gate_profile`. Mechanics evidence only; AGENTS.md names such a row a regression test | Earned when the save is from the earned corpus and no other setup write is made (`d2scenario validate` refuses mixes, S pgfocus); else as S1 | Earned (fresh hero, zero writes, registered seed, clean tree on main, scored equip) |
| Duration (wall) | seconds to minutes | PG rows median 56 to 375 s (S pgfocus table); target under 5 min | Paladin `from-earned-save` and palrepl-size arms 0.4 to 0.8 h (V, AF cell PR); target under 90 min | median 2.7 h, p75 5.2 h, p90 7.9 h, max 11.1 h (V, 103 lines) |
| Cost | none | one lab slot for minutes | one slot, about 1 core | one slot for hours; a fresh registered seed per arm |
| Cadence | every change, before the report | per change that touches the rule (`touches`), plus nightly for rows GREEN at least once | nightly filler in free slots; per change for boss or door work | nightly recipe (section 3); G1 and release rows weekly and per release candidate |
| Owner | the lane of the code (bot, hero, api; `tools/lanes/check.py`) | lane-lab owns rows and runs (`tools/provingground`, `internal/scenario`, `cmd/d2scenario` are lab, V `check.py --lane-of`); the hero or bot lane supplies the assert text | lane-lab | lane-lab runs; hero and bot lanes read their signals; coordinator closes cards |

Which claims need an earned zero-write run (CRUTCH RULE and EARNED EVIDENCE, V AGENTS.md):

1. Any claim of play progress ("the Barbarian enters Act 2"), any gate, baseline, soak or release reading: S3 (or S2 only if the owner accepts chained earned starts).
2. "Change X lowers deaths, trips, gold spend or time": an Earned comparison (S3, or S2 when the effect lives inside one segment). Deaths are reported, not gated, below 30 arms per side (S R3 6.1).
3. A behaviour change to play is Done only with an earned or zero-write run. So an S1 row from a CHEATED setup never closes such a card alone: it shows the rule fires, and the card closes when an earned arm logs the same rule firing with zero writes (the assert table of section 3.2).
4. Needs no earned run: engine facts (S1a), pure wiring and data (S0), tooling that reads logs (S0 on a stored arm), a must-fail check that a scenario discriminates.

Rule for placing a new check: take the lowest tier whose "may prove" column contains the claim; a higher tier is added only for the part the lower one cannot prove.

## 2. What a long arm logs today

Read from one Barbarian arm of night AF (`SXBT6713`, first 300 MB of the bot log, message counts) and its ledger line (V), plus class-survival (S).

| # | Signal (per arm, and per class group) | Source today | State |
|---|---|---|---|
| 1 | Identity: pin, engine, row, seed, cell, knobs, `config_hash`, build table, label, writes after start | `ARM.txt`, `ledger.jsonl`, `effcfg.json`, `results.json`, `table` on the `minute` line | V logged |
| 2 | Pace: clvl at virtual hour 5 and 10, split minutes (`den`, `before_andariel`, ...), virtual minutes to the goal | `minute` line (`clvl`, `xp`, `age`), `split` lines (S) | V logged; panel reads clvl at hour 5 (S R3 6.1) |
| 3 | Deaths: count, per 1,000 virtual min, per boss run, by area and killer, flat-low-life deaths with no potion | `deaths` on `minute`; `character died` with `killer`, `lifeTrail10s`, `beltHP`, `packHP` (S); `boss run` lines | V logged; "per boss run" and "flat low, no potion" are not in the panel (U): panel card |
| 4 | Refusals per virtual hour, by reason | `step refused` (3,548 lines in the sample, V); `combat escape blocked` (S) | logged; no per-hour rate by reason in any report (U): panel card |
| 5 | Supply: potions used and bought by tier, belt and pack counts, trips per virtual hour, scrolls bought, gold and stash gold, share of trips that return with less than a scroll costs | `minute` (`potionsUsed`, `packHP`, `packMP`, `beltBoxes`, `tp`, `gold`, `stashGold`), `shop: bought`, `mana trip: bought`, `town entry`, `trip budget: trip done` | V logged |
| 6 | Stalls: frozen-clock stall, `mode-no-exit` and `stall` invariant hits, paused minutes, the stall dump | `stallwatch.sh` writes STALLED to `RUN.txt` (V script); invariant hits in `results.json` asserts (V); dump by cards stalldump and stalldump2 | watchdog V; the dump is not yet seen on a real episode (both cards in Verify, V) |
| 7 | Bow and ammo state | `combat weapon problem, not attacking` with `why`, `weapon`, `ammo` (V, Amazon arm SXA26717); `worn at zone entry` (V message, fields U) | only logged when it is already a problem. Missing: weapon class and ammo count on the `minute` line: **log card (hero)** |
| 8 | Time to kill | `killtime` (7,050 lines, V), `combat fight` (`sec`, `casts`, `end`), `combat obs dps` per boss fight (1,970 lines, V) | V logged; no per-clvl-band median in the panel (U) |
| 9 | Build executed: top attack skills by engage share, planner agreement | `journal` engage lines (S), `planner shadow` (V message) | V logged; panel has "build executed" (S R3 6.1) |
| 10 | Boss attempts: runs, end cause, lowest boss life, clvl and gold at entry | `boss run`, `boss view`, decisions (S) | logged |
| 11 | Hit source | killer at death only (S). `minute` has `dmgTaken`, `hitsTaken`, `lifeLost` (V) with no source | **log card only if cheap**: damage taken per monster class in `area summary` (message V, fields U). Without it, hit source stays a death-line read |
| 12 | Engine health: restarts, nav stuck and bounce counts, pace and host load | `minute` (`restarts`, `bounces`), `nav stuck`, ledger `pace`, `load1` | V logged |

The gap is not logging, it is the report: nothing writes these twelve as one file per arm. `rowmetrics.py --panel --json` is the closest (V header), and `stopread.sh` already expects a `results.json` with `life_lost_per_kill`, `potions_bought_per_vh`, `boss_decisions`, `paused`, `stalled`, with field names it marks U.

## 3. Making long runs worth more

### 3.1 The fixed report

Every arm writes `SIGNALS.json` at the minute-600 read and at the end (rows of section 2, fixed keys, plus `pin`, `cell`, `seed`). A night writes one table: rows = signals, columns = cells, with the class control beside each treatment. This is an extension of `rowmetrics.py --panel` (lane-lab) and can be built and tested on the stored arms.

### 3.2 The assert table (one long run closes many cards)

A data file, one line per Verify card: card id, merge commit, class filter, the knob that must be on (if any), and one of: `count(pattern) >= n`, `count(pattern) == 0`, `metric op value`, `metric not worse than control by more than band`. An evaluator runs over every finished arm and writes per card PASS, FAIL or NOT-EXERCISED with the count, the first virtual minute, the arm id, pin, seed, label and writes after start. That is the evidence sentence the Verify closing rule asks for (S `docs/probes/verify-matrix-2026-12-17.md` section 4 via the lane-ops plan). Two guards: the card's merge commit must be an ancestor of the arm's pin, and the knob must read on in `effcfg.json`; otherwise the row is NOT-EXERCISED, never PASS. A `== 0` assert also needs proof the path was reachable (a companion `count(trigger) >= 1`), or absence proves nothing.

### 3.3 The recipe

1. **One pin per night.** The newest `origin/main` commit that passed the queue at launch time; every arm of the night uses it, and the seed register is present in that checkout (else Unverified). Night AF used six pins (V): that is six unrelated experiments.
2. **Groups, declared in `arms.txt`** (the `knobs3way.sh check` already refuses an undeclared knob, V): group C = the pin with shipped defaults, per class; group D1..Dk = the pin plus ONE named dark knob (or one named knob set that is a single card). No control tree is built per change: the control is the same binary with the knob off. A change that wants an A/B therefore ships as a dark knob or a data-row switch (inside R3 freeze rule 2: one knob, a removal date).
3. **Seeds.** A seed is spent once. A classic pair costs 2n seeds per change; k dark groups against one shared control cost (k+1)n. For the 12 lane-ops G2 cards at 3 seeds that is 39 arms instead of 72. Registered seed entries today: 653 in 64 files (V count of `seeds` keys); how many are unspent is U and needs a ledger join (action 4).
4. **Attribution when several default-on changes ride on one pin.** In order: (a) each change is judged first on its own mechanism assert (its line fires, its own metric moves), which does not depend on the other changes; (b) the outcome metrics (deaths, pace, supply) of group C are compared with the rolling control of the last three night pins for the same class and row, and recorded as "bundle, not attributed" (R3 rule 5 wording); (c) only if the bundle moves an outcome metric outside the band of the rolling control does lane-lab bisect, and only then is a pair built on two pins. A bundle reading never flips a default and never closes an outcome card.
5. **A pair is still needed when:** the claim is an outcome (deaths, time, gold) and the change has no dark knob; the expected effect is under the noise (R3 6.1: about 8 arms per side for a 30 percent shift, S); a default flip of a safety rule; a gate or release claim. Everything else rides.
6. **Stop and cap.** Non-sentinel arms stop at the minute-600 read when the read decides (`stopread.sh group`, exists, V); one sentinel per group runs on. A fresh arm's virtual budget is set so it ends inside the window at the loaded pace (median pace 13.6 virtual per wall minute, 9.8 to 11.6 on the busy nights, V): at pace 10 an 8 h window holds 4,800 virtual minutes, so a 6,000-minute row cannot finish in it and the five SIGINT-cut arms of AF and AC ended VOID with no label (V reasons "stopped by request"). Rows that need more start from an earned save (S2).

### 3.4 Batch schedule

Window and limits are the lab rules (night window, load gate 30 on the 16-core worker host, 12 slots shown possible, coordinator facts). Proposal:

| Slots | Use | Length |
|---|---|---|
| 6 | group C: control per class, 2 classes per night at 3 seeds, rotating so each class is controlled every third night; the Paladin and the Sorceress keep 1 seed every night as canaries | to the cap |
| 4 | dark groups D1, D2 (2 seeds each beside the same night's control of that class) | stop at the read, 1 sentinel |
| 2 | backfill queue: S2 segment rows and S1 rows, started whenever a slot frees and the 5-minute load is under the gate | under 90 min each |

A slot that frees is refilled from a queue file by the launcher; today the mean is 5.6 of 12 (V), and GREEN arms end after a median of 1.8 h (V), so the first wave leaves most of the window empty. Heavy jobs (whole-repo race, builds, queue preflights beyond one) stay out of the window (S act2 plan section 6).

## 4. Pilots

### 4.1 Pilot 1: the Barbarian go-home rule (approved in principle)

Subject (S cards supplyknob TASK-75766, supplywire TASK-75769, supplyarm TASK-75767; I did not read `internal/town/chores.go`, so the exact rule text is U): with `town.classSupply` 1 the Barbarian row sets `beltTrigger 0`, `tripMinHPPotions 4`. The finding it answers: 8 of 16 Barbarian deaths on seed 6712 were flat low-life walks, 6 with no potion at all (S class-survival section 5).

- **Tier:** S1b, a Proving Ground row (`tools/provingground/scenarios/`, lane-lab), plus one S3 assert for the earned half.
- **Start state (`pre`, all fields exist in `internal/scenario/scenario.go`, V):** Barbarian, level 18 with the class gear tier, `gold: 40`, `belt: []`, no potions in the pack, `life_pct: 63`, standing in a field one walk from a waypoint with monsters in reach; two variants: one town portal scroll in the tome, and none.
- **CRUTCH:** every write is a ledgered `pre` verb on the lab d2d before `runstart`; the bot's d2d refuses gated verbs; the row asserts `no_writes` (writes after start: 0). `life_pct` is outside the gate profile (V run-labels.md section 6), so the row is tagged CHEATED and prints **Unverified**: a regression test, mechanics evidence only, never progress evidence.
- **Asserts (treatment, knob 1):** (1) a `town entry` line within 3 virtual minutes of the start whose cause names supply; (2) no `combat fight start` between the start and that town entry other than fights forced on the way (count at most 1); (3) no `character died`; (4) the hero does not leave town with zero healing potions while life is under 60 percent (40 gold buys one Minor Healing at 30, S class-survival 1.3; the row asserts the purchase or a hold, whichever the card defines: U, hero lane supplies the line); (5) `no_writes`.
- **Must-fail arm:** the same row with `town.classSupply` 0 must NOT satisfy assert 1 (else the row does not discriminate and is dropped). **Second build:** the same state for a Sorceress must follow her own row (two-build rule), asserted on her row's trigger.
- **Budget:** 5 virtual minutes, target 4 wall minutes per run (drill rows run 115 to 200 s median, S pgfocus). 3 seeds x 2 knob states x 2 classes = 12 runs, about 40 slot-minutes at parallel 2 (U).
- **Earned half (S3, free):** assert-table row "flat low-life deaths with `beltHP 0` and `packHP 0` per run, Barbarian, treatment group not above control" on the next Barbarian group. The card closes only on this.

### 4.2 Two more pilots

| Candidate (card) | Tier | Check | Why this tier |
|---|---|---|---|
| **Quiver reserve** (quivercheck TASK-75802) | S1b, plus an S3 `== 0` assert | Amazon in town with gold for a bow but not for arrows: no bow bought without arrow money; a worn launcher with `ammo 0` makes the next trip buy arrows first; zero `launcher without quiver` lines in 5 virtual minutes | the card says the sell guard `launcherToWear` has no discriminating offline test (S card result); the S0 tests for the other two causes exist. Note: `combat weapon problem ... launcher without quiver` lines are still present in Amazon arm SXA26717 on 2026-12-25 (V); whether that arm's pin contains the fix is U: check before closing |
| **Portal timing** (portalms TASK-75790: `bot.portalCastMs` and `bot.portalWalkMs` 3000 to 2000) | S1b, plus S3 free signals | Sorceress and Paladin at a safe spot cast and take a town portal 20 times: p90 cast-to-town at most 4,000 virtual ms, zero missed entries | a timing constant against the engine; the guard decision is already S0 (card evidence). Whether the world-tier runner can time the portal without the bot is U (no cast op read) |
| Paladin potion check (slpaldrink TASK-75596) | S3 free signal only | drink lines of a Paladin arm show the 75/55 thresholds | S0 test exists; the claim left is "it happens in play", which any Paladin arm shows |
| Necromancer start build (necroslstart TASK-75215) | S3 only | `table` on the `minute` line names the SoloLeveling table (free); "is it better than the summoner" needs a pair | a build is a pace and survival claim over hours; no short scenario can carry it |

## 5. Cost model

| Number | Value | Tag |
|---|---|---|
| Long arms, nights 12-23 and 12-24 | 103 ledger lines, 356.7 arm-hours; GREEN 44 (92.7 h), RED 35 (168.1 h), VOID 19 (95.9 h), BLOCKED 5 | V |
| Label | 79 Earned, 24 Unverified | V |
| RED reason | 27 of 35 are `boss_killed ... got 0 lines` (Andariel 15, Radament 12): the arm ran to its cap | V |
| Non-GREEN arms of 3,800+ virtual minutes | 37 arms, 242.5 h; 213.8 h of it after minute 600 | V |
| Stop at the read, 1 sentinel in 4 | up to about 160 h of those 213.8 h | U (upper bound: a boss-kill row is not decided at minute 600; holds only for rows whose question is a panel metric) |
| Barbarian supply question, night AF | 6 arms, 61.1 h, no reading of the rule | V |
| Same mechanism at S1 | about 0.7 h of one slot | U |
| Concurrency | max 12, mean 5.6 over 64.2 h | V |
| Seeds | 66 distinct in the two nights; 20 seeds appear on more than one ledger line | V (whether each reuse kept its label was not checked, U) |
| Proving Ground, 3 weeks | 118.6 h wall; RED 41.9 h; `level.fresh-*` VOID 19.7 h | S pgfocus |
| Verify cards of the last 7 days readable for free from arms | 63 (59 free signal + 4 stored-log); at the median arm of 2.74 h each, 173 arm-hours if every card got its own arm | V count, U product (assumes each path fires in an ordinary arm) |
| lane-ops group G2 | 12 paired cards, "one night of 6 slots" each = 12 nights; with a shared control 39 arms | S lane-ops, arithmetic V |

Moving down a tier saves, per item: a mechanism question S3 to S1 saves one arm group (6 arms at the 2.7 h median = 16 h, at the Barbarian's 10 h = 61 h, V figures); an Act 2 row S3 to S2 (start from the `before-andariel` or an Act 2 entry save) saves the Act 1 replay, 1,000 to 2,400 virtual minutes per arm (S class-survival split minutes), about 1.5 to 4 h at pace 10 (U). I give no weekly total: the two nights were an exceptional burst, and a weekly figure would be the sample times a guessed number of nights.

## 6. Risks and how to detect them

| Risk | Detection |
|---|---|
| **Attribution mistake**: a bundle's gain is credited to one card | the evaluator writes "bundle, not attributed" for every outcome metric unless the arm is in a one-knob group; an outcome card cannot be closed from group C; one pin per night is checked at launch |
| **Setup-state realism**: an S1 state that play never reaches (63 percent life with a full-quality kit and 40 gold) | derive every S1 start state from a stored earned log line (for pilot 1: the death lines of seed 6712) and cite the line in the row; the S3 assert reports how often play enters the state; NOT-EXERCISED three nights running means the state is unreal or rare: review the row |
| **Survivorship bias in logs**: arms that die early, stall or are cut contribute fewer lines; VOID arms are dropped | fixed-age windows (panel rule, S R3 6.1); every table prints arms started, judged, VOID and cut, and the stored-log sources the lane-ops plan picked are GREEN arms only (V its table): a `== 0` assert read on GREEN arms only is biased, so the evaluator runs on RED arms too |
| **Absence asserts** pass because the path never ran | the companion trigger count (3.2) |
| **Seed exhaustion** | a spent-seed report (register joined with all ledgers) printed by the launcher; refuse a night whose plan needs more unspent seeds than exist for a row |
| **Stale pin**: a card closed on an arm that did not contain it | ancestor check in the evaluator |
| **Stop-read hides late failures** (a stall at hour 30) | the sentinel arm; stall and `mode-no-exit` asserts are read on sentinels and on the weekly full-length rows only |
| **Load skews timing** (load 28 median, 70 max, V) | every timing assert is in virtual time; wall-time asserts are not allowed in the table |

## 7. The Verify backlog on these tiers (owner addition)

State (V, my count on `origin/main` f1164d9450): 396 cards in status Verify (the lane-ops plan counted 324 a few hours earlier, S); 213 of them were created on or after 2026-12-18. The lane-ops plan classed the 136 older than 14 days (S); verifybatch1 is merged and verifybatch2 (branch `agent/verifybatch2`, 42 files, notes on 33 cards, TASK-25755 Done, V `git log`) handled its classes 1 and 2.

### 7.1 The older 136 (lane-ops classes) on scope tiers

| lane-ops class | Cards | Scope tier that closes it | Label of the evidence |
|---|---|---|---|
| 1 offline | 10 | S0 | `verified: offline` |
| 2 stored-log read | 38 | S3 for free: the assert table over stored arms (rows already listed with patterns in the lane-ops plan) | Earned (the arm's), if pin and knob guards hold |
| G1 Proving Ground | 24 | S1b; the board, vault and town-plan rows among them (bsmnight, boardsidestart, bsm7, vaultreveal, vaultwire, equipswap, sellall, townnight) fit S0 by pgfocus class A' | Unverified (CHEATED setup): closes mechanism cards only |
| G2 paired Earned | 12 | S3, as dark groups on a shared control (earnedsave TASK-22600 is S2) | Earned |
| G3 Act 2 and hard events | 9 | S3 for navact25, navbridge, act2fix, durielaura, andykit (free signals on an Act 2 arm); the three drills (act2temple, bossdone, act2handin) are S1b; cellar3gate is a capture, S1 | Earned; drills Unverified |
| G4 fork engine | 16 | S1b on an engine pin with the capability; questbot, auraupkeep, respecgear are S3 free signals once the pin has it | as the row's setup |
| G5 soak, fault, flip | 10 | S2-sized sandbox runs; faultstall and faultsoak are their own soak rows | Unverified or Earned by setup |
| G6 platform hands-on | 7 | none of the tiers | owner or hardware |
| G7 sandbox drills | 10 | S1b for the drills; palzeal, prereq, beltplan, stopstartunpark, fightdesk are S3 free signals | by setup |

### 7.2 The 213 cards of the last 7 days

Counts by tier (V text of each card's `live_check` or open criteria; tier S, by keyword and then by hand for the unclear ones; the pair/free split is by comparison words in the text and is the least certain line):

| Tier | Cards | What closes them |
|---|---|---|
| No test tier: process, tooling or owner-read (lane-ops cards such as procq, lockcap, startstamp, the groom and ADR cards, the three `sl*` decision docs) | 38 | the coordinator, on the named observation or the owner's read; not lab work |
| S0 (docs-only, CI job green, widget goldens, dry-runs, build-file start) | 29 | the named command; `verified: offline` |
| S3 stored-log read | 4 | `rowmetrics --panel` on the named stored arm (econstall, panel2, bossrunmetric, ticklogfix) |
| S3 free signal ("the next arm logs X", "an earned run shows Y") | 59 | the assert table on any arm whose pin contains the card |
| S3 comparison ("not above control", "fewer than", "vs") | 41 | a dark group against the shared control, or the rolling class baseline when the text names an old seed (6212, 6186) |
| S1 (journal pair compares, wire checks, a state-specific bot check) | 16 | one short slot each |
| S2 (door bench family, `from-earned-save` reruns) | 11 | segment runs in the backfill slots |
| No `live_check` text and no open criterion | 15 | card hygiene first (necroslstart, stallinv, darkrows, slandgate, slroadfloors, slshop, slpaldrink, slchoreorder, giveupfix, supplyknob, supplywire, slsorcdefault, stalldump2, portalms, quivercheck); most are S3 free signals plus the pilots of section 4 |

So 67 of 213 need no game, 63 ride for free, 27 are short, and 41 need a designed comparison. The signal rows of section 2 that carry the free cards (examples by card name, not the full 63): row 5 supply: manatriplog, kitrelaxlog, potiontier, potionpackbelt, belthprootcause, amazonrebuy, amazonrebuybot; row 7 bow and ammo: amaquiver, amazonlauncher, amazoncastbug, amazonbowup, quivercheck; row 10 boss attempts: bosstry, bosstriplog, bossrun-cancel-race, bossrun-elapsed-clock, amazonandyrow, necrogate, obsdps; row 6 stalls: stalldump, stalldump2, crowdtrip, restockloop, stopread; row 9 build executed: necroband, slband-ratchet, slband-sltables, drustartband-hero, barbduals, skillkey, sldrink, sldrink-one-hero, sldrink-one-bot, necroslstart, slsorcdefault; row 5 town entry cause: causefields-hero, causefields-portal, portalwire, portalstale, backfieldhero, backfieldbot, returnfieldwalk; row 1 identity and rows: palrepl, act2rows1, act2rows2, act2seeds2, act2entryrow, act2row2, firesorcrows, amazonassassinrows, gsarm, gswire, gsarmlog, gsadapter.

### 7.3 Top 30 by value (cheap first, then cards on this week's changes)

Durations are U unless a V source is named. "Read" = no new run.

| # | Card | Title (short) | Tier | Check | Duration |
|---|---|---|---|---|---|
| 1 | TASK-75465 fixred-dualwire | leveler panic without tables | S0 | main CI test job green on the merge commit | read |
| 2 | TASK-75538 fixred-gearstate | same, gear state | S0 | same | read |
| 3 | TASK-75357 silentsorcb | d2bot starts with each build file | S0 | table test over the shipped build files | minutes |
| 4 | TASK-75455 armspause | launcher prints the pause knob | S0 | launcher dry-run and `knobs3way.sh check` | minutes |
| 5 | TASK-75249 cfg3way, TASK-75330 cfg3arm | undeclared knob refuses the arm | S0 | seeded bad arm, dry | minutes |
| 6 | TASK-75469 bossready-ui, TASK-75473 notifyui | widget tests and goldens | S0 (ui lane, lab Mac) | `tools/ci/ui-gates.sh` | minutes |
| 7 | TASK-75462 manatriplog | `mana trip: bought` per trip | S3 read | 303 such lines in arm SXBT6713 (V); confirm pin ancestry | read |
| 8 | TASK-75460 obsdps | `combat obs dps` per boss fight | S3 read | 1,970 lines in the same arm (V); check one per boss fight | read |
| 9 | TASK-75299 palrepl | 5 registered seeds, one pin, Earned | S3 read | AF cell PR: 6393 to 6397, 4 GREEN, 1 RED (`mode-no-exit`), all Earned (V) | read |
| 10 | TASK-75778 firesorcrows | 4-seed smoke of the Act 2 Sorceress row | S3 read | AF cell S2: 2 GREEN, 2 VOID, rows load (V) | read |
| 11 | TASK-75450 econstall | `paused_min` on SXB6115 | S3 stored | `rowmetrics.py --panel` | minutes |
| 12 | TASK-75247 panel2, TASK-75390 bossrunmetric | panel matches a hand read; boss runs non-zero | S3 stored | panel on one AF arm against a grep | minutes |
| 13 | TASK-75738 ticklogfix | no bare retreat key in `fight.tick` | S3 read | grep one arm on a pin with the fix | read |
| 14 | TASK-75215 necroslstart, TASK-75777 slsorcdefault | default start builds | S3 read | `table` on the first `minute` line of a fresh Necromancer and Sorceress arm (AF cells NC2, A) | read |
| 15 | TASK-75775 firedefault | 3+ seeds, Andariel killed, under 50 deaths | S3 | AF cell A has 2 GREEN seeds (V); one more seed | one arm, 2 to 3 h (V) |
| 16 | TASK-75802 quivercheck | no `launcher without quiver` | S1 + S3 | pilot 4.2; the line still appears on 12-25 (V): possible FAIL | 0.5 h |
| 17 | TASK-75766 supplyknob, TASK-75769 supplywire | class supply rows | S1 + S3 | pilot 4.1, then the Barbarian dark group | 0.7 h, then one group |
| 18 | TASK-75790 portalms | portal cast and walk 2,000 ms | S1 + S3 | pilot 4.2 | 0.5 h |
| 19 | TASK-75736 portalstale | no `standing portal leads elsewhere` loop | S3 read | 533 such lines in SXBT6713 (V): possible FAIL, check the pin | read |
| 20 | TASK-75596 slpaldrink | Paladin drinks at 75/55 | S3 read | drink lines of a Paladin arm (AF cell PR) | read |
| 21 | TASK-75349 stallroot3 | broke Sorceress farms a walkable field | S1 | clvl 18, no scroll, under 190 gold | minutes |
| 22 | TASK-75404 shopsecondweapon | Barbarian buys a second weapon at clvl 18 | S1 | one shop visit row | minutes |
| 23 | TASK-75518 andyhold | Start tap leaves the chunk held | S1 | board tap row | minutes |
| 24 | TASK-75271, 75331, 75332, 75352, 75353 census | commands-only pair identical | S1 | `tools/d2ddet/pair.sh --compare` on two recorded journals | minutes each |
| 25 | TASK-75363 jnllean | lean journal equals full | S1 | one Paladin scenario in both modes | minutes |
| 26 | TASK-75707 act2fix1, TASK-75709 act2fix2 | Act 2 judging fixes | S2 | rerun `act2v.paladin.r1.from-earned-save` 6700 | under 2 h (U) |
| 27 | TASK-75386 doorreconcile, TASK-75445 doorladder, TASK-75374 doorvariants | door bench grid | S2 | `doorbench.sh` from the merged tree | backfill slots |
| 28 | TASK-75266, 75328, 75334 causefields, portalwire | emitter and cause on town entries | S3 free | share of `town entry` lines with a cause | read on the next pin |
| 29 | TASK-75244 stalldump, TASK-75788 stalldump2 | dump on a stall | S3 free | first stall episode of any arm | waits for an episode |
| 30 | TASK-75096 leavetime | `combat.leaveTime` 1 against 0 | S3 pair | dark group D1 on the shared control | one group |

### 7.4 Cards that cannot close by any tier: defer or close

- **Platform hands-on (lane-ops G6, 7 cards: uxwins1, macdmg, notiftray, linuxtray, appfresh, openwait, macnotify):** need the owner's hardware or a tagged release. Recommend a release-checklist status (Deferred), out of the Verify count.
- **Fork-capability chains (itemsvc TASK-9301, choiceboard, choiceservice, planrespecgold, k1layout, vaultpay, equipv2):** blocked on an engine pin with the capability. Defer with the capability name as the trigger.
- **Frozen scope:** the cheated Act 2 drills (act2temple TASK-1023, bossdone TASK-1044, act2handin TASK-1045) no longer count as progress evidence (freeze 2026-12-14): close as regression tests with that wording or defer; arbloop TASK-1034 names a frozen third-class seed; viewerfps TASK-536 is closable offline only (ADR 0043, S lane-ops).
- **Looks like FAIL, not Verify (S lane-ops "odd findings", plus two of mine):** replan TASK-1143, builddrift TASK-8330, beltgrade TASK-2476 and beltslotlift TASK-5420 on old pins; portalstale and quivercheck above. Re-read on a current pin, then reopen or close; do not leave them in Verify.
- **Process and owner-read cards (38 of the last 7 days):** not evidence work; the coordinator closes them on the observation. Superseded: necrodefault TASK-74539 by necroslstart (S card text).

### 7.5 Closing order

1. S0 and the process class (10 + 29 + 38): no lab time. 2. Stored-log reads with the evaluator on nights 12-23 and 12-24 (38 old + the free 63, as far as the pins contain them). 3. The first recipe night: free-signal cards on its pin, and the first dark groups for the comparison cards. 4. S1 rows (16 + G1 24 + the pilots) in the backfill slots. 5. S2 segments. 6. Remaining comparisons, 2 dark groups per night. 7. Defer list.

## 8. Ordered actions (offline-buildable first)

| # | Action | Lane | Needs a game? |
|---|---|---|---|
| 1 | `SIGNALS.json`: extend `rowmetrics.py --panel --json` to the twelve signals; test on stored arms | lab | no |
| 2 | Assert table and evaluator with the pin-ancestor, knob-on and trigger-count guards; first rows = the lane-ops class 2 patterns and section 7.3 rows 7 to 14 | lab (data rows supplied by hero and bot) | no |
| 3 | Close the S0 and process classes (7.5 step 1); fix `live_check` on the 15 cards without one | coordinator, ops | no |
| 4 | Night recipe file (one pin, groups, seeds, caps) and launcher checks: mixed pins refused, spent-seed report, budget fits the window | lab | no (dry-run) |
| 5 | Log card: weapon class and ammo count on the `minute` line; refusal counters by reason; flat-low-life death flag in the panel | hero (panel part lab) | no |
| 6 | Pilot 1 row with its must-fail arm and second build; `d2scenario smoke` golden | lab (assert lines from hero) | row offline, then one slot |
| 7 | Backfill queue in the launcher (start when a slot frees and the load is under the gate) | lab | no (fake) |
| 8 | Pilots 2 and 3 (quiver reserve, portal timing) | lab, hero | one slot |
| 9 | Segment rows from earned saves for Act 2 entry and the Barbarian (the 6,000-minute fresh rows do not fit the window) | lab | S2 |
| 10 | First recipe night: one pin, control per class, dark groups `town.classSupply` and `combat.leaveTime`; evaluator output attached to the cards | lab; bot and hero read; coordinator closes | S3 |

## 9. Owner questions

1. **Bundles:** may default-on changes ride together on the night pin and close their Verify card on the mechanism assert alone (the line fires in an Earned arm, pin contains the merge), with outcome metrics recorded as "bundle, not attributed"? This relaxes R3 rule 5 (one behaviour change per arm group) for mechanism cards only.
2. **Shared control:** is one control group per class per night accepted as the control of every dark group that night, and the rolling three-night control as the baseline for bundles?
3. **S1 evidence:** an S1 row from a CHEATED setup is Unverified. Is "S1 GREEN with its must-fail arm, plus one Earned arm where the rule fires" enough for Done on a mechanism card, and is S1 alone enough when the state is NOT-EXERCISED in three nights of arms?
4. **Stop and cap:** stop non-sentinel arms at the minute-600 read and cap fresh rows to fit the window, accepting fewer boss-kill verdicts per night? (37 capped non-GREEN arms cost 242.5 h in two days, V.)
5. **Defer status:** may platform, fork-capability and frozen-scope cards leave Verify for a Deferred state with a named trigger, and may the coordinator close the 38 process cards on observation?

## 10. Limits and dead ends

- Tier assignment of 213 cards is from the `live_check` text, not from the code; the 41/59 split between comparison and free signal is by wording. The top-30 "read" rows cite counts from one arm log each and are pointers until the pin ancestry is checked.
- Message counts are from the first 300 to 400 MB of two decompressed logs, not whole logs.
- I did not verify `stopread.sh` against a live `results.json` (its own header marks the field names U), the unspent seed count, or which lab window rule applies to daytime arms (arms of 12-24 started at 20:56 UTC, V).
- The brief's "1 to 6 h per arm" does not match the ledgers for the long rows: p90 is 7.9 h and the Barbarian and Sorceress Act 2 rows ran 9 to 11 h (V).
- Not done: reading `cmd/d2scenario` for an existing early-exit; the world-tier runner's op list (S via pgfocus only).
