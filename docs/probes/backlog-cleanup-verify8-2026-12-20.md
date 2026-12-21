# Backlog cleanup shard verify8, 2026-12-20

> status: current (card bcleanverify8). Reader: the coordinator, to queue the branch and to see which Verify cards stay open. Tags: V read in a named file or log, S from the card text, U unverified. Nothing was run live; no tests were re-run here.

Rules applied: docs/probes/verify-matrix-2026-12-17.md (offline classes O/X/D close as Done `verified: offline` by the creating lane), plus one earned run read read-only: `docs/probes/earned-andariel-f6140-2026-12-18.md` (night-2026-12-18 F 6140, pin 6c033f5d1, defaults only, Earned) and its bot.log in the andyrecert cache (V: line counts quoted on each card).

Counts: 92 cards examined. Done offline 70, Done live 8, kept Verify 14 (with `live_check:` and lane), lane label fixes 2 (75002 gained lane-bot, 74656 lane-api to lane-ops). No needs-triage, no duplicates, no Deferred.

| TASK | old | new | lane | reason / evidence | open question |
| TASK-74644 | Verify | Done (offline) | api | offline class O (verify-matrix 2026-12-17): contract goldens, wirecheck and fixture tests named in evidence are the acceptance |  |
| TASK-74645 | Verify | Done (offline) | ui | offline class O (verify-matrix 2026-12-17): the flutter tests/goldens named in evidence are the acceptance; no wire or bot change |  |
| TASK-74647 | Verify | Done (offline) | bot | offline class O (verify-matrix 2026-12-17): contract goldens, wirecheck and fixture tests named in evidence are the acceptance |  |
| TASK-74649 | Verify | Done (offline) | ui | offline class O (verify-matrix 2026-12-17): the flutter tests/goldens named in evidence are the acceptance; no wire or bot change |  |
| TASK-74650 | Verify | Done (offline) | api | offline class O (verify-matrix 2026-12-17): contract goldens, wirecheck and fixture tests named in evidence are the acceptance |  |
| TASK-74651 | Verify | Done (offline) | api | offline class O (verify-matrix 2026-12-17): contract goldens, wirecheck and fixture tests named in evidence are the acceptance |  |
| TASK-74652 | Verify | Done (offline) | ui | offline class O (verify-matrix 2026-12-17): the flutter tests/goldens named in evidence are the acceptance; no wire or bot change |  |
| TASK-74656 | Verify | Done (offline) | ops | offline class O (verify-matrix 2026-12-17): contract goldens, wirecheck and fixture tests named in evidence are the acceptance |  |
| TASK-74657 | Verify | Done (offline) | ui | offline class O (verify-matrix 2026-12-17): the flutter tests/goldens named in evidence are the acceptance; no wire or bot change |  |
| TASK-74658 | Verify | Done (offline) | bot | bot code with a unit or race test that fails before the fix and passes after (named in evidence); no behaviour depends on a live-only signal |  |
| TASK-74659 | Verify | Done (offline) | api | offline class O (verify-matrix 2026-12-17): contract goldens, wirecheck and fixture tests named in evidence are the acceptance |  |
| TASK-74660 | Verify | Done (offline) | ui | offline class O (verify-matrix 2026-12-17): the flutter tests/goldens named in evidence are the acceptance; no wire or bot change |  |
| TASK-74663 | Verify | Done (offline) | ui | offline class O (verify-matrix 2026-12-17): the flutter tests/goldens named in evidence are the acceptance; no wire or bot change |  |
| TASK-74664 | Verify | Done (offline) | ui | offline class O (verify-matrix 2026-12-17): the flutter tests/goldens named in evidence are the acceptance; no wire or bot change |  |
| TASK-74665 | Verify | Done (offline) | ui | offline class O (verify-matrix 2026-12-17): the flutter tests/goldens named in evidence are the acceptance; no wire or bot change |  |
| TASK-74666 | Verify | Done (offline) | ui | offline class O (verify-matrix 2026-12-17): the flutter tests/goldens named in evidence are the acceptance; no wire or bot change |  |
| TASK-74667 | Verify | Done (offline) | ui | offline class O (verify-matrix 2026-12-17): the flutter tests/goldens named in evidence are the acceptance; no wire or bot change U numbers (zoom steps, merc panel size) stay owner opinion, nothing live can settle them. |  |
| TASK-74668 | Verify | Done (offline) | ui | offline class O (verify-matrix 2026-12-17): the flutter tests/goldens named in evidence are the acceptance; no wire or bot change |  |
| TASK-74669 | Verify | Verify | ui | run the built app on the lab Mac (ui/tools/mac.sh) and on Linux, drag the window smaller than 560 x 480; success: the window stops at 560 x 480 and nothing is cut | live check still wanted |
| TASK-74677 | Verify | Done (offline) | bot | bot code with a unit or race test that fails before the fix and passes after (named in evidence); no behaviour depends on a live-only signal |  |
| TASK-74683 | Verify | Done (offline) | ui | offline class O (verify-matrix 2026-12-17): the flutter tests/goldens named in evidence are the acceptance; no wire or bot change |  |
| TASK-74686 | Verify | Done (live) | bot | earned run F 6140: bot.log 4 'combat escape blocked' lines and 'death autopsy:' line carry the new logging |  |
| TASK-74687 | Verify | Done (offline) | ui | offline class O (verify-matrix 2026-12-17): the flutter tests/goldens named in evidence are the acceptance; no wire or bot change |  |
| TASK-74689 | Verify | Done (offline) | ui | offline class O (verify-matrix 2026-12-17): the flutter tests/goldens named in evidence are the acceptance; no wire or bot change |  |
| TASK-74690 | Verify | Done (offline) | bot | offline class O (verify-matrix 2026-12-17): the flutter tests/goldens named in evidence are the acceptance; no wire or bot change Real-install test run on the worker host is in the evidence (V). |  |
| TASK-74691 | Verify | Done (offline) | ui | offline class O (verify-matrix 2026-12-17): the flutter tests/goldens named in evidence are the acceptance; no wire or bot change Real-art look was later viewed on the lab Mac under uiarthero3 (TASK-74704) and rects fixed in uiart |  |
| TASK-74693 | Verify | Done (offline) | ui | offline class O (verify-matrix 2026-12-17): the flutter tests/goldens named in evidence are the acceptance; no wire or bot change |  |
| TASK-74695 | Verify | Done (offline) | ui | offline class O (verify-matrix 2026-12-17): the flutter tests/goldens named in evidence are the acceptance; no wire or bot change |  |
| TASK-74702 | Verify | Done (offline) | ui | offline class O (verify-matrix 2026-12-17): the flutter tests/goldens named in evidence are the acceptance; no wire or bot change |  |
| TASK-74704 | Verify | Done (offline) | ui | offline class O (verify-matrix 2026-12-17): the flutter tests/goldens named in evidence are the acceptance; no wire or bot change Real-art look on the lab Mac 2026-12-16 recorded in the result (V). |  |
| TASK-74706 | Verify | Done (offline) | ops | offline class O (verify-matrix 2026-12-17): tooling/checker covered by the tests named in evidence |  |
| TASK-74707 | Verify | Done (offline) | ui | offline class O (verify-matrix 2026-12-17): the flutter tests/goldens named in evidence are the acceptance; no wire or bot change |  |
| TASK-74708 | Verify | Done (offline) | bot | bot code with a unit or race test that fails before the fix and passes after (named in evidence); no behaviour depends on a live-only signal In-game wording of the Paladin tab stays U (data override, owner decision 2026-12-16). |  |
| TASK-74709 | Verify | Done (offline) | api | offline class O (verify-matrix 2026-12-17): contract goldens, wirecheck and fixture tests named in evidence are the acceptance |  |
| TASK-74711 | Verify | Done (live) | bot | earned run F 6140: bot.log 7 'potion: not drinking because chose town-portal first' lines (early portal exercised, knob default ON) |  |
| TASK-74780 | Verify | Verify | bot | on a lab hero open the game's C screen and the Hero panel side by side; success: Stamina and Attack Rating match, second damage row decision recorded (needs d2-sme or decomp) | live check still wanted |
| TASK-74791 | Verify | Verify | bot | next earned Paladin or Sorceress night row with items.ladderRunewords default ON: grep bot.log for the ladder runeword craft/socket lines; success: at least one runeword made and no new invariant hit, writes after start 0 | live check still wanted |
| TASK-74792 | Verify | Done (offline) | ops | offline class O (verify-matrix 2026-12-17): tooling/checker covered by the tests named in evidence |  |
| TASK-74793 | Verify | Done (offline) | ops | offline class O (verify-matrix 2026-12-17): tooling/checker covered by the tests named in evidence |  |
| TASK-74794 | Verify | Done (offline) | ops | offline class O (verify-matrix 2026-12-17): tooling/checker covered by the tests named in evidence |  |
| TASK-74796 | Verify | Verify | bot | same lab comparison as TASK-74780 for a Paladin and a Sorceress with different dex: Hero panel Attack Rating equals the game C screen; success line: both match, else the U formula is replaced | live check still wanted |
| TASK-74797 | Verify | Done (offline) | bot | bot code with a unit or race test that fails before the fix and passes after (named in evidence); no behaviour depends on a live-only signal |  |
| TASK-74798 | Verify | Done (offline) | bot | bot code with a unit or race test that fails before the fix and passes after (named in evidence); no behaviour depends on a live-only signal town.plan defaults 0, so the code is inert today. |  |
| TASK-74802 | Verify | Done (offline) | bot | bot code with a unit or race test that fails before the fix and passes after (named in evidence); no behaviour depends on a live-only signal Race fix: the race test fails under -race before the fix. |  |
| TASK-74804 | Verify | Done (offline) | bot | docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D) Finding only; the fix is brokehero2 (TASK-74821). |  |
| TASK-74821 | Verify | Verify | bot | earned row with a hero that has no portal scroll or tome and gold under resource.recoveryKitGold (e.g. the 6116/6117 scenario): success: bot.log shows the needs_gold_farm refusal once and the failsafe pause ladder does not replay  | live check still wanted |
| TASK-74831 | Verify | Done (offline) | ops | offline class O (verify-matrix 2026-12-17): tooling/checker covered by the tests named in evidence |  |
| TASK-74863 | Verify | Done (offline) | ops | offline class O (verify-matrix 2026-12-17): tooling/checker covered by the tests named in evidence |  |
| TASK-74873 | Verify | Done (offline) | ops | offline class O (verify-matrix 2026-12-17): tooling/checker covered by the tests named in evidence |  |
| TASK-74874 | Verify | Done (offline) | decomp | docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D) |  |
| TASK-74882 | Verify | Done (live) | bot | earned Paladin run F 6140 (night-2026-12-18, pin 6c033f5d1, defaults only, label Earned, 0 writes after start): bot.log has 72 'sell: sold' lines under the SL junk-sale defaults |  |
| TASK-74883 | Verify | Done (live) | bot | earned run F 6140: bot.log 'blood raven: gate clvl=6 kit=ok' then attempt 1/3 at level 6 with the SL gate defaults |  |
| TASK-74884 | Verify | Done (live) | bot | earned run F 6140: bot.log 'shop: bought Tome of Town Portal' at 350 gold with 200 left, before potion buying (tome first default) |  |
| TASK-74885 | Verify | Done (live) | bot | earned run F 6140: bot.log 12 'merc: revived' lines and 'zone revive: merc_left_dead ... kit comes first'; town trips 'merc dead, revive due' (merc alive at zone entry 74 to 83 percent in the probe doc) |  |
| TASK-74886 | Verify | Done (offline) | bot | docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D) |  |
| TASK-74892 | Verify | Done (offline) | decomp | docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D) |  |
| TASK-74893 | Verify | Done (offline) | ops | docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D) |  |
| TASK-74896 | Verify | Done (offline) | bot | docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D) |  |
| TASK-74897 | Verify | Done (offline) | decomp | docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D) |  |
| TASK-74941 | Verify | Done (offline) | bot | docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D) |  |
| TASK-74946 | Verify | Done (live) | bot | earned run F 6140: bot.log 'auto-alloc: clvl 2 -> skill Might (build sololeveling_paladin_start)' so the configured build reaches the allocator |  |
| TASK-74961 | Verify | Done (offline) | decomp | docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D) |  |
| TASK-74963 | Verify | Done (offline) | decomp | docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D) |  |
| TASK-74964 | Verify | Done (offline) | decomp | docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D) |  |
| TASK-74966 | Verify | Done (offline) | decomp | docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D) |  |
| TASK-74967 | Verify | Done (offline) | lab | lab/fork/seed record: output is the named probe doc, fork commit or registered seed list; nothing to verify live |  |
| TASK-74970 | Verify | Done (offline) | lab | lab/fork/seed record: output is the named probe doc, fork commit or registered seed list; nothing to verify live |  |
| TASK-74971 | Verify | Done (offline) | lab | lab/fork/seed record: output is the named probe doc, fork commit or registered seed list; nothing to verify live |  |
| TASK-74982 | Verify | Done (offline) | lab | docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D) |  |
| TASK-74985 | Verify | Done (offline) | lab | lab/fork/seed record: output is the named probe doc, fork commit or registered seed list; nothing to verify live |  |
| TASK-74988 | Verify | Done (offline) | lab | lab/fork/seed record: output is the named probe doc, fork commit or registered seed list; nothing to verify live |  |
| TASK-74989 | Verify | Done (offline) | bot | docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D) |  |
| TASK-74996 | Verify | Done (offline) | decomp | docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D) |  |
| TASK-74998 | Verify | Verify | bot | earned night row, grep bot.log 'town trip' reasons; success: a trip only on an empty belt (reason '[0 healing potions]' style), no kit-count trips on the road (earned run F 6140 had 1 such line, too few to close) | live check still wanted |
| TASK-75001 | Verify | Done (live) | bot | earned run F 6140: bot.log 56 'combat aura up' lines; probe doc: aura on in 99 percent of minutes in all four Paladins, 0 minutes on the old pins |  |
| TASK-75002 | Verify | Done (offline) | bot | docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D) |  |
| TASK-75005 | Verify | Verify | bot | earned Paladin row, grep 'potion: drinking' lines for rejuvenation; success: rejuvenation drunk at or below 40 percent life (combat.drinkRejuvPct 40), no regression in deaths per hour | live check still wanted |
| TASK-75006 | Verify | Verify | bot | earned row with a Paladin death: grep 'corpse: recovered in town' vs 'not found in town, giving up'; success: pickup reports taken only after the body is gone, no repeated pending count after the load grace | live check still wanted |
| TASK-75007 | Verify | Verify | bot | earned Paladin or Sorceress row where a buff/summon skill is learned after prepare: success: bot.log shows the buff cast (e.g. aura/Static Field) after the learn without a pseudo hotkey | live check still wanted |
| TASK-75008 | Verify | Done (offline) | bot | docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D) |  |
| TASK-75009 | Verify | Done (offline) | lab | lab/fork/seed record: output is the named probe doc, fork commit or registered seed list; nothing to verify live Data row for recert scenarios; effect shows in the next Sorceress earned row, no separate check. |  |
| TASK-75010 | Verify | Done (offline) | lab | lab/fork/seed record: output is the named probe doc, fork commit or registered seed list; nothing to verify live |  |
| TASK-75014 | Verify | Verify | bot | earned Sorceress row clvl 6 to 12: count Charged Bolt vs Fire Bolt casts in bot.log; success: the primary named by the profile is cast most of the time unless mana is under economyManaPct | live check still wanted |
| TASK-75015 | Verify | Done (offline) | ops | offline class O (verify-matrix 2026-12-17): tooling/checker covered by the tests named in evidence |  |
| TASK-75016 | Verify | Verify | bot | earned row that ends in self-pause after 8 deaths: success: bot.log shows no endless 'npc visit failed' loop, the runner parks with the recovery open and resumes | live check still wanted |
| TASK-75017 | Verify | Verify | bot | earned Sorceress row on sololeveling_sorceress_start: success: bot.log potion drink lines show life 75 and mana 65 thresholds from the drink profile; Paladin rows keep the knobs | live check still wanted |
| TASK-75018 | Verify | Done (offline) | lab | lab/fork/seed record: output is the named probe doc, fork commit or registered seed list; nothing to verify live |  |
| TASK-75021 | Verify | Verify | bot | earned row with a death and respawn: success: no 'life-zero-alive' invariant hit within 20 s of the death, still flagged when stuck beyond 20 s | live check still wanted |
| TASK-75026 | Verify | Done (offline) | ops | docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D) |  |
| TASK-75027 | Verify | Done (offline) | ops | docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D) |  |
| TASK-75029 | Verify | Verify | bot | earned row with a Sorceress death near a portal click (GK/GL runs): success: bot.log shows give-up at once with errPlayerDead instead of repeated dropped clicks | live check still wanted |
| TASK-75031 | Verify | Done (offline) | lab | lab/fork/seed record: output is the named probe doc, fork commit or registered seed list; nothing to verify live |  |
