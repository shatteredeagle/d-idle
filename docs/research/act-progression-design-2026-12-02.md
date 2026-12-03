# Act-by-act progression: review of today's shape and one design for readiness, advance, failure and earned automation

Author: Claude (internal design review, card fabledesign, TASK-1530). Date: 2026-12-02. Docs only: no Go, no data, no game, nothing run. Classic 1.14d, not D2R.

> status: proposal. Nothing here is decided; section 9 lists what needs the user. Consumers: cards palandy (TASK-1522), palact2data (TASK-1523), actmetrics (TASK-1526), epic-act2 (TASK-937).

Tags: V = read in this tree at `4c7b93c49`, in a named branch, or fetched from the named public source today; I = my inference from V; S = second hand (another doc read it); U = unverified or from memory. Numbers with an owner (knobs, floors) are cited, not owned here.

Inputs read: `paladin-act2-diagnosis-2026-12-02.md` (branch `agent/palact2`, not on main yet), `paladin-act-progress-2026-12-02.md` and `docs/probes/paladin-quests-long-2026-12-02.md` (branch `agent/palproof5`), the cards and row data of branches `agent/palandy`, `agent/palact2data`, `agent/actmetrics`, `internal/bot/{plan,goal,config}.go`, `internal/plandata/{act2plan.go,act2plan.json,boss_levels.go}`, `internal/task/{campaign,gate}.go`, `internal/env/tuning_boss.go`, `data/questboard/{act1,act2,readiness}.json`, `cmd/d2scenario/tap.go`, [questboard.md](../questboard.md), [andarielplan.md](../andarielplan.md), [contracts/death-rule.md](../contracts/death-rule.md), the "Current truth" block of [decisions.md](../decisions.md), ADR 0016.

User direction this design serves (2026-12-02): a build is "solid" for an act when the uncheated bot kills that act's boss; runs are segmented by act with per-segment metrics. Two standing user rules apply as tiebreakers: when unclear, do what the original game does (2026-11-29), and convenience is earned, a hero stalling at a player choice is acceptable (2026-11-29).

## 1. Short answer

The parts exist; the decision of who advances does not. Quest boards for all five acts, per-act campaign code, a boss script, a kit gate, a readiness word and a death rule are in the tree (V, section 2). What is missing is one owner for the question "is the hero ready for the act boss, and who says go". Today three drivers each answer part of it and none composes with the others, so the work in flight closes the gap with one scenario row and one knob flip at a time.

The design in one paragraph: add ONE data table of act gates (per act and difficulty: boss, what the game itself requires, what readiness requires, what a failed attempt changes), ONE readiness function that returns a word plus reasons and feeds the board, the campaign planner and the lab alike, ONE attempt ledger that makes a retry depend on a changed state, and ONE advance policy with three values (`ask`, `auto when ready`, `lab proxy`), where `ask` is the product default and the other two are the same code reached by an earned unlock or by a declared lab player. Acts stop being a config list and become a consequence of quest state.

## 2. Review findings on today's shape

Ranked. Each has the evidence and one recommendation.

