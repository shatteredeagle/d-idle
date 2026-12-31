# Proving Ground rows 2026-12-29: cain, board and nav, per-card verdicts

> status: current. Card TASK-76138 (pgrows). Read of EXISTING run output only; no run was made for this doc. Tags: V verified (the ledger or log line quoted), J a reading of mine, U unverified.

## Basis (V)

- Tree: lab-b3, origin/main f7fafdfd41, engine d2d.line20261209-e882f88b, bot sha256 25b4b3aa5c. Runs 2026-12-29 about 04:00 to 05:45 (batches B18, B18b, B21, B22, B22b of docs/research/drift-live-owner-triage-2026-12-28.md).
- Every row: setup CHEATED (tags in the ledger: waypoint, given-item, position, quest-word, spawn, merc), run_label Unverified, `writes_after_start` 0 in every ledger row read. So these rows are mechanics evidence only and carry no gate weight. Nothing here is an earned run.
- Sources: `~/.cache/b18-out`, `b18b-out`, `b21-out`, `b22-out`, `b22b-out` (`ledger.jsonl`, per-row `.json`, `.bot.log`, `.replies.json`, `.taps.log`, `.board.jsonl`).
- The pace of this host was about 15 to 30 virtual seconds per wall second (ledger `pace`); several RED rows below follow from that (V in the replies and board samples).
- Not run in these batches: cain.chain with knob `bot.portalRetryWaitSec` 0 (effcfg shows the default 3, V), cain.chain Paladin 11 three times (one run), a two-run pair of one board row, evid.missile-dodge, the knob arms of nav.barracks-return (nav.fullGrid, nav.warpRead, quests.layoutRead; effcfg not read for those, the batch ran the plain row).

## 1. Rows (V, from the ledger)

| Scenario | Class/seed | Verdict | Detail |
|---|---|---|---|
| cain.chain | Paladin 11 | GREEN | quest_bits 0x8019, bks/bkd 0, wall 207 s, 80 virtual min; no "flail" line, 2 "run finished" |
| cain.chain | Sorceress 11 | GREEN | quest_bits 0x0019, wall 229 s |
| cain.cage | Paladin 11, Paladin 3, Sorceress 11 | GREEN x3 | record 4 = 0x2019 (bit 0x2000 set) |
| cain.cage | Sorceress 3 | RED | quest_bits record 4 wanted set 0x2000, got 0x0018, wall 28 s |
| board.prereq-start-tap | 4/4 (Pal and Sorc, 11 and 3) | GREEN x4 | "accepted search_for_cain/stones (after: scroll...)", scroll starts, no park |
| board.prereq-not-accepted | 4/4 | RED x4 | wanted log line `quest board: stones waits for scroll` >= 1, got 0; the other three asserts passed |
| board.sm.one-head | 4/4 | GREEN x4 | |
| board.sm.restart-mid-chain | 4/4 | GREEN x4 | one "starting chunk search_for_cain/scroll", scroll done at end, 2 "d2bot start" in the Paladin 11 log (restart fired), 0 "gave up" |
| board.sm.busy-second-quest | Pal 11, Pal 3, Sorc 11 | RED x3 | wanted 409 busy, got 200 ok (den_of_evil started) |
| board.sm.busy-second-quest | Sorc 3 | GREEN | reply 409 busy ("search_for_cain/scroll is already accepted") |
| board.sm.start-idempotent | 4/4 | RED x4 | reply 1 wanted ok/already true, got 409 code done ("The Search for Cain is already done.") |
| board.sm.stop-cascades | Pal 11, Pal 3, Sorc 11 | RED x3 | reply 0 wanted ok with changed has read, stones; got 409 done |
| board.sm.stop-cascades | Sorc 3 | GREEN | |
| board.sm.stop-idempotent | Pal 11, Pal 3, Sorc 11 | RED x3 | wanted ok already false, got 409 done (both replies) |
| board.sm.stop-idempotent | Sorc 3 | GREEN | |
| board.sm.regress-proxy | none | PENDING | scenario status pending: "setup still cannot leave the cairn stones done" (no row ran) |
| board.hold.broke | 4/4 | GREEN x4 | "start gate: waiting for the recovery" present, no park |
| board.hold.restock-stash-gold | 4/4 | GREEN x4 | |
| board.hold.restock | 4/4 | RED x4 | wanted `hold needs_potions` >= 1, got 0; "parked" 0 and "Entered Black Marsh" 11 to 16 lines passed |
| board.hold.timeout | none | PENDING | needs a hero that stays broke after the recovery (U, from results.json) |
| board.hold.too-weak | none | PENDING | hero levelled past the guard floor, no too_weak hold (U, from results.json) |
| board.park.persist-restart | Sorceress 3 | RED | wanted `^quest board: parked forgotten_tower/countess` once, got 0; board end state in_progress, not blocked |
| nav.barracks-return | Necro 11, Necro 3, Pal 11, Pal 3 | RED x4 | wanted `^Entered Outer Cloister` >= 1, got 0 (area_changes_le and the unwanted-exit asserts passed) |
| nav.barracks-return.goto | same four | RED x4 | same line; area sequence identical to the plain row (diff of the Paladin 11 area lists is empty) |
| evid.threat-dodge | Pal 11, Sorc 11 | GREEN x2 | "combat evidence ... missiles=0 outcome=kill-shooter rule=threatDodge shooters=1", 4 lines each, no death |

