# Backlog grooming pass, phase 1: inventory and recommended actions (2026-12-24)

> status: proposal for the owner, docs only (card groom1224, TASK-75741). Nothing was applied: no card, status, label or dependency was changed. The owner picks the actions for phase 2. Ids are bare task numbers (75278 = TASK-75278). Tags: V = read in a named card, file, command output or git commit of this run; S = a card or doc's own claim, not re-checked; U = unverified or my inference. Target is classic 1.14d on d2d; nothing here touches D2R.

## 0. Method, sources, honest limits

- Commands run on `origin/main` (tip a308b6962a at start): `tools/backlog/plan.py`, `board.py`, `hygiene.py --json`, `drift.py --summary` (V). Hygiene counts today (V `hygiene.py --json`): lane_mismatch 2, verify_all_ticked 96, dead_dependency 2, in_progress_idle 2, scheme 5, every other metric 0 (done_unticked 0, stale_proposed 0, duplicate_titles 0, verify_old_unchecked 0). Drift (V): 660 findings, of which D "merged but not Done" 298 and F "Verify too long" 133.
- Board population (V, parse of all 3728 card files): Done 2924, Verify 335, Proposed 261, Deferred 138, To Do 59, Dark 8, In Progress 2, Queued 1.
- Merge truth: I mapped each open card to `git log origin/main --merges` subjects "Merge agent/<branch>" using the card's `branch:` or `card:` key, ignoring `board-*` batch branches, then checked with `git diff <merge>^1 <merge>` whether the merge touched a path in the card's `owns:` outside `backlog/` (class "work"), or only card files (class "cardonly"). Finding (V): a card file merging is NOT the work merging. 45 open Proposed/To Do cards merged only their card file (example: 75557 r4taunt, merge 3db003af9f, result "not started: card only"). drift.py class D and plan.py "MERGED, OPEN BOXES" overcount for that reason; the lists below separate the two.
- The brief's "72 Verify cards with an open live_check" does not reproduce exactly (U). Closest counts (V, my parse): 233 Verify cards have at least one unticked box; 90 carry `verify: live`; 71 of those have an open box and `partial: true`. Section 3 groups all 233.
- Sample checks (V, read card result and open boxes or the run text): section 1 lists 40 of 320 cards read (12.5 percent); section 2 scanned all 666 open cards by title similarity (158 pairs at 0.7 or more) and read 14 candidates; section 3 read 28 of 233 grouping assignments (12 percent, 28 of 28 sensible after 6 hand moves) and 12 of 95 all-ticked cards (12.6 percent); section 5 read all 11 cards.
- Not done: no run was started, no game touched, no git branch of another agent read beyond `git log`. "Card closes" below always names a merge commit or a run record; where none exists the recommendation is "owner decides" or "lane-lab runs it", never close.

## 1. Stale or already satisfied (Proposed and To Do: 320 cards)

Stale by the 60-day rule: ZERO (V hygiene stale_proposed 0; oldest created_date on any open card is 2026-11-21, 33 days; the card files were touched by the 2026-12-20 cleanup so file-commit age is under 8 days for all). So the real findings are "merged work still open" and "never started".

| bucket | count | what it is | recommended action |
|---|---|---|---|
| 1a work merged, every box ticked | 18 | merge touched the card's owns paths, no box open | status Done (coordinator). Merge commits in the list below |
| 1b work merged, only live-check boxes open | 54 | merged offline, waits for a lab run | status Verify with the card's `live_check` kept (50 of 54 already carry one); they join section 3 |
| 1c work merged, other boxes open | 37 | partial: code merged, a non-live box still open | owning lane reads each and either ticks, splits or reopens; sample of 4 read below |
| 1d card file only merged (not started) | 45 | card filed, work not done | these are the real queue (section 6); 9 have results that say decided, closed or merged (list under 1d below) |
| 1e merge hit outside owns | 19 | skp-*, fam-*, a few row cards | lane review; skp proof cards are live-box cards (V 1291 to 1314 result texts) |
| 1f no own-branch merge at all | 147 | never started or done on a batch branch | 42 of them are older than 2026-12-10, see 1g |

