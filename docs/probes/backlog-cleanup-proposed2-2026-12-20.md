# Backlog cleanup, shard proposed2 (2026-12-20)

> status: current record of card bclean-proposed2 (TASK-75222). Coordinator cleanup rules of 2026-12-20; every card of the shard (63 Proposed cards) examined once. Tags: V = checked in git or a doc on origin/main this session, S = judgment, U = unverified.

| TASK | old | new | lane | reason + evidence | open question |
|---|---|---|---|---|---|
| TASK-2231 | Proposed | Deferred | lane-bot, parked | Act 2 merc hire wiring; pure plan internal/merc/auraplan.go merged, unwired (V); waits for earned Act 2 (S) | |
| TASK-2430 | Proposed | Done | lane-bot | merged ON 8231c3b298 (V); 8-seed A/B arm obsolete, the earned G1 recert nights measure the shipping config with these knobs on (S) | manaidle leg 2 and two townloopguard legs never built and have no card: file one? |
| TASK-9504 | Proposed | Done (obsolete) | lane-lab | A/B ran on follow-ups TASK-9902 and TASK-10501, both Done (V) | |
| TASK-53103 | Proposed | Done | lane-lab | start record merged 98e743c51c; outcome (h6 Blood Raven stall) in docs/probes/standin-soaks-h6-stall-2026-12-11.md (V) | |
| TASK-59910 | Proposed | Done (duplicate) | lane-lab | duplicate of TASK-59915 imbueverify2, verdict in docs/probes/imbue-verification-2026-12-11.md (V) | |
| TASK-69108 | Proposed | Done | lane-ui | ui/ skeleton merged 83926b2509 (V); box 4 bake-off pictures obsolete after ADR 0038 (S) | |
| TASK-69111 | Proposed | Proposed | lane-ui, next | box 2 (hero-switch gap window test) still open per the 2026-12-16 audit (V); dep TASK-69108 removed (Done), milestone m-19 | |
| TASK-69134 | Proposed | Done | lane-lab | PASS WITH CHANGES doc merged 7cc8de49d4 (V); box 3 not satisfiable on 1.14d data, ticked with that note | |
| TASK-74485 | Proposed | Proposed | lane-ops, later | entry criteria now met (uipilot Done, lanemanifest on main) (V); dep TASK-74484 removed | |
| TASK-74487 | Proposed | Done (obsolete) | lane-bot | lanes/bot/CLAUDE.md exists (lanebotdoc 6a96e407a6); core has no session (lanedec-03 Done) (V) | |
| TASK-74488 | Proposed | Proposed | lane-ops, later | still gated on the ui CI job being required (TASK-74504); dep TASK-74484 removed (Done) | |