Counts over the rows above (V, summed from the table): GREEN 30, RED 31, PENDING 3 (no row ran for those). RED: cain.cage 1, prereq-not-accepted 4, busy 3, start-idempotent 4, stop-cascades 3, stop-idempotent 3, hold.restock 4, park 1, nav 4, nav.goto 4.

## 2. Per card

| Card | The live check needs | Rows that bear on it | Verdict |
|---|---|---|---|
| 1103 cainspin | cain.chain Paladin 11 with `bot.portalRetryWaitSec` 0 ends inside its virtual budget | cain.chain Paladin 11 GREEN, but with the default knob (3, effcfg V) and 0 flail lines | not run (the knob arm is missing; V). The GREEN run shows no spin on the default knob only (J) |
| 680 cainfix3 | cain.chain Paladin 11 three runs, GREEN 3 of 3; cain.cage both | cain.chain Paladin 11 GREEN x1; cain.cage Pal 11, Sorc 11, Pal 3 GREEN, Sorc 3 RED | inconclusive for #3 (1 of 3 runs, V); cain.cage is not clean on this tree (1 RED of 4) |
| 709 boardprereq | board.prereq-not-accepted and board.prereq-start-tap, Paladin 11 and Sorceress 3, GREEN | start-tap GREEN 4/4; not-accepted RED 4/4 on one log assertion | start-tap supports closing; not-accepted does not support closing as written (RED 4/4), but the log shows the behaviour works (stale assertion, section 3, J). Needs the row fixed and rerun |
| 643 cain5b | cain.cage Paladin 11 and Sorceress 3, cage opened, GREEN 3 of 3 | cage GREEN Pal 11, Pal 3, Sorc 11; Sorc 3 RED | does not support closing as stated (Sorceress 3 RED, a bot-side reading, section 3); the card asks real archers, these are CHEATED warps |
| 1120 boardsidestart | board.sm.restart-mid-chain Paladin 11 GREEN, no gave_up in one second | restart-mid-chain Paladin 11 GREEN; 0 "gave up" and 0 "no exit to that level" lines | supports (J: the run is GREEN and shows no gave_up, but the side-level start the fix targets never occurred in it, V 0 lines) |
| 781 bsm7 | board.hold.* GREEN with quests.boardSM, line `quest board: hold needs_potions` appears | broke GREEN x4, restock-stash-gold GREEN x4, restock RED x4 (no hold line), timeout and too-weak PENDING | does not support (the named hold line was seen 0 times in 4 rows, V); inconclusive for the rest |
| 738 pgtaps | one board row twice, equal D1 and equal Start tick | no pair was run; D1 differs per run in the ledger as expected for different rows | not run |
| 1106 bsmnight #3 | restart-mid-chain and stop-cascades both GREEN for Paladin 11 and Sorceress 3 | restart-mid-chain GREEN 4/4; stop-cascades GREEN only Sorc 3, RED on both Paladin and Sorc 11 | does not support (stop-cascades RED x3); the cause is the wall-second trigger (section 3, scenario-stale, J) |
| 1102 navbarracks | nav.barracks-return GREEN for Paladin 11 and 3, knobs off and on; route found | nav.barracks-return RED x4 (Pal and Necro) | does not support (RED 4/4, V); the knob arms were not run |
| 1141 navdodge #4 | nav.barracks-return and evid.missile-dodge GREEN (Paladin and Sorceress); no-gate line prints pos, reach, closedDoors, scan | nav RED; evid.missile-dodge not run; evid.threat-dodge GREEN x2 | does not support (nav RED; the no-gate line was not seen, "no-gate" and "closedDoors" grep 0 in the Paladin 11 log, V). threat-dodge shows an evidence line with outcome kill-shooter, which bears on AC 3 only (J) |
| 75939 barracksexit | ToTown from the Barracks, no scroll, reaches town | nav.barracks-return, same four starts | supports (J): in all four logs "town entry area 1 from 28 cause walk" 0.04 s after arrival with `hastp false`, then town chores and normal play (V lines). It is the nav row's assert, not this card's rig test, that fails |

