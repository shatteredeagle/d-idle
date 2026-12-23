# Act 2 verification plan: earned runs per class (2026-12-23)

> status: plan, docs only, written for the coordinator. Tags: V = read in a named file in this worktree (path given), S = secondary (a doc's claim, not re-checked against run data), U = unverified or inferred. Nothing was run. Capacity numbers in section 6 are the coordinator's measurements of this week (U beyond that message).

## 0. Frame and the freeze

Owner decision 2026-12-23 (relayed by the coordinator, S): a class's Act 1 is DONE at an EARNED Andariel kill (label Earned, zero writes after start, board-path kill); the class then moves into Act 2 verification, then Act 3.

The freeze of 2026-12-14 still stands (V AGENTS.md "Freeze", decisions.md Current truth, "Freeze list"): no new Act 3 to 5 quest chains, no more cheated Act 2 drills as progress evidence, lifted only by the owner. So here: Act 2 verification means EARNED runs only (fresh or from an earned save, writes after start 0). Cheated stand-in drills (`drill.act2.*`, 6/9 GREEN, V data/stepgrounds/verdicts/drill.act2.json) stay mechanics evidence. Act 3 stays frozen; the one boat hop (`act2_done`, Act 3 landing) is an existing Act 2 row, see question 2.

Caveat on the premise (V docs/probes/amazonboss-cause-2026-12-23.md section 1, druidlev-cause-2026-12-23.md section 1): the Amazon (6210) and Druid (6283) kills cited were ledger-VOID, "killed by the leveler's plain clear (path=leveler), not a board boss run". Under the stated rule (board-path kill) those two are not yet Earned reads. Question 1.

## 1. Act 2 quest list and today's verdicts

Source of truth: `data/questboard/act2.json` (V; every row tagged U until a live drill; `requires: act1_done`). Verdicts are CHEATED drills unless marked; no Act 2 quest has an earned record (V docs/probes/act2-status-audit-2026-12-20.md section 0, still true: only the entry hop is earned).

| board id (act2.json line) | quest | chunks | drill verdict today (all CHEATED) | earned |
|---|---|---|---|---|
| `radament` (:7) | Radament's Lair, Atma, Book of Skill, Cain scroll | radament | `drill.act2.radament(.l30)` GREEN; stepexec Pal and Sorc GREEN 3/3 (S act2-integration, act2-rerun) | no |
| `tainted_sun` (:96) | Amulet of the Viper, Fangskin | amulet | `drill.act2.amulet` RED 0/3 on 11-25 (V verdicts); Pal and Sorc GREEN 1 rep each 12-13/14 (S) | no |
| `horadric_staff` (:174) | Cube (Halls of the Dead), Staff of Kings (Maggot Lair), assemble; `requires: radament` (:262) | cube, shaft, assemble | cube GREEN, shaft GREEN (Sorc fixed by act2maggot), assemble Pal 2/3, Sorc 3/3 (S) | no |
| `arcane_sanctuary` (:300) | Palace Cellar to Arcane portal, Journal | portal | step RED (died in Palace Cellar, 11-25 V); 12-13 integration GREEN 3/3 both (S) | no |
| `summoner` (:357) | The Summoner | kill_summoner | GREEN both classes after act2fixes (S); gate inversion 28 vs Duriel 24 is card 75190 | no |
| `seven_tombs` (:415) | Tal Rasha's tomb, Duriel, Tyrael | duriel | `drill.act2.duriel` RED legacy path; Tyrael-door binary Pal 2/3, Sorc 3/3, 6000-life stand-in (S) | no |
| `act2_done` (:486) | Jerhyn / Meshif sail | sail_east | faithful sail RED then fixed by act2sailgate (74358, "not verified live") (S) | no |

Earned today: only the Act 1 to Act 2 hop (Paladin act2b seeds 6210/6211 GREEN, brief; row V tools/provingground/scenarios/levelfresh.json `level.fresh-andariel-b-recert-act2b`) and two earned entry saves (Pal seed 3631, Sorc seed 3620, S probes/act2-entry-2026-12-12.md). Cain: no Act 2 board row, the Cain read is a step inside `radament` (S).

## 2. What "earned Act 2 verification" should mean

Start: two legitimate starts, both Earned.
- A. Fresh continuation (the act2b pattern, V levelfresh.json): fresh level 1 hero, plays Act 1, kills Andariel, hops, plays on; `stop_on: boss_killed` plus a long `stop_grace_s`. Needs no corpus save; costs the whole Act 1 (2 to 5 h wall) every run.
- B. From an earned save (`pre.from_save`, V tools/provingground/scenarios/earnedsave.json rows `act2entry.*.from-earned-save`): byte copy of a corpus set, zero writes. Only Paladin and Sorceress have `act2_entry` saves (S act2-entry doc; promotion card 74335 and the runner gap in audit section 4 item 2, U whether closed). The other five classes have none.

How the Act 1 kill is carried: by the save in B; by replaying Act 1 in A (the Act 1 kill of that same run is then also a G1 read). Recommendation: rung 1 on all classes via A (no prerequisite card), and have each rung-1 run also write an `act2_entry` split (`D2SCEN_STOP_AFTER_SPLIT` style, V earnedsave.json provenance) so later rungs use B and drop 2 to 5 h per run. Paladin and Sorceress go to B at once.

Ladder (each rung asserts bot-log lines and saved quest words; wording of the farm-gate lines is U until the first run, same caveat as card 75181 AC 2):

| rung | claim | end point | asserts |
|---|---|---|---|
| R0 | Act 2 entered | Lut Gholein, word 7 bit 0 | exists for Paladin (act2b); copy for others |
| R1 (first rung) | entered + Radament done | hand-in to Atma, Book of Skill used | R0 asserts + `cleared:radament=done`, no death in areas 40-74 after landing, `writes after start: 0` |
| R2 | Horadric Staff assembled | cube, amulet, shaft, assemble; Cain read | `cleared:horadric_cube`, `horadric_staff` cleared |
| R3 | Summoner killed | Arcane Sanctuary, Journal, tomb known | boss run Summoner `killed:true` |
| R4 (final rung) | Duriel killed, Tyrael talked | Tal Rasha's tomb | boss run Duriel `killed:true`, Tyrael line |
| R5 optional | sail east | Act 3 Docktown landing | only if owner lifts the Act 3 side (question 2) |

Recommended: first rung R1, final rung R4 (Duriel killed earned), exactly the owner order of 12-14 "earned Act 2 to Duriel" (V decisions.md). R2 to R4 can be one long row per class like card 75181 (3000 vmin / 420 wall min, S); keep R1 as its own cheap row so night 1 is useful.

Row shapes (copy `level.fresh-andariel-b-recert-act2b`, V levelfresh.json): `expect_label: Earned`, `pre.hero_profile banked`, `trigger.knobs` as the recert rows, `tap_quest` Act 1 chain plus `act1_done,radament` (R1) or the Act2Order list (R2+), `budget.stop_on` a log line or boss, asserts `no_writes`, `boss_killed Andariel`, `quest_bits record 7 set 1`, log-line `Entered Lut Gholein`, death max 0 for areas 40-74. Note: bit 13 of word 7 is not in the reloaded save (U why, V act2b notes), so assert the log line, not the saved bit.

## 3. Readiness and supply expected from Act 1

- Act 2 admission floors: ~40 Act 2 cards sit in Verify "not verified live"; 75189 drops invented level floors to SoloLeveling none (keep life and kit floors); 75190 fixes Summoner 28 vs Duriel 24 (S backlog, Proposed).
- Mercenary: Act 2 hire (Greiz) has no auto-hire path, only a stand-in drill and a unit test (V cmd/d2bot/mercact2hire_test.go; S audit); card 75182 audits whether the earned save has a merc. Expect a merc-less Act 2 start (U), the Act 1 Rogue usually dead.
- Potions and gold: Amazon seed 6212, 34 board runs killed nothing; weapon stayed Short Bow `dmg 1-4` to clvl 19 (V amazonboss2-cause section 1); potion-not-drunk RED in earned Assassin 6226 and Amazon 6210 (card 75477, Proposed). Druid 6283 started the board run with three potions and ended in 44 s (V druidlev-cause). Act 1 kills of those classes were by the leveler path, so the hero arrives at Act 2 with a weak kit; Radament's Sewers (Horror, maxlife 610 stand-in died 11-25, S verdicts) is the first lethal spot.
- Thawing prep for Duriel is card 75191; Act 2 retry in place 75192; arrival crowd rule scoped off quest chunks 75193 (all Proposed).

## 4. What exists per class vs missing

| class | Act 1 earned row (V scenarios) | act2 row | act2_entry save | needed |
|---|---|---|---|---|
| Paladin | `level.fresh-andariel-b-recert` 6100-6109 | act2b 6210/6211 GREEN | yes | R1+ rows only |
| Sorceress | `level.fresh-andariel-sorc-b-recert` 6110-6119 | none (only cheated `level.fresh-act2-sorc` 3804+, cap-run) | yes | R1+ rows |
| Necromancer | `level.fresh-andariel-necro-b` 2860-2865 | none | no | recert 75218 open; R0+ |
| Amazon | `level.fresh-andariel-amazon-b` 6210-6213 | none | no | kill is leveler-path, see 0 |
| Assassin | `level.fresh-andariel-assassin-b` 6225-6228 | none | no | same |
| Barbarian | `level.fresh-andariel-bar-b` 6270-6273 | none | no | 75211 recert open |
| Druid | `level.fresh-andariel-dru-b` 6280-6283 | none | no | 75214 open |

Seeds 6210/6211 are used for both Paladin act2b and Amazon-b rows; seeds are registered per class key so likely not a clash (U, check the register). Free range: no seed 67xx appears in `data/seeds/heldout.d/` (V grep), so 6700-6727 is proposed.

## 5. Ranked card list (lane via `tools/lanes/check.py --lane-of`; all open cards named are Proposed or To Do, V backlog/tasks)

| # | card | owns | lane | size | depends on |
|---|---|---|---|---|---|
| 1 | act2vseeds: register seeds ahead (see 6) | `data/seeds/heldout.d/act2verify.json` | commons | S | none |
| 2 | act2vrows-a: R1 rows for Paladin and Sorceress from earned save (first box: read the SL helper scripts of section 7) | `tools/provingground/scenarios/act2verify.json`, golden | commons | S | 1, 75181 (merge into it) |
| 3 | act2vrows-b: R0/R1 fresh rows for Necro, Barb, Amazon, Assassin, Druid with entry-save capture | same file | commons | M | 1 |
| 4 | act2promote: promote entry saves per class to hero corpus; runner `writes_after_start` on the split path | corpus, runner | lab | M | 74335 (Verify), runner gap U |
| 5 | act2r24: R2 to R4 row per class (Act2Order taps, Duriel) | act2verify.json | commons | M | 2, 75191, 75190 |
| 6 | act2janitor: snapshot retention (section 6), card to lane-ops | ops script | ops | S | none |
| 7 | existing cleanups that change run outcomes: 75182, 75189, 75193, 75192 | per card | bot/lab | S to M each | none |

Live arms (lane-lab, U until run) follow cards 2, 3 and 5, one night per batch.

## 6. Capacity, seeds and night plan (coordinator facts, U beyond the message)

The worker host: ~8 to 9 concurrent earned arms at load 25-30; Act 1 arm 2 to 5 h wall (Barbarian/Amazon cap 4000 vmin about 5 h); Act 2 plan 8 concurrent, 16 to 20 runs per 24 h, 12 to 16 inside 23:00-07:00 with 3 to 4 h arms; an Act 2 run is longer, plan 8 to 12 per night until one measured sample. Seeds max 4 per class-row per night (28 for seven classes = 2 to 3 nights). Heavy worker-host jobs (whole-repo race, builds) stay out of the arm window.

Proposed rows and seed lists (register ahead of the arms, one commons card, registered before any run):

| row (act2verify.json) | class | seeds |
|---|---|---|
| `act2v.paladin.r1.from-earned-save` | Paladin | 6700-6703 |
| `act2v.sorceress.r1.from-earned-save` | Sorceress | 6704-6707 |
| `act2v.necromancer.r1.fresh` | Necromancer | 6708-6711 |
| `act2v.barbarian.r1.fresh` | Barbarian | 6712-6715 |
| `act2v.amazon.r1.fresh` | Amazon | 6716-6719 |
| `act2v.assassin.r1.fresh` | Assassin | 6720-6723 |
| `act2v.druid.r1.fresh` | Druid | 6724-6727 |

Night order (8 concurrent, saves-based arms are Act 2 only so short, U):
- Night 1: Paladin 4 + Sorceress 4 from earned saves (cheapest, two classes at 4 seeds; if they finish early, a second wave of the two Act 1 classes with the best kill record, Necromancer and Barbarian, 4 each).
- Night 2: Necromancer 4 + Barbarian 4 fresh (also capture entry saves).
- Night 3: Amazon 4 + Assassin 4, plus Druid 4 if a second wave fits. Covering all seven at 4 seeds in one night is not possible at 8 concurrent; a smoke of 1 seed per class on night 1 is possible (7 arms) but gives no rate.
R2 to R4 rows start once R1 shows a measured Act 2 duration.

Disk retention proposal (worker host 86 GB free, several GB of snapshots per arm; janitor card for lane-ops): after judging, keep per run only `ledger.jsonl`, `results.json`, the compressed bot log, the final hero save and any `act2_entry` split; delete other snapshots and saves older than 7 days; keep the last two nights untouched; hard stop of new arms below 30 GB free; never delete a run whose verdict is unread.

## 7. What SoloLeveling does in Act 2 (owner question 2026-12-23)

Checkout read: `~/d2d-lab/priorart/Kolbot-SoloPlay/libs/SoloPlay/` (V, read this session; line numbers are of that checkout and differ from the 12-05 and 12-08 docs, which cite `Globals.js:262-392`; the Act 2 predicates sit at `Functions/Globals.js:513-562` here). Already read and not redone (S, cited): docs/research/sololeveling-deep-read-2026-12-05.md (script order, quest-bit done tests, `accessToAct`, no level test between acts, merc plan section 2) and docs/research/priorart-sololeveling-gates-2026-12-08.md (A2, A5, A14, A15, A18, B4, C20, D5, D10; it marked cube, radament, amulet, staff, summoner, tombs, ancienttunnels PARTIAL "grep for conditions").

Now read in full (V, all eight scripts, 390 lines): `Scripts/cube.js`, `radament.js`, `amulet.js`, `staff.js`, `summoner.js`, `tombs.js`, `ancienttunnels.js`, `duriel.js`.

| step | SoloLeveling (file:line, V) | ours (S/U) |
|---|---|---|
| order | `Globals.js:114` list: cube, radament, amulet, summoner, tombs, ancienttunnels, staff, duriel; every script is a predicate on quest bits plus `Pather.accessToAct(2)` (`Globals.js:513-562`) | `Act2Order` in `internal/questboard` (V act2order_test.go) with `horadric_staff requires radament` (act2.json:262); SL has no such lock, treatment rows `level.fresh-act2-nostaffx` exist (V levelfresh.json) |
| cube | WP Halls of the Dead 2, `clearToExit` to level 3, `moveToPreset(2, 354)`, `securePosition` 30 yd 3 s, `collectItem` (`cube.js:12-20`) | `cube` chunk (act2.json:187); drill GREEN, earned never |
| Radament | WP Sewers 2 (walks Sewers 1 to get the WP first), clear to Sewers 3, preset 355, `killTarget`, pick items; if `checkQuest(9,1)` talk to Atma and use the Book at once (`radament.js:12-37`); predicate also repeats in Hell for some builds (`Globals.js:520`) | `radament` chunk, steps talk_atma, travel_sewers, kill_radament, use_book, return_atma (act2.json:20); SL does NOT talk to Atma before the kill, we accept first (U which is required by the game; the quest bit tested is 9) |
| amulet | WP Lost City, exits to Valley of Snakes, Claw Viper 1 and 2, fixed waypoints near (15045,14051) (Sorceress with Teleport goes straight), `collectItem` preset 149, give it to Drognan to stash (`amulet.js:11-27`); skipped if the staff exists (`Globals.js:531`) | `amulet` chunk; drill RED 0/3 11-25, GREEN 1 rep later (V verdicts); SL does not fight Fangskin deliberately: it uses `moveTo` then collect (U whether the temple is cleared) |
| staff shaft | WP Far Oasis, clear Maggot Lair 1 to 3, preset 356, collect (`staff.js:12-27`) | `shaft` chunk, GREEN, Sorc loop fixed |
| Summoner | WP Arcane Sanctuary; without Teleport walks the four pad layouts from hard-coded offset tables (`summoner.js:8-69`), preset 357, kill; Journal opens the red portal to the Canyon; WP there then back to Lut Gholein (`summoner.js:76-117`) | pad hops were our RED until act2fixes (S audit); SL needs the pad layout by room coordinates (case 25011/25866/25431) |
| tombs | Normal and clvl under 24 only (`Globals.js:550`): visit seven tombs, clear 50 yd, grab chests/orifice, town each time (`tombs.js:11-38`) | an XP road, not a quest; our 75189 floors question |
| Duriel | `preReqs` fetch amulet and shaft up to 5 tries each (`Quest.js:9-40`); cube the staff; Canyon WP; `getRoom().correcttomb`; `securePosition` at orifice 152; `placeStaff` (open orifice chest, submit staff, `Quest.js:137-190`); chores, buy 10 Thawing; MercWatch off; portal back, enter lair (Sorceress uses telekinesis on the stairs); `pwnDury` for non-Normal Sorceress, else `killTarget`; Tyrael tomb walk by fixed coordinates (22629,15714 to 22577,15609); Jerhyn at quest bit 14/4; `changeAct` (`duriel.js:7-72`, `Quest.js:194-215`) | `seven_tombs` chunk and the tomb scan stall (S audit); Thawing prep is card 75191 (Proposed); our Tyrael door flake |

Merc (V `Functions/Mercenary.js:32-60`): only Act 1 (Cold Arrow Rogue) or Act 2 mercs; `typeOfMerc` Act 1 until Act 2 is reachable in Normal, wanted aura per build (`mercAuraWanted`), Normal buys a temporary Defiance merc (`tmpAuraName`), hire needs gold of 250 per clvl (Act 1) or 500 per clvl (otherwise). Nightmare is the aura-merc difficulty (S 12-05 doc). Ours: no auto hire, stand-in drill only (S, section 3). Thawing: bought 10 at the Duriel door (`duriel.js:21`), plus 8..10 by gold rule (`TownOverrides.js:787-789` needs gold over 10000 and cold res below 75) and 2 on Frozen heal (`TownOverrides.js:72`); skipped when cold res is 75 or more (`TownOverrides.js:1141`).

Not yet read in detail (plain statement): the helpers the quest scripts call, `Quest.collectItem`, `Quest.cubeItems`, `Pather.getWP`, `clearToExit`, `Attack.securePosition`, `Attack.pwnDury` (`AttackOverrides.js:1081`), `Quest.tyraelTomb` past line 215, and the per-class `BuildFiles` act transitions (mercAct, mercDiff, level cap; only the merc lines were sampled). Each class build file's Act 2 attack rotation and gear/rune plan are unread. The scripts themselves are small enough that no separate read card is needed: add a half-day read of those helpers as the first acceptance box of card 2 or 3 in section 5 (so the row's asserts follow SL's step order), not a card of its own.

Acts 3 to 5 pointer list (for when the owner lifts the freeze; nothing here is in scope now; line counts V `wc -l`): Act 3 `lamessen` 24, `templeruns` 50, `lowerkurast` 17, `eye` 33, `heart` 27, `brain` 27, `travincal` 107, `mephisto` 78 (boss prep FULL in the 12-08 doc, rest PARTIAL). Act 4 `izual` 26, `hellforge` 60, `river` 31, `hephasto` 29, `diablo` 418 (skimmed only). Act 5 `shenk` 28, `savebarby` 47, `anya` 66, `ancients` 153, `baal` 317 (skimmed only), `a5chests`, `cows`. Predicates for these are in `Globals.js:562` onward (`eye` needs Act 3 access and no eye/Khalim's Will/Travincal, V `Globals.js:565`).

## 8. Questions only the owner can answer

1. Do the Amazon and Druid kills of the ledger-VOID leveler-path kind (6210, 6283) count as "Act 1 done", or must each class first land a board-path Earned kill?
2. Is the sail to Act 3 (`act2_done`, Docktown landing) inside Act 2 verification, or does the final rung stop at Duriel killed (recommended) because Act 3 is frozen?
3. Is R4 (Duriel killed on the stock engine, Tyrael door patch in the pin) the bar, or must the Act 2 quests R2/R3 each be earned in the same run?
4. Shall the Act 2 run budget be the 3000 vmin / 420 wall min of card 75181, or longer (Act 1 arms already hit 4000 vmin)?
5. May R1 rows run on the night of the same week as the Act 1 recert arms, or does Act 1 recert (Barbarian, Druid, Necromancer 10-seed rows) keep priority on the 8 slots?