| # | rank | finding | evidence | recommendation |
|---|---|---|---|---|
| F1 | blocker | Three progress drivers do not compose. The level picker reads farm slices only; the campaign planner (`taskStep`) plays quests by floors but runs only with `quests.board` 0; the board (default) starts a chunk only on a player tap, and the act boss rows are `autoStart: never`. With the default knobs and no player, nothing can leave Act 1. | V `internal/bot/goal.go:113-131` (board, then `taskStep` only when the board is off), `plan.go:332-355` (`c.Farms()` only), `data/questboard/act1.json` (`sisters_to_the_slaughter` never, `act1_done` allowed) | Section 4: one advance policy above the three drivers, not a fourth driver. |
| F2 | blocker | The T4 acceptance asks for an unattended Act 1 clear ("Andariel dead, Act 2 entered", Current truth), but the only unattended quest path that needs no tap (`quests.board` 0) is set by no scenario, and the board path needs a tap that the hazard rule forbids automating. The acceptance cannot be run as written with either path proven. | V `grep '"quests.board": 0' tools/provingground/scenarios/*.json` returns nothing; V questboard.md line 338 (`auto_never`) | Decide the lab player (D2, section 9). I recommend the proxy player of section 4.3, not reviving the board-off path. |
| F3 | high | The Andariel row in flight (`loadout.paladin-act1-andariel`, branch `agent/palandy`) will tap Start as soon as the board offers her. The class floors are 11 without and 10 with a merc, the base run reaches clvl 12 near virtual minute 240, the hero has an empty torso slot under the player gear default, and Act 1 sells only Minor potions. A chunk that sees two deaths parks, and the tapper does not retry a parked chunk. So the likely outcomes are a kill at about clvl 11, or a park followed by 2500 minutes of Act 1 farming with no second attempt. | V row JSON on `agent/palandy` (`boss.andarielHold` 0, tap list, no gear knob); V `internal/plandata/boss_levels.go` rows `{14, 13, 11, 10}`; V `cmd/d2scenario/tap.go:116-117` ("a parked chunk is the bot's verdict, the tapper does not retry it"); V questboard.md line 64 ("the second death on one chunk parks it"); S clvl 12 at minute 240 and the empty torso (the two diagnosis docs). The outcome is I, not run. | Run it anyway (it is cheap evidence), but read a park as "no retry policy exists" (section 6), not as "the Paladin is weak". Add `resource.gearDecisions` 1 to the row: the gear row was GREEN on seed 13 (V card palact2 result). |
| F4 | high | After the sail the level picker has nothing to pick unless the palact2data slices are merged first: `allowedActs` drops every act before the current one and the Paladin steps on main are Act 1 only. An Act 2 arrival on main is a hero with no target. | V `goal.go:876-890` (`if a >= cur`), `plan.go:567`; V palact2data card result ("6 Paladin Act 2 farm slices in levelplan-normal.json"); the no-target outcome is I | Merge order: actmetrics, palact2data, then the Andariel row (section 8, slice 0). |
| F5 | high | Level is not the binding gate and the docs disagree about its value. The knob text still says "Paladin 16, recommended 17" while the table it points to says 11 and 14; both diagnosis docs quote 16/17 second hand. The proof hero stood at clvl 23 with no attempt: twelve levels over the floor. | V `internal/env/tuning_boss.go:44-46` against `boss_levels.go:29`; V log line `route guard: andariel floor=10/11` quoted in the diagnosis | Fix the knob text when the gate table moves to data (slice 1). Readiness must name more than level (section 3). |
| F6 | high | "Hold until a throwaway fight has won once" is a knob (`boss.andarielHold`), not a state: nothing records the win, so lifting it is a manual edit per scenario. The same idea, stored as a fact, is exactly the earned unlock the product wants. | V `internal/task/gate.go:121-122`; V andarielplan.md "Missing" item 7 | Replace the knob by a recorded fact "this boss was beaten on this difficulty" (section 5). |
| F7 | medium | Two sources of Act 2 farm slices: `act2plan.json` (no caller outside tests) and the new slices in `levelplan-normal.json` on `agent/palact2data`. Its Duriel and merc blocks have no consumer either. | V `act2plan.go:62` and the grep in the diagnosis; V palact2data card | Keep one: slices live in the level plan; the Duriel and merc blocks move into the act gate table; `act2plan.json` gets a status note and is retired by the card that does it. |
| F8 | medium | Failure handling is per mechanism: Blood Raven has `boss.brMaxRetreats` and "the next attempt waits for more levels", a board chunk parks on the second death, an area gets a death ban, Andariel has script lines only. There is no rule that a retry needs a changed state, and no per-boss attempt record. | V `tuning_boss.go` (BR knobs), questboard.md lines 62-65, death-rule.md line 56, andarielplan.md section 2 | Section 6: one attempt ledger and one retry rule, as data. |
| F9 | medium | The per-class boss level table is a Go map keyed by class name with seven identical rows; `MeleeTank` in `plan.go:96` is a class check. Both are known build-flexibility leftovers in spirit. | V `boss_levels.go:28-36`, `plan.go:96` | The act gate table is JSON keyed by archetype with an optional per-build override; do not add class names to Go. |
| F10 | medium | "Current truth" still says new classes and acts wait (ADR 0020 bullet) and ADR 0016 item 2 says the ladder is built inside Act 1 Normal first. The 2026-12-02 direction (solid per act, act segments) is not in the index. | V decisions.md Current truth, ADR 0016 line 43 | The coordinator records the 2026-12-02 direction (proposed line in section 9); I did not edit it. |
| F11 | low | Row asserts use log-line patterns for the boss kill; the `boss_killed` assert and the act segment report exist on `agent/actmetrics`, not verified on a real kill or act change. | V actmetrics card result | The first real Andariel run is also the first real test of that tool; keep both asserts in that row once. |

