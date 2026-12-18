# kitbuy-gold: field-entry-no-kit lines with gold >= 100 (analysis, 2026-12-18)

Card TASK-75070. Read-only analysis of the Sorceress bot logs of the lab night dirs (night 2026-12-18-L: GQ1, GQ4, GS1 to GS5; each `<dir>/*/out/*Sorceress*.bot.log`). No run, no game. Tags: V = read in a log line or in the source, U = inferred, not proven.

## Finding in one paragraph

The `gold=` in the invariant line is purse PLUS stash (V: `internal/bot/invariants.go:581`, `gold: p.Gold + p.StashGold`; GQ1 line 2724: purse 100 + 388 net banked in the same trip = 488). So "gold 488" or "gold 12651" is mostly bank gold, not money the hero could spend in the shop. Of 16 lines with gold >= 100 (GQ1 1, GQ4 6, GS1 2, GS2 2, GS3 2, GS4 3, GS5 0), none is a skipped or short buy in the sense of the card. They fall in four classes; class A (8 lines) is a real mismatch between the shop and the kit gate.

- A. Mana potions are in the pack, the belt has no box for them (8 lines). V: `internal/town/shop.go:262,294` count pack mana potions as owned (so `wantMP` is 0 or small and the buy is "covered"), while `internal/bot/kitgate.go:42` counts only `in.Belt.MP` for the kit. The belt chore ran or was "not needed", and `beltafter` was "not needed" (V log). U: why the belt takes no mana potion (`belt.PlaceFor` finds no free box in a mana column; HP and RV fill the columns, GS2 125306 shows the belt chore moving a rejuvenation potion into the last free box right before the mana buy: `hp 6->6 mp 0->0 rv 0->1`).
- B. Bounce through town without chores (4 lines). The hero arrives by an emergency or nav-stall portal, the belt fill runs (HP only), no shop visit, and it leaves with belt mana 0 while the purse and bank would pay.
- C. Poverty or a priority rule (3 lines): scroll waits for potions, stash gold not withdrawn, or truly broke.
- D. Unresolved (1 line).

## Table (file = `<dir>/*/out/*_Sorceress_<seed>.bot.log` in the lab night dirs; line = log line number)

