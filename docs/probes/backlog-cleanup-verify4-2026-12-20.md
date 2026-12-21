# Backlog cleanup, shard verify4 (2026-12-20)

> status: result record of card bcleanverify4 (92 Verify cards, TASK-8140 to TASK-25702). Tags: V = read in the named record or log this session, S = secondary. Evidence runs read offline with zstd -dc: Earned Paladin 6140 (night-2026-12-18/F) and Earned Sorceress 3007 (night-2026-12-18-L/DMGSORC), both ledger run_label Earned with writes after start 0. Page checks: tools/uishots/pagechecks.sh run on the dev box, headless Playwright against the fixture viewer (ADR 0031).

| TASK | old | new | lane | reason and evidence | open question |
|---|---|---|---|---|---|
| TASK-8140 sorcaheadhold | Verify | Done | - | live: verified live: the earned Sorceress now stays on its table through the whole run (the card named sorceress_normal30_atk, the class default is now the SoloLeveling table). |  |
| TASK-8310 sorcstandoff | Verify | Done | - | live: verified live on both classes: the staged-yield line fires and the run goes on to a kill. AC4 arena A/B was never run and is superseded by earned rows (owner order of work 2026-12-14). |  |
| TASK-8330 builddrift | Verify | Verify | next | live_check: Triage first: the runtime invariant fired in an Earned Paladin run. In the bot log of level.fresh-andariel-b-recert seed 6140 (night-2026-12-18/F, zstd -dc *.bot.log.zst  | needs-triage: the invariant fires 6 times in the earned Paladin run 6140 on sololeveling_paladin_start (Charge 0 where the table says 1, Zeal 2 where it says 1). Question for lane-bot: is the Charge p |
| TASK-8417 gameclock | Verify | Verify | next | live_check: In an Earned run that reaches the Andariel boss runner (Paladin or Sorceress row of andyrecert), grep the bot log for the boss runner's retreat-check lines ('combat stage |  |
| TASK-8560 navid | Verify | Verify | next | live_check: An Earned run that crosses Tower Cellar 3 to 4 (barrel-sealed gate): grep the bot log for 'nav: breakable objects seal the way to the gate, breaking one' followed by a 'n |  |
| TASK-8601 imbuepick | Verify | Verify | next | live_check: An Earned Paladin run that reaches clvl 20 and hands in the Malus (Charsi imbue, quest imbue): grep the bot log for the imbue pick lines and 'did not change after the pic |  |
| TASK-9100 navledger | Verify | Done | - | offline: offline measurement tool and probe doc; nothing to run live. |  |
| TASK-9301 itemsvc | Verify | Verify | later | live_check: Lab engine built from fork branch didle/item-verbs (private remote): stand a lab hero next to Charsi, send item imbue / item socket / item personalize and item reward-sta |  |
| TASK-9503 choiceboard | Verify | Verify | later | live_check: After TASK-9301 passes: one hero with a pending imbue choice shows board state awaiting_choice, choose posts confirm:true with a nonce, and the reward state confirms the  |  |
| TASK-9702 choiceservice | Verify | Verify | later | live_check: After TASK-9301 passes: an earned Paladin at the Charsi imbue chunk resolves the choice through talk.Choices (item service verbs), logs one feed line and one alert, and t |  |
| TASK-9901 choiceui | Verify | Done | - | offline: offline proof by node stub-DOM tests (the card result states all three criteria hold on main); the choice flow itself waits on the imbue/socket live checks (TASK-9301). |  |
| TASK-10100 navact25 | Verify | Verify | later | live_check: An Earned Act 2 run (row level.fresh-act2 or act2.<class> rows, data/seeds/heldout.d/act2earned.json) crossing the act2.json rows: grep 'nav exit' lines for to=<Act 2 lev |  |
| TASK-10400 navvoid9905 | Verify | Done | - | offline: diagnosis plus fixtures and a two-build regression test; the 9905 map itself was never recorded and cannot be rerun. |  |
| TASK-10500 navbridge | Verify | Verify | later | live_check: An Earned Act 2 run (Sorceress or other Teleport hero) crossing Act 2 stairs gates 50 to 51, 51 to 52, 52 to 53 and Harrogath 107 to 106: grep 'nav exit' lines and the ab |  |
| TASK-10710 navwphop | Verify | Verify | next | live_check: An Earned run (Paladin or Sorceress) that dies or chickens in Catacombs 4 (level 37) and returns with no town portal: grep the bot log for 'nav: waypoint hop toward a lev |  |
| TASK-10910 navcorpus | Verify | Done | - | offline: offline map corpus and CI coverage gate (TestTransitionCoverage on the committed 20-seed sample); the gate is its own proof. |  |
| TASK-11070 levelgen | Verify | Done | - | offline: research doc; the claims are proven by the per-template nav proofs (TASK-11300, TASK-11742). |  |
| TASK-11300 navtemplate | Verify | Done | - | offline: offline proof tool run against the 1.14d MPQs and the fork drlg-dump; check mode in CI against data/navtemplate/failing.json. |  |
| TASK-11400 corpseidea | Verify | Verify | next | live_check: Ideas 1 to 3 and 5 are still unseen live. Death summary (idea 4) is verified live: 'death summary: hero=.. level=.. killer=.. mode=softcore ..' appears in Earned runs 614 |  |
| TASK-11510 navexec2 | Verify | Done | - | offline: offline coverage gate numbers before and after (executor failures 292 to 132 on the 20-seed sample); the paths (cave mouth step-away, stuck recovery) also fire in earned runs. |  |
| TASK-11742 navtemplate2 | Verify | Done | - | offline: offline proof tool fix with agreement numbers per act. |  |
| TASK-12100 modeflag | Verify | Done | - | live: verified live: the game hardcore bit is read and the mode is logged once per character. |  |
| TASK-12101 bossliterals | Verify | Done | - | offline: data move with a golden test that every script resolves to its old literals; no behaviour change. |  |
| TASK-12420 necrorerun | Verify | Done | - | obsolete/offline: AC4 (Verified arena rerun, never started) is obsolete: arena Verified rows no longer count; the Necromancer earned rows level.fresh-andariel-necro-b/-c (TASK-21500) are the live path. Offline gaps are closed. |  |
| TASK-12560 judgeminion | Verify | Done | - | offline: offline scenario judge change with table tests (hero, minion, merc, DoT, wrong boss). |  |
| TASK-12701 dochyg | Verify | Done | - | offline: CI check wired into check.sh --hygiene-only, tests with fixtures. |  |
| TASK-12801 uihdr | Verify | Done | - | offline: rendered check of the shared header now passes; the card boxes that asked for it are met. |  |
| TASK-13100 backlogdrift2 | Verify | Done | - | offline: tool fix and board evidence closes; nothing to run live. |  |
| TASK-13300 feedretire | Verify | Done | - | offline: docs only. |  |
| TASK-13600 dlretire1207 | Verify | Done | - | offline: three retired knobs, no behaviour change (behaviour was OFF); tests on two classes. |  |
| TASK-13701 builddrift2 | Verify | Done | - | live: verified live (Sorceress): no false build-drift on a late quest point. |  |
| TASK-13800 uilive2 | Verify | Done | - | offline: rendered Live page check passes on both fixtures. |  |
| TASK-13901 uipolicy2 | Verify | Done | - | offline: rendered Policy page check passes. |  |
| TASK-14001 heroplan | Verify | Done | - | offline: /api/hero plan field renders in the plan band on both fixtures. |  |
| TASK-14100 needsquiet | Verify | Done | - | offline: offline tests on two classes show no repair, chore or proposal needs on Live; ADR 0031 makes scripted tests the proof. |  |
| TASK-14237 uiret2 | Verify | Done | - | offline: rendered Return page check passes. |  |
| TASK-14300 uisetup | Verify | Done | - | offline: rendered Setup page check passes. |  |
| TASK-14400 uiret2wait | Verify | Done | - | offline: offline wiring test on two classes. |  |
| TASK-14500 setupapi | Verify | Done | - | offline: Setup backend serves the rendered Setup page end to end. |  |
| TASK-14650 uijourney | Verify | Verify | later | live_check: On a host with google-chrome-stable: tools/uishots.sh --fit journey* passes at 390 px (Quests tab) and 1280 px (drawer): shared header, Now line, finished and current que |  |
| TASK-14700 uivault2 | Verify | Done | - | offline: rendered Vault page check passes. |  |
| TASK-14800 retwait14800 | Verify | Done | - | offline: offline tests on two classes (result says verified offline on main 2026-12-17). |  |
| TASK-14900 hallfit | Verify | Done | - | offline: rendered Hall check passes. |  |
| TASK-15000 setupwire | Verify | Done | - | offline: Setup and Policy pages on the new endpoints render and pass. |  |
| TASK-15100 verify15100 | Verify | Done | - | offline: all seven UI cards pass their rendered checks and the Vault points word holds. |  |
| TASK-15200 policycheck | Verify | Done | - | offline: policycheck.py passes at 390 and 1280 px for both classes and pagechecks.sh runs every page check. |  |
| TASK-15300 necroofficial | Verify | Done | - | offline: official arena row data and a test; arena rows no longer decide progress, earned Necromancer rows are TASK-21500. |  |
| TASK-15400 rel015 | Verify | Done | - | obsolete/offline: obsolete: the 0.1.5 pre-release was prepared and drilled offline and has been followed by releases up to 0.1.10; nothing left to do on this card. |  |
| TASK-15610 macdmg | Verify | Verify | later | live_check: On the next tagged didle release build where mac-sign ran: the build job places d.idle-<version>.dmg in didle-out and in SHA256SUMS, and tools/didle-release-files.sh pass |  |
| TASK-15700 plandataflake | Verify | Done | - | offline: CI diagnostic change (check.sh keeps the first failure output); the flake did not reproduce in 70 runs. |  |
| TASK-15800 savedirs | Verify | Done | - | live: verified live on a packaged Mac bundle (API level): the Characters list sees a hero in <data>/save. |  |
| TASK-16100 qsave | Verify | Done | - | offline: finding only (no gap: the live dump is the quest source on d2d); no code to verify. |  |
| TASK-16500 planroad | Verify | Done | - | offline: road and one switch render end to end on both fixtures. |  |
| TASK-16501 planfacts | Verify | Done | - | offline: plan facts reach the Setup and Plan pages end to end. |  |
| TASK-16800 roadfull | Verify | Done | - | offline: build preview covers the whole table; payload rendered by the Plan page. |  |
| TASK-16900 uiplanpage | Verify | Done | - | offline: rendered Plan page check passes. |  |
| TASK-17050 uisetupplan | Verify | Done | - | offline: rendered plan step check passes. |  |
| TASK-17100 updnotes | Verify | Done | - | offline: docs and release.json text fix. |  |
| TASK-17200 uitreeplan | Verify | Done | - | offline: rendered Tree tab check passes. |  |
| TASK-17300 uifighting | Verify | Verify | next | live_check: Finding: tools/uishots/fightcheck.py line 60 expects the first summary line to match 'Your <class> fights with ..' but the page now says 'Fights with Zeal.' (api short wo |  |
| TASK-17400 uipolicyplan | Verify | Done | - | offline: rendered Policy plan card check passes. |  |
| TASK-17500 ordercreate | Verify | Done | - | offline: offline tests with Paladin, Sorceress and Necromancer order ids (result says verified offline on main 2026-12-17). |  |
| TASK-17600 policycompact | Verify | Done | - | offline: rendered compact plan band check passes. |  |
| TASK-17800 uicheckwait | Verify | Verify | later | live_check: Run tools/uishots/pagechecks.sh three times under load and once with UISHOTS_DELAY=8 (a delayed viewer); success: all runs finish with no readiness or settle failure (onl |  |
| TASK-18300 fightmerc | Verify | Verify | next | live_check: After the fightcheck.py regex fix named on TASK-17300: python3 -I tools/uishots/fightcheck.py passes and the summary shows the Mercenary and Gear lines (Sorceress 'not re |  |
| TASK-18900 sorcvit | Verify | Done | - | obsolete/offline: obsolete: vitality-first rows were superseded by the faithful table (TASK-20200); the variant stays as opt-in sorceress_leveling_vitfirst on row sorc-c. The rerun of seeds 2720-2723 is moot. |  |
| TASK-19200 fightdesk | Verify | Verify | next | live_check: A running hero (Earned Paladin run or the packaged app): GET /api/loadout summary lines Mercenary and Gear show the hired merc type/level/alive and worn weapon, armor and |  |
| TASK-19700 splitbandy | Verify | Done | - | live: verified live: the before_andariel split fires in an earned run and the runner snapshot is saved. |  |
| TASK-19800 snappromote | Verify | Done | - | live: verified live: d2splits promote was run on two real earned snapshots. |  |
| TASK-19902 macsoakfix | Verify | Done | - | offline: tool fix tested with a fake bundle; the 0.1.5 soak doc records the script could not find the log before this fix. |  |
| TASK-19905 reachtriage | Verify | Done | - | offline: generated table plus triage doc; no live run applies. |  |
| TASK-20200 sorcfaith | Verify | Done | - | live: verified live: the faithful SoloLeveling Sorceress table is the sorc-b table and an earned hero ran it to the Andariel kill. |  |
| TASK-20900 sorcseeds | Verify | Done | - | offline: seed registration only; validate green. |  |
| TASK-21100 gatefloors | Verify | Verify | later | live_check: Paired Earned rows level.fresh-andariel-b-nofloor (seeds 2740-2745) and level.fresh-andariel-sorc-b-nofloor against their controls (knob route.roadFloorsOff 1): compare d |  |
| TASK-21200 potiontrig | Verify | Done | - | obsolete/live: obsolete as a trial: knob town.beltTrigger graduated to default 1 on the owner go of 2026-12-17 (SoloLeveling alignment, commit 20de5b56a6); paired -b-potion rows are no longer a decision input. |  |
| TASK-21300 chickenprior | Verify | Verify | later | live_check: Paired Earned rows level.fresh-andariel-b-chicken (seeds 2820-2825) and level.fresh-andariel-sorc-b-chicken against their -b controls (chickenPct 10, drinkLifePct 75, dri |  |
| TASK-21500 necroearned | Verify | Verify | next | live_check: Run Earned rows level.fresh-andariel-necro-b (seeds 2860-2865) and level.fresh-andariel-necro-c (2866-2871) through the andyrecert drain; success: ledger run_label Earned |  |
| TASK-21700 hcarena | Verify | Deferred | parked | hardcore arena row is an Unverified CHEATED-setup drill; hardcore stays unbuilt until the earned Act 1 gate passes (ADR 0035 one system, owner order of work 2026-12-14).  | owner: when to plan a hardcore earned arm |
| TASK-22200 policyfix | Verify | Done | - | offline: the rendered run the card was waiting for passes. |  |
| TASK-22300 denpair | Verify | Verify | later | live_check: Paired Earned rows -den1 and -den8 for Paladin and Sorceress (6 registered seeds each from 2900) against their -b controls; knob campaign.denNoKitMinLevel (dark-launch ro |  |
| TASK-22500 dmgunits | Verify | Done | - | live: verified live (Paladin arms): six paired Earned runs of the dmgfix arm against control were run; knob bot.monDmgPct stays default 0 and dark (ledger row data/darklaunch/bot.monDmgPct.json owns the enable decision, not enabled: 15 vs 15 deaths, 14 of 15 dmgfix deaths still follow a cast-blocked skip). |  |
| TASK-22600 earnedsave | Verify | Verify | later | live_check: Run row arena.andariel.sorceress.from-earned-save (seeds 3600-3607) on the lab d2d, first on an unregistered seed such as 13: read the prep line for 'hero level 18' in th |  |
| TASK-22800 dangerelem | Verify | Done | - | offline: opt-in term, default off is zero-diff, goldens at Normal and Hell; nothing runs until the term is enabled. |  |
| TASK-23000 hardknobs | Verify | Done | - | offline: five knobs at today values, zero-diff grid tests on two classes; paired den arms belong to the kit-gate true-up (epic-slecon), not to this card. |  |
| TASK-23100 clockmask | Verify | Done | - | offline: hash masking with unit test; no live behaviour. |  |
| TASK-23600 attnfix | Verify | Done | - | live: verified live on a Linux bundle: info rows no longer raise needs-attention, a real warn row is named. |  |
| TASK-23800 gatekn2 | Verify | Done | - | offline: three knobs at today values, zero-diff grid tests on two classes; arms belong to the kit-gate true-up. |  |
| TASK-23901 planrespecgold | Verify | Verify | later | live_check: Lab engine from the private fork branch didle/respec-gold-20261208 (caps vault.paygold and hero.respecgold): a lab hero with the free respec spent switches plan with resp |  |
| TASK-24100 relstable | Verify | Done | - | offline: script plus tests; the next tagged release exercises it. |  |
| TASK-24400 dlapply | Verify | Done | - | offline: data and ledger decisions applied; checker green. |  |
| TASK-25200 phase2arms | Verify | Verify | later | live_check: Paired Earned rows level.fresh-andariel-b-keep / -sorc-b-keep / -b-mercrev / -sorc-b-mercrev (seeds 3700-3723, earned17.json) against their controls: deaths and game minu |  |
| TASK-25702 defaultplan | Verify | Done | - | live: verified live: a hero with no plan gets the class default plan, logged once. |  |

Counts: Done 67, Verify kept 24, Deferred 1.

## Findings
- TASK-8330: the build-drift invariant fires 6 times in the Earned Paladin run 6140 on sololeveling_paladin_start (Charge 0, Zeal 2 against table 1 and 1, clvl 13 to 15); Sorceress 3007 has 0. Needs lane-bot triage (false positive or real drift).
- TASK-17300 and TASK-18300: tools/uishots/fightcheck.py expects "Your <class> fights with" but the page prints "Fights with ..."; 4 of 6 runs fail on origin/main. Needs a card for the api lane.
- Not exercised by Earned runs 6140 and 3007 (0 log hits): the barrel-seal break (TASK-8560), the waypoint hop (TASK-10710), imbue at clvl 20 (TASK-8601).