**1a (Done candidates, V merge hash in brackets, all boxes ticked, sample of 4 read: 75222, 75459, 75739, 75478):** 75222(27cb3c6b) 75439(2210fc50) 75541(685e7351) 75418(280d6430) 75234(4305a3e7) 75478(a7a08b28) 74697(9a5e465d) 75481(df68b7a3) 75221(4817c773) 75136(5b8e1eb8) 75243(37260e60) 75482(4f058236) 75459(6065b156) 75739(4df7defc) 75223(1f82e5ce) 75033(0aa41e87) 74485(31f43c1f) 75356(e03cc0b0)
Note 75739 pr3rebase2: the card is Proposed but its work merged (4df7defc25, "Merge agent/pr3rebase2"), tip 8dc852224 on the private remote, six tests and pr_guard ok (S card result).

**1b (move to Verify):** 75302 75331 75529 75383 75467 75333 75415 75424 75369 75435 75393 75451 75377 75416 75336 75738 75389 75323 75352 75349 75427 75413 75531 75334 75294 75295 75447 75277 75463 75432 75491 75514 75299 75304 75328 75464 75130 75341 75335 75452 75357 75735 75455 75374 75372 75545 75536 75217 75582 75364 75376 75465 75395 75380

**1c (partial, lane review, 37):** 75348 75116 75366 75128 75454 75134 75477 75132 2028 75539 75251 75417 75252 2087 75314 75338 75133 2044 1661 75401 972 2093 75426 75421 75280 75248 1292 75060 75534 75483 69111 74640 2001 75023 75129 75499 75318
Sample read (V result and open boxes): 75128 fkline (2 of 7 open: fork ctest and dxwirelive), 75023 d2botcpu (pprof profile doc and hot-spot fix open, merged offline only), 75251 detpair (six identical runs on seed 23 open), 75483 slbuildsrows (scoped down 2026-12-22), 75209 is NOT here (card only, 1d). 1661 respecdriver (To Do, merged DARK, box 3 class-table sequence open) is the head of the respec chain 75194, 75591, 75592.

**1e (outside owns, 19):** 75378 75453 75710 75422 2201 1311 1333 1314 2231 1310 1309 1312 1331 1291 75441 1313 1332 75444 75442

**1d cards whose own result already says decided or finished (V result text), recommend owner or lane close with that result as the evidence:** 75253 sorcexp (CLOSED UNCLEAR by the fixed rule, owner 2026-12-21), 75375 sorcfloors (closed by owner decision 2026-12-22, keep slgate-none), 75256 g1pal (10 of 10 Paladin earned kills, commit e3ab7bc644), 75362 evfix (docs only, boxes ticked), 75281 census2-bot and 75270 census1-hero (results say "merged, not verified live", merge commits ee2bc0a5a7 and an earlier census merge not found by my branch map, U), 75414 epiclabels (partial: live_check added to 936 and 945, commit e9c4f01a70). 74864 malusgold, 74865 pointtrap, 74866 sorcdodge are "investigation cards, nothing fixed" with 0 boxes (V results): lane-lab decides whether any finding still stands.

**1g Dormant (never started, created 2026-11-21 to 2026-12-10, 42 cards, V created_date).** Not stale by the rule, but they have sat. Of these, 30 are `lane: later`, low or medium priority, non-epic: recommend lane parked with a `lane_note` (the only retire path; nothing is deleted): 723 727 730 731 732 736 763 973 1136 1735 1792 1873 1875 1877 2070 2089 2124 2126 2127 2129 2131 1908 1909 2345 2346 2347 2348 2349 2350 2351. The kolbot* cards (2121 to 2131, from 2026-12-05) are the Kolbot-SoloPlay idea list; the SoloLeveling alignment cards of 12-23 (75598 to 75620) cover the same ground and should absorb them (U, titles compared, bodies not diffed). Keep in NEXT (8, `lane: next`): 757 town5 (waits for 74864), 936 epic-act1, 945 epic-class-paladin, 990 ckptlive, 1677 paladinrow, 1879 summonercaster, 2121 kolbotbuffs, 2125 kolbotbarbmarks. Epics 937 944 948 951 (lane later) need an owner word, not a park.

