# Verify matrix 2026-12-17: the Verify column grouped by the check that closes it

> status: current (card verifymatrix, owner go 2026-12-17: verify triage, no verify lane; live checks are batched through the lane-lab drain nights, offline ones are closed by the creating lane). Nothing here was run live. Every classification below carries a tag: V = read from the card text, labels, `owns:` or a named file; U = a guess from labels or path (the guess rule is named in the row's reason). No card status was changed.

## 1. Input and counts

- Input: every card with `status: Verify` on `origin/main` after the three board branches merged (`agent/board-close`, `agent/board-stale`, `agent/board-doneopen`; merge commits 52b88b5a4, 8b69d0d36, e31b63217; base `e60b0d858`). V (git log).
- Verify cards: **891**. V (script below).
- Lane = the card's `lane-*` label; when it has none (115 cards) the lane of the first non-doc `owns:` path in `tools/lanes/lanes.tsv`, else of the first path. V for labelled cards, U for the 115.

Command (read-only, from a worktree root; the script is in section 8):

```
python3 -I classify.py > rows.json   # one JSON row per Verify card: id, card, lane, cls, tag, why, cluster, drain
python3 -I -c "import json,collections as C;r=json.load(open('rows.json'));print(C.Counter(x['lane'] for x in r));print(C.Counter((x['lane'],x['cls']) for x in r))"
```

| lane | cards | L live | O offline | D decomp | S superseded | X accepted |
|---|---:|---:|---:|---:|---:|---:|
| bot | 365 | 309 | 17 | 1 | 6 | 32 |
| ops | 154 | 7 | 72 | 0 | 0 | 75 |
| lab | 116 | 12 | 39 | 18 | 0 | 47 |
| ui | 79 | 4 | 51 | 0 | 0 | 24 |
| api | 77 | 29 | 44 | 1 | 0 | 3 |
| ship | 60 | 13 | 30 | 0 | 0 | 17 |
| decomp | 14 | 0 | 0 | 14 | 0 | 0 |
| core | 8 | 6 | 1 | 0 | 0 | 1 |
| commons | 15 | 2 | 3 | 3 | 2 | 5 |
| board | 3 | 0 | 0 | 0 | 0 | 3 |
| **all** | **891** | **382** | **257** | **37** | **8** | **207** |

## 2. Classes and how each card was sorted

| class | meaning | rule (first match wins, in this order) | close by |
|---|---|---|---|
| S | superseded or obsolete | card key in the explicit list (retired by the owner, or replaced by a later card named in a card text) = V; title matches a row of epic-slecon (kit gate, potion kit, merc revive, junk sale, gold floor, tome, stage retreat) = U, because the true-up may change the default and the check should be written after it | coordinator moves it to Deferred or Done with a pointer; epic cards: re-judge after epic-slecon |
| D | decomp, fork, upstream-PR or fidelity claim | `lane-decomp` label, label upstream-pr, fidelity, oracle or model-check, `owns:` under tools/emu or docs/upstream, or a d2d-labelled docs-only card = V | lane-decomp independent verifier (d2-reviewer) or the upstream PR outcome; not a drain night |
| X | accepted already | (X-live) `verified: live` in the card with a non-empty `evidence:` = V; (X-doc) `owns:` only under docs/, backlog/, lanes/, data/seeds or data/darklaunch, no behaviour to run = V (the howto, Statuses, says Done when the card needs no live check; ADR 0031 point 1 dismisses a user look, so a doc or board card has nothing left to prove) | the creating lane sets Done with `verified: offline` (X-doc) or `verified: live` (X-live) and names the evidence it already has |
| L | needs a live game or lab run | `owns:` touches behaviour code (internal/ outside watch, didleupdate, scenario; cmd/d2bot; data rows) and the card says not verified live or carries `verify: live` = V; same code without that text = U; a docs-only probe or drill card with a run still to do = U (L-prep) | an Earned drain run, section 4 |
| O | offline check the creating lane can run | everything else: Flutter ui/ (flutter test, analyze, goldens via `ui/tools/mac.sh`), internal/watch and web/ (go test plus `tools/uishots` headless screenshots on the fixture server, ADR 0031 point 1), tools/ and CI, updater and bundle (bundle drill, Windows test run), scenario tooling, and code cards that say comments only, no behaviour change, test only or flake = tag V when the card says `verified: offline`, else U | the creating lane runs the named command and sets Done with `verified: offline` |

Known limits (U): the L/O boundary is by path, so a Go card in internal/watch that also needs a real hero is classed O; an L card whose code is a refactor is classed L when its text says not verified live. 'drain Y' means the cluster is on the Act 1 Paladin or Sorceress route that the andyrecert rows run (U, from the package and title, not from a ledger); the cards whose `evidence:` names a log line, journal event or ledger field are flagged V in section 4.

## 3. The 15 largest clusters (one check closes many cards)

A cluster is one check that applies to every card in it. Sizes are card counts; ids are the numeric part of TASK-n; the appendix lists the card key, lane and tag per id. L clusters close only through the rule in section 4; 'drain Y' counts cards whose package and title sit on the Act 1 route that the `level.fresh-andariel-b-recert` and `level.fresh-andariel-sorc-b-recert` rows already walk, so an ordinary drain night produces the log line or ledger field (U unless the evidence column says V).

### 1. X-doc (182 cards, class X)

- Check: Docs, research, probe-result and board cards: nothing to run. Mark Done, `verified: offline`, evidence = the doc or the card's own `evidence:` line.
- Closed by: creating lane, one batch edit per lane (docs/backlog-howto.md Statuses: Done when no live check is needed)
- Lanes: ops 73, lab 38, bot 29, ui 19, ship 12, commons 5, api 3, board 3
- Cards: 198 312 582 1548 1589 1595 1614 1615 1742 2250 2450 2641 3520 8720 13410 15500 16742 18000 25700 27360 30511 36100 38102 38310 38320 39310 40750 41600 41800 46300 47001 48300 48400 48500 49100 49400 49600 49601 50100 51200 51601 54001 54004 54400 54704 54705 55500 55700 55900 56200 56201 56501 56902 58000 58200 58210 58300 58302 58400 58800 58900 58902 59500 59504 59506 59900 59902 59904 59906 59909 59913 61801 61806 62603 62608 62609 62611 62616 64600 64603 65203 65211 65212 65218 65220 65222 67600 67602 67603 69100 69105 69119 69122 69127 69132 71904 71907 71908 71910 71915 71917 71920 74200 74201 74304 74309 74324 74350 74361 74396 74404 74418 74437 74445 74457 74483 74505 74507 74511 74515 74517 74526 74550 74551 74552 74563 74568 74569 74575 74576 74577 74578 74585 74591 74592 74598 74600 74601 74602 74606 74608 74609 74612 74616 74619 74620 74621 74622 74624 74629 74631 74632 74633 74635 74637 74641 74642 74646 74648 74653 74661 74662 74671 74672 74674 74676 74678 74680 74681 74684 74685 74688 74692 74694 74696 74698 74700 74701 74703 74705 74710 74803

### 2. L-town-economy (65 cards, class L)

- Check: One earned drain night: andyrecert drain run: town visit lines (buy, sell, repair, potions) and gold/belt fields in the run ledger.
- Produced by an ordinary andyrecert drain night: up to 65 of 65 cards (U, an upper bound: the cluster sits on the Act 1 route by package and title, not checked card by card, and a feature that ships OFF or needs another class is not exercised); 6 of them name a log line, journal event or ledger field in `evidence:` (V). The others have no such evidence line and need the grep list written for them (section 4, step 2).
- Lanes: bot 58, api 4, lab 1, ui 1, ship 1
- Cards: 138 183 212 538 616 654 658 709 711 778 781 786 816 930 1050 1108 1114 1132 1143 1535 1541 1577 1608 1630 1651 1752 1809 2021 2190 2560 3090 3210 3900 4410 5420 5430 6200 7020 7460 8601 14100 16500 21100 21200 22300 23901 25771 25772 26411 29950 53600 56700 69116 71911 74351 74356 74439 74443 74444 74449 74451 74604 74610 74643 74798

### 3. O-tools-ci (59 cards, class O)

- Check: `python3 -I <tool>_test.py` and `tools/ci/check.sh` for the tool the card changed; both run offline.
- Closed by: lane-ops
- Lanes: ops 56, lab 2, commons 1
- Cards: 53 1110 1591 1592 2270 2460 2467 2470 12701 13100 19902 25748 26412 26531 27330 29310 29320 29400 34010 44302 48802 56903 59901 62606 64601 69103 69104 71900 71903 71906 71912 74307 74423 74447 74450 74465 74477 74478 74480 74490 74493 74533 74535 74557 74564 74565 74567 74570 74571 74572 74581 74583 74595 74706 74793 74794 74831 74863 74873

### 4. L-combat (55 cards, class L)

- Check: One earned drain night: andyrecert drain run: fight lines (fight.tick, skill use) in the bot log; Andariel kill assert boss_killed ok.
- Produced by an ordinary andyrecert drain night: up to 55 of 55 cards (U, an upper bound: the cluster sits on the Act 1 route by package and title, not checked card by card, and a feature that ships OFF or needs another class is not exercised); 4 of them name a log line, journal event or ledger field in `evidence:` (V). The others have no such evidence line and need the grep list written for them (section 4, step 2).
- Lanes: bot 52, core 2, lab 1
- Cards: 164 186 233 239 414 655 722 724 1037 1038 1039 1040 1042 1047 1327 1545 1638 1640 1650 1732 1733 1906 2024 2026 2043 2200 2240 2241 2465 2469 2750 3870 8140 8417 19200 19700 20200 22500 41301 48601 54002 54401 65215 74375 74440 74553 74554 74596 74658 74677 74708 74780 74796 74797 74802

### 5. O-ui-flutter (52 cards, class O)

- Check: `ui/tools/mac.sh` flutter test plus analyze plus goldens on the lab Mac; the card result names the screens.
- Closed by: lane-ui
- Lanes: ui 51, api 1
- Cards: 69113 69136 71914 71918 74315 74347 74369 74377 74378 74379 74380 74381 74382 74385 74388 74397 74399 74405 74406 74410 74413 74415 74432 74461 74462 74558 74623 74626 74627 74638 74639 74645 74649 74652 74657 74660 74663 74664 74665 74666 74667 74668 74669 74683 74687 74689 74691 74693 74695 74702 74704 74707

### 6. L-bot-core (48 cards, class L)

- Check: One earned drain night: andyrecert drain run: the card own log line (evidence field) present and no new park reason.
- Produced by an ordinary andyrecert drain night: up to 48 of 48 cards (U, an upper bound: the cluster sits on the Act 1 route by package and title, not checked card by card, and a feature that ships OFF or needs another class is not exercised); 2 of them name a log line, journal event or ledger field in `evidence:` (V). The others have no such evidence line and need the grep list written for them (section 4, step 2).
- Lanes: bot 20, lab 8, api 6, ship 5, ops 4, core 2, ui 2, commons 1
- Cards: 123 158 159 161 170 245 609 738 791 979 981 994 1077 1100 1135 1328 1346 1462 1525 1536 1544 1568 1590 1593 1808 2045 2310 2343 3400 3700 5830 9301 15800 19800 25709 25774 28171 44000 51602 51604 62605 68700 71919 74300 74354 74391 74428 74562

### 7. L-nav (44 cards, class L)

- Check: One earned drain night: andyrecert drain run: no journal ev=stall cause=nav_no_progress, level transitions logged along the Act 1 route.
- Produced by an ordinary andyrecert drain night: up to 44 of 44 cards (U, an upper bound: the cluster sits on the Act 1 route by package and title, not checked card by card, and a feature that ships OFF or needs another class is not exercised); 0 of them name a log line, journal event or ledger field in `evidence:` (V). The others have no such evidence line and need the grep list written for them (section 4, step 2).
- Lanes: bot 34, api 5, ship 3, lab 1, ops 1
- Cards: 160 320 497 542 699 708 1035 1084 1102 1141 1575 1596 1611 1643 1734 1803 1961 2046 2440 6040 6110 6610 6850 8310 8560 9610 10400 10500 10710 10910 11300 11510 16900 17200 17300 17400 36101 49801 52201 65221 69110 74599 74804 74821

### 8. O-ship-bundle (43 cards, class O)

- Check: Bundle drill (`tools/updatedrill.sh`, loopback) and the Windows test run of `internal/didleupdate` and `cmd/didlebundle`; no game needed.
- Closed by: lane-ship
- Lanes: ship 30, ops 13
- Cards: 227 1415 1463 1464 1466 1469 1512 1537 1617 1623 1804 1880 2490 13300 15400 15610 17100 23600 24100 54700 69123 69125 69131 71901 74302 74305 74306 74316 74326 74386 74392 74452 74454 74458 74512 74516 74529 74573 74586 74587 74588 74590 74594

### 9. L-act2plus (41 cards, class L)

- Check: One earned drain night: earned run reaching the Act 2+ step (level.fresh-act2 style row), not produced by andyrecert.
- Produced by an ordinary andyrecert drain night: up to 0 of 41 cards (U, an upper bound: the cluster sits on the Act 1 route by package and title, not checked card by card, and a feature that ships OFF or needs another class is not exercised); 1 of them name a log line, journal event or ledger field in `evidence:` (V). The others have no such evidence line and need the grep list written for them (section 4, step 2).
- Lanes: bot 40, api 1
- Cards: 807 976 1023 1041 1044 1045 1104 1107 1126 1539 1542 1871 1872 5600 5700 9702 10100 11742 12101 30512 30720 31622 42500 42600 43301 43302 43401 44400 45900 46900 52600 56901 74333 74348 74359 74362 74390 74394 74420 74434 74438

### 10. O-scenario-offline (41 cards, class O)

- Check: `go test -p 1 ./cmd/d2scenario ./internal/scenario` (per package, then the whole repo on the worker host); no game.
- Closed by: lane-lab
- Lanes: lab 37, ops 2, commons 2
- Cards: 705 1105 1522 1526 1547 1601 1713 1805 1806 2150 3010 3300 3600 5230 6700 7100 12560 15300 20900 21500 21700 22600 25200 27380 27520 27801 43100 45200 45401 50900 62604 65213 65214 65224 74313 74334 74337 74353 74387 74426 74597

### 11. L-boss-quest (40 cards, class L)

- Check: One earned drain night: andyrecert drain run: quest/boss split lines (msg split id=...) and the boss_killed assert.
- Produced by an ordinary andyrecert drain night: up to 40 of 40 cards (U, an upper bound: the cluster sits on the Act 1 route by package and title, not checked card by card, and a feature that ships OFF or needs another class is not exercised); 5 of them name a log line, journal event or ledger field in `evidence:` (V). The others have no such evidence line and need the grep list written for them (section 4, step 2).
- Lanes: bot 29, api 5, ship 2, commons 1, lab 1, ops 1, ui 1
- Cards: 193 247 511 639 643 688 710 801 1106 1120 1517 1555 1562 1573 1574 1588 1605 1627 1720 1904 1960 2344 4910 6450 6520 9503 13701 16100 16800 22800 25736 25760 25769 27312 32633 42300 44100 47500 58600 74412

### 12. O-pages-uishots (40 cards, class O)

- Check: `go test -p 1 ./internal/watch` plus `tools/uishots` headless screenshots on the fixture server (ADR 0031 point 1: synthetic proof is enough).
- Closed by: lane-api
- Lanes: api 39, bot 1
- Cards: 215 225 536 580 1566 1807 1950 9901 12801 13800 13901 14237 14300 14400 14650 14700 14800 14900 15100 15200 17050 17600 17800 18300 22200 44901 49101 55901 69109 69133 74416 74510 74545 74636 74644 74650 74651 74656 74659 74709

### 13. D-decomp (37 cards, class D)

- Check: Decomp, fork and upstream-PR claims: independent verifier or PR outcome.
- Closed by: lane-decomp (d2-reviewer singly, or the upstream PR merge)
- Lanes: lab 18, decomp 14, commons 3, bot 1, api 1
- Cards: 75 80 220 444 1249 1580 1731 1740 1830 1840 2083 2084 2088 2092 11070 19905 51605 52601 52900 53102 55400 56400 56500 57601 58100 58402 59501 59502 59905 59915 61802 64602 69102 69128 69130 74338 74874

### 14. L-safety (32 cards, class L)

- Check: One earned drain night: andyrecert drain run: chicken / safety-portal / death lines in the bot log match the rule; deaths count in results.json.
- Produced by an ordinary andyrecert drain night: up to 32 of 32 cards (U, an upper bound: the cluster sits on the Act 1 route by package and title, not checked card by card, and a feature that ships OFF or needs another class is not exercised); 3 of them name a log line, journal event or ledger field in `evidence:` (V). The others have no such evidence line and need the grep list written for them (section 4, step 2).
- Lanes: bot 31, api 1
- Cards: 206 391 680 1034 1538 1546 1551 1597 1642 1817 2341 2370 2476 4010 4163 4231 7200 11400 21300 23800 29801 52400 58700 74301 74365 74441 74455 74456 74603 74611 74686 74711

### 15. L-leveler-build (32 cards, class L)

- Check: One earned drain night: andyrecert drain run: leveler/area choice lines and clvl-by-minute in the run ledger.
- Produced by an ordinary andyrecert drain night: up to 32 of 32 cards (U, an upper bound: the cluster sits on the Act 1 route by package and title, not checked card by card, and a feature that ships OFF or needs another class is not exercised); 1 of them name a log line, journal event or ledger field in `evidence:` (V). The others have no such evidence line and need the grep list written for them (section 4, step 2).
- Lanes: bot 20, api 7, ship 2, core 2, ops 1
- Cards: 378 529 1610 1618 1793 1905 2230 4300 14001 14500 15000 16501 17500 18900 23100 25702 25755 46800 53601 54701 57300 57700 59908 59911 69118 74314 74352 74355 74383 74647 74690 74791

Clusters below the top 15: L-otherclass 25, X-live-field 25, O-go 22, S-epic-slecon 6, S-superseded 2 (all in the appendix).

### Classes S and D outside the clusters

- S (all 8): 1083 mercgold (U: touches a row of epic-slecon (SoloLeveling true-up, owner priority 1);); 1907 goldfloor (U: touches a row of epic-slecon (SoloLeveling true-up, owner priority 1);); 23000 hardknobs (U: touches a row of epic-slecon (SoloLeveling true-up, owner priority 1);); 2400 beltrefill (U: touches a row of epic-slecon (SoloLeveling true-up, owner priority 1);); 246 sessions (V: retired by owner 2026-12-10, superseded (card body)); 248 awaydrill (V: retired by owner 2026-12-10, superseded (card body)); 50901 bosscap (U: touches a row of epic-slecon (SoloLeveling true-up, owner priority 1);); 74328 brgate (U: touches a row of epic-slecon (SoloLeveling true-up, owner priority 1);).

## 4. Close rule for L cards

A Verify card with class L moves to Done when ONE earned run satisfies all of these (the same label rules as `docs/process/run-labels.md`; the Earned label already requires a registered seed, a clean tree on main and writes after start 0):

1. The run's ledger line has `run_label` Earned and `writes after start: 0` (`d2cheat ledger --since-run <run>`). Anything else is Unverified and closes nothing. V (run-labels.md section 1).
2. The card's feature was ON in that run: the knob or table row named in the card's `result:` has its shipping value in the run's `RUN.txt` config dump or the `effcfg` line, and the card's own `evidence:` log line or journal event appears at least once in the run's bot log (count and first game minute noted). A run in which the code path never fired proves nothing: the card stays Verify. U (no tool prints this join today; lane-lab writes it by hand or as a grep list per cluster).
3. No regression: for the same seed set and engine pin, deaths, park reasons and (when the run reached it) the `boss_killed` assert are not worse than the last Earned drain night; `andyrecert.py report` prints GATE G1 MET or PARTIAL for the Andariel rows. U.
4. The run is on the shipping engine (8-character pin of `release/fork-pins.json`; `andyrecert.sh` refuses another binary). V (runbook).

Fields the close edits on the card (the howto, Closing fields, makes `check.py` enforce `verified: live|offline|U` for cards created and updated on or after 2026-12-05; older cards are grandfathered):

| field | value |
|---|---|
| `status` | Done (`backlog task edit <n> -s Done`) |
| `verified` | `live` for an Earned run; `offline` only for classes O and X |
| `evidence` | append one sentence: run id, scenario row, seed, engine pin, `run_label` Earned, `writes after start: 0`, the log line with its count and first minute, the regression comparison, the night's date |
| `result` | keep; add 'verified live in run <id>' |
| `controls` | only for probe, drill, model-check or gate cards: must not be empty or TODO |

Open point for the coordinator (U): `docs/backlog-howto.md` (Statuses) says the Verify to Done edit adds ONE line `verified: <date> <where> <how>`, while the Closing fields section and `check.py` allow only `live`, `offline` or `U`. This doc follows the enum and puts the date and run in `evidence:`; one of the two paragraphs needs a fix.

Who: lane-lab produces a close sheet after each drain night (card id, run id, count of the log line, first minute, regression line) from the ledger and the bot logs; the lane that created the card, or the coordinator for cards of a lane with no session, applies the edit. A failed or inconclusive night changes nothing. Cards in clusters marked drain N (other classes, Act 2 and later, ladder, vault, updater on a real machine) need their own registered seed row first; that row is a card for lane-lab, not part of this doc.

## 5. Close these first, per lane (offline, this week)

X-doc and X-live cards need no check; the lane edits them in one pass. The named O cards have `verified: offline` already and a command in their evidence. All V.

- **bot** (365 Verify): 32 X cards close with no check: 1654 1790 1813 2250 8720 36100 38102 38310 38320 39310 40750 50100 54001 54004 56501 59909 62609 64600 64603 65203 65218 65222 71904 71907 74418 74550 74551 74552 74591 74598 74612 74685; 17 O cards, 5 already `verified: offline`, first 74308 flakeclear, 1622 whymvp1, 1876 durielaura, 38101 hopwords, 74491 areavault-knobs; 309 L cards wait for a drain night; 7 D or S.
- **ops** (154 Verify): 75 X cards close with no check: 1621 1742 2260 3520 13410 54705 55500 58300 58800 58902 59500 59506 59902 59913 61801 61806 62608 62616 65211 65212 67600 67602 67603 69100 69105 69132 71910 71915 74201 74324 74483 74507 74517 74526 74563 74568 74569 74575 74577 74578 ...; 72 O cards, 11 already `verified: offline`, first 2460 tmpfix, 26531 updrun, 1592 govtools, 2150 ciflow, 2270 hookfix, 13100 backlogdrift2, 74447 verifycol, 74465 lanetags; 7 L cards wait for a drain night; 0 D or S.
- **lab** (116 Verify): 47 X cards close with no check: 1548 1595 1614 1615 1800 1815 2160 2450 2641 2655 3150 5410 18000 18100 23300 23700 25700 27360 30511 41600 41800 49601 51601 56200 56201 58000 58200 58210 58302 58400 58900 59504 59904 59906 62603 65220 69122 69127 71908 71920 ...; 39 O cards, 4 already `verified: offline`, first 20900 sorcseeds, 22600 earnedsave, 27380 placerlive, 45200 saveedit; 12 L cards wait for a drain night; 18 D or S.
- **ui** (79 Verify): 24 X cards close with no check: 47001 48300 48400 48500 49100 49400 51200 54400 55900 69119 74200 74340 74395 74396 74422 74435 74436 74457 74576 74624 74629 74632 74633 74662; 51 O cards, 0 already `verified: offline`; 4 L cards wait for a drain night; 0 D or S.
- **api** (77 Verify): 3 X cards close with no check: 55700 74350 74622; 44 O cards, 15 already `verified: offline`, first 9901 choiceui, 14800 retwait14800, 44901 w-tidy1, 49101 routetable, 69109 apicontract, 69133 apiresume, 74416 watchapi2, 74545 wirepin3; 29 L cards wait for a drain night; 1 D or S.
- **ship** (60 Verify): 17 X cards close with no check: 1589 1750 1794 1797 1798 1799 15500 16742 46300 49600 54704 56902 59900 62611 74361 74511 74515; 30 O cards, 2 already `verified: offline`, first 74386 uigo2, 13300 feedretire; 13 L cards wait for a drain night; 0 D or S.
- **decomp** (14 Verify): 0 X cards close with no check; 0 O cards, 0 already `verified: offline`; 0 L cards wait for a drain night; 14 D or S.
- **core** (8 Verify): 1 X cards close with no check: 1702; 1 O cards, 0 already `verified: offline`; 6 L cards wait for a drain night; 0 D or S.
- **commons** (15 Verify): 5 X cards close with no check: 198 312 582 71917 74437; 3 O cards, 0 already `verified: offline`; 2 L cards wait for a drain night; 5 D or S.
- **board** (3 Verify): 3 X cards close with no check: 74309 74620 74672; 0 O cards, 0 already `verified: offline`; 0 L cards wait for a drain night; 0 D or S.

## 6. Honesty notes

- Nothing was run. The classes come from card text, labels and paths; the V/U column says which. U cards (tag U) are about 302 of 891; they are mostly O cards without `verified: offline` and L cards whose text does not say not verified live.
- 'Accepted by ADR 0031' covers only cards with nothing left to prove or with evidence already in the card. ADR 0031 point 3 reserves a user look for taste or feel; no card was found that needs one by its text, but the check was a text match, not a read of every acceptance box (U).
- Cards with a partial acceptance (unticked boxes already moved to `docs/live-checks.md` rows) are class L when their code is behaviour code; the live-checks row text names the drill and was not re-read for every card (U).
- The epic-slecon S guesses (U) depend on the owner's true-up outcome: if a default stays as it is, the card is L again.

## 7. Appendix: every Verify card

Columns: numeric TASK id, card key, lane, class, tag (V read, U guess), cluster, drain (L only: Y on the Act 1 route, N needs its own row).

| id | card | lane | class | tag | cluster | drain |
|---:|---|---|:-:|:-:|---|:-:|
| 220 | ready-meter | api | D | V | D-decomp |  |
| 44400 | act3chain | api | L | V | L-act2plus | N |
| 193 | originfix | api | L | U | L-boss-quest | Y |
| 1555 | uxwins1 | api | L | V | L-boss-quest | Y |
| 9503 | choiceboard | api | L | V | L-boss-quest | Y |
| 25736 | questnext | api | L | V | L-boss-quest | Y |
| 58600 | apiadd2 | api | L | V | L-boss-quest | Y |
| 158 | unlockbestiary | api | L | V | L-bot-core | Y |
| 159 | unlockrisk | api | L | V | L-bot-core | Y |
| 161 | unlockorderqueue | api | L | V | L-bot-core | Y |
| 1346 | vaultart | api | L | U | L-bot-core | Y |
| 25774 | vaultorders | api | L | V | L-bot-core | Y |
| 74428 | h264prod-go | api | L | V | L-bot-core | Y |
| 14001 | heroplan | api | L | V | L-leveler-build | Y |
| 14500 | setupapi | api | L | V | L-leveler-build | Y |
| 15000 | setupwire | api | L | V | L-leveler-build | Y |
| 16501 | planfacts | api | L | V | L-leveler-build | Y |
| 17500 | ordercreate | api | L | U | L-leveler-build | Y |
| 74314 | apifields | api | L | V | L-leveler-build | Y |
| 74383 | uigo | api | L | V | L-leveler-build | Y |
| 160 | unlockatlas | api | L | V | L-nav | Y |
| 16900 | uiplanpage | api | L | V | L-nav | Y |
| 17200 | uitreeplan | api | L | V | L-nav | Y |
| 17300 | uifighting | api | L | V | L-nav | Y |
| 17400 | uipolicyplan | api | L | V | L-nav | Y |
| 206 | whyline | api | L | U | L-safety | Y |
| 616 | jewelicons | api | L | U | L-town-economy | Y |
| 1752 | langedit | api | L | U | L-town-economy | Y |
| 14100 | needsquiet | api | L | V | L-town-economy | Y |
| 25772 | vaulttip3 | api | L | V | L-town-economy | Y |
| 162 | unlockalerts | api | O | V | O-go |  |
| 25773 | vaultwords | api | O | V | O-go |  |
| 61803 | flakes | api | O | V | O-go |  |
| 62619 | flakes2 | api | O | V | O-go |  |
| 215 | panelgrid | api | O | U | O-pages-uishots |  |
| 225 | panelgrid2 | api | O | U | O-pages-uishots |  |
| 536 | viewerfps | api | O | U | O-pages-uishots |  |
| 580 | pausemenufit | api | O | U | O-pages-uishots |  |
| 1566 | notiftray | api | O | U | O-pages-uishots |  |
| 1807 | livefeed | api | O | U | O-pages-uishots |  |
| 1950 | livefeed2 | api | O | U | O-pages-uishots |  |
| 9901 | choiceui | api | O | V | O-pages-uishots |  |
| 12801 | uihdr | api | O | U | O-pages-uishots |  |
| 13800 | uilive2 | api | O | U | O-pages-uishots |  |
| 13901 | uipolicy2 | api | O | U | O-pages-uishots |  |
| 14237 | uiret2 | api | O | U | O-pages-uishots |  |
| 14300 | uisetup | api | O | U | O-pages-uishots |  |
| 14400 | uiret2wait | api | O | U | O-pages-uishots |  |
| 14650 | uijourney | api | O | U | O-pages-uishots |  |
| 14700 | uivault2 | api | O | U | O-pages-uishots |  |
| 14800 | retwait14800 | api | O | V | O-pages-uishots |  |
| 14900 | hallfit | api | O | U | O-pages-uishots |  |
| 15100 | verify15100 | api | O | U | O-pages-uishots |  |
| 15200 | policycheck | api | O | U | O-pages-uishots |  |
| 17050 | uisetupplan | api | O | U | O-pages-uishots |  |
| 17600 | policycompact | api | O | U | O-pages-uishots |  |
| 17800 | uicheckwait | api | O | U | O-pages-uishots |  |
| 18300 | fightmerc | api | O | U | O-pages-uishots |  |
| 22200 | policyfix | api | O | U | O-pages-uishots |  |
| 44901 | w-tidy1 | api | O | V | O-pages-uishots |  |
| 49101 | routetable | api | O | V | O-pages-uishots |  |
| 69109 | apicontract | api | O | V | O-pages-uishots |  |
| 69133 | apiresume | api | O | V | O-pages-uishots |  |
| 74416 | watchapi2 | api | O | V | O-pages-uishots |  |
| 74510 | neologin | api | O | U | O-pages-uishots |  |
| 74545 | wirepin3 | api | O | V | O-pages-uishots |  |
| 74636 | uishotschar | api | O | V | O-pages-uishots |  |
| 74644 | mercfieldsapi | api | O | V | O-pages-uishots |  |
| 74650 | apibuildcur | api | O | V | O-pages-uishots |  |
| 74651 | uishotsbuild | api | O | V | O-pages-uishots |  |
| 74656 | uishotsskills | api | O | V | O-pages-uishots |  |
| 74659 | skilltabapi | api | O | V | O-pages-uishots |  |
| 74709 | skilltabpalapi | api | O | V | O-pages-uishots |  |
| 74413 | uifixture2 | api | O | U | O-ui-flutter |  |
| 55700 | apigaps | api | X | V | X-doc |  |
| 74350 | land019docs | api | X | V | X-doc |  |
| 74622 | attach404 | api | X | V | X-doc |  |
| 74309 | adr38b | board | X | V | X-doc |  |
| 74620 | uifreezedec | board | X | V | X-doc |  |
| 74672 | uigamedec | board | X | V | X-doc |  |
| 19905 | reachtriage | bot | D | V | D-decomp |  |
| 807 | equipswap | bot | L | U | L-act2plus | N |
| 976 | stepexec1 | bot | L | U | L-act2plus | N |
| 1023 | act2temple | bot | L | V | L-act2plus | N |
| 1041 | placefix | bot | L | V | L-act2plus | N |
| 1044 | bossdone | bot | L | V | L-act2plus | N |
| 1045 | act2handin | bot | L | V | L-act2plus | N |
| 1104 | summonerstall | bot | L | V | L-act2plus | N |
| 1107 | act2night | bot | L | V | L-act2plus | N |
| 1126 | durieltyrael | bot | L | V | L-act2plus | N |
| 1539 | act2fix | bot | L | V | L-act2plus | N |
| 1542 | bossstage2 | bot | L | V | L-act2plus | N |
| 1871 | durielhp | bot | L | V | L-act2plus | N |
| 1872 | act2threat | bot | L | V | L-act2plus | N |
| 5600 | questgatefix | bot | L | V | L-act2plus | N |
| 5700 | sevenfix | bot | L | V | L-act2plus | N |
| 9702 | choiceservice | bot | L | V | L-act2plus | N |
| 10100 | navact25 | bot | L | V | L-act2plus | N |
| 11742 | navtemplate2 | bot | L | V | L-act2plus | N |
| 12101 | bossliterals | bot | L | V | L-act2plus | N |
| 30512 | act34auto | bot | L | V | L-act2plus | N |
| 30720 | act3town | bot | L | V | L-act2plus | N |
| 31622 | act3portal | bot | L | V | L-act2plus | N |
| 42500 | w-act3 | bot | L | V | L-act2plus | N |
| 42600 | w-act4 | bot | L | V | L-act2plus | N |
| 43301 | w-act5 | bot | L | V | L-act2plus | N |
| 43302 | wseals | bot | L | V | L-act2plus | N |
| 43401 | wstairs | bot | L | V | L-act2plus | N |
| 45900 | gidskip | bot | L | V | L-act2plus | N |
| 46900 | act2chain | bot | L | U | L-act2plus | N |
| 52600 | w-act3b | bot | L | V | L-act2plus | N |
| 56901 | w-mercprice | bot | L | V | L-act2plus | N |
| 74333 | act2nav | bot | L | V | L-act2plus | N |
| 74348 | act2tests | bot | L | U | L-act2plus | N |
| 74359 | tyrbot | bot | L | V | L-act2plus | N |
| 74362 | act2fix3 | bot | L | U | L-act2plus | N |
| 74390 | act2summoner | bot | L | V | L-act2plus | N |
| 74394 | act2sancgate | bot | L | V | L-act2plus | N |
| 74420 | act2fixes | bot | L | V | L-act2plus | N |
| 74434 | act2rerun | bot | L | V | L-act2plus | N |
| 74438 | act2maggot | bot | L | V | L-act2plus | N |
| 247 | firstminutes | bot | L | V | L-boss-quest | Y |
| 511 | farmloop | bot | L | V | L-boss-quest | Y |
| 639 | cain45 | bot | L | U | L-boss-quest | Y |
| 643 | cain5b | bot | L | U | L-boss-quest | Y |
| 688 | k1layout | bot | L | V | L-boss-quest | Y |
| 710 | countess3 | bot | L | U | L-boss-quest | Y |
| 801 | handinbtn | bot | L | U | L-boss-quest | Y |
| 1120 | boardsidestart | bot | L | V | L-boss-quest | Y |
| 1562 | bossretry | bot | L | V | L-boss-quest | Y |
| 1573 | splits | bot | L | V | L-boss-quest | Y |
| 1574 | splitsave | bot | L | V | L-boss-quest | Y |
| 1720 | respecword | bot | L | U | L-boss-quest | Y |
| 1904 | tierscore | bot | L | U | L-boss-quest | Y |
| 1960 | d2denvfix | bot | L | V | L-boss-quest | Y |
| 2344 | cardsoff | bot | L | U | L-boss-quest | Y |
| 4910 | parkletgo | bot | L | V | L-boss-quest | Y |
| 6450 | questdrink | bot | L | V | L-boss-quest | Y |
| 6520 | stopstartunpark | bot | L | V | L-boss-quest | Y |
| 13701 | builddrift2 | bot | L | U | L-boss-quest | Y |
| 16100 | qsave | bot | L | V | L-boss-quest | Y |
| 16800 | roadfull | bot | L | U | L-boss-quest | Y |
| 22800 | dangerelem | bot | L | U | L-boss-quest | Y |
| 25760 | playcap | bot | L | V | L-boss-quest | Y |
| 25769 | qwait | bot | L | V | L-boss-quest | Y |
| 27312 | placerwire | bot | L | V | L-boss-quest | Y |
| 32633 | cfgorder | bot | L | V | L-boss-quest | Y |
| 42300 | w-hop | bot | L | U | L-boss-quest | Y |
| 44100 | baalrestart | bot | L | V | L-boss-quest | Y |
| 47500 | whywait | bot | L | V | L-boss-quest | Y |
| 609 | survrecover | bot | L | U | L-bot-core | Y |
| 738 | pgtaps | bot | L | U | L-bot-core | Y |
| 791 | vaultwire | bot | L | U | L-bot-core | Y |
| 981 | ticklog | bot | L | V | L-bot-core | Y |
| 1077 | tuningwrite | bot | L | V | L-bot-core | Y |
| 1135 | zonek | bot | L | V | L-bot-core | Y |
| 1328 | vaultclear | bot | L | V | L-bot-core | Y |
| 1525 | gearsetup | bot | L | V | L-bot-core | Y |
| 1568 | logfix | bot | L | V | L-bot-core | Y |
| 2045 | itemscore | bot | L | U | L-bot-core | Y |
| 2343 | sheetisolation | bot | L | U | L-bot-core | Y |
| 15800 | savedirs | bot | L | V | L-bot-core | Y |
| 25709 | didleon | bot | L | V | L-bot-core | Y |
| 28171 | g7synth | bot | L | V | L-bot-core | Y |
| 44000 | g7faithful | bot | L | V | L-bot-core | Y |
| 62605 | roamloop | bot | L | V | L-bot-core | Y |
| 68700 | cleanupfix | bot | L | V | L-bot-core | Y |
| 74300 | tablesrace | bot | L | V | L-bot-core | Y |
| 74354 | land019knobs | bot | L | V | L-bot-core | Y |
| 74391 | vault404 | bot | L | V | L-bot-core | Y |
| 164 | beltplan | bot | L | V | L-combat | Y |
| 186 | sensestarget | bot | L | V | L-combat | Y |
| 233 | packfight | bot | L | U | L-combat | Y |
| 239 | packfight2 | bot | L | U | L-combat | Y |
| 414 | levelplan3 | bot | L | V | L-combat | Y |
| 655 | survhold3 | bot | L | U | L-combat | Y |
| 722 | dlv-upkeep-state | bot | L | V | L-combat | Y |
| 724 | dlv-mark | bot | L | V | L-combat | Y |
| 1037 | auraupkeep | bot | L | V | L-combat | Y |
| 1039 | upkeepcmp | bot | L | V | L-combat | Y |
| 1042 | palzeal | bot | L | V | L-combat | Y |
| 1047 | prereq | bot | L | V | L-combat | Y |
| 1327 | towerguard | bot | L | V | L-combat | Y |
| 1545 | sorcstr | bot | L | U | L-combat | Y |
| 1638 | fighttrace | bot | L | V | L-combat | Y |
| 1640 | bosslog | bot | L | V | L-combat | Y |
| 1650 | engagefix | bot | L | U | L-combat | Y |
| 1732 | monrange | bot | L | V | L-combat | Y |
| 1733 | monstand | bot | L | V | L-combat | Y |
| 1906 | mercplan | bot | L | V | L-combat | Y |
| 2024 | antidotestack | bot | L | V | L-combat | Y |
| 2026 | awaydensity | bot | L | U | L-combat | Y |
| 2043 | tracekinds | bot | L | U | L-combat | Y |
| 2200 | andystage | bot | L | V | L-combat | Y |
| 2240 | nestdepth | bot | L | U | L-combat | Y |
| 2241 | pinfight | bot | L | V | L-combat | Y |
| 2465 | potsupply | bot | L | U | L-combat | Y |
| 2469 | potgrade | bot | L | V | L-combat | Y |
| 2750 | fmlight | bot | L | V | L-combat | Y |
| 3870 | mercchores | bot | L | V | L-combat | Y |
| 8140 | sorcaheadhold | bot | L | V | L-combat | Y |
| 8417 | gameclock | bot | L | V | L-combat | Y |
| 19200 | fightdesk | bot | L | V | L-combat | Y |
| 20200 | sorcfaith | bot | L | U | L-combat | Y |
| 22500 | dmgunits | bot | L | U | L-combat | Y |
| 41301 | capdata | bot | L | V | L-combat | Y |
| 48601 | w-dualwield | bot | L | V | L-combat | Y |
| 54002 | capdata2 | bot | L | V | L-combat | Y |
| 54401 | capdata3 | bot | L | V | L-combat | Y |
| 65215 | akaraheal | bot | L | V | L-combat | Y |
| 74375 | casterband | bot | L | V | L-combat | Y |
| 74440 | earned-potions | bot | L | V | L-combat | Y |
| 74553 | stageportalfix | bot | L | V | L-combat | Y |
| 74554 | mercfeedfix | bot | L | V | L-combat | Y |
| 74596 | mercantidote2 | bot | L | V | L-combat | Y |
| 74658 | skilltabnames | bot | L | V | L-combat | Y |
| 74677 | skillswirenames | bot | L | V | L-combat | Y |
| 74708 | skilltabpal | bot | L | V | L-combat | Y |
| 74780 | herostatbot | bot | L | V | L-combat | Y |
| 74796 | herostatar | bot | L | V | L-combat | Y |
| 74797 | herostatwire | bot | L | V | L-combat | Y |
| 74802 | ignorerace | bot | L | V | L-combat | Y |
| 378 | bounce3 | bot | L | U | L-leveler-build | Y |
| 529 | resetinstant | bot | L | V | L-leveler-build | Y |
| 1618 | sorcfields | bot | L | U | L-leveler-build | Y |
| 1905 | respecgear | bot | L | V | L-leveler-build | Y |
| 2230 | farmsched | bot | L | U | L-leveler-build | Y |
| 4300 | brokengear | bot | L | V | L-leveler-build | Y |
| 18900 | sorcvit | bot | L | U | L-leveler-build | Y |
| 25702 | defaultplan | bot | L | V | L-leveler-build | Y |
| 25755 | strfloor | bot | L | V | L-leveler-build | Y |
| 53601 | w-rogue | bot | L | V | L-leveler-build | Y |
| 54701 | farmgates | bot | L | V | L-leveler-build | Y |
| 57300 | past30b | bot | L | V | L-leveler-build | Y |
| 57700 | resistpen | bot | L | V | L-leveler-build | Y |
| 59908 | leanloop | bot | L | V | L-leveler-build | Y |
| 59911 | bandfix | bot | L | V | L-leveler-build | Y |
| 74352 | land019lean | bot | L | V | L-leveler-build | Y |
| 74355 | land019zero | bot | L | V | L-leveler-build | Y |
| 74647 | apiwordsbot | bot | L | V | L-leveler-build | Y |
| 74690 | artkeyshero | bot | L | V | L-leveler-build | Y |
| 74791 | ladderrw | bot | L | V | L-leveler-build | Y |
| 320 | lootmemory | bot | L | V | L-nav | Y |
| 497 | botstuck | bot | L | V | L-nav | Y |
| 542 | support | bot | L | V | L-nav | Y |
| 699 | countess | bot | L | U | L-nav | Y |
| 708 | andariel1 | bot | L | U | L-nav | Y |
| 1084 | cellar3gate | bot | L | U | L-nav | Y |
| 1102 | navbarracks | bot | L | V | L-nav | Y |
| 1141 | navdodge | bot | L | V | L-nav | Y |
| 1575 | stagefix | bot | L | V | L-nav | Y |
| 1596 | navsweep | bot | L | U | L-nav | Y |
| 1611 | smithfix | bot | L | V | L-nav | Y |
| 1643 | navbot | bot | L | V | L-nav | Y |
| 1734 | monkite | bot | L | V | L-nav | Y |
| 2046 | progresswatch | bot | L | V | L-nav | Y |
| 2440 | wiredeliv | bot | L | U | L-nav | Y |
| 6040 | monkgatenav | bot | L | V | L-nav | Y |
| 6110 | casterrestock | bot | L | V | L-nav | Y |
| 6610 | gatedoorlog | bot | L | V | L-nav | Y |
| 6850 | farsidetp | bot | L | V | L-nav | Y |
| 8310 | sorcstandoff | bot | L | V | L-nav | Y |
| 8560 | navid | bot | L | V | L-nav | Y |
| 9610 | navexec | bot | L | V | L-nav | Y |
| 10400 | navvoid9905 | bot | L | U | L-nav | Y |
| 10500 | navbridge | bot | L | V | L-nav | Y |
| 10710 | navwphop | bot | L | V | L-nav | Y |
| 10910 | navcorpus | bot | L | V | L-nav | Y |
| 11300 | navtemplate | bot | L | V | L-nav | Y |
| 11510 | navexec2 | bot | L | V | L-nav | Y |
| 36101 | padfix | bot | L | V | L-nav | Y |
| 52201 | nofallback | bot | L | V | L-nav | Y |
| 65221 | probes | bot | L | U | L-nav | Y |
| 74599 | portalsupply2 | bot | L | V | L-nav | Y |
| 74804 | failsafestall | bot | L | V | L-nav | Y |
| 74821 | brokehero2 | bot | L | V | L-nav | Y |
| 817 | necro5 | bot | L | V | L-otherclass | N |
| 846 | allocfix | bot | L | V | L-otherclass | N |
| 1127 | drilldrivers | bot | L | V | L-otherclass | N |
| 1137 | amazonbow | bot | L | V | L-otherclass | N |
| 1142 | clsfix | bot | L | V | L-otherclass | N |
| 1144 | ownerdec | bot | L | V | L-otherclass | N |
| 1657 | dlgrad1 | bot | L | V | L-otherclass | N |
| 2100 | slotest | bot | L | U | L-otherclass | N |
| 2410 | barbarianfull | bot | L | U | L-otherclass | N |
| 2420 | palskills | bot | L | V | L-otherclass | N |
| 2472 | barbsmelevers | bot | L | U | L-otherclass | N |
| 2640 | slbuilds | bot | L | V | L-otherclass | N |
| 3077 | necrosolid | bot | L | U | L-otherclass | N |
| 8330 | builddrift | bot | L | V | L-otherclass | N |
| 12420 | necrorerun | bot | L | V | L-otherclass | N |
| 49900 | w-barb019 | bot | L | V | L-otherclass | N |
| 53104 | w-barb019c | bot | L | V | L-otherclass | N |
| 55800 | w-barb019d | bot | L | V | L-otherclass | N |
| 74540 | necrocaps2 | bot | L | V | L-otherclass | N |
| 74541 | drudefault | bot | L | V | L-otherclass | N |
| 74542 | barbdead | bot | L | V | L-otherclass | N |
| 74543 | amazondead | bot | L | V | L-otherclass | N |
| 74544 | assfade | bot | L | V | L-otherclass | N |
| 74549 | tablewire | bot | L | V | L-otherclass | N |
| 74556 | necrotag | bot | L | V | L-otherclass | N |
| 391 | beltfix | bot | L | V | L-safety | Y |
| 680 | cainfix3 | bot | L | U | L-safety | Y |
| 1034 | arbloop | bot | L | V | L-safety | Y |
| 1538 | bossstage | bot | L | V | L-safety | Y |
| 1546 | bossadapter | bot | L | V | L-safety | Y |
| 1551 | arenarun | bot | L | U | L-safety | Y |
| 1597 | adaptsave | bot | L | V | L-safety | Y |
| 1642 | bossbehaviour | bot | L | V | L-safety | Y |
| 1817 | palgatefix | bot | L | V | L-safety | Y |
| 2341 | hcparity | bot | L | V | L-safety | Y |
| 2370 | questionswave1 | bot | L | V | L-safety | Y |
| 2476 | beltgrade | bot | L | V | L-safety | Y |
| 4010 | corpseretrieve | bot | L | V | L-safety | Y |
| 4163 | monkgate | bot | L | V | L-safety | Y |
| 4231 | potionpause | bot | L | V | L-safety | Y |
| 7200 | rewardpaid | bot | L | V | L-safety | Y |
| 11400 | corpseidea | bot | L | V | L-safety | Y |
| 21300 | chickenprior | bot | L | U | L-safety | Y |
| 23800 | gatekn2 | bot | L | U | L-safety | Y |
| 29801 | hcwire | bot | L | V | L-safety | Y |
| 52400 | mercplayer | bot | L | V | L-safety | Y |
| 58700 | w-brcount | bot | L | V | L-safety | Y |
| 74301 | deskpanic | bot | L | V | L-safety | Y |
| 74365 | land019p7fix | bot | L | V | L-safety | Y |
| 74441 | earnedreflex | bot | L | V | L-safety | Y |
| 74455 | andlog | bot | L | V | L-safety | Y |
| 74456 | andfix | bot | L | V | L-safety | Y |
| 74603 | stageretreat | bot | L | V | L-safety | Y |
| 74611 | deathlog | bot | L | V | L-safety | Y |
| 74686 | escapelog | bot | L | V | L-safety | Y |
| 74711 | portalearly | bot | L | V | L-safety | Y |
| 138 | freshstart | bot | L | U | L-town-economy | Y |
| 183 | recoverypace | bot | L | U | L-town-economy | Y |
| 212 | invui | bot | L | V | L-town-economy | Y |
| 538 | farmloop2 | bot | L | V | L-town-economy | Y |
| 654 | bulkid | bot | L | U | L-town-economy | Y |
| 658 | bulkid2 | bot | L | U | L-town-economy | Y |
| 709 | boardprereq | bot | L | V | L-town-economy | Y |
| 711 | chores2 | bot | L | U | L-town-economy | Y |
| 778 | vaultreveal | bot | L | U | L-town-economy | Y |
| 781 | bsm7 | bot | L | U | L-town-economy | Y |
| 786 | vaultpay | bot | L | U | L-town-economy | Y |
| 816 | sellall | bot | L | U | L-town-economy | Y |
| 930 | equipv2 | bot | L | V | L-town-economy | Y |
| 1050 | vaultperf | bot | L | U | L-town-economy | Y |
| 1108 | townnight | bot | L | U | L-town-economy | Y |
| 1114 | fix1b | bot | L | V | L-town-economy | Y |
| 1132 | savesafe | bot | L | V | L-town-economy | Y |
| 1143 | replan | bot | L | V | L-town-economy | Y |
| 1535 | gearsetup2 | bot | L | V | L-town-economy | Y |
| 1541 | bossquest | bot | L | V | L-town-economy | Y |
| 1577 | imbuefix | bot | L | V | L-town-economy | Y |
| 1608 | imbueslot | bot | L | V | L-town-economy | Y |
| 1651 | townnpcpreset | bot | L | U | L-town-economy | Y |
| 1809 | vaultgrad | bot | L | V | L-town-economy | Y |
| 2021 | bossdrink | bot | L | U | L-town-economy | Y |
| 2190 | townbuycure | bot | L | V | L-town-economy | Y |
| 2560 | slgear | bot | L | U | L-town-economy | Y |
| 3090 | potionloop | bot | L | V | L-town-economy | Y |
| 3210 | potionloop2 | bot | L | V | L-town-economy | Y |
| 3900 | weaponrebuy | bot | L | V | L-town-economy | Y |
| 4410 | repairauto | bot | L | V | L-town-economy | Y |
| 5420 | beltslotlift | bot | L | V | L-town-economy | Y |
| 5430 | andykit | bot | L | V | L-town-economy | Y |
| 6200 | invdrink | bot | L | V | L-town-economy | Y |
| 7020 | rewardheal | bot | L | V | L-town-economy | Y |
| 7460 | questbot | bot | L | V | L-town-economy | Y |
| 8601 | imbuepick | bot | L | V | L-town-economy | Y |
| 16500 | planroad | bot | L | U | L-town-economy | Y |
| 21100 | gatefloors | bot | L | U | L-town-economy | Y |
| 21200 | potiontrig | bot | L | U | L-town-economy | Y |
| 22300 | denpair | bot | L | U | L-town-economy | Y |
| 23901 | planrespecgold | bot | L | U | L-town-economy | Y |
| 25771 | vaulttab | bot | L | V | L-town-economy | Y |
| 26411 | resistown | bot | L | V | L-town-economy | Y |
| 29950 | hopreview | bot | L | V | L-town-economy | Y |
| 53600 | bosscapneeds | bot | L | V | L-town-economy | Y |
| 56700 | w-hirereader | bot | L | V | L-town-economy | Y |
| 71911 | potionA | bot | L | V | L-town-economy | Y |
| 74351 | land019claim | bot | L | V | L-town-economy | Y |
| 74356 | tidy019 | bot | L | V | L-town-economy | Y |
| 74439 | earnedrogue | bot | L | V | L-town-economy | Y |
| 74443 | earnedpicker | bot | L | V | L-town-economy | Y |
| 74444 | earnedtrips | bot | L | V | L-town-economy | Y |
| 74449 | earned-rogue2 | bot | L | V | L-town-economy | Y |
| 74604 | gatekitwait | bot | L | V | L-town-economy | Y |
| 74610 | merchandin | bot | L | V | L-town-economy | Y |
| 74643 | mercfieldsbot | bot | L | V | L-town-economy | Y |
| 74798 | packshadow | bot | L | V | L-town-economy | Y |
| 1103 | cainspin | bot | O | V | O-go |  |
| 1622 | whymvp1 | bot | O | V | O-go |  |
| 1876 | durielaura | bot | O | V | O-go |  |
| 9100 | navledger | bot | O | U | O-go |  |
| 12100 | modeflag | bot | O | V | O-go |  |
| 13600 | dlretire1207 | bot | O | V | O-go |  |
| 24400 | dlapply | bot | O | V | O-go |  |
| 32634 | radfix | bot | O | V | O-go |  |
| 38101 | hopwords | bot | O | V | O-go |  |
| 65204 | campaignflake | bot | O | V | O-go |  |
| 67601 | orderflake | bot | O | V | O-go |  |
| 67605 | orderproof | bot | O | V | O-go |  |
| 74308 | flakeclear | bot | O | V | O-go |  |
| 74358 | act2sailgate | bot | O | V | O-go |  |
| 74389 | act2duriel | bot | O | V | O-go |  |
| 74491 | areavault-knobs | bot | O | V | O-go |  |
| 55901 | apiadd | bot | O | U | O-pages-uishots |  |
| 1083 | mercgold | bot | S | U | S-epic-slecon |  |
| 1907 | goldfloor | bot | S | U | S-epic-slecon |  |
| 2400 | beltrefill | bot | S | U | S-epic-slecon |  |
| 23000 | hardknobs | bot | S | U | S-epic-slecon |  |
| 50901 | bosscap | bot | S | U | S-epic-slecon |  |
| 74328 | brgate | bot | S | U | S-epic-slecon |  |
| 2250 | priorartround2 | bot | X | V | X-doc |  |
| 8720 | navroot | bot | X | V | X-doc |  |
| 36100 | necroscope | bot | X | V | X-doc |  |
| 38102 | classaudit-assassin | bot | X | V | X-doc |  |
| 38310 | amazonaudit | bot | X | V | X-doc |  |
| 38320 | druidaudit | bot | X | V | X-doc |  |
| 39310 | barbaudit | bot | X | V | X-doc |  |
| 40750 | necroaudit2 | bot | X | V | X-doc |  |
| 50100 | brokehero | bot | X | V | X-doc |  |
| 54001 | sme3145 | bot | X | V | X-doc |  |
| 54004 | past30gap | bot | X | V | X-doc |  |
| 56501 | mercprice | bot | X | V | X-doc |  |
| 59909 | xphour | bot | X | V | X-doc |  |
| 62609 | prnext7 | bot | X | V | X-doc |  |
| 64600 | lifegate | bot | X | V | X-doc |  |
| 64603 | pitdata | bot | X | V | X-doc |  |
| 65203 | xpreconcile | bot | X | V | X-doc |  |
| 65218 | barracksdesign | bot | X | V | X-doc |  |
| 65222 | barracksdata | bot | X | V | X-doc |  |
| 71904 | slact1 | bot | X | V | X-doc |  |
| 71907 | deathprice | bot | X | V | X-doc |  |
| 74418 | act2review | bot | X | V | X-doc |  |
| 74550 | andyrecert2 | bot | X | V | X-doc |  |
| 74551 | stageportal | bot | X | V | X-doc |  |
| 74552 | mercfeed | bot | X | V | X-doc |  |
| 74591 | earnedtreat | bot | X | V | X-doc |  |
| 74598 | portalprobe | bot | X | V | X-doc |  |
| 74612 | levelwall | bot | X | V | X-doc |  |
| 74685 | deathsum | bot | X | V | X-doc |  |
| 1654 | barbshouts | bot | X | V | X-live-field |  |
| 1790 | palexp | bot | X | V | X-live-field |  |
| 1813 | navstall | bot | X | V | X-live-field |  |
| 75 | fid-xp-award | commons | D | V | D-decomp |  |
| 80 | fid-layout-act1 | commons | D | V | D-decomp |  |
| 1249 | fightrowdiag | commons | D | V | D-decomp |  |
| 1106 | bsmnight | commons | L | U | L-boss-quest | Y |
| 3400 | runlabeldocs | commons | L | U | L-bot-core | Y |
| 705 | countess2 | commons | O | U | O-scenario-offline |  |
| 27520 | andyrecert | commons | O | U | O-scenario-offline |  |
| 1110 | led1 | commons | O | U | O-tools-ci |  |
| 246 | sessions | commons | S | V | S-superseded |  |
| 248 | awaydrill | commons | S | V | S-superseded |  |
| 198 | questdrill | commons | X | V | X-doc |  |
| 312 | queuespeed | commons | X | V | X-doc |  |
| 582 | botcpulive | commons | X | V | X-doc |  |
| 71917 | gateown2 | commons | X | V | X-doc |  |
| 74437 | projreview | commons | X | V | X-doc |  |
| 1808 | vaultverbs | core | L | V | L-bot-core | Y |
| 9301 | itemsvc | core | L | V | L-bot-core | Y |
| 1038 | casthold | core | L | V | L-combat | Y |
| 1040 | skillhand | core | L | V | L-combat | Y |
| 23100 | clockmask | core | L | U | L-leveler-build | Y |
| 46800 | nophone | core | L | V | L-leveler-build | Y |
| 71902 | flakefix2 | core | O | V | O-go |  |
| 1702 | doorsverb | core | X | V | X-live-field |  |
| 444 | verifyp03p05 | decomp | D | V | D-decomp |  |
| 1731 | monfid2 | decomp | D | V | D-decomp |  |
| 2083 | d2mooaip | decomp | D | V | D-decomp |  |
| 2084 | monguide | decomp | D | V | D-decomp |  |
| 2088 | structnames | decomp | D | V | D-decomp |  |
| 2092 | inactiverestore | decomp | D | V | D-decomp |  |
| 11070 | levelgen | decomp | D | V | D-decomp |  |
| 56400 | gidgfix | decomp | D | V | D-decomp |  |
| 59502 | radfix2 | decomp | D | V | D-decomp |  |
| 59905 | radfix3 | decomp | D | V | D-decomp |  |
| 61802 | councilfix6 | decomp | D | V | D-decomp |  |
| 64602 | imbuetext2 | decomp | D | V | D-decomp |  |
| 74338 | tyraeldoor | decomp | D | V | D-decomp |  |
| 74874 | pr29fix | decomp | D | V | D-decomp |  |
| 1580 | pallheld | lab | D | V | D-decomp |  |
| 1740 | fidstatic | lab | D | V | D-decomp |  |
| 1830 | monfid2a | lab | D | V | D-decomp |  |
| 1840 | monfid2b | lab | D | V | D-decomp |  |
| 51605 | gidfix | lab | D | V | D-decomp |  |
| 52601 | prnext | lab | D | V | D-decomp |  |
| 52900 | meshverify | lab | D | V | D-decomp |  |
| 53102 | meshfix | lab | D | V | D-decomp |  |
| 55400 | prnext2 | lab | D | V | D-decomp |  |
| 56500 | hirereader | lab | D | V | D-decomp |  |
| 57601 | prnext3 | lab | D | V | D-decomp |  |
| 58100 | councilfix | lab | D | V | D-decomp |  |
| 58402 | prnext4 | lab | D | V | D-decomp |  |
| 59501 | prnext5 | lab | D | V | D-decomp |  |
| 59915 | imbueverify2 | lab | D | V | D-decomp |  |
| 69102 | councilfollow | lab | D | V | D-decomp |  |
| 69128 | decompnext2 | lab | D | V | D-decomp |  |
| 69130 | decompnext3 | lab | D | V | D-decomp |  |
| 1605 | sorcheld | lab | L | V | L-boss-quest | Y |
| 123 | updboot | lab | L | U | L-bot-core | Y |
| 170 | pactnative | lab | L | U | L-bot-core | Y |
| 979 | faultsoak | lab | L | U | L-bot-core | Y |
| 1593 | splitrestore | lab | L | V | L-bot-core | Y |
| 3700 | mirrorfacts | lab | L | U | L-bot-core | Y |
| 5830 | healholdtap | lab | L | V | L-bot-core | Y |
| 19800 | snappromote | lab | L | V | L-bot-core | Y |
| 74562 | ui110packlinux | lab | L | V | L-bot-core | Y |
| 19700 | splitbandy | lab | L | V | L-combat | Y |
| 1035 | faultstall | lab | L | U | L-nav | Y |
| 1630 | officialrows | lab | L | V | L-town-economy | Y |
| 1105 | drillskills | lab | O | U | O-scenario-offline |  |
| 1522 | palandy | lab | O | U | O-scenario-offline |  |
| 1526 | actmetrics | lab | O | U | O-scenario-offline |  |
| 1547 | bossarena | lab | O | U | O-scenario-offline |  |
| 1601 | readyarb | lab | O | U | O-scenario-offline |  |
| 1713 | necroneeds | lab | O | U | O-scenario-offline |  |
| 1805 | vaultscfix | lab | O | U | O-scenario-offline |  |
| 1806 | vaultnowhere | lab | O | U | O-scenario-offline |  |
| 3010 | officialtool | lab | O | U | O-scenario-offline |  |
| 3300 | runlabels | lab | O | U | O-scenario-offline |  |
| 3600 | runlabel2 | lab | O | U | O-scenario-offline |  |
| 5230 | handintap | lab | O | U | O-scenario-offline |  |
| 6700 | tapperrearm | lab | O | U | O-scenario-offline |  |
| 7100 | act2earned | lab | O | U | O-scenario-offline |  |
| 12560 | judgeminion | lab | O | U | O-scenario-offline |  |
| 15300 | necroofficial | lab | O | U | O-scenario-offline |  |
| 20900 | sorcseeds | lab | O | V | O-scenario-offline |  |
| 21500 | necroearned | lab | O | U | O-scenario-offline |  |
| 21700 | hcarena | lab | O | U | O-scenario-offline |  |
| 22600 | earnedsave | lab | O | V | O-scenario-offline |  |
| 25200 | phase2arms | lab | O | U | O-scenario-offline |  |
| 27380 | placerlive | lab | O | V | O-scenario-offline |  |
| 27801 | nightv2 | lab | O | U | O-scenario-offline |  |
| 43100 | drillrows | lab | O | U | O-scenario-offline |  |
| 45200 | saveedit | lab | O | V | O-scenario-offline |  |
| 45401 | m4relaunch | lab | O | U | O-scenario-offline |  |
| 50900 | tapskip | lab | O | U | O-scenario-offline |  |
| 62604 | stallfreeze | lab | O | U | O-scenario-offline |  |
| 65213 | rowmetrics | lab | O | U | O-scenario-offline |  |
| 65214 | paladintools | lab | O | U | O-scenario-offline |  |
| 65224 | tapswitch | lab | O | U | O-scenario-offline |  |
| 74334 | splitpromote | lab | O | U | O-scenario-offline |  |
| 74337 | act2sorckit | lab | O | U | O-scenario-offline |  |
| 74353 | land019gold5 | lab | O | U | O-scenario-offline |  |
| 74387 | act2town | lab | O | U | O-scenario-offline |  |
| 74426 | labstat | lab | O | U | O-scenario-offline |  |
| 74597 | runlabelblank | lab | O | U | O-scenario-offline |  |
| 53 | abmerc | lab | O | U | O-tools-ci |  |
| 71906 | utcdate | lab | O | U | O-tools-ci |  |
| 1548 | linsoak | lab | X | V | X-doc |  |
| 1595 | recert | lab | X | V | X-doc |  |
| 1614 | earnedpal | lab | X | V | X-doc |  |
| 1615 | earnedsorc | lab | X | V | X-doc |  |
| 2450 | regress1 | lab | X | V | X-doc |  |
| 2641 | solidstatus | lab | X | V | X-doc |  |
| 18000 | earned13 | lab | X | V | X-doc |  |
| 25700 | soakstall | lab | X | V | X-doc |  |
| 27360 | soakwrite | lab | X | V | X-doc |  |
| 30511 | act2m4 | lab | X | V | X-doc |  |
| 41600 | nightready | lab | X | V | X-doc |  |
| 41800 | rcdiff | lab | X | V | X-doc |  |
| 49601 | andystall | lab | X | V | X-doc |  |
| 51601 | gidverify | lab | X | V | X-doc |  |
| 56200 | gidgverify | lab | X | V | X-doc |  |
| 56201 | gatepre | lab | X | V | X-doc |  |
| 58000 | councilverify | lab | X | V | X-doc |  |
| 58200 | g1val | lab | X | V | X-doc |  |
| 58210 | councilverify2 | lab | X | V | X-doc |  |
| 58302 | h6diag | lab | X | V | X-doc |  |
| 58400 | h6stall | lab | X | V | X-doc |  |
| 58900 | radverify | lab | X | V | X-doc |  |
| 59504 | radverify2 | lab | X | V | X-doc |  |
| 59904 | councilverify3 | lab | X | V | X-doc |  |
| 59906 | timebudget | lab | X | V | X-doc |  |
| 62603 | stall6111 | lab | X | V | X-doc |  |
| 65220 | tapsign | lab | X | V | X-doc |  |
| 69122 | healerverify | lab | X | V | X-doc |  |
| 69127 | extractreview | lab | X | V | X-doc |  |
| 71908 | archash | lab | X | V | X-doc |  |
| 71920 | softarm | lab | X | V | X-doc |  |
| 74304 | chickenarm | lab | X | V | X-doc |  |
| 74404 | act2integ | lab | X | V | X-doc |  |
| 74445 | earned-baseline | lab | X | V | X-doc |  |
| 74505 | lanelab | lab | X | V | X-doc |  |
| 74701 | charboxes | lab | X | V | X-doc |  |
| 74710 | charboxfix | lab | X | V | X-doc |  |
| 74803 | nightdoc | lab | X | V | X-doc |  |
| 1800 | palgate | lab | X | V | X-live-field |  |
| 1815 | macbuild3 | lab | X | V | X-live-field |  |
| 2160 | macbuild5 | lab | X | V | X-live-field |  |
| 2655 | officialtown | lab | X | V | X-live-field |  |
| 3150 | necroctl | lab | X | V | X-live-field |  |
| 5410 | sorcearned | lab | X | V | X-live-field |  |
| 18100 | macsmoke | lab | X | V | X-live-field |  |
| 23300 | linuxsmoke | lab | X | V | X-live-field |  |
| 23700 | attnlive | lab | X | V | X-live-field |  |
| 1627 | maclab | ops | L | V | L-boss-quest | Y |
| 994 | autorevert1 | ops | L | V | L-bot-core | Y |
| 1544 | trueup | ops | L | V | L-bot-core | Y |
| 1590 | govlabels | ops | L | V | L-bot-core | Y |
| 2310 | leakfast | ops | L | U | L-bot-core | Y |
| 69118 | uisign | ops | L | V | L-leveler-build | Y |
| 49801 | buildstamp | ops | L | V | L-nav | Y |
| 15700 | plandataflake | ops | O | V | O-go |  |
| 2150 | ciflow | ops | O | V | O-scenario-offline |  |
| 74313 | nightharden | ops | O | U | O-scenario-offline |  |
| 1617 | macdeploy | ops | O | U | O-ship-bundle |  |
| 15610 | macdmg | ops | O | U | O-ship-bundle |  |
| 24100 | relstable | ops | O | U | O-ship-bundle |  |
| 74302 | relfix | ops | O | U | O-ship-bundle |  |
| 74316 | relmetafix | ops | O | U | O-ship-bundle |  |
| 74516 | ui110e | ops | O | U | O-ship-bundle |  |
| 74529 | uiworkflow | ops | O | U | O-ship-bundle |  |
| 74573 | ffpin | ops | O | U | O-ship-bundle |  |
| 74586 | machorpath | ops | O | U | O-ship-bundle |  |
| 74587 | machofat | ops | O | U | O-ship-bundle |  |
| 74588 | machorpath2 | ops | O | U | O-ship-bundle |  |
| 74590 | rel0110b | ops | O | U | O-ship-bundle |  |
| 74594 | ffmpegcomment | ops | O | U | O-ship-bundle |  |
| 1591 | govdocs | ops | O | U | O-tools-ci |  |
| 1592 | govtools | ops | O | V | O-tools-ci |  |
| 2270 | hookfix | ops | O | V | O-tools-ci |  |
| 2460 | tmpfix | ops | O | V | O-tools-ci |  |
| 2467 | ownsrename | ops | O | U | O-tools-ci |  |
| 2470 | labwinleak | ops | O | U | O-tools-ci |  |
| 12701 | dochyg | ops | O | U | O-tools-ci |  |
| 13100 | backlogdrift2 | ops | O | V | O-tools-ci |  |
| 19902 | macsoakfix | ops | O | U | O-tools-ci |  |
| 25748 | winsmoke | ops | O | U | O-tools-ci |  |
| 26412 | drills | ops | O | U | O-tools-ci |  |
| 26531 | updrun | ops | O | V | O-tools-ci |  |
| 27330 | updrillfix | ops | O | U | O-tools-ci |  |
| 29310 | g3prep | ops | O | U | O-tools-ci |  |
| 29320 | g2prep | ops | O | U | O-tools-ci |  |
| 29400 | g2rejudge | ops | O | U | O-tools-ci |  |
| 34010 | macE | ops | O | U | O-tools-ci |  |
| 44302 | macsoakfix2 | ops | O | U | O-tools-ci |  |
| 48802 | guirun | ops | O | U | O-tools-ci |  |
| 56903 | morning0117 | ops | O | U | O-tools-ci |  |
| 59901 | nighttools | ops | O | U | O-tools-ci |  |
| 62606 | soakfreeze | ops | O | U | O-tools-ci |  |
| 64601 | precheck | ops | O | U | O-tools-ci |  |
| 69103 | nightfix | ops | O | U | O-tools-ci |  |
| 69104 | nightproof | ops | O | U | O-tools-ci |  |
| 71900 | g5tool2 | ops | O | U | O-tools-ci |  |
| 71903 | redfix | ops | O | U | O-tools-ci |  |
| 71912 | evidmask | ops | O | U | O-tools-ci |  |
| 74307 | soakmerc | ops | O | U | O-tools-ci |  |
| 74423 | fixeskey | ops | O | U | O-tools-ci |  |
| 74447 | verifycol | ops | O | V | O-tools-ci |  |
| 74450 | nightly-uistamp | ops | O | U | O-tools-ci |  |
| 74465 | lanetags | ops | O | V | O-tools-ci |  |
| 74477 | lanemanifest | ops | O | U | O-tools-ci |  |
| 74478 | lanelink | ops | O | U | O-tools-ci |  |
| 74480 | uici | ops | O | U | O-tools-ci |  |
| 74490 | areavault-rules | ops | O | V | O-tools-ci |  |
| 74493 | areavault-ci | ops | O | U | O-tools-ci |  |
| 74533 | nightprep | ops | O | U | O-tools-ci |  |
| 74535 | actionlint | ops | O | U | O-tools-ci |  |
| 74557 | hangulcheck | ops | O | U | O-tools-ci |  |
| 74564 | backlogsize | ops | O | U | O-tools-ci |  |
| 74565 | wirechecksize | ops | O | U | O-tools-ci |  |
| 74567 | backlogprune | ops | O | U | O-tools-ci |  |
| 74570 | cardstateev | ops | O | V | O-tools-ci |  |
| 74571 | archivefix | ops | O | U | O-tools-ci |  |
| 74572 | changelogprune | ops | O | U | O-tools-ci |  |
| 74581 | runnerharden | ops | O | U | O-tools-ci |  |
| 74583 | runnerredfix | ops | O | V | O-tools-ci |  |
| 74595 | backlogexempt | ops | O | U | O-tools-ci |  |
| 74706 | lanesupstatus | ops | O | U | O-tools-ci |  |
| 74793 | dlreviewafter | ops | O | U | O-tools-ci |  |
| 74794 | dlownerrows | ops | O | U | O-tools-ci |  |
| 74831 | decomplane | ops | O | U | O-tools-ci |  |
| 74863 | epicnolane | ops | O | U | O-tools-ci |  |
| 74873 | anchornote | ops | O | U | O-tools-ci |  |
| 1742 | dlmana | ops | X | V | X-doc |  |
| 3520 | crutchlabel | ops | X | V | X-doc |  |
| 13410 | dlapply1207 | ops | X | V | X-doc |  |
| 54705 | drillsteps | ops | X | V | X-doc |  |
| 55500 | cut018plan | ops | X | V | X-doc |  |
| 58300 | handoff2 | ops | X | V | X-doc |  |
| 58800 | waivers | ops | X | V | X-doc |  |
| 58902 | finalsteps | ops | X | V | X-doc |  |
| 59500 | waivers2 | ops | X | V | X-doc |  |
| 59506 | nightcmds | ops | X | V | X-doc |  |
| 59902 | stack19map | ops | X | V | X-doc |  |
| 59913 | workerplan | ops | X | V | X-doc |  |
| 61801 | macdrain | ops | X | V | X-doc |  |
| 61806 | potionpol | ops | X | V | X-doc |  |
| 62608 | rehearse | ops | X | V | X-doc |  |
| 62616 | stack19map2 | ops | X | V | X-doc |  |
| 65211 | paladinplan | ops | X | V | X-doc |  |
| 65212 | levers | ops | X | V | X-doc |  |
| 67600 | nightfinal | ops | X | V | X-doc |  |
| 67602 | drynote | ops | X | V | X-doc |  |
| 67603 | decisionbrief | ops | X | V | X-doc |  |
| 69100 | nightreview | ops | X | V | X-doc |  |
| 69105 | 69500 | ops | X | V | X-doc |  |
| 69132 | redprevent | ops | X | V | X-doc |  |
| 71910 | stack19c | ops | X | V | X-doc |  |
| 71915 | recert19 | ops | X | V | X-doc |  |
| 74201 | handoff3 | ops | X | V | X-doc |  |
| 74324 | cardclose3 | ops | X | V | X-doc |  |
| 74483 | coordrunbook | ops | X | V | X-doc |  |
| 74507 | agentsmd-lanes | ops | X | V | X-doc |  |
| 74517 | lanemsg | ops | X | V | X-doc |  |
| 74526 | verifysweep2 | ops | X | V | X-doc |  |
| 74563 | laneopsdoc | ops | X | V | X-doc |  |
| 74568 | dryrunfix | ops | X | V | X-doc |  |
| 74569 | closepass | ops | X | V | X-doc |  |
| 74575 | runnerdoc | ops | X | V | X-doc |  |
| 74577 | runneryaml | ops | X | V | X-doc |  |
| 74578 | closepass2 | ops | X | V | X-doc |  |
| 74585 | uiarm64 | ops | X | V | X-doc |  |
| 74592 | runnertoday | ops | X | V | X-doc |  |
| 74600 | officiallabel | ops | X | V | X-doc |  |
| 74601 | lanebotdoc | ops | X | V | X-doc |  |
| 74602 | laneapidoc | ops | X | V | X-doc |  |
| 74606 | board20261216 | ops | X | V | X-doc |  |
| 74608 | board20261216b | ops | X | V | X-doc |  |
| 74609 | board20261216c | ops | X | V | X-doc |  |
| 74616 | board20261216d | ops | X | V | X-doc |  |
| 74619 | board20261216e | ops | X | V | X-doc |  |
| 74621 | uifreezeagents | ops | X | V | X-doc |  |
| 74631 | board20261216g | ops | X | V | X-doc |  |
| 74635 | board20261216h | ops | X | V | X-doc |  |
| 74637 | board20261216i | ops | X | V | X-doc |  |
| 74641 | board20261216j | ops | X | V | X-doc |  |
| 74642 | uicharsfix | ops | X | V | X-doc |  |
| 74646 | board20261216k | ops | X | V | X-doc |  |
| 74648 | board20261216m | ops | X | V | X-doc |  |
| 74653 | board20261216n | ops | X | V | X-doc |  |
| 74661 | board20261216o | ops | X | V | X-doc |  |
| 74671 | board20261216p | ops | X | V | X-doc |  |
| 74674 | board20261216r | ops | X | V | X-doc |  |
| 74676 | board20261216s | ops | X | V | X-doc |  |
| 74678 | board20261216t | ops | X | V | X-doc |  |
| 74680 | board20261216u | ops | X | V | X-doc |  |
| 74681 | board20261216v | ops | X | V | X-doc |  |
| 74684 | board20261216w | ops | X | V | X-doc |  |
| 74688 | board20261216x | ops | X | V | X-doc |  |
| 74692 | board20261216y | ops | X | V | X-doc |  |
| 74694 | board20261216z | ops | X | V | X-doc |  |
| 74696 | board20261217a | ops | X | V | X-doc |  |
| 74698 | board20261217b | ops | X | V | X-doc |  |
| 74700 | board20261217c | ops | X | V | X-doc |  |
| 74703 | board20261217d | ops | X | V | X-doc |  |
| 74705 | board20261217e | ops | X | V | X-doc |  |
| 1621 | clips | ops | X | V | X-live-field |  |
| 2260 | venuslab | ops | X | V | X-live-field |  |
| 1517 | orphanfix | ship | L | V | L-boss-quest | Y |
| 1588 | macgo | ship | L | V | L-boss-quest | Y |
| 245 | firsthour | ship | L | U | L-bot-core | Y |
| 1100 | fix4 | ship | L | V | L-bot-core | Y |
| 1462 | upd1-manifest | ship | L | V | L-bot-core | Y |
| 1536 | updfix | ship | L | V | L-bot-core | Y |
| 71919 | uisignfix | ship | L | U | L-bot-core | Y |
| 1610 | macrelease | ship | L | V | L-leveler-build | Y |
| 1793 | linuxtray | ship | L | U | L-leveler-build | Y |
| 1803 | appfresh | ship | L | U | L-nav | Y |
| 1961 | trayquit | ship | L | U | L-nav | Y |
| 69110 | uiextract | ship | L | U | L-nav | Y |
| 74451 | decisions-apply | ship | L | V | L-town-economy | Y |
| 227 | desktopapp | ship | O | U | O-ship-bundle |  |
| 1415 | patchwire | ship | O | U | O-ship-bundle |  |
| 1463 | upd2-fetch | ship | O | U | O-ship-bundle |  |
| 1464 | upd3-extract | ship | O | U | O-ship-bundle |  |
| 1466 | upd4-swap | ship | O | U | O-ship-bundle |  |
| 1469 | upd5-launcher | ship | O | U | O-ship-bundle |  |
| 1512 | didlestatus | ship | O | U | O-ship-bundle |  |
| 1537 | supfix | ship | O | U | O-ship-bundle |  |
| 1623 | macsign | ship | O | U | O-ship-bundle |  |
| 1804 | openwait | ship | O | U | O-ship-bundle |  |
| 1880 | macnotify | ship | O | U | O-ship-bundle |  |
| 2490 | launchstopfix | ship | O | U | O-ship-bundle |  |
| 13300 | feedretire | ship | O | V | O-ship-bundle |  |
| 15400 | rel015 | ship | O | U | O-ship-bundle |  |
| 17100 | updnotes | ship | O | U | O-ship-bundle |  |
| 23600 | attnfix | ship | O | U | O-ship-bundle |  |
| 54700 | w-lastchar | ship | O | U | O-ship-bundle |  |
| 69123 | extractsec | ship | O | U | O-ship-bundle |  |
| 69125 | extractmac | ship | O | U | O-ship-bundle |  |
| 69131 | winfix4 | ship | O | U | O-ship-bundle |  |
| 71901 | winfix5 | ship | O | U | O-ship-bundle |  |
| 74305 | relreviewer | ship | O | U | O-ship-bundle |  |
| 74306 | rel017main | ship | O | U | O-ship-bundle |  |
| 74326 | rel018main | ship | O | U | O-ship-bundle |  |
| 74386 | uigo2 | ship | O | V | O-ship-bundle |  |
| 74392 | uigo3 | ship | O | U | O-ship-bundle |  |
| 74452 | rel019 | ship | O | U | O-ship-bundle |  |
| 74454 | wizfix | ship | O | U | O-ship-bundle |  |
| 74458 | uilaunch | ship | O | U | O-ship-bundle |  |
| 74512 | ui110-launcher | ship | O | U | O-ship-bundle |  |
| 1589 | macengine | ship | X | V | X-doc |  |
| 15500 | macnotes | ship | X | V | X-doc |  |
| 16742 | updatepath | ship | X | V | X-doc |  |
| 46300 | notes018c | ship | X | V | X-doc |  |
| 49600 | notes018d | ship | X | V | X-doc |  |
| 54704 | readme016 | ship | X | V | X-doc |  |
| 56902 | notes018e | ship | X | V | X-doc |  |
| 59900 | notes018f | ship | X | V | X-doc |  |
| 62611 | notes018h | ship | X | V | X-doc |  |
| 74361 | updreview | ship | X | V | X-doc |  |
| 74511 | ui110plan | ship | X | V | X-doc |  |
| 74515 | ui110d | ship | X | V | X-doc |  |
| 1750 | macapp | ship | X | V | X-live-field |  |
| 1794 | wincheck | ship | X | V | X-live-field |  |
| 1797 | mactray | ship | X | V | X-live-field |  |
| 1798 | winswapfix | ship | X | V | X-live-field |  |
| 1799 | wintests | ship | X | V | X-live-field |  |
| 74412 | uirc2 | ui | L | V | L-boss-quest | Y |
| 51602 | fluttermac | ui | L | U | L-bot-core | Y |
| 51604 | uifair | ui | L | V | L-bot-core | Y |
| 69116 | fwvault | ui | L | V | L-town-economy | Y |
| 69113 | uigates | ui | O | U | O-ui-flutter |  |
| 69136 | tripprobe | ui | O | U | O-ui-flutter |  |
| 71914 | uiwire2 | ui | O | U | O-ui-flutter |  |
| 71918 | uiquests | ui | O | U | O-ui-flutter |  |
| 74315 | uiports | ui | O | U | O-ui-flutter |  |
| 74347 | flactions | ui | O | U | O-ui-flutter |  |
| 74369 | uitrip | ui | O | U | O-ui-flutter |  |
| 74377 | uislice | ui | O | U | O-ui-flutter |  |
| 74378 | uiart | ui | O | U | O-ui-flutter |  |
| 74379 | livegame | ui | O | U | O-ui-flutter |  |
| 74380 | uirc | ui | O | U | O-ui-flutter |  |
| 74381 | uihero | ui | O | U | O-ui-flutter |  |
| 74382 | uiact | ui | O | U | O-ui-flutter |  |
| 74385 | uiwire3 | ui | O | U | O-ui-flutter |  |
| 74388 | uireal2 | ui | O | U | O-ui-flutter |  |
| 74397 | uifixes | ui | O | U | O-ui-flutter |  |
| 74399 | uivideopolicy | ui | O | U | O-ui-flutter |  |
| 74405 | uipanels2 | ui | O | U | O-ui-flutter |  |
| 74406 | uipolish2 | ui | O | U | O-ui-flutter |  |
| 74410 | uipolish3 | ui | O | U | O-ui-flutter |  |
| 74415 | uilicense | ui | O | U | O-ui-flutter |  |
| 74432 | uifixture3 | ui | O | U | O-ui-flutter |  |
| 74461 | vaultglow | ui | O | U | O-ui-flutter |  |
| 74462 | vaultdetail | ui | O | U | O-ui-flutter |  |
| 74558 | uinotice | ui | O | U | O-ui-flutter |  |
| 74623 | uiherofit | ui | O | U | O-ui-flutter |  |
| 74626 | uicharsui | ui | O | U | O-ui-flutter |  |
| 74627 | uiwords | ui | O | U | O-ui-flutter |  |
| 74638 | uireplaychar | ui | O | U | O-ui-flutter |  |
| 74639 | uimercwords | ui | O | U | O-ui-flutter |  |
| 74645 | mercfieldsui | ui | O | U | O-ui-flutter |  |
| 74649 | uiskills | ui | O | U | O-ui-flutter |  |
| 74652 | uireplaybuild | ui | O | U | O-ui-flutter |  |
| 74657 | uireplayskills | ui | O | U | O-ui-flutter |  |
| 74660 | uiskilltabs | ui | O | U | O-ui-flutter |  |
| 74663 | uiresp2 | ui | O | U | O-ui-flutter |  |
| 74664 | uiresp3 | ui | O | U | O-ui-flutter |  |
| 74665 | uiresp4 | ui | O | U | O-ui-flutter |  |
| 74666 | uiresp5 | ui | O | U | O-ui-flutter |  |
| 74667 | uiresp6 | ui | O | U | O-ui-flutter |  |
| 74668 | uiresp7 | ui | O | U | O-ui-flutter |  |
| 74669 | uiresp8 | ui | O | U | O-ui-flutter |  |
| 74683 | uiscrollcompact | ui | O | U | O-ui-flutter |  |
| 74687 | uishotwait | ui | O | U | O-ui-flutter |  |
| 74689 | uiartguard | ui | O | U | O-ui-flutter |  |
| 74691 | uiarthero | ui | O | U | O-ui-flutter |  |
| 74693 | uirespbuilds | ui | O | U | O-ui-flutter |  |
| 74695 | uirespsections | ui | O | U | O-ui-flutter |  |
| 74702 | uiarthero3a | ui | O | U | O-ui-flutter |  |
| 74704 | uiarthero3 | ui | O | U | O-ui-flutter |  |
| 74707 | uiarthero4 | ui | O | U | O-ui-flutter |  |
| 47001 | uipics | ui | X | V | X-doc |  |
| 48300 | bake-flutter | ui | X | V | X-doc |  |
| 48400 | bake-slint | ui | X | V | X-doc |  |
| 48500 | bakegio | ui | X | V | X-doc |  |
| 49100 | bakecmp | ui | X | V | X-doc |  |
| 49400 | slintrisk | ui | X | V | X-doc |  |
| 51200 | uinext | ui | X | V | X-doc |  |
| 54400 | flutterpack | ui | X | V | X-doc |  |
| 55900 | idlemode | ui | X | V | X-doc |  |
| 69119 | flutterweek1 | ui | X | V | X-doc |  |
| 74200 | uiwinlin | ui | X | V | X-doc |  |
| 74396 | uiprinc | ui | X | V | X-doc |  |
| 74457 | uilinux | ui | X | V | X-doc |  |
| 74576 | uidocbuild | ui | X | V | X-doc |  |
| 74624 | uirow20 | ui | X | V | X-doc |  |
| 74629 | uiresp | ui | X | V | X-doc |  |
| 74632 | uigamelook | ui | X | V | X-doc |  |
| 74633 | uiartsrc | ui | X | V | X-doc |  |
| 74662 | uirespread | ui | X | V | X-doc |  |
| 74340 | uiqueryfix | ui | X | V | X-live-field |  |
| 74395 | uiwindow | ui | X | V | X-live-field |  |
| 74422 | uilivevideo | ui | X | V | X-live-field |  |
| 74435 | rcfinal | ui | X | V | X-live-field |  |
| 74436 | rcpair | ui | X | V | X-live-field |  |

## 8. The script

Saved here so the counts can be reproduced; it only reads `backlog/tasks/*.md` and `tools/lanes/lanes.tsv`. Save as `classify.py` and run from a worktree root as above. The tables in this doc are counts and groupings of its JSON rows (cluster sizes, lane by class).

```python
#!/usr/bin/env python3
"""Verify-matrix classifier. Run from a worktree root: python3 -I classify.py [--md|--json]"""
import re,glob,sys,json,collections
# ---- load Verify cards
def load():
    cards=[]
    for f in sorted(glob.glob('backlog/tasks/*.md')):
        t=open(f).read()
        m=re.match(r'---\n(.*?)\n---\n(.*)',t,re.S)
        if not m: continue
        fm,body=m.groups()
        if not re.search(r'^status: Verify\s*$',fm,re.M): continue
        d={'fm':fm,'body':body}
        tl=re.search(r'^title: (.*?)\n(?=\w+:)',fm,re.M|re.S); d['title']=re.sub(r'\s+',' ',tl.group(1)).strip('>-"\' ') if tl else ''
        d['id']=re.search(r'^id: (\S+)',fm,re.M).group(1)
        c=re.search(r'^card: "?([^"\n]+)"?',fm,re.M); d['card']=c.group(1) if c else d['id']
        lab=re.search(r'^labels:\n((?:  - .*\n)+)',fm+'\n',re.M)
        d['labels']=[x.strip()[2:] for x in lab.group(1).splitlines()] if lab else []
        for k in ['result','evidence','verified','verify','updated_date']:
            mm=re.search(r'^%s: (.*)$'%k,fm,re.M); d[k]=mm.group(1).strip('"\'') if mm else ''
        mo=re.search(r'^owns:\n((?:  - .*\n)+)',fm+'\n',re.M)
        d['owns']=[x.strip()[2:].strip('"\'') for x in mo.group(1).splitlines()] if mo else []
        desc=re.search(r'DESCRIPTION:BEGIN -->\n(.*?)\n<!--',body,re.S)
        d['desc']=desc.group(1) if desc else ''
        cards.append(d)
    return cards
# ---- lane: lane-* label, else longest prefix of the first owns path in tools/lanes/lanes.tsv
def lane_table():
    t=[]
    for l in open('tools/lanes/lanes.tsv'):
        if l.startswith('#') or not l.strip(): continue
        p=l.rstrip('\n').split('\t'); t.append((p[0],p[1]))
    return sorted(t,key=lambda x:-len(x[0]))
LT=lane_table()
def lane(c):
    for l in c['labels']:
        if l.startswith('lane-'): return l[5:],'label'
    for o in sorted(c['owns'],key=lambda o:o.startswith(('docs/','backlog/'))):
        for p,ln in LT:
            if o==p or (p.endswith('/') and o.startswith(p)): return ln,'owns'
    return 'unknown','none'
# ---- classes
SUPERSEDED={ # explicit, read from the cards
 'sessions':'retired by owner 2026-12-10, superseded (card body)',
 'awaydrill':'retired by owner 2026-12-10, superseded (card body)',
 'repairmanual':'default manual repair superseded by repairauto (owner popup 2026-12-06, TASK-4410 result)',
}
EPIC=re.compile(r'kit gate|potion[- ]kit|merc.{0,12}revive|junk|gold ?floor|\btome\b|stage retreat|brgate|hardknobs',re.I)
DOCPATH=('docs/','backlog/','lanes/','AGENTS.md','CLAUDE.md','data/seeds','data/darklaunch','README','CHANGELOG')
OPKG=('internal/watch','web/','tools/','cmd/didlebundle','internal/didleupdate','cmd/d2scenario','internal/scenario','ui/','release/','packaging/','deploy/','.github','apps/','assets/','cmd/navledger','cmd/navtable','cmd/leakcheck','internal/backlog')
def alltext(c): return ' '.join([c['result'],c['evidence'],c['desc']])
def is_doc_only(c): return all(o.startswith(DOCPATH) for o in c['owns'])
def classify(c):
    t=alltext(c); lab=set(c['labels']); card=c['card']
    if card in SUPERSEDED: return 'S','V',SUPERSEDED[card],'S-superseded'
    if EPIC.search(c['title']) and not is_doc_only(c) and any('internal/' in o for o in c['owns']):
        return 'S','U','touches a row of epic-slecon (SoloLeveling true-up, owner priority 1); default may change','S-epic-slecon'
    if 'lane-decomp' in lab or lab & {'upstream-pr','fidelity','oracle','model-check'} or any(o.startswith(('tools/emu','docs/upstream')) for o in c['owns']) or (any(l.startswith('d2d') for l in lab) and is_doc_only(c)):
        return 'D','V','decomp/fork/upstream claim (lane label, label or owns)','D-decomp'
    if c['verified']=='live' and c['evidence'].strip():
        return 'X','V','verified: live already in the card; evidence: '+c['evidence'][:70],'X-live-field'
    if is_doc_only(c):
        live=re.search(r'nothing has been run|ready-to-run|night commands|to run live',t,re.I) and lab&{'probe','drill'}
        if live: return 'L','U','doc/probe card whose run is still to do','L-prep'
        return 'X','V','owns only docs/backlog/data rows: no behaviour to run live','X-doc'
    # code cards
    nolive=re.search(r'comments only|zero behaviou?r change|no behaviou?r change|test[- ]only|flake',t+' '+c['card']+' '+c['title'],re.I)
    prim=c['owns']
    if all(o.startswith(OPKG) or o.startswith(DOCPATH) for o in prim):
        pass
    elif nolive:
        return 'O','V','no behaviour change, go test of the package','O-go'
    else:
        return 'L','V' if (c['verify']=='live' or re.search(r'not verified live',t,re.I)) else 'U','behaviour code in owns, live proof open','L'
    # O sub-clusters
    o0=' '.join(prim)
    if 'ui/' in o0 and not 'internal/' in o0: k=('O','O-ui-flutter','flutter test, analyze, goldens via ui/tools/mac.sh')
    elif re.search(r'internal/watch|web/|tools/uishots',o0): k=('O','O-pages-uishots','go test ./internal/watch plus tools/uishots headless screenshots on the fixture server')
    elif re.search(r'didleupdate|didlebundle|release|packaging|deploy|apps/',o0): k=('O','O-ship-bundle','bundle drill / Windows test run of the updater and launcher')
    elif re.search(r'd2scenario|internal/scenario|provingground',o0): k=('O','O-scenario-offline','offline scenario/Proving Ground dry run')
    elif o0.startswith('tools/') or ' tools/' in o0 or '.github' in o0: k=('O','O-tools-ci','tool unit tests and tools/ci/check.sh')
    else: k=('O','O-go','go test of the package')
    return k[0],'V' if c['verified'] in('offline',) else 'U',k[2],k[1]
# L cluster naming
LCL=[('L-otherclass',r'barb|necro|amazon|assassin|druid',None),
 ('L-act2plus',r'act ?[2-5]|duriel|radament|tyrael|kurast|harem|lut gholein|summoner|mephisto',None),
 ('L-nav',r'\bnav|transition|waypoint|stall|stuck|door|pathing|walk',None),
 ('L-safety',r'chicken|death|dead|retreat|crowd|safety|panic|escape|corpse',None),
 ('L-combat',r'fight|combat|melee|swing|mana|aura|skill|attack|kite|cast',None),
 ('L-town-economy',r'town|repair|potion|belt|gold|sell|shop|loot|merc|stash|gamble|inventory|kit|identify',None),
 ('L-boss-quest',r'boss|quest|andariel|cain|den|countess|smith|blood raven|chain|board',None),
 ('L-leveler-build',r'level|plan|build|respec|stat|clvl|farm|picker|area',None)]
def lcluster(c):
    s=(c['card']+' '+c['title']+' '+' '.join(c['owns'])).lower()
    for n,p,_ in LCL:
        if re.search(p,s,re.I): return n
    return 'L-bot-core'
LOBS={'L-otherclass':'earned fresh run of the named class (not in the andyrecert queue; needs a registered seed row), feature ON, writes after start 0',
 'L-act2plus':'earned run reaching the Act 2+ step (level.fresh-act2 style row), not produced by andyrecert',
 'L-nav':'andyrecert drain run: no journal ev=stall cause=nav_no_progress, level transitions logged along the Act 1 route',
 'L-safety':'andyrecert drain run: chicken / safety-portal / death lines in the bot log match the rule; deaths count in results.json',
 'L-combat':'andyrecert drain run: fight lines (fight.tick, skill use) in the bot log; Andariel kill assert boss_killed ok',
 'L-town-economy':'andyrecert drain run: town visit lines (buy, sell, repair, potions) and gold/belt fields in the run ledger',
 'L-boss-quest':'andyrecert drain run: quest/boss split lines (msg split id=...) and the boss_killed assert',
 'L-leveler-build':'andyrecert drain run: leveler/area choice lines and clvl-by-minute in the run ledger',
 'L-bot-core':'andyrecert drain run: the card own log line (evidence field) present and no new park reason',
 'L-prep':'the run the doc prepares; named in the doc'}
DRAINY={'L-nav','L-safety','L-combat','L-town-economy','L-boss-quest','L-leveler-build','L-bot-core'}
def full(c):
    cl,tag,why,cluster=classify(c)
    ln,src=lane(c)
    if cl=='L' and cluster=='L':
        cluster=lcluster(c)
    drain=''
    if cl=='L':
        drain='Y' if cluster in DRAINY and not re.search(r'barb|necro|amazon|assassin|druid',c['card']+c['title'],re.I) else 'N'
    return dict(id=c['id'],card=c['card'],lane=ln,lane_src=src,cls=cl,tag=tag,why=why,cluster=cluster,drain=drain,verified=c['verified'],owns=c['owns'])
if __name__=='__main__':
    rows=[full(c) for c in load()]
    json.dump(rows,sys.stdout)
```