Nothing above says a card closes; the coordinator decides. All verdicts are on CHEATED, Unverified rows.

## 3. Every RED and PENDING row, read in its bot log (V quotes, J readings)

Legend: real = bot behaviour wrong; stale = assertion or trigger out of date; unknown.

### board.prereq-not-accepted (4/4): scenario-stale (J)
- V: the behaviour the row wants happens. Log: `quest auto-start held back ... search_for_cain/scroll is open (queued: waits_for)`, then `quest board: starting chunk search_for_cain/scroll`, journal `run ... chunk stones from "" to queued code waits_for`; no `stones parked`. The three other asserts passed.
- V: the string `stones waits for scroll` is not in `internal/` or `cmd/` (grep of non-test sources, 0 hits); the queued-run state machine now reports it as a journal run event `waits_for`.
- J: the row asserts a log phrase that the run state machine replaced. Needs a card to the board owner (lane-bot) to retarget the assertion (journal `waits_for`, or the `queued` run line).

### board.sm.busy-second-quest, start-idempotent, stop-cascades, stop-idempotent (13 RED rows): scenario-stale, trigger timing (J)
- V (replies): the API answers are internally correct for the state at call time. busy-second-quest Paladin 11: `status 200 ... Den of Evil started` because the board sample at that time reads scroll done, read done, stones ready (`board.jsonl`, 04:26:29). The Sorceress 3 row, whose scroll was still in progress, got `409 busy ... search_for_cain/scroll is already accepted`.
- V (log): scroll is started 04:26:17.96 and done within about 5 s wall; the api trigger `after_s 8` (wall seconds from the bot start) fires at 04:26:22, after the chunk finished. stop-cascades Paladin 11: scroll start 04:55:16.0, `awaiting hand-in of search_for_cain/read` 04:55:17.9, cancel at 04:55:20 returns `409 done`, stones already `in_progress`.
- V: start-idempotent: first start 200 at 04:49:18, second 409 `done` at 04:49:33, chunk already finished. stop-idempotent: both replies 409 done.
- J: not an API defect; the trigger clock is wall time and this host runs at pace 15 to 30, so the chain finishes before the call. The scenario notes (TASK-1106 AC 2) already name the real fix: a trigger tied to a board state, not to wall seconds. Needs a card to the board owner plus lab (scenario file board.json).

### board.hold.restock (4/4): scenario-stale, assertion on one log line (J)
- V: asserts passed: `parked` 0 lines, `Entered Black Marsh` 11 to 16 lines. Failed: `hold needs_potions` 0 lines.
- V: in all four logs the hero takes an ordinary resource trip before the guard can refuse: Paladin 11 `town trip ... reason [resource: pack buffer low (healing 3/6)]` at 05:17:06.6, Sorceress 3 `[resource: pack buffer low (mana 0/3) kit: mana potions 0/1]`; no `needs_potions` anywhere in the logs (grep 0).
- J: the restock happens (and the road goes on), but through the town-trip layer, so the kit gate hold that the line `quest board: hold needs_potions` belongs to never fires. Card 781 box 3 names that line; either the row setup must reach the hold, or the row asserts the trip. U which is intended. Needs a card to the board owner (lane-bot).

### board.park.persist-restart (Sorceress 3): unknown, leaning stale (J)
- V: asserts failed: `parked forgotten_tower/countess` 0 lines; board end state `in_progress`, 0 of 10 samples blocked. Passed: one `starting chunk forgotten_tower/countess`.
- V: the setup (gold 0, belt of 3 hp1) leads to `quest board: hold needs_gold_farm: not ready: 3 healing potions < 4` (05:23:04) and the board sample reads `in_progress reason needs_gold_farm`; no gave_up park after three guard refusals as in the 2026-11-28 notes (the scenario note describes a park at 62 virtual minutes on `0 mana potions < 2`).
- J: the chunk is held, not parked, so the row's premise (a park that survives a restart) is not reproduced on this tree; the restart did fire (2 `d2bot start` in the log, jnl.leg1 present). The wall-time `restart_at_s 420` also exceeds the 158 s wall of this run, so timing is a second unknown. Needs a lab card to rework the setup.

