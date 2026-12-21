# Backlog cleanup, shard verify3 (2026-12-20)

> status: current. Card bcleanverify3. Reader: the coordinator (queue and board true-up). Tags V = read from a named record, U = judgement. Evidence for earned-run closes: the andyrecert results cache (11 Earned, zero-write bot logs of the nights 2026-12-15 to 2026-12-17) read read-only.

| TASK | old | new | lane | reason and evidence | open question |
|---|---|---|---|---|---|
| TASK-1803 | Verify | Verify | ship | Mac install drill still wanted; live_check line added; lane later (Mac notarization batch) |  |
| TASK-1804 | Verify | Verify | ship | Mac and Windows first-start check still wanted; live_check added |  |
| TASK-1805 | Verify | Done | lab | vault scenario rows GREEN on the Mac lab, writes after start 0 (vault-tabs-graduation-runs doc) |  |
| TASK-1806 | Verify | Done | lab | vault.tabs-nowhere GREEN 4 of 4 twice, writes after start 0 (vault-tabs-graduation-runs doc) |  |
| TASK-1807 | Verify | Done | api | poster test passes on main; browser look dismissed by ADR 0031 (Current truth) |  |
| TASK-1808 | Verify | Done | core | NoUnit parse tested; vault rows no longer blocked, GREEN in the graduation runs doc |  |
| TASK-1809 | Verify | Done | bot | graduation result doc and runs doc: graduated build GREEN |  |
| TASK-1817 | Verify | Verify | bot | gate data fires in earned runs; value judged by G1 (RED so far); live_check added |  |
| TASK-1830 | Verify | Done | lab | docs-only static trace delivered; claims stay tagged U inside the doc |  |
| TASK-1840 | Verify | Done | lab | docs-only static trace delivered; claims stay tagged U inside the doc |  |
| TASK-2083 | Verify | Done | decomp | docs-only research deliverable on main; claims tagged U in the doc |  |
| TASK-2084 | Verify | Done | decomp | docs-only research deliverable on main; claims tagged U in the doc |  |
| TASK-2088 | Verify | Done | decomp | docs-only research deliverable on main; claims tagged U in the doc |  |
| TASK-2092 | Verify | Done | decomp | docs-only research deliverable on main; claims tagged U in the doc |  |
| TASK-1871 | Verify | Done | bot | docs fix plus deterministic table test; no behaviour to run live |  |
| TASK-1872 | Verify | Verify | bot | Act 2 behaviour; earned runs do not reach Act 2; live_check added; lane later |  |
| TASK-1876 | Verify | Verify | bot | Act 2; constant U until D6 differential; lane later; live_check added |  |
| TASK-1880 | Verify | Verify | ship | banner and click never seen (screen was locked in the probe); live_check added |  |
| TASK-1904 | Verify | Done | bot | pure scorer, unit tests on two builds; live use is carried by TASK-2560 |  |
| TASK-2045 | Verify | Done | bot | same package as TASK-1904, tests on two builds |  |
| TASK-1905 | Verify | Verify | bot | depends on the respec driver (TASK-1661, live agent branch); live_check added; lane later |  |
| TASK-1906 | Verify | Done | bot | pure unwired AuraPlan, offline tests on two classes; wiring is a future card |  |
| TASK-2046 | Verify | Done | bot | pure unwired ladder state machine, offline tests; no behaviour to check live |  |
| TASK-1907 | Verify | Deferred | bot | Nightmare/Hell-only behaviour, unreachable by earned runs; Normal rows unchanged |  |
| TASK-1950 | Verify | Done | api | node poster test plus headless Chrome timings doc; browser look dismissed by ADR 0031 |  |
| TASK-1960 | Verify | Verify | core | owns are core paths; Mac live proof (macbuild4) still wanted; live_check added |  |
| TASK-1961 | Verify | Done | ship | M4 GUI drill recorded in docs/probes/tray-quit-2026-12-05.md (V rows) |  |
| TASK-2021 | Verify | Done | bot | experiment concluded: no arm beat the noise, default unchanged, nothing to verify later |  |
| TASK-2024 | Verify | Deferred | bot | dark knob default 0; probe not run; unfreeze = poison deaths in an earned Normal run |  |
| TASK-2026 | Verify | Done | bot | fixtures plus arena no-regression doc; the rule is on main and fires in earned runs (away moves) |  |
| TASK-2043 | Verify | Done | bot | read-only log tool; d2why -detect runs on earned logs of 2026-12-16 (V, run today) |  |
| TASK-2100 | Verify | Done | bot | Experiment A live on the Mac lab (arena); B dropped, earned rows replace it |  |
| TASK-2150 | Verify | Done | ops | tooling used in every preflight since; tests named in evidence |  |
| TASK-2270 | Verify | Done | ops | tooling used in every commit since; evidence ran the hook with GIT_DIR set |  |
| TASK-2310 | Verify | Done | ops | tooling used in every preflight since (leakcheck -base), TestBaseModeScansOnlyChangedFiles |  |
| TASK-2190 | Verify | Verify | bot | antidote stock purchase not seen in earned logs yet; live_check added |  |
| TASK-2200 | Verify | Verify | bot | partial: arena no-regression arms (box 3) never ran; live_check added |  |
| TASK-2230 | Verify | Verify | bot | no band log line in earned runs; A/B rows (box 4) still wanted; lane later |  |
| TASK-2240 | Verify | Verify (needs-triage) | bot | d2why -detect on an earned log reports 233 nested/late events; detector merges two kinds | Is box 2 (0 nesting episodes) meant for nested only, with late ticks separate? |
| TASK-2241 | Verify | Verify (needs-triage) | bot | box 2 failing on earned logs: 265 pinned episodes, 13586 s of 21553 s without a swing (V, d2why -detect run today) | Is the pinned detector counting waits or town time as pinned, or does pinFight not fire? |
| TASK-2341 | Verify | Done | bot | hc rows removed from the decision data; data test (offline tests) |  |
| TASK-2343 | Verify | Done | bot | policy-isolation test on the rule data (offline tests) |  |
| TASK-2344 | Verify | Done | bot | knob ladder.cards, SetCards tests; cardsoff probe doc (offline tests) |  |
| TASK-2370 | Verify | Done | bot | wave 1 engine side; evidence docs named (offline tests) |  |
| TASK-2400 | Verify | Done | bot | log line fires 1,408 times in 11 earned zero-write runs; caster buffer stays off (separate) |  |
| TASK-2410 | Verify | Deferred | bot | Barbarian frozen by the class freeze (AGENTS.md); unfreeze condition recorded |  |
| TASK-2472 | Verify | Deferred | bot | Barbarian frozen by the class freeze (AGENTS.md); unfreeze condition recorded |  |
| TASK-2420 | Verify | Verify | bot | skill-row conditions not yet read from an earned log; live_check added |  |
| TASK-2440 | Verify | Verify (needs-triage) | bot | shrine seen 4,278, shrine used 0 in 11 earned logs (V grep) | Why is shrineStep never reaching use in earned runs (gate, knob or reach)? |
| TASK-2460 | Verify | Done | ops | GOTMPDIR set by the scripts; used by every preflight and agentrun since |  |
| TASK-2467 | Verify | Done | ops | ownscheck rename test; ownscheck runs in every preflight |  |
| TASK-2470 | Verify | Done | ops | labwin.sh EXIT trap tested with stubbed ssh |  |
| TASK-2465 | Verify | Done | bot | pack drink log line fires 574 times in 11 earned zero-write runs (V grep) |  |
| TASK-2469 | Verify | Verify | bot | refill has no own log line; not provable from earned logs; live_check added |  |
| TASK-2476 | Verify | Verify (needs-triage) | bot | belt grade swaps all fail: 1,241 swapping vs 1,241 could-not-move in 11 earned logs (V grep) | Is the belt-box lift failure a d2d click-path bug (shared with TASK-5420)? |
| TASK-2490 | Verify | Done | ship | flake fix, TestStatusStopLifecycleEndToEnd -count=20 ok; Windows CI covers it |  |
| TASK-2560 | Verify | Verify | bot | A/B of box 2 never recorded; lane later (default-off experiment) |  |
| TASK-2640 | Verify | Done | bot | inventory doc and 26 opt-in tables, load tests green; default unchanged |  |
| TASK-2750 | Verify | Done | bot | data-driven rule, tests on two classes; effect only in Hell |  |
| TASK-3010 | Verify | Done | lab | ran on the M4 Mac lab per its evidence (facts match, bundle and clean clone) |  |
| TASK-3077 | Verify | Deferred | bot | non-first class cell; owner rule (b) unfreeze condition recorded |  |
| TASK-3090 | Verify | Done | bot | earned Paladin run 6102 GREEN, guard cleared, Andariel fight started (zero writes) |  |
| TASK-3210 | Verify | Done | bot | same earned GREEN run 6102: route guard open then the Andariel fight |  |
| TASK-3300 | Verify | Done | lab | run_label present on all 46 andyrecert ledger rows (12 Earned, 34 Unverified); tests named in evidence |  |
| TASK-3600 | Verify | Done | lab | run_label present on all 46 andyrecert ledger rows (12 Earned, 34 Unverified); tests named in evidence |  |
| TASK-3700 | Verify | Done | lab | run_label present on all 46 andyrecert ledger rows (12 Earned, 34 Unverified); tests named in evidence |  |
| TASK-3400 | Verify | Done | ops | docs-only, entries present |  |
| TASK-3870 | Verify | Verify | bot | gate-met line fires 218 times in earned runs; paid hire still unbuilt (partial) |  |
| TASK-3900 | Verify | Done | bot | 601 poverty rebuy lines in earned runs, 151 spent gold, budget not 0 |  |
| TASK-4010 | Verify | Verify (needs-triage) | bot | 0 of 341 corpse attempts retrieved in 11 earned logs (V grep) | Is retrieved mis-computed, or are bodies never recovered? |
| TASK-4163 | Verify | Verify | bot | no own log line for the fight-before-retry path; live_check added |  |
| TASK-4231 | Verify | Verify (needs-triage) | bot | potion-not-drunk fired once with hostiles 17 during a walk step in an earned log (V grep) | Is that gap inside the watched pause or a different path? |
| TASK-4300 | Verify | Verify | bot | no isolating log line; live_check added |  |
| TASK-4410 | Verify | Done | bot | repair ran in 4,580 of 6,547 town visits in earned logs, 1,021 not needed (V grep) |  |
| TASK-4910 | Verify | Verify | bot | 0 parkRelease events in 46 earned board logs though parks of 60 min occur; live_check added |  |
| TASK-5230 | Verify | Done | lab | taps.log of earned runs show later chunks tapped after the Den and Cain hand-ins |  |
| TASK-5830 | Verify | Done | lab | taps.log of earned runs show later chunks tapped after the Den and Cain hand-ins |  |
| TASK-6700 | Verify | Done | lab | re-arm lines (level up and 3601 s waited) in 20 earned taps.log files |  |
| TASK-5420 | Verify | Verify (needs-triage) | bot | belt-box lift failures 1,241 in earned logs (V grep), shared with TASK-2476 | Same question as TASK-2476 |
| TASK-5430 | Verify | Verify | bot | one earned Sorceress log, 0 antidote lines; live_check added |  |
| TASK-5700 | Verify | Done | bot | data fix with tests; lab confirmation 2026-11-23 cited in the card |  |
| TASK-6040 | Verify | Done | bot | gate crossings succeed in earned logs: 120 Outer Cloister entries vs 132 Gate entries (V grep) |  |
| TASK-6610 | Verify | Done | bot | interrupted-walk line fires 599 times, real failures 57 (V grep, 11 earned logs) |  |
| TASK-6110 | Verify | Verify | bot | one earned Sorceress log; splice-home path has no own line; live_check added |  |
| TASK-6200 | Verify | Done | bot | potion-not-drunk never fired with hostiles 0 in 11 earned logs; 2 firings both with hostiles near (V grep) |  |
| TASK-6450 | Verify | Verify | bot | no own log line; live_check added |  |
| TASK-6520 | Verify | Verify | bot | no earned stop/start seen; live_check added |  |
| TASK-6850 | Verify | Verify (needs-triage) | bot | door_far_side still fails 3,483 times and town portal failed 3,074 times in earned logs (V grep) | Is the portal unavailable (no scroll) or does the leg retry the walk? |
| TASK-7020 | Verify | Verify | bot | no isolating log line; live_check added |  |
| TASK-7100 | Verify | Done | lab | scenario row provisioned; run results live in the named act2-earned probe docs |  |
| TASK-7200 | Verify | Verify | bot | no reward-paid event in earned board logs; live_check added |  |
| TASK-7460 | Verify | Verify (needs-triage) | core | 0 verb-talk lines in 11 earned logs: engine pin lacks input.quest-talk or knob off | Which pinned d2d build carries input.quest-talk? |