plan.py STALE list (20, V): the 15 `later` ones are covered above; the 5 `next` ones are 74699 artserve (high), 990 ckptlive, 2121 kolbotbuffs, 1879 summonercaster, 74628 uiattachver.

Other stale statuses (V): 1492 paldiffs is "Queued" with queue failed, but its work merged 2026-12-02 (4a13877564 then palroute 83cacdb50c); set it to Verify or Done after reading `mergeq list`.

## 2. Duplicates (same job)

`hygiene.py duplicate_titles` is 0 (V), so these are same-job, not same-title. Method: title similarity over all open cards, then read the candidates.

| group | cards | evidence | recommended action |
|---|---|---|---|
| verify-row sweeps | 75423 verifyrows, 75429 verifyrows2, 75456 verifyrows3, 75474 autodone4 | all four carry the same live check "hygiene.py verify_all_ticked is at most 99 on main" (V live_check lines); today it reads 96 (V) | the check is met: close the first three with merge commits 86a62f4956, 1ccc7a8d94, f70392fee0 and the evidence "hygiene.py --json 2026-12-24: verify_all_ticked 96"; 75474 (merge 14a6c704a4) wants three cards shown as Verify, which the board does (V), so it also closes |
| cleanup shards | 75221, 75222, 75223, 75234 (bclean-*) , 75400 hygsweep, 75740 hygiene1224 | one job, shards of the 2026-12-20 cleanup; all boxes ticked; hygsweep asks in_progress_idle at most 10 and dead_dependency at most 32, now 2 and 2 (V) | Done (1a); 75400 and 75740 close on the same hygiene output once the owner nods (the 75740 check "targeted counts down against baseline" is met: lane_mismatch 11 to 2, done_unticked 71 to 0, dead_dependency 30 to 2, V json) |
| codegraph | 75277 codegraphdeploy and 75463 cgdeploy (both deploy the helper, same live check "a lane lead uses it in a session", V); 75419 cgdecision and 75411 codegraphdoc (both are the keep-or-drop decision, V) | two cards per job | keep one card per job; ask the owner the single keep-or-drop question once (75411 live_check), then Done or Deferred both |
| journal lean | 75363 jnllean (Verify), 75397 jnllean-lab, 75703 jnlcap, 75704 coldjnldoc (three card-only) | all about the d2dctl command journal size and flags (V titles) | one lane-lab card owner; U whether 75397 and 75703 overlap in code |
| pairs that are NOT duplicates (V titles and owns) | census1/2/3 hero vs bot, amazonrebuy vs amazonrebuybot, backfieldhero vs backfieldbot, sorcdoor vs necrodoor | hero lane vs bot lane split on purpose | leave |

## 3. Verify cards (335)