### board.sm.regress-proxy, board.hold.timeout, board.hold.too-weak (PENDING): no row ran
- V (results.json and scenario JSON): reasons are stated in the scenarios (setup cannot leave stones done; hero stays broke only on a setup that does not exist; hero levels past the guard floor). Scenario-stale in the sense that the setup verbs are missing (U). Each needs a lab card for a setup, not a bot card.

### cain.cage Sorceress 3: real, bot behaviour (J)
- V: quest_bits got 0x0018 (cage never opened). Log: at arrival in Tristram `potion: not drinking because chose crowd-abandon first life=60%`, `combat decision ... action crowd-abandon ... hostiles 3 adjacent 3`, `crowd: walk abandoned, retreated and opened a portal`, then `town trip ... [kit: healing potions 0/1 ... no town portal scroll]` 04:09:30.45. Only afterwards `quest board: starting chunk search_for_cain/free_cain` 04:09:31.5 (road from Blood Moor, no portal pair back).
- V: the log line `search_for_cain/free_cain queued: waiting for the fight to end` precedes the abandon, so the chunk was not yet started when the crowd rule fired. The scenario provenance says the cainfix3 started-quest override of crowd-abandon applies; here the chunk was queued, not started (J).
- J: real bot behaviour on a start gate that queues behind the fight, seed 3 only (3 other rows green, with 33 and 40 crowd lines in two of them). This is the open question in card 643 (chicken logic never fires). Needs a card to lane-bot; mark U whether it also happens uncheated.

### nav.barracks-return and nav.barracks-return.goto (8 rows): real or stale, unknown; the row cannot pass as written (J)
- V: all four starts print the same chain: `d2dworld: arrived in level 28: 0 adjacent entries`, `nav: the way is a shut door of the target level (table row), not operable from here` (to 27 from 28), `travel: the way out is a shut door of the neighbour, leaving by town portal`, `town entry area 1 from 28 cause walk` 0.04 s later with `hastp false`. The 44-fold `no route` failsafe ladder of the card text is gone. Afterwards the hero resupplies and walks Blood Moor, Cold Plains, Stony Field, Dark Wood, Black Marsh, Tamoe Highland; 11 area changes in 10 virtual minutes; never Outer Cloister.
- V: the warp row and the goto row now produce the same area list (the warp was removed 2026-11-28, so the second arm is no longer a control).
- J: the bot leaves the Barracks by town, as card 75939 intends, and the row's assertion `Entered Outer Cloister` in 10 virtual minutes cannot hold on that path (the walk back up from town is longer than the budget). Whether "door not operable, go to town" is the wanted product behaviour for a hero without a scroll is a lane-bot question; if yes the row is stale, if no it is real (the route up is not found). Needs a card to lane-bot (decide) and then to lab (retune or rework the row).

## 4. Scenarios needing a card to the owning lane (lab files cards, never fixes)

| Scenario or item | Lane | Why |
|---|---|---|
| board.prereq-not-accepted | bot (board) | assertion on a retired log phrase |
| board.sm.busy-second-quest, start-idempotent, stop-cascades, stop-idempotent | bot (board), with lab for board.json | wall-second API triggers; need a state-tied trigger (TASK-1106 AC 2) |
| board.hold.restock | bot (board) | hold line never fires, a resource trip does the restock |
| board.park.persist-restart | lab | setup no longer parks; wall-time restart |
| board.sm.regress-proxy, board.hold.timeout, board.hold.too-weak | lab | no setup verb for the state |
| cain.cage Sorceress 3 | bot | crowd-abandon at arrival while the chunk is queued |
| nav.barracks-return and .goto | bot decision, then lab | town exit vs route up; second arm now identical |
| cain.chain knob arm, 3x Paladin 11, determinism pair, evid.missile-dodge, nav knob arms | lab | runs not made (not a defect) |

## Checks

This doc is the only product of the card; no code ran. Reads were of files under the lab-b3 output directories and the scenario JSON of this tree.