| # | Dir, line, time | missing, purse / hit gold | Preceding trip (V unless marked) | Why the kit was not covered | Class |
|---|---|---|---|---|---|
| 1 | GQ1 L2724 09:37:38 | mana 0/1, purse 100 / 488 | trip done L2708 `[pack 80% full]`; chores bank -538, withdraw +150, shop -450: Tome of Town Portal 450 bought first; potion plan L2684 `wantMP 0 beltHP 4 beltMP 0 packMP 1 slots 4 gold 100` | pack mana potion counted, belt (4 boxes) full of HP; belt chore "not needed". Purse after the tome was 100 (goldFloor 300) | A (U for the belt reason) |
| 2 | GQ4 L79168 09:48:01 | mana 0/1, purse 190 / 3214 | trip done `[low on mana potions]` L79155; shop bought 3 Minor Mana + 1 TP scroll (280); plan `wantMP 1 beltMP 0 packMP 2 slots 8` | the buy worked (3 mana in pack) but nothing moved them to the belt: belt, beltafter "not needed" | A |
| 3 | GQ4 L80568 09:48:12 | mana 0/1, purse 195 / 3219 | visit L80309 bought nothing; plan `wantMP 0 beltHP 5 beltMP 0 packHP 3 packMP 3` | mana potions in pack, no belt box | A |
| 4 | GQ4 L81254 09:48:16 | mana 0/1, purse 109 / 3133 | trip `[pack 82% full]` L81237; bought 2 TP scrolls (208); plan `wantMP 0 beltHP 6 beltMP 0 packMP 5` | same: 5 mana potions in the pack, belt MP 0; the 100-gold scroll buy took the purse | A |
| 5 | GQ4 L86905 09:49:14 | mana 0/1, purse 150 / 2579 | trip `[heal]` L86734; withdraw 595, shop 6 TP scrolls (600); plan `wantMP 0 packMP 5 beltMP 0` | same, and 600 gold went to 6 scrolls (tome present, tp 7) | A |
| 6 | GQ4 L120663 09:56:04 | mana 0/1, purse 478 / 8155 | trip `[heal]` L119173 (shop "not needed"); belt mp 4->1->2->0 within a minute (L116537, L118623, L120457) | belt mana was drunk after the last chores, no new trip before the portal out; U: where mana went | B (U) |
| 7 | GQ4 L741502 12:05:32 | TP + mana 0/1, purse 53 / 100 | trip `[1 healing potions]` L739484: `broke:true`, bought 2 healing; tripsInWindow 4 > budget 3 | poverty (stash 47); merc revive skipped for gold | C |
| 8 | GS1 L168427 15:28:43 | mana 0/1, purse 246 / 4296 | trip done 15:28:30 (L166907, emergency portal); then "arrived in town through an open portal" L168160, `guard_exit` (chain survive), belt fill HP only, no shop; left 5 s later | second arrival 13 s after chores did not run them (potions >= potions_min 2 after the HP fill; mana 0 is not a trigger there, U) | B |
| 9 | GS1 L181890 15:31:20 | healing 0/1, purse 656 / 1336 | after a death: shop visit L181736 bought 6 healing, 2 mana, 4 TP; `belt: moved 0 ... failed 1` L181742; portal out L181811 | belt fill failed once; U: kit read taken before the buy (the departure edge uses the last town-tick read, `invariants.go:393`) | D |
| 10 | GS2 L104517 15:15:49 | mana 0/1, purse ~348 / 12651 | trip 15:15:36 (L102778, emergency, tripsInWindow 4 > budget 3); at 15:15:43 `nav: stalled in a pocket, escaping by town portal`, no chores | mana drained in 7 s of fighting ("out of mana"), no trip allowed (budget) | B |
| 11 | GS2 L125306 15:21:01 | mana 0/1, purse 788 / 10801 | trip `[kit: mana potions 0/1 ...]` L125293; belt chore moved only RV (`rv 0->1`), shop bought 3 mana (164), `beltafter` "not needed" | A: the trip existed for exactly this and the buy was right; the potions stayed in the pack | A |
| 12 | GS3 L80193 15:12:02 | mana 0/1, purse 188 / 5426 | trip 15:11:53 L78973 bought 4 mana; belt moved 2 (mp 0->2); nav-stall escape 15:11:58 `arrived in town`, belt fill HP, left in 4 s | mana drunk between trip and the escape; no chores on the bounce | B |
| 13 | GS3 L181375 15:32:17 | TP, purse 17 / 194 | trip `[1 healing potions]` L(-1302) `broke:true`, 2 healing bought; `withdraw (not needed)` with 177 in the stash | purse 17 buys no scroll (100); the stash gold stays banked | C |
| 14 | GS4 L2476 14:55:17 | mana 0/1, purse 133 / 133 | trip `[pack 80% full]` L2457: bought 1 Minor Mana (65); plan `beltMP 0 packMP 2 slots 8`; belt "not needed" | A (pack mana, belt box) | A |
| 15 | GS4 L7326 14:56:21 | TP, purse 113 / 113 | trip `[heal]` L7261; bought nothing; log `town: portal source still empty after restocking, no scroll trip for a while` | V: `internal/town/basicsfix.go:156` the first scroll needs scroll 100 + `TPScrollPotions` x potion; 113 < 160, so nothing is bought; potions were already planned (want 0) | C (rule) |
| 16 | GS4 L48828 15:05:19 | mana 0/1, purse 520 / 12308 | trip `[kit: mana potions 0/1 low on mana potions]` L48816; belt chore ran before the buy, bought 3 mana (181), `beltafter` "not needed" | A: same as 11 | A |

GS5: 20 invariant lines, none with gold >= 100.

## Verdict

Class A is a bug (lane: bot, with the town code): the kit gate demands mana in the BELT, the shop treats mana in the PACK as owned and the belt stage refuses to move it, so the trip that was made for the kit ends without covering it and the invariant fires with money available (rows 1 to 5, 11, 14, 16). It is also self-reinforcing: a later "low on mana potions" trip sees `packMP` > 0 and buys nothing. Class B is a trip-budget interaction (budget 3 per 10 minutes, emergency and nav-stall arrivals do not shop). Class C is by design or poverty; row 13 (stash gold never withdrawn while the purse cannot buy a scroll) is worth a second look.

Not checked (U): `belt.PlaceFor` and the Sorceress plan columns, i.e. why the belt (HP 4 to 6 + RV 0 to 2 of 4 or 8 boxes) leaves no mana box; this needs the belt layout of one of the rows read in a unit test, not a run.

## Proposed card (text only)

- Title: `kitgap: pack mana potions never reach the belt, so the kit trip ends without a kit`
- Lane bot (town code under `internal/town`, kit gate in `internal/bot/kitgate.go`); owns `internal/town/beltfill.go`, `internal/town/shop.go`, `internal/bot/kitgate.go` (and tests); exclusive none; contracts none unless a knob changes.
- Acceptance: (1) a unit test with a belt where HP/RV occupy the free boxes and the pack holds mana potions: after the town chores the belt holds at least `kitMinMP` mana potions (a surplus HP/RV box is given up, as BELTFIX does for a surplus mana column), or the kit counts the pack; test with the default Sorceress and one other build. (2) `shop: potion plan` does not count pack mana potions as owned when the belt has no box for them. (3) Row 11 replayed from its snapshot: no `field-entry-no-kit` after a `[kit: mana potions]` trip. (4) Verified live: a run with `writes after start: 0`, otherwise "merged, not verified live".
- Optional second card (bounce, class B): an arrival by emergency or nav-stall portal runs the kit pass when the kit is incomplete and gold is on hand, even when the trip window is spent.