## 3. Readiness: what decides "ready to attempt the act boss"

### 3.1 Two kinds of gate, kept apart

- GAME gates are what the original game enforces, and nothing else is a wall: the act boss quest opens the next act (Andariel then Warriv, Duriel then Jerhyn and Meshif, Mephisto's portal, Diablo, then Baal for the next difficulty), and the Ancients ask a character level per difficulty. The game never refuses a level 5 hero at Andariel's door. (U: from memory of 1.14d; the board rows already encode the chain as `requires` and `kind: unlock`, V `data/questboard/act1.json`, `act2.json`.)
- READINESS gates are ours. By the game-behaviour rule they are advice with reasons, never a wall the player cannot pass: the owner's `Try anyway` already exists and skips floors but never the kit gates or combat safety (V Current truth, "Owner try-anyway start"). The design keeps that split.

### 3.2 One table: `actgates` (data, proposed)

One JSON file in `internal/plandata` (name is a proposal: `actgates.json`), one row per act and difficulty, keyed by archetype with an optional per-build override, loaded strictly, unknown archetype or build is an error that names it. It replaces the Go map in `boss_levels.go`, the `duriel` block of `act2plan.json` and the per-boss constants in `gate.go`. Fields:

| field | meaning | today's value to carry over | tag |
|---|---|---|---|
| `boss`, `quest`, `handoff` | boss name, board quest id, the sail or portal chunk | andariel, `sisters_to_the_slaughter`, `act1_done`; duriel, `seven_tombs`, `act2_done` | V board data |
| `level.floor`, `level.floorMerc`, `level.recommended` | may attempt, should attempt | Andariel 11 / 10 / 14 (13 with merc); Duriel 24 melee, 26 caster | V `boss_levels.go`; V `act2plan.json` (its own tags say S and U) |
| `kit.healing`, `kit.mana`, `kit.portal` | potions and portal at the door | Andariel: the gate's `minPotions`, 3 mana, a portal | V `gate.go:200` |
| `threat.element`, `threat.cure`, `threat.cureCount`, `threat.minResist` | what the boss mostly does and what answers it | Andariel poison, antidote, 2; Duriel cold, thawing, count U; `minResist` normal 0 | V `gate.go:200` (antidotes 2), V `readiness.json` (`kit.minResist`, tagged uncalibrated); Duriel values U |
| `gear.requireSlots` | body slots that must not be empty | new; proposal: weapon and torso | I, from the empty torso slot at clvl 23 (S diagnosis) |
| `merc` | `alive`, `any` or `none` | Andariel `any` with the merc floor; revive before the attempt if affordable | V merc floors; V ADR 0011 "keeper mercs always revived" |
| `overlevel.add`, `overlevel.plateauMin` | levels over `recommended`, or minutes without a level in this act, after which staying is the worse choice | new; start value from the measured plateau: clvl 20 to 23 took 1600 virtual minutes | V `paladin-quests-long` table; the threshold itself is a user number (D4) |
| `retry` | section 6 | new | proposal |

Nothing in it names a class, a skill or a skill id. A build that needs a different answer (a poison-resistant build, a no-merc build) overrides its row in its own build file.

### 3.3 One function: the readiness word with reasons

The board already has the right shape: `Readiness{Word, Reasons, ...}` with words `safe`, `risky`, `too hard`, `unknown`, where the word of a chunk is the worst of its encounters and the margin model replaces the legacy floor where it has data (V questboard.md lines 123-126, 162). The proposal extends that function, it does not add a second model:

1. Margin word from the survival and power model for the boss (exists; falls back to the level floor where the boss is missing from the tables).
2. Checklist facts from the `actgates` row, each producing a reason in words: level under floor, kit short, cure potions short, resist under the line, an empty required slot, merc dead.
3. Word = worst of 1 and 2. A missing checklist item caps the word at `risky` when the player can fix it in town for gold (kit, cure, merc revive, and those are fetched by the town trip the gate already inserts) and at `too hard` when it cannot be fixed without play (level under the floor by more than `quests.legacyWall`).
4. Plateau: when `overlevel` trips and the only reasons left are advisory (word `risky`, not `too hard`), the readiness carries the flag `stalled`. The flag never changes the word; it changes who is asked and how loudly (section 4).

Every consumer reads this one answer: the board offer, the campaign planner's floor (`Entry.floor`), the route guard line, the lab proxy and the dashboard.

Why a checklist next to the margin model: the proof hero was clvl 23, far over any level floor, with an empty torso slot and Minor potions. A level gate says ready; a human says "put on armour first". The margin model may already see the armour through the hero's defence (U: I did not read `internal/power`), but the reason a player can act on is the named slot.

## 4. Advance: how the hero moves from act to act

### 4.1 The spine is the board data plus one small policy

The order inside an act is already data: board quests with `kind` (story, optional, unlock), `requires`, `softAfter` (V). The act spine is: story quests in board order, the boss, the hand-off chunk. Which OPTIONAL quests an automatic policy takes is one more data list by reward class, not by quest name in Go: permanent hero power (a skill point, a merc, resist scrolls) yes; a rune or an imbue only when the build file asks. The Paladin evidence backs the first class: the free Rogue is the only merc source before Act 2 in this lab build (S progress doc section 4).

### 4.2 What happens at an act change (data-driven arrival routine)

On the first tick in a new town, in this order, each a step the planner already knows or a named gap:

1. Take the town waypoint (so death recovery and travel work).
2. Chores with the new vendor stock. The belt plan's tier cap must rise with the act: Act 1 sells Minor only (S `docs/sme/economy-data.md`), so the 99k to 161k of hoarded gold has its first potion sink here.
3. Merc decision by the merc policy for that act (Act 2: a paid hire at Greiz; `act2plan.json` has `hireFromClvl` 12, tagged U live). A paid hire is a gold decision: under `ask` it is a Needs-you row, not an automatic purchase (D5).
4. Level picker continues with the new act's slices. `Config.Acts` stops being the gate: the allowed set is "the current act, plus later acts the quest state has opened". The config value stays only as an optional upper cap for the lab. Going back to an earlier act is possible in the game by waypoint (U, memory) and impossible in the bot today (V `goal.go:881-883`); it is not needed for the first slices and is listed as a later one.

Difficulty change is the same shape with a bigger gate: `internal/task/nightmare.go` has boss floors per difficulty (V); the gate row adds the resist line after the difficulty penalty. The user rule quoted in the standing direction says a hero waiting for the owner's go to hop to Nightmare is acceptable, so `ask` is the default there too.

### 4.3 The advance policy: three values, one code path

| value | who says go | where |
|---|---|---|
| `ask` | the player taps Start on the offer. The hero trains in the act meanwhile. When readiness is `safe` or `stalled`, a Needs-you row says so. | product default (friction is not removed by default) |
| `auto when ready` | the board starts the boss chunk by itself on a `safe` word, with the existing countdown, day cap and away rules | an EARNED unlock per boss and difficulty (section 5); needs the user to relax `autoStart: never` for an earned case (D1) |
| `lab proxy` | a declared scripted player: taps Start on the spine quests in board order when the word is `safe`, or `risky` with `stalled`; taps hand-ins; makes the gear and point decisions (`resource.gearDecisions` 1, `resource.pointsDecisions` 1); never uses `Try anyway` | Proving Ground rows only; the run record names it (`player: proxy/1`) |

The lab proxy replaces per-row tap lists and per-row knob flips of safety holds. It is input only (the same API taps a player makes), so `writes after start` stays 0 and the run is uncheated by the crutch rule (V AGENTS.md: taps are not memory writes). What it changes is honesty of the claim: "solid" then means "the bot with a fixed, declared, minimal player", and every build is measured against the same player. Today each row carries its own list (`den_of_evil,sisters_burial_grounds,...`), so two rows are not comparable.

## 5. "Friction-free is earned": how the stall and the unlock fit

- Default product behaviour at the act boss is a stall by design: the offer stands ("Andariel: ready"), the hero keeps training, XP decays, the dashboard says the hero has outgrown the act. That is a player choice point, and the user rule says that is acceptable.
- The unlock that removes it should be explainable by word of mouth: "beat an act boss once on this account and your heroes will dare that boss by themselves". Mechanically that is finding F6 turned around: the recorded fact `beaten[boss][difficulty]` per account lifts the hold and enables `auto when ready` for that boss on that difficulty. It is the automation ladder's T4 Questor step for one boss (I; ADR 0016 names the tier, not this trigger).
- Later unlocks on the same rail, each its own decision: optional quests by reward class, the paid merc hire, the difficulty hop, a "risky is fine" dial.
- What must NOT be earned: the game gates and the safety rules (kit gate, chicken line, death rule). An unlock removes a tap, never a check.
- Lab runs do not need the unlock: the proxy player is the player. A row that wants to test the unlock itself grants the fact in `pre` and says so in its provenance (a bot-side policy record, not a game-memory write).

## 6. Failure and death loops at a boss

### 6.1 One attempt ledger

Per hero, boss and difficulty, in the plan file next to the board's run records (ADR 0025 already stores run lifecycle there, V Current truth): attempt number, clvl, the readiness reasons at the door, outcome (`killed`, `retreated`, `died`, `timeout`), boss life minimum reached, potions and cures used, merc alive at the end. The `boss andariel` summary line that andarielplan.md lists as missing (item 1, V) is the same record as a log line.

### 6.2 One retry rule: no second attempt in the same state

| after | next attempt needs | cap |
|---|---|---|
| retreat without a death (potions out, chicken) | a full kit again; up to `retry.retreats` trips inside one attempt (the Blood Raven rule generalised: `boss.brMaxRetreats` 2, V) | then the attempt ends and counts as failed |
| a failed attempt, boss under a quarter life | one of: +1 clvl, a filled slot that was empty, a better potion tier, a merc alive that was dead | |
| a failed attempt, boss over a quarter life | +`retry.levelsPerFail` clvl (proposal 2, then 3), or a `safe` word where it was `risky` | |
| `retry.maxFails` failed attempts (proposal 3) | `ask`: the chunk parks with a Needs-you row that carries the ledger in words. `lab proxy`: keep the level backoff until `overlevel` trips once more, then end the act segment with reason `boss_failed` | a result, never a hang |

The existing mechanisms stay and feed it: a chunk parks on its second death (V); the area death ban (V death-rule line 56) keeps applying to the road, and a player-started chunk already waives the ban unless the word is `too hard` (V questboard.md line 97). The death-rule judge (streak, recovery share) is unchanged and still fails a run that loops.

### 6.3 Merc, potions, corpse

- Merc: revive before every attempt when the purse allows (ADR 0011, V). During the fight do not leave to revive: a dead merc ends at the next retreat or after the fight.
- Potions: the boss kit is the best tier the current act sells, belt full plus the pack count from the gate row, plus the cure potions for the boss's element drunk on the status, with a pre-drink rule from the script (`PreAntidoteBelow`, V andarielplan.md section 2).
- Corpse in the boss room is the classic death loop: a naked hero walks back to the boss. In the original game a new game puts the corpse in town (U, memory). Which of the two the bot does at a boss today I did not read (U). This is the one failure case I would test first (slice 2), because the death rule's 5 minute recovery line (V) will fail a run that walks back naked to Catacombs 4.

## 7. Prior art: how comparable bots sequence acts

| project | what I read | what it does | tag |
|---|---|---|---|
| kolbot-SoloPlay (theBGuy, D2BS, legacy 1.14d, levels 1 to 99) | `libs/SoloPlay/Functions/Globals.js`, `Scripts/andariel.js`, `Scripts/duriel.js`, `libs/config/Paladin.SoloPlay.js`, `libs/bots/SoloPlay.js` at commit `6ce746288a` (fetched 2026-12-02), and the README | One fixed ordered script list for all five acts (`SetUp.scripts`: den, bloodraven, tristram, countess, smith, ..., andariel, cube, radament, amulet, summoner, tombs, staff, duriel, ...). Each script has a predicate in `Check.Task`. The Andariel predicate has NO level term: it runs when the quest is not done. Duriel: act 2 access and not done. Boss prep is in the script: at Catacombs 4, `if (me.poisonRes < 75)` go to town, buy 10 antidotes, return by portal; Duriel: place the staff, town chores, 10 thawing potions, return. `Config.MercWatch = false` during both fights (no leaving to revive). Difficulty hop is the only real gate: `charlvl >= Config.levelCap` (Paladin 33, 65, 100) and no negative fire, lightning or cold resist after the next difficulty's penalty, with an escape: 2 levels (Normal) or 5 over the cap goes anyway. Gold poverty (`brokeAf`: under 10000, 25000, 50000 by difficulty from clvl 15) reorders farming scripts. | V (source read) |
| koolo (Go, D2R memory reader) | `internal/run/leveling.go`, `leveling_act1.go`, `leveling_act2.go` in the fork snapshot `dulingzhi/koolo` (2023-11; the original repository returned 404 today) | A chain per act chosen by the town the hero stands in. Act 1: Den if not done; `Level < 13` farms the Countess; then Cain; then Andariel. Before Andariel it walks to Catacombs 4, returns to town, buys 4 potions (8 with a merc), goes back. Act 2: cube, staff, amulet, summoner, then `Level < 18` farms the Tal Rasha tombs, else Duriel. Level thresholds are literals in Go. | V (source read, old snapshot; current behaviour U) |
| Botty (aeon0, D2R pixel bot) | README | No leveling and no act progression: the hero must already stand in Act 3, 4 or 5; routes are farm runs (Pindle, Eldritch, Shenk, Nihlathak, ...). | V (README) |
| MapAssist | not fetched | A map overlay, not a bot; no sequencing to compare. | U (memory) |
| speedrun and ladder-start practice | not fetched | Humans gate Andariel by kit and gear rather than level and leave Act 1 early because XP decays. The repo's own SME text says the same (human median clvl 9 to 10 at Andariel, user 2026-11-24, V `tuning_boss.go` comment). | S / U |

What I take from it:
1. Both leveling bots advance by QUEST STATE, with level thresholds only where farming is cheaper than dying, and both are far less cautious than our floors plus hold. Neither has a "may we attempt" hold. That matches the game-behaviour tiebreaker.
2. Both put the boss prep INSIDE the boss step (go to the door, town trip for the cure and potions, portal back). That is the cheapest robust form of a kit gate and we already have the pieces (kit gate inserts a town trip, V).
3. The one gate kolbot treats as real is the difficulty hop, with a resist line and an overlevel escape. The overlevel escape is the idea our Act 1 plateau lacks.
4. Neither is a model for failure handling: a kolbot script that dies is simply run again next game. Our death rule is stricter on purpose, so section 6 is ours to design.
5. Neither has a player. `ask` and the earned unlock have no prior art here; they come from the product direction.

## 8. Staged plan

Data first, one Proving Ground row per slice, every row uncheated (`no_writes`, fresh hero, `writes after start: 0`), every rule tested against the Paladin and one other class before it counts (build-flexibility rule). Row ids are proposals.

| slice | what | Go? | Proving Ground row | green when | main risk |
|---|---|---|---|---|---|
| 0. Attempt and arrive with what exists | Merge order actmetrics, palact2data, then the palandy row amended: add `resource.gearDecisions` 1 and `trigger.acts` [1, 2], add the `boss_killed` assert next to the log-line assert. No new code. | no | `act.paladin-a1-boss-arrive` (the amended `loadout.paladin-act1-andariel`), seeds 13 and 11, 3000 virtual minutes | Andariel killed, `Entered Lut Gholein`, an act 2 segment with at least one level gained in `d2scenario acts`, potion tier above Minor in a shop line | F3: an early attempt at about clvl 11 parks the chunk and nothing retries. A RED here is the evidence for slice 2, and the ledger of what happened decides the floor question with data instead of opinion |
| 1. Act gate table and readiness reasons | `actgates.json` with the Act 1 and Act 2 rows carrying today's numbers; loader and tests; `boss_levels.go` and the `gate.go` constants read it; the readiness reasons of 3.3; knob text corrected | small (loader, one consumer) | `act.readiness-a1` for Paladin and Sorceress: a board-samples row | the offer for Andariel carries the expected reasons at three checkpoints (under floor; over floor with an empty slot; kit complete) and the word changes with them; 120 Act 1 picks unchanged | changing who reads the floors moves a gate by accident: pin with the existing floor tests first |
| 2. Attempt ledger and retry rule | ledger in the plan file, the `boss <name>` summary line, the retry rule of 6.2 as data in the gate row, corpse-at-boss handling decided and tested | yes (one package family) | `act.paladin-a1-boss-retry`: same as slice 0 with a low level override (`boss.andarielMinLevel`) so the first attempt is early on purpose | a failed attempt is followed by a later attempt at a higher clvl or a changed kit, no death streak, the segment ends `boss_killed` or `boss_failed`, never `stalled` | provoking a failure without a write is not deterministic: accept "either outcome is recorded correctly" as green and pin the logic with an offline table test over two classes |
| 3. Lab proxy player | the tapper reads the readiness word and the spine instead of a tap list; run record names `player: proxy/1` | lab tool only (`cmd/d2scenario`) | `act.<class>-a1-solid` for Paladin and one other build, 3 seeds | the same row definition works for both builds with no per-row tap list or hold knob | the proxy is more patient than the tap list, so run time to the boss changes: re-baseline, do not compare across the switch |
| 4. Arrival routine and derived acts | town waypoint, belt tier cap by act, merc decision row, allowed acts from quest state | yes | `act.paladin-a2-arrive`, starting from a played-clone save at the Act 1 hand-off (zero-write clone, not cheated, V Current truth "test heroes") | waypoint taken, potion tier rises, merc decision logged, picker in Act 2 areas within 10 virtual minutes of arrival | the paid hire needs the hire-window reader that the log says is not wired (S progress doc section 4) |
| 5. Dashboard act strip and segment report | section 10 | web and API | headless screenshot rows (ADR 0031 allows synthetic proof) | the strip states act, boss, readiness word, reasons, attempts, and who must act | number-free wording rule of the board must hold |
| 6. Earned auto-advance | the `beaten` fact, `auto when ready` for an earned boss, `boss.andarielHold` retired | yes, after D1 | `act.unlock-auto-boss`: fact granted in `pre`, no taps for the boss | the boss chunk auto-starts only on `safe`, counts down, respects the day cap; without the fact it never starts | relaxing `autoStart: never` is a user rule change |
| 7. Act 2 spine to Duriel, then difficulty | reuse the same table, readiness, ledger and proxy | per epic | `act.<class>-a2-solid` | Duriel killed, act 3 segment opens | blocked by epic-act2's own list: `place_staff` needs a hover-scan verb, flaky Act 2 fight rows (V TASK-937 text) |

Smallest first slice in one line: slice 0 is three merges and one edited row, no new Go, and it produces the first real Andariel attempt, the first real act change and the first real test of the segment tool.

## 9. Open decisions that need the user

| # | decision | options | my recommendation |
|---|---|---|---|
| D1 | May an act boss ever auto-start? Today hazard quests are `autoStart: never` by rule. | (a) never; (b) only as an earned unlock per boss and difficulty; (c) always when `safe` | (b). It keeps the default stall and gives the unlock a meaning. |
| D2 | What counts as "the uncheated bot" in a solid verdict: the bot plus a declared proxy player, or a bot that needs no taps? | proxy player; board-off campaign path; auto-advance on by default in the lab | proxy player, named in the run record. |
| D3 | The numbers of "solid": seeds, budget, allowed deaths, allowed attempts. | to set after slice 0 has real segments | propose after two seeds of slice 0; start from the death rule, not a new death count. |
| D4 | The plateau line: when is staying in an act worse than trying (levels over recommended, or minutes without a level)? | a number per act | take it from the measured curve: the 1600 minute clvl 20 to 23 plateau is far past any sensible line. |
| D5 | Gold decisions on arrival (paid merc, gear): player or bot? Gear is player-owned today. | player; bot when earned; bot in the lab only | player by default, proxy in the lab, an unlock later. |
| D6 | Andariel floors 11 and 10 against the old 17 and 15: keep, or let slice 0 and 2 data move them? | keep; revisit with ledger data | keep until the ledger has attempts; do not tune on one seed. |
| D7 | Record the 2026-12-02 direction in decisions.md (it amends "new classes and acts wait" and ADR 0016 item 2). | coordinator or grill session writes it | proposed line: "Acts are judged one by one (user, 2026-12-02): a build is solid for an act when the uncheated bot kills that act's boss; runs are segmented by act with per-segment metrics; act progression work is no longer waiting behind the Act 1 ladder." |

## 10. What the dashboard and the user see

- Act strip per hero: act and town, the next spine quest, the boss with its readiness word, and the reasons as chips in words (Level, Kit, Cure, Gear, Merc, Resist), no margin numbers (the board's existing rule, V questboard.md line 179).
- Who must act: "Waiting for you: Start Andariel" (ask), "Starts by itself in N seconds" (earned), "Training: two levels to go" (not ready), "Outgrown this act" (stalled flag).
- Attempt history from the ledger in words: "Tried twice. Last time she was nearly dead when the potions ran out."
- After a park: the Needs-you row offers the real choices: train more, fix the named reason, or Try anyway.
- Lab report per run: the act segment rows of `d2scenario acts` (entry and exit minute, clvl in and out, hero and merc deaths, potions, kills, gold, boss minute, end reason; V actmetrics doc) plus four columns this design adds: first minute ready, minutes ready but waiting (friction, kept apart from not-ready time), attempts, and the end reason `boss_failed`.

## 11. Risks

- Scope creep into a fourth driver. The design is only worth doing if the board, the planner and the lab read one readiness answer; a slice that adds a parallel check should be rejected in review.
- Tuning on thin data: every number here that is not V is a placeholder; two seeds of one class decide nothing (D3, D6).
- Lab time: a 3000 virtual minute row is about 2.9 hours of wall time per seed (V palproof5 doc), nightly window only. Slices 1 and 2 need offline table tests to carry most of the proof.
- Act 2 depth is blocked by known backend gaps (slice 7); "enter Act 2 and level there" is not.
- A stale doc trail: three diagnosis docs quote Andariel floors of 16 and 17 that the table no longer holds (F5).

## 12. Not established

- Whether the power margin model already accounts for an empty armour slot (I did not read `internal/power`).
- What the bot does today with a corpse in a boss room, and whether a new game is available to the bot on d2d.
- Whether the `quests.board` 0 campaign path plays a Paladin through Act 1 today (no scenario; S).
- Game facts tagged U above (act gates, the Ancients level rule, corpse on a new game, return by waypoint) are from memory and were not re-fetched; MapAssist was not fetched.
- The koolo reading is from an old fork snapshot; the kolbot-SoloPlay reading is the default branch head at the named commit and may differ from later forks.
- Nothing in this document was run.
