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
