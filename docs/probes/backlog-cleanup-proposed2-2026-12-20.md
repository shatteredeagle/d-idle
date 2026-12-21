# Backlog cleanup, shard proposed2 (2026-12-20)

> status: current record of card bclean-proposed2 (TASK-75222). Coordinator cleanup rules of 2026-12-20; every card of the shard (63 Proposed cards) examined once. Tags: V = checked in git or a doc on origin/main this session, S = judgment, U = unverified.

| TASK | old | new | lane | reason + evidence | open question |
|---|---|---|---|---|---|
| TASK-2231 | Proposed | Proposed | lane-bot, later | Act 2 merc aura-plan wiring; pure plan internal/merc/auraplan.go merged, unwired (V); owner opened Paladin Act 2 on 2026-12-20, so it now waits on act2merc TASK-75182's hire recommendation (dependency added) | |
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
| TASK-74501 | Proposed | Proposed | lane-ops, waiting-owner | owner question (next area after the vault pilot, area labels) still open (V: no decisions.md line); dep TASK-74484 removed (Done) | owner: next area and area labels |
| TASK-74504 | Proposed | Proposed | lane-ops, later | entry criterion (20 green ui runs over 7 days) not shown; ci.yml still has continue-on-error (V); dep TASK-74480 removed (Verify) | |
| TASK-74523 | Proposed | Done | lane-ui | goldens/linux on main (a34e7b19b7) and ci.yml ui-linux sets GOLDEN_STRICT=1 (V), so box 3 met | |
| TASK-74539 | Proposed | Deferred | lane-bot, parked | Necromancer is a third class, frozen 2026-12-14; box 1 on main d66bb3cc40 (V) | |
| TASK-74881 | Proposed | Proposed (epic) | none (epic), now | children merged and in Verify except slecontoolsdrop (V); result line brought up to date | |
| TASK-74968 | Proposed | Proposed (epic) | none (epic), now | T1 to T6 green across follow-up records, T7 partial (V); open children sr-p6-split, srr3levels | coordinator: close the epic once sr-p6-split is decided? |
| TASK-74969 | Proposed | Verify | lane-lab, next | P0 merge done; only box 2, the Tyrael door drill (K5), is open and still gates the lab cutover; live_check line added | |
| TASK-74972 | Proposed | Done | lane-lab | box 2's Opus review ran as srp3rev TASK-74982 (sr-p3-hash-review.md), fixes in sr-p3b-hashfix.md (V) | |
| TASK-74974 | Proposed | Done | lane-lab | T4 day two (TASK-75109), T6 green (TASK-75108), Opus review (sr-p5-opus-review.md) (V); T7 stays partial, stated | |
| TASK-74975 | Proposed | Proposed | lane-lab, next | not started; owner decides any upstream offer; dep TASK-74974 removed (Done) | |
| TASK-74979 | Proposed | Done (obsolete) | lane-lab | live-slot pairs parked; the monster-block r4 evidence came from the world-tier gate srgate TASK-74993 and srnext/mbmissile (V) | |
| TASK-74991 | Proposed | Done | lane-lab | its one box ticked, fixes on the private fork e4455c551, remaining gaps listed in sr-p3b-hashfix.md (V) | |
| TASK-74995 | Proposed | Done | lane-lab | its one box ticked, bow GO at Normal in sr-next.md, used by mbmissile (V) | session-tier difficulty, seed sweep, call-site attribution have no card |
| TASK-75024 | Proposed | Proposed | lane-lab (was lane-ops), next | owner question not answered, no doc (V); relabelled to lab (measurement from run journals) | |
| TASK-75028 | Proposed | Verify | lane-bot, now | AC1 merged 0bab669388, AC2 done by portalclick TASK-75029 (V); live_check: safety-portal death share on the next earned Sorceress run | |
| TASK-75033 | Proposed | Proposed | lane-ops, next | not fixed; wingate.py is in the ops repo, scope note added (V) | |
| TASK-75045 | Proposed | Proposed | lane-lab, next (was now) | no reprofile doc yet (V); d2botgc2/3/gogc all in Verify; nobody holds a branch | |
| TASK-75052 | Proposed | Verify | lane-bot, now | code merged 07297452e4, two-class test passes, re-run today (V); live_check: re-plan line count per level | |
| TASK-75055 | Proposed | Proposed | lane-lab, next | depends on d2botreprof: dependency TASK-75045 added | |
| TASK-75083 | Proposed | Done | lane-lab | T6 rerun record merged 5f06750002; followed by srt6rerun2 TASK-75108 (V) | |
| TASK-75089 | Proposed | Proposed | lane-lab, next | tools_of_the_trade still in both recert rows (V); epic-slecon child, priority medium | |
| TASK-75102 | Proposed | Proposed | lane-lab, next | only the card merged (7799c2ada5), tap.go still re-arms every 3600 s (V); still wanted | |
| TASK-75126 | Proposed | Proposed | lane-api, next | devctl exit plan item 8, not started (V: no commit); dep TASK-75119 dxverbmap removed (Done) | |
| TASK-75127 | Proposed | Proposed | lane-lab, next | plan item 10, not started; deps dxwirepin1-4 all Verify (met) | |
| TASK-75128 | Proposed | Proposed | lane-lab, next | plan item 11 fork line merge, not started; agrees with forkgap TASK-75170 recommendation (V) | |
| TASK-75129 | Proposed | Proposed | lane-lab, next | plan item 12, not started, after fkline | |
| TASK-75130 | Proposed | Proposed | lane-lab, next | plan item 13, not started, after fkline | |
| TASK-75131 | Proposed | Proposed | lane-bot, next | plan item 14 Pause through the game menu probe, not started | |
| TASK-75132 | Proposed | Proposed | lane-ship, later | audit merged e8abbfb4ee (boxes 3, 4); box 2 carried by TASK-75166 and TASK-75167, box 1 waits for dxwirelive: deps set to those three | |
| TASK-75133 | Proposed | Proposed | lane-lab, next | plan item 20, after fkline | |
| TASK-75134 | Proposed | Proposed | lane-lab, next | plan item 21, after fkverbfiles | |
| TASK-75135 | Proposed | Proposed | lane-api, next | plan item 22, low value until fkdevctlopt; not started | |
| TASK-75136 | Proposed | Proposed | lane-lab, next | gate D4 lab cutover; deps TASK-75113 and TASK-75114 removed (Done); sr-p0-merge K5 drill (TASK-74969 Verify) still gates the cutover | is D4 ("flip when all green", dxreframe) recorded as decided? |
| TASK-75137 | Proposed | Proposed | lane-core, next | plan item 17a, after dxlabcut | |
| TASK-75138 | Proposed | Proposed | lane-lab, next | plan item 17b, after 17a (d2ddetfloor dep is Done) | |
| TASK-75139 | Proposed | Proposed | lane-lab, next | plan item 18, after dxlabcut | |
| TASK-75140 | Proposed | Proposed | lane-lab, next | plan item 19, after dxsetupfile | |
| TASK-75146 | Proposed | Proposed | lane-lab (added), next | plan doc not yet reworded (V: title still "follow the maintainer's plan"); lane label and scope note added | |
| TASK-75166 | Proposed | Proposed | lane-ship (was lane-ops), next | EnsureSocketDir still not called in cmd/didlebundle/main.go (V); owns are ship-lane paths | |
| TASK-75167 | Proposed | Proposed | lane-bot, next | d2bot still puts the socket in the temp dir (V: no d2bot-<uid>); queue after featsread (same file) | |
| TASK-75168 | Proposed | Proposed | lane-ship (was lane-ops), next | timescale:N still in the four container docs (V); topic is the container | |
| TASK-75142 | Proposed | Done | lane-bot | keytick merged be4e6336a9; box 2 met by stretch 2/3 delayed pairs (V) | |
| TASK-75143 | Proposed | Done | lane-core | chain merged 0031d458d6; cause = guard registration race (drvspike), fixed by guardreg; pinned runs agree in stretch 3/5 (V) | |
| TASK-75144 | Proposed | Done | lane-core | merged 7a635067a0; raw-journal compares pass every game end in stretch 3 (V) | |
| TASK-75155 | Proposed | Proposed | lane-bot, later (was next) | drvspike reported; T6 green to run end; remaining scope (questboard, invdesk, feats, pact) unexercised, lane_note says when to start (S) | |
| TASK-75156 | Proposed | Proposed | lane-api, later (was next) | follows ticksync1 | |
| TASK-75157 | Proposed | Done | lane-bot | merged 87170942fc, on main under stretch 3 and stretch 5; one-core pairs agree (V) | |
| TASK-75163 | Proposed | Done | lane-bot | merged 21ec69ea33; pinned runs identical to plain in stretch 3/5 (V) | |
| TASK-75174 | Proposed | Deferred | lane-bot, parked | already parked by lane-bot (SoloLeveling holds no trip for gold, owner rule 2026-12-08); status aligned to Deferred | |
| TASK-75181 | Proposed | Proposed | lane-bot, next | owner opened Paladin Act 2 on 2026-12-20; card only so far (V); fits the freeze rule (first class in Act 2, earned) | |
| TASK-75182 | Proposed | Proposed | lane-bot, next | read-only audit, not started (V); TASK-2231 now waits on it | |
| TASK-75184 | Proposed | Done | lane-lab | cause named and fixed (merge b11e9b6f29); main CI green on every run after it (V, gh run list) | |

## Totals

63 of 63 cards examined. Done 20 (of them obsolete 3: TASK-9504, TASK-74487, TASK-74979; duplicate 1: TASK-59910), Verify 3 (TASK-74969, TASK-75028, TASK-75052, each with a `live_check:` line), Deferred 2 (TASK-74539 third-class freeze, TASK-75174 SoloLeveling rule), kept Proposed 38 (lane label fixed on 4: TASK-75024, TASK-75146, TASK-75166, TASK-75168; dependencies on Done cards removed on 10; lane moved on 5). No card was In Progress, Queued or on a live agent branch.