### 3a. All boxes ticked, can close or need a live-checks row: 95 (hygiene says 96, V; my parse misses one)
Rule in force (V TASK-75325 lane_note, docs/live-checks.md header): all-ticked and not a play change closes Done; a play change stays Verify with a docs/live-checks.md row, which exempts it from `verify_all_ticked`.
- Non-play by `owns:` path (23, recommend Done, evidence = each card's merge commit): 6520 75241 74302 71911 75067 75228 54700 29950 17800 9503 74399 74458 15610 74385 74512 74669 75152 1803 6110 1793 75262 74382 1566
- Play paths (72, recommend: add a live-checks row for each, or lane confirms no play change): 25709 74791 1328 1732 65215 4010 8601 74643 2476 1608 75260 1872 654 1905 58700 75096 3870 4231 67605 53601 75006 75165 75005 8417 6450 1597 52400 74391 74375 8330 7200 4300 26411 7020 57700 42300 74428 5420 6850 9702 10710 75029 75016 75028 4163 5600 1327 2469 75021 74383 47500 36101 4910 17300 74356 75245 53600 1876 59908 50901 75017 74998 75052 11400 57300 75014 25771 5430 25769 8560 56901 1734
- Caveat from the sample of 12 (V): the path test is coarse. 6520 stopstartunpark owns internal/questboard, so it is a play change although my list put it with non-play; the lane must confirm each (U for the split, V for the rule).

### 3b. Live check already satisfied or nearly (cite the run) 
- 75423, 75429, 75456, 75400, 75740: "verify_all_ticked at most 99", "in_progress_idle at most 10 and dead_dependency at most 32", "targeted counts down" are met by `hygiene.py --json` of 2026-12-24 (V). Merge commits (V, `git log origin/main --merges`): 75423 86a62f4956, 75429 1ccc7a8d94, 75456 f70392fee0, 75400 7a7d8811b2, 75740 79604af89e, 75474 14a6c704a4.
- 21500 necroearned: LIVE READ 2026-12-22, row necro-b, pin cf5d8010d9, writes after start 0, 4 of 4 seeds killed Andariel (V in the card result). Partial: row necro-c was not read. Recommend Done only for the necro-b half; keep a box for necro-c.
- 1618 sorcfields and 1108 townnight, 1143 replan, 1575 stagefix, 1103 cainspin: their live_check text cites earned andyrecert rows RN6180 and 6140 (GREEN, Earned, writes after start 0, tips 169d67da8 and 6c033f5d1; V card text). The cited row proves a different arm than the success line asks for (no ratio A/B for 1618), so recommend lane-lab reads each against its own success line (U whether they close).
- 75433 act2row2: asks "earned Paladin run of level.fresh-andariel-b-recert-act2b (seeds 6210, 6211) GREEN, writes 0"; docs/research/act2-verification-plan-2026-12-23.md section 1 says those seeds read GREEN (S, from a brief; no run record cited). Recommend lane-lab cites the run dir, then close.
- Docs-only and no-run cards in Verify (group J below, 15): by rule 75325 they are Done, or need the owner's read: 75371 75382 75392 75407 75446 (docs, nothing to run, V live_check text "none", "docs only"), owner reads: 75411 75504 75513 75528 75535 75537 75727 75731 75733.

### 3c. Waiting on a run, grouped by the run or arm that closes them (233 Verify cards with an open box; 12 percent sample read)
The closer is named once; lane-lab batches the group. Counts are after the hand moves from the sample.

| group | cards | closer (V from the live_check texts) |
|---|---|---|
| A Act 2 earned, R1 and later (15) | 1023 1044 1045 1539 10100 10500 46900 56700 74334 74969 75433 75707 75709 75716 75734 | one Act 2 R1 batch: rows act2v.paladin.r1.from-earned-save (seeds 6700-6703), act2v.sorceress.r1.fresh (6704-6707), five fresh rows 6708-6727 (merged: 75582, 75716, 75735, 75707, 75709). Cheated Act 2 drills (1023, 1044, 1045, 1539, 10100, 10500, 46900, 56700, 74334, 74969) are frozen as progress evidence (AGENTS.md Freeze, V); they close by Earned R1 or R2 reads, not by new drills |
| E1 next earned lightning/Sorceress arm group, any pin with the log cards (29) | 1618 2190 25200 75244 75246 75247 75265 75266 75267 75268 75275 75279 75296 75297 75298 75316 75317 75319 75339 75342 75343 75344 75351 75390 75460 75461 75462 75519 75736 | one group read on a tip that has obsdps, leavefallog, manatriplog (all merged, V) and panel2; this is the group read fabletrack (75278) boxes 2 to 4 and 12 wait for |
| E2 RT6186-shaped arms on pin fb48b7cfa (5) | 75158 75173 75180 75185 75186 | the running arms RT6186 to RT6188 and a seed 6186 replay (S card texts); read the five logs once |
| E3 earned Paladin or Sorceress Andariel rows (32) | 164 233 239 320 378 391 414 497 708 1037 1042 1047 1103 1108 1141 1143 1547 1575 2200 2230 2420 2440 2560 21100 21300 22300 22600 25755 27520 75188 75388 75518 | the andyrecert night rows and paired arms (level.fresh-andariel-b-recert, -sorc-b-recert and the -nofloor, -chicken, -den, -keep paired rows, seeds 2740-2900 and 6100-6140); many predate the SoloLeveling setup, so the old paired arms (21100 21300 22300 25200) should be re-asked, not run blindly (U) |
| G single earned-run log reads (6) | 643 2022 7460 75007 75492 75533 | any earned arm on a current pin that logs the line; no dedicated run |
| C Amazon earned reruns (13) | 75303 75515 75516 75517 75521 75525 75532 75543 75544 75546 75547 75548 75553 | one earned Amazon rerun (seed 6210/6212 shape): 75516 75517 75521 75525 75532 75543 75544 75546 75547 75548 75553 name the same log lines |
| D Barbarian, Necromancer, Druid, Assassin arms (8) | 846 1034 21500 75305 75307 75404 75428 75737 | the class recert rows (75211 barbrecert, 75214 druidrecert, 75218 necrorecert, 75207 assassinrecert), not yet runnable (section 6) |
| F Proving Ground scenario rows and lab-slot drills (30) | 186 198 212 639 658 680 699 705 709 710 711 722 738 778 781 791 801 807 816 1084 1102 1106 1120 1135 1632 1643 1650 27312 27380 74821 | old Act 1 and board rows from 2026-11, run on a lab slot with seeds Paladin 11 and Sorceress 3; many are CHEATED stand-ins (mechanics only, V ops rules): recommend re-asking the owner which still matter before a night spends on them |
| H Windows, Mac, UI, packaging hands-on (13) | 536 1100 1415 1454 1555 1804 1880 1960 74347 74379 74380 74480 75151 | the lab Mac and the Windows test PC; UI and packaging, not on the Act 1 path (freeze: no non-blocker UI polish, V) |
| I private fork engine verbs (6) | 688 786 930 1038 9301 23901 | a lab engine built from a named fork branch; decomp lane |
| K worker-host or CI reads, no game (39) | 979 1035 2240 2241 14650 18300 19200 75249 75250 75271 75320 75321 75322 75326 75327 75329 75330 75332 75353 75354 75363 75373 75385 75386 75399 75400 75406 75410 75423 75429 75436 75437 75445 75450 75456 75474 75476 75493 75740 | commands on the worker host (hygiene, d2ddet pair, door bench driver, knobs3way, next 5 queue adds); these close from the next normal merges, no lab slot |
| L sandbox, flip, session drills (9) | 246 248 981 994 1039 1040 1114 1132 1144 | sandbox drills; owner-gated flips |
| J owner reads or doc only (15) | 75371 75382 75392 75407 75411 75446 75504 75513 75528 75535 75537 75538 75727 75731 75733 | no run; see 3b |
| N no live_check line (10) | 9610 75240 75242 75263 75264 75272 75274 75469 75473 75505 | needs a line or Done (hygiene verify_old_unchecked is 0 only because these are under 21 days or carry `controls:`, U) |
| Z unclassified (3) | 75269 75368 75425 | linesgold (golden offline), hygexempt, beltskip |

## 4. Epics and umbrella cards with every child Done

- None qualifies today (V): no open epic-* card has a dependency-linked child (936 to 951 show 0 children by `dependencies:`), and the `backlog/families.json` parents are: fam-vaultv (1334) already Done; fam-vaulttabs 1333: 23 of 24 children Done, the last is 1328 vaultclear (Verify, all boxes ticked, merged, V board); fam-town 1332: 12 of 16 (open 757, 972, 763 To Do, 764 Deferred); fam-dlv 1331: 9 of 17 (open 722, 723, 724, 727, 730, 731, 732, 736).
- Recommendation: 1328 to Done (or a live-checks row) then 1333 to Done; leave 1331 and 1332 (children open).
- Epic cards 936 epic-act1 and 937 epic-act2 are the objective-bearing epics (936: boxes 2 to 7 open; its doc docs/epics/epic-act1.md says the Act 1 gate is "Andariel dead, Act 2 entered", V). 938 to 940, 941 to 943 and 946 to 950 are Deferred (freeze: Act 3 to 5 and the third class), no action.
- Tracker card 75278 fabletrack (Proposed, lane now): 8 of 15 boxes ticked (V card). 7 open boxes wait on E1 above and on the stalldump read; keep.
- Shard and plan cards done in fact (1a): 75221 75222 75223 75234 (bclean shards). 75361 planmerged (In Progress): merged 2026-12-22 (a5e1b6da1f), box 2 ("21 skp-* evidence lines cleared") open; see 5.

## 5. The hygiene exceptions (V `hygiene.py --json`)

| id | finding | recommendation |
|---|---|---|
| scheme 1598, 1599, 1600 dark-bot.savePoint* | Deferred on `lane: waiting-owner`, not `parked`; the owner question (turn on the adaptive save point, arm B of docs/adaptive-save.md, open since 2026-12-05) is in their lane_note (V) | move to `lane: parked` and put the one-line question in docs/needs-you.md, or ask the owner now; the metric wants Deferred = parked |
| scheme 542 support | Deferred waiting-owner; owner 2026-12-20: update server not needed now, receiver deployed (V lane_note) | `lane: parked`; the note already says why |
| scheme 2093 elreference | To Do with no `lane:` key; oracle spec written, merge 7027e780a6, box 2 (mf2a_el.py comparison) open (V) | add `lane: later` (decomp lane) or Done if box 2 is dropped |
| lane_mismatch 1136 missilekind | label lane-bot, owns internal/combat/ (hero), internal/d2/ (core), scenarios/evidence.json (commons) (V lanes/check.py --lane-of) | relabel lane-hero; one card per lane for the d2 and scenario parts. It is also a 1g park candidate |
| lane_mismatch 2476 beltgrade | label lane-bot, owns town/combat/env (hero), cmd/d2scenario/bossarena.go (lab), commons data (V) | relabel lane-hero. NB (V card 5420 lane_note): in 11 earned logs "belt grade: could not move a potion out" appears 1,241 times, so the live read of beltgrade has already shown it not working; 75339 beltgrade2 asks "no more such lines". Keep Verify, add a live-checks row naming 75339 |
| dead_dependency 67605 orderproof | depends on 67601 orderflake, Done (V) | remove the dependency; card is all-ticked (3a play list), add a live-checks row or Done |
| dead_dependency 74618 zonepick | depends on 74611 deathlog, Done (V); it is a conditional card ("U, conditional on deathlog data") with 2 of 2 boxes open | remove the dependency, then lane-bot decides whether the deathlog data exist; else park (1g style) |
| in_progress_idle 75361 planmerged | In Progress, branch merged on origin/main (a5e1b6da1f, V) | box 1 of 2 ticked, box 2 open: either tick or drop box 2 with a note, then Verify/Done |
| in_progress_idle 75440 fkfollow2 | In Progress, merged 8bc93e58e3 (2026-12-22, V), 0 of 2 boxes open | Done (docs probe; result says "headless, not verified live") |

## 6. Re-ranked NOW (8) and NEXT (20)

Owner objectives (brief): (1) Act 1 done when all seven classes pass Act 2 R1 (entered Act 2 and Radament killed, earned); (2) SoloLeveling alignment, every deviation a cited patch break; (3) the fabletrack group read (75278); (4) the upstream PR ladder (PR3 posted as #1245, PR4 needs a real differential).

State read (V): no class has a recorded Earned Act 2 R1 pass yet. Rows merged for all seven (act2rows1 6c47ac2b07: Paladin 6700-6703, Sorceress 6704-6707; act2rows2 7a0c97127e: five classes 6708-6727; act2seeds2 9b7e725e41: Assassin 6728-6731, Druid 6732-6735; assert fixes act2fix1 7632614b73 and act2fix2 d9c40bff7c). Every result says "not verified live". The Sorceress never reached Andariel in 4000 game minutes on ND6110 (V 75512, Catacombs loop). The Amazon 6210 and Druid 6283 kills in the plan were leveler-path, not board kills (S docs/research/act2-verification-plan-2026-12-23.md section 0). The SoloLeveling audit (V docs/research/sololeveling-alignment-audit-2026-12-23.md section 0) finds patch drift explains NONE of our differences: they are environment, harness, build or "new" classes, so each open difference needs a card or a cited reason (owner objective 2).

**NOW (8):**
1. Act 2 R1 batch run, new lane-lab run card (no card exists; the closer is the live_check of 75716): the seven classes' R1 rows in one night plan. Closes group A (14 cards) and is objective 1 itself.
2. 75278 fabletrack plus the E1 group read on one current tip: closes up to 24 Verify cards and 7 of its open boxes.
3. 75512 sorcdoor1 (with 75302 sorcdoor): the Sorceress never reaches Andariel, so no Sorceress R1; cause study 75513 already written.
4. Amazon earned rerun batch (group C, 13 cards, 75516 75517 75521 75525 75532 75543 75544 75546 75547 75548 75553 plus 75515): merged fixes for the 55-retreat Amazon, none read.
5. 75299 palrepl (earned Paladin replication on the SoloLeveling setup): head of the profiles.json owner-order chain, everything below waits on it.
6. New decomp-lane card: PR4 differential (real, not a scope doc) plus the CodeRabbit round on #1245 (standing go). 75730 pr4scope recommends preparing scope now and no port before PR3 is posted or merged; PR3 is posted (b5a23816e0, round 1 recorded 6c1800bdcc, V). No open card holds this.
7. 1661 respecdriver, then 75591 slrespecrepl: respec into the SoloLeveling build (M3), the largest unaligned default (audit group 1). Plan.py already had 1661 in NOW.
8. 75593 slbossflat (flat boss arm; SoloLeveling walks in and kills): the Amazon and Sorceress boss losses are the retreat design (audit group 3).

**NEXT (20):** 1 75293 slclassrecert-launch (launcher takes every class key; unblocks the recert cards). 2 75202 amazonslammo. 3 75206 assassinmana. 4 75216 necroandygate. 5 75213 druidandygate. 6 75189 act2slfloors, then 75190. 7 75181 act2quests (Paladin Act 2 row). 8 75594 slbossflatdef. 9 75592 slrespecon. 10 75712 slmercparity (high, not started). 11 75442 andydoorpotions with 75333 and 75595 (door potion check equals the board gate, one number table). 12 75348 andygate (Sorceress admission floor, partial). 13 75182 act2merc (merc-less Act 2 start, U). 14 75191 act2thawing (Duriel, R4 not R1). 15 75480 gstiers and live read of 75478 gswtsl. 16 74975 sr-p6-split (cut the fork line into upstream-shaped PRs; PR-ladder adjacent). 17 74968 epic-scenariorunner. 18 74881 epic-slecon. 19 75703 jnlcap (demoted from plan NOW: lab capacity, not an objective). 20 75023 d2botcpu (demoted from plan NOW: merged offline, only the pprof read left).

**Dependency finding (V plan.py BLOCKED and card 75306 worker notes):** the class band cards form one serial chain on `internal/combat/classdata/profiles.json` ownership: 75299 palrepl, 75300 palsldefault, 75306 slpal-holyfire, 75313 amakite, 75315 necro-dim-curse, then 75203 amazonband, 75208 barbband, 75212 druidstartband, then the recerts 75205 75211 75214. Objective 1 for Amazon, Barbarian, Druid cannot start until a low-priority Necromancer curse card (75315) finishes. Recommend the coordinator decide whether this is a real code dependency or only the "one owner of profiles.json" order; if the latter, reorder it so the high-priority class bands (75203 75208 75212) do not wait behind a `low` card (75315).

Hot-file note (V AGENTS.md): this is a re-ranking only; no card was edited.
