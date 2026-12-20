# Backlog cleanup, shard verify9, 2026-12-20

> status: current, 2026-12-20 (card bcleanverify9, TASK-75229). Running table of the shard file ~/.cache/tick/backlog-shards/verify9.txt (91 Verify cards). Evidence tags: V verified (log, doc or merge read), S secondary, U unverified. Earned-run evidence is read from the lab night run dirs (night-2026-12-18-L, 90 bot logs, `writes after start: 0` in every cheats ledger).

| TASK | old | new | verified | lane | reason and evidence | open question |
|---|---|---|---|---|---|---|
| TASK-75041 | Verify | Done | live |  | research doc is on main and its numbers come from 12 earned lab runs (zero writes after start); nothing further to check live. |  |
| TASK-75047 | Verify | Done | offline |  | review report only; the report is on main and its proposed cards were filed as text, no behaviour to check live. |  |
| TASK-75048 | Verify | Done | offline |  | review report only; on main, no behaviour to check live. |  |
| TASK-75049 | Verify | Done | offline |  | review report only; on main, no behaviour to check live (its findings became cards such as leavetime 75096, guardone 75087). |  |
| TASK-75050 | Verify | Done | offline |  | review report only; on main (its findings became corpsebook 75063, guardexitloop 75064, deathholdfarm 75067). |  |
| TASK-75051 | Verify | Done | offline |  | review report only; on main (its findings became andyzst 75062, stallwin 75061, slotclean 75078). |  |
| TASK-75056 | Verify | Done | offline |  | offline log replay analysis; doc and tool are on main, the analysis is the deliverable. |  |
| TASK-75070 | Verify | Done | offline |  | analysis doc only; on main, the bug it found is its own card. |  |
| TASK-75072 | Verify | Done | offline |  | analysis of the T6 divergence; the cause it named (wall-clock allocator) was fixed by lockstepalloc 75074 and confirmed by sr-p5-t6-rerun.md and sr-p5-t6-rerun2.md (GREEN). |  |
| TASK-75082 | Verify | Done | offline |  | docs-only verdicts; its follow-up (drop the armor rows) is card sorcarmordrop 75097, merged. |  |
| TASK-75084 | Verify | Done | offline |  | reconciliation doc only; the open rows it lists live on their own cards. |  |
| TASK-75101 | Verify | Done | offline |  | read-only analysis doc on main; recommendation handled by retrycaplab 75149 and bosstry 75158. |  |
| TASK-75118 | Verify | Done | offline |  | docs-only change (comparer flags, exit 3); nothing to run. |  |
| TASK-75122 | Verify | Done | offline |  | grep sweep doc on main; nothing to run. |  |
| TASK-75141 | Verify | Done | offline |  | plan and card-text docs on main, both ACs ticked; nothing to run. |  |
| TASK-75145 | Verify | Done | offline |  | research doc on main; the spike it proposed ran as drvspike 75154. |  |
| TASK-75147 | Verify | Done | offline |  | classification doc and pilot (6 cain rows GREEN on path 1) are the deliverable; lab evidence, not earned, as the result already says. |  |
| TASK-75170 | Verify | Done | offline |  | read-only measurement doc on main. |  |
| TASK-75175 | Verify | Done | offline |  | review doc on main; docs only. |  |
| TASK-75176 | Verify | Done | offline |  | draft text only (nothing posted); leakcheck and preflight clean at merge. |  |
| TASK-75183 | Verify | Done | offline |  | read-only audit docs on main; nothing to run. |  |
