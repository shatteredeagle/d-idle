# E1: structure and churn (architecture review evidence pack)

Reader E1. Read-only. Repo: ~/code/d2lod-wt/coordinator detached at origin/main (dd520187b5 for the line counts; origin/main moved to 68690bd7bf during the run, only history growth numbers use it). Tags: V = checked (command or file:line in this run), S = read in a doc, U = not checked / heuristic. Go counts are from `go list` on linux (build-tag-excluded files not counted). Scratch outputs in /tmp/e1/. Repo history in this clone starts 2026-10-30, so "last 60 days" = the whole history (V: `git log --reverse`).

## 1. Package inventory (V)

Totals: 154 internal/ packages + 80 cmd/ main packages (go list). Non-test Go 390,030 lines, test Go 297,876 lines (test:prod 0.76). 4,193 tracked .go files; 24,142 commits on origin/main.

Top 30 by non-test lines (files / prod lines / test files / test lines / internal imports):

| pkg | files | prod | test files | test lines | imports |
|---|---|---|---|---|---|
| internal/bot | 130 | 30468 | 270 | 34562 | 45 |
| internal/watch | 122 | 29822 | 213 | 31771 | 48 |
| cmd/d2bot | 114 | 21178 | 142 | 17539 | 101 |
| internal/combat | 86 | 17869 | 153 | 20106 | 21 |
| internal/town | 40 | 11504 | 111 | 10102 | 26 |
| internal/nav | 34 | 9899 | 87 | 12117 | 5 |
| internal/questboard | 32 | 9533 | 44 | 8044 | 7 |
| cmd/d2drill | 31 | 8983 | 9 | 477 | 28 |
| cmd/d2scenario | 34 | 8724 | 38 | 4972 | 20 |
| cmd/didlebundle | 56 | 8089 | 46 | 7682 | 10 |
| internal/d2dctl | 33 | 7841 | 42 | 7339 | 1 |
| internal/vaultkeep | 18 | 7827 | 28 | 6599 | 9 |
| internal/scenario | 34 | 7587 | 38 | 5377 | 9 |
| internal/drill | 29 | 6361 | 14 | 1625 | 3 |
| internal/boss | 19 | 5282 | 36 | 5763 | 3 |
| internal/launch | 29 | 5147 | 20 | 2344 | 3 |
| internal/task | 27 | 5093 | 54 | 7232 | 10 |
| internal/invdesk | 14 | 4650 | 17 | 4186 | 4 |
| internal/leveler | 23 | 4632 | 46 | 5935 | 13 |
| internal/loot | 19 | 4595 | 29 | 4298 | 15 |
| cmd/d2soak | 16 | 4501 | 20 | 2767 | 6 |
| internal/data | 21 | 3961 | 15 | 2073 | 3 |
| internal/decide | 13 | 3643 | 21 | 3844 | 0 |
| internal/vault | 8 | 3274 | 10 | 2305 | 2 |
| internal/resource | 21 | 3263 | 25 | 2803 | 4 |
| internal/d2dsoakstat | 13 | 3150 | 11 | 1605 | 1 |
| cmd/navtemplate | 15 | 2893 | 1 | 288 | 2 |
| internal/lootrules | 17 | 2875 | 6 | 1420 | 0 |
| internal/didleupdate | 15 | 2861 | 14 | 2828 | 1 |
| internal/d2dsrc | 12 | 2794 | 17 | 2034 | 4 |

Full list: /tmp/e1/inv.txt (235 rows). Concentration (V, computed from the table): internal/bot + internal/watch + cmd/d2bot + internal/combat = 99,337 prod lines = 25% of all prod Go; the ten largest packages = about 165k lines (42%).

Growth of non-test lines (V, `git ls-tree` per date; origin/main): internal/bot 11,084 (11-01) -> 13,453 (11-10) -> 18,973 (11-20) -> 24,945 (12-01) -> 28,318 (12-10) -> 30,468 (12-20); internal/combat 8,973 -> 8,797 -> 9,543 -> 14,021 -> 16,410 -> 17,869; internal/watch 15,930 (11-10) -> 24,201 -> 27,930 -> 29,332 -> 31,356. internal/bot grew 2.75x in 50 days; 75 prod files at 11-20, 130 now.

## 2. Import graph (V: `go list -f '{{.Imports}}'`, internal edges only)

- No import cycles (Tarjan SCC over all 234 packages: none). Max chain depth 15 (cmd/d2fleet).
- cmd/ mains are composition roots. cmd/d2bot imports 101 internal packages (largest fan-out in the repo).
- Fan-in top 20 (all importers incl. cmd): internal/d2 64, internal/data 54, internal/env 39, internal/input 39, internal/mem 34, internal/d2dctl 33, internal/plandata 25, internal/goals 23, internal/d2map 21, internal/nav 19, internal/buildinfo 19, internal/combat 17, internal/launch 17, internal/cheat 15, internal/paths 14, internal/saves 13, internal/d2dsrc 13, internal/quest 12, internal/vault 11, internal/leveler 11.
- Fan-in counting only internal/ importers: d2 43, data 33, env 25, plandata 19, input 18, d2dctl 13, goals 12, mem 12, quest 9, vault 9, resource 9, leveler 8. "Almost everything imports" = internal/d2 (snapshot/game types), internal/data (game tables), internal/env (Tuning + knobs).
- Fan-out top (imports of internal packages): cmd/d2bot 101, internal/watch 48, internal/bot 45, cmd/d2drill 28, internal/town 26, internal/combat 21, cmd/d2scenario 20, cmd/bossrun 17, internal/loot 15, cmd/fiddyn 15, cmd/townlive 14, internal/d2denv 13, internal/leveler 13, cmd/d2fleet 13.
- internal/bot imports 45 packages incl. internal/watch (the dashboard/API server package, 29.8k lines), internal/api, internal/combat, internal/town, internal/task, internal/questboard, internal/boss, internal/nav, internal/leveler, internal/store. Importers of internal/bot: cmd/bossrun, cmd/d2bot, cmd/d2drill, cmd/fiddyn, internal/d2dcombat, internal/d2denv, internal/effcfg, internal/fleet.
- Layer violations vs the lane draft ALLOWED table (V, lanegraph.py at dd520187b5): 10 edges among internal/ packages: bot->api 3 (internal/bot imports internal/api, internal/watch; internal/invdesk imports internal/status), bot->lab 2 (internal/bot imports internal/splits, internal/stepgroup), ship->api 2, lab->ship 1, ship->bot 1 (internal/fleet imports internal/bot), api->ship 1 (internal/watch imports internal/selfupdate).
- Lane x lane production import edges (V, lanegraph.py): bot->bot 179, bot->core 140, api->bot 26, lab->bot 20, bot->api 3, bot->lab 2. The "bot" lane (per the draft manifest) holds 107 Go packages and 205k lines; core 60 pkgs 57k; api 31 pkgs 54k; lab 48 pkgs 58k; ship 37 pkgs 30k.
- God packages (V): internal/bot is a Runner (type at internal/bot/runner.go:122, 166 lines of struct) with 838 methods on `*Runner` spread over 111 files (V grep); 62 package-level `var` lines in the package. internal/watch (122 files) mixes HTTP views, vault API, return screen, funwire, policy sheet; it is imported by internal/bot, i.e. runtime depends on the web-view package (U whether the edge is only types).

## 3. Files over 1000 lines (V, non-test; 25 files)

internal/bot/goal.go 2503; internal/bot/loop.go 1775; internal/vault/store.go 1748; internal/bot/task.go 1683; internal/watch/vaultapi.go 1621; cmd/d2scenario/run.go 1576; internal/bot/questboard.go 1558; internal/bot/observe.go 1432; internal/questboard/desk.go 1354; internal/combat/fight.go 1333; internal/town/shop.go 1331; internal/combat/fighter.go 1328; internal/watch/returnscreen.go 1307; cmd/d2bot/mercwire.go 1297; internal/goals/manager.go 1276; internal/boss/run.go 1274; internal/invdesk/desk.go 1258; internal/nav/exit.go 1235; internal/watch/funwire.go 1198; internal/questboard/exec.go 1127; internal/town/chores.go 1126; internal/watch/policysheet.go 1112; internal/nav/walk.go 1085; cmd/d2scenario/bossarena.go 1032. (Counted 24 listed; internal/bot holds 5 of them, 6 with runner at 899 close behind.) Test files over 1000 lines: 4 (largest cmd/d2bot/mercwire_test.go 1392, internal/bot/runner_test.go 1241). internal/bot top files: goal 2503, loop 1775, task 1683, questboard 1558, observe 1432, runner 899, plan 771, invariants 726, routeguard 725, leveling 702, death 665.

## 4. Churn

Window: 2026-10-21..2026-12-20 (= entire history). Non-merge commits in window: 16,128 (V; almost all authored "Claude", 15 human).

Per package, commits touching its Go files (V): internal/bot 765, cmd/d2bot 590, internal/watch 568, internal/combat 322, internal/env 313, internal/town 217, internal/nav 187, cmd/d2scenario 155, internal/scenario 131, cmd/d2drill 125, internal/task 120, internal/questboard 112, internal/leveler 98, internal/plandata 89, cmd/didlebundle 88, internal/d2dctl 86, internal/drill 80, internal/loot 77, internal/resource 75, internal/vaultkeep 71, internal/boss 65.

Hottest files by commits touching them (V, incl. tests): internal/bot/goal.go 149, internal/bot/runner.go 122, cmd/d2bot/d2dbackend.go 106, internal/combat/fighter.go 98, internal/bot/loop.go 97, internal/watch/funwire.go 94, cmd/d2bot/ladder.go 93, internal/bot/task.go 80, internal/bot/observe.go 80, cmd/d2scenario/run.go 74, cmd/d2bot/live.go 73, internal/env/tuning_bot.go 70, internal/town/chores.go 68, internal/combat/fight.go 68, internal/bot/questboard.go 67, internal/bot/routeguard.go 65.

Co-change pairs (V, prod files, commits with 2..25 Go files; count): cmd/d2bot/d2dbackend.go + live.go 65; d2dbackend.go + ladder.go 52; internal/bot/loop.go + runner.go 42; goal.go + runner.go 40; cmd/d2bot/ladder.go + live.go 37; combat/fight.go + fighter.go 32; town/chores.go + town.go 29; bot/runner.go + env/tuning_bot.go 27; cmd/d2bot/ladder.go + watch/funwire.go 26; town/chores.go + shop.go 25; bot/observe.go + runner.go 25; bot/loop.go + observe.go 25; bot/runner.go + task.go 22; bot/routeguard.go + task/world.go 21; combat/fighter.go + env/tuning_combat.go 20; bot/goal.go + observe.go 20; bot/goal.go + resource.go 20. Pattern: goal/runner/loop/observe/task are one co-changing cluster inside internal/bot; the cmd/d2bot wiring trio (d2dbackend, live, ladder) changes together; a knob edit pairs with its reader (tuning_bot.go <-> runner.go, tuning_combat.go <-> fighter.go).

What a "bot fix" touches (V, 359 non-merge commits whose subject matches `fix`, Go files only): median 2 prod Go files, mean 2.2, median 1 package. Of the 62 fix commits touching internal/bot, files touched: observe.go 11, runner.go 10, goal.go 10, task.go 8, loop.go 6, resource.go 5, env/tuning_bot.go 5, invariants.go 5, shadow.go 4, diffready.go 4, task/act2.go 3, routeguard.go 3. Packages touched by those 62: internal/bot 104 file-touches, cmd/d2bot 17, combat 15, task 8, town 7, env 6, arbiter 6, nav 6. So a typical fix is small and local; the hot-file problem is frequency, not size per change.

Hot-file collision history (V):
- Merge commits in the window whose combined (-cc) diff on the file is non-empty, i.e. hand-resolved or main-merged-into-branch merges with changes: internal/bot/goal.go 25, runner.go 33, loop.go 25, combat/fighter.go 18, cmd/d2bot/d2dbackend.go 21, bot/task.go 10, bot/observe.go 5. (Heuristic for conflicts; U whether each was a textual conflict.) Example subjects: "Merge origin/main into agent/act2-duriel: keep wpHub and townHopForWaypoint", "Merge branch 'main' into knobh2; drop duplicate town.potionTripMinGold".
- First-parent merges touching goal.go: 132 of 3,933 first-parent merges in the window (3.4%); 170 non-merge commits touch goal.go.
- Backlog cards naming goal.go in `owns:`: 77 (runner.go 73, d2dbackend.go 71, ladder.go 67, funwire.go 63, loop.go 56).
- Governance already reacting (S): AGENTS.md "Hot files have one integrator per day" (ui/lib/app.dart, panels/vault.dart, video_panel.dart, internal/bot/goal.go); commit c694de0786 "docs: how to avoid merge conflicts (verdict files, queue union rules)"; 28 commit subjects in the window mention "conflict".

Cards per package (V: `owns:` frontmatter of backlog/tasks, 3,327 cards: Done 2235, Verify 752, To Do 93, Proposed 158, Deferred 61, Dark 17, In Progress 10): docs 2365, tools 815, internal/bot 425, internal/watch 407, cmd/d2bot 403, data 388, backlog 260, internal/combat 224, internal/env 221, internal/plandata 147, internal/town 109, internal/scenario 108, ui 106, cmd/d2scenario 101, internal/nav 84, internal/task 83, internal/questboard 82, cmd/didlebundle 65, internal/leveler 61, internal/d2dctl 58, internal/boss 52, internal/loot 43, internal/resource 41. (Cards can own several packages.) Go files most often named in owns: bot/goal.go 77, bot/runner.go 73, d2dbackend.go 71, ladder.go 67, watch/funwire.go 63, bot/loop.go 56, combat/fighter.go 48, bot/task.go 47, bot/questboard.go 47, env/tuning_bot.go 44, bot/observe.go 42.

## 5. Code smells with counts (V unless marked)

- Functions over 150 lines (non-test, `^func` to `^}` heuristic): 65 of 13,871; over 100: 177; over 300: 7. Top 20: cmd/townlive/main.go:33 main 561; cmd/d2bot/d2dbackend.go:226 runD2D 451; cmd/didlebundle/main.go:161 run 382; internal/combat/fight.go:607 Fighter.engage 372; internal/scenario/setup.go:73 BuildSetup 343; internal/nav/walk.go:114 walk 339; cmd/d2bot/live.go:41 runLive 318; internal/nav/exit.go:102 exitToLegacy 298; internal/combat/fight.go:219 Fighter.fight 295; internal/vault/store.go:331 apply 288; internal/watch/commands.go:209 BuildCommands 282; internal/nav/transition.go:217 Cross 281; internal/setup/steps.go:123 NewSteps 266; cmd/d2soak/deathrule.go:316 AnalyzeDeaths 259; cmd/navtemplate/run.go:106 runCmd 256; cmd/d2drill/field_lab.go:193 lab.Fight 256; internal/env/tuning_bot.go:229 botKnobs 251; internal/town/chores.go:396 Town.Chores 248; internal/questboard/desk.go:381 Desk.build 248; cmd/d2scenario/run.go:361 execOne 244. internal/bot has only 3 functions over 150 (goal.go:657 advanceTrip 173, invariants.go:337 invMon.tick 161, goal.go:1125 target0 156) and 14 over 100; the bot's weight is breadth (838 Runner methods, 130 files), not giant functions. internal/combat has 2 over 150 (the 372 and 295 line engage/fight).
- Global state: 45 `func init()` (non-test); 1,166 package-level `var` lines; 399 of them are maps, slices, pointers, sync/atomic or make() (candidate mutable singletons; U how many are read-only tables); top dirs: cmd/d2bot 43, internal/watch 30, internal/combat 25, internal/bot 24, internal/town 13, internal/lootrules 13. internal/bot package-level sync state: loggedUnknownPlanClass sync.Map (plan.go:414), MercClaimOrder atomic.Bool (mercclaim.go:17), warnedGate sync.Map (plan_farmband.go:89), guardExitTable sync.Map keyed by *Runner (routeguard.go:446). 37 package-level function variables (test hooks/seams). 10 non-test `os.Setenv`.
- Knobs: `go run ./tools/knobdump` registers 575 tuning knobs in 18 groups: bot 123, combat 84, resource 82, town 71, loot 48, nav 34, merc 28, route 22, boss 19, campaign 19, quests 18, identify 8, respec 8, ladder 5, items 2, leveler 2, senses 1, invdesk 1. The knobdump "readers" column (a field-reference grep heuristic, U) shows 58 knobs with 0 readers (resource 11, identify 7, boss 6, loot 6, route 6, respec 6, bot 5, combat 4, campaign 3, merc 2, items 1; 7 nav read via accessor), and 233 with exactly 1 reader. 15 `retired_*` knob stubs exist in internal/env/. Config surface also includes ~186 distinct env var names read via os.Getenv/LookupEnv in 202 non-test files (V grep `os.Getenv|LookupEnv|D2BOT_`; some are tools). 73 files in data/darklaunch (S: each a default-0 knob row). docs/knobs.md states "No knob has a recorded live A/B test of its range" (S, written 2026-10-29, U if still true). Precedence layers: 7 (code default, handicap profile, mode overlay, app preset/config, saved tuning.json, post hooks, earned automations) (S docs/knobs.md).
- Knob-field reads per function (V regex `.Bot|Resource|Route|Quests|Campaign|Combat|Town|Nav|Loot|Boss|Merc|Leveler .Field`): internal/bot has 353 reads across 239 of 1,195 functions; max 12 in goal.go:519 choresDue (137 lines), 7 in task.go:341 taskEnv.World (128 lines) and routeguard.go:35 fillRouteTP (33 lines), 6 in goal.go:657 advanceTrip, 6 in goal.go:1791 sweepPass. goal.go has 61 knob field reads, task.go 31, loop.go 24, leveling.go 16, death.go 13, routeguard.go 12. Whole-repo field-reference counts: `.Bot.X` 414, `.Resource.X` 183, `.Town.X` 194, `.Combat.X` 148, `.Nav.X` 79, `.Quests.X` 92, `.Route.X` 66. internal/combat reads tuning through a local `f.tune()` struct (fighter.go:216) so the regex under-counts it (U; regex found 4 reads).
- Class/skill literals: skill ids as numeric literals in non-test code: 2 hits, both internal/d2/skills.go (the skill table), so ids are data (V). Sorceress skill NAMES as string literals in non-test Go: 16 lines in ~12 files (internal/data/levels.go, combat/rules.go, combat/necro.go, combat/castlog.go, combat/telekey.go, cmd/d2bot/telewire.go, bot/plan_gate.go, resource/sim.go, cmd/d2view/sim.go, cmd/d2drill/d22_lab.go) (V). Direct `d2.<Class>` constants in non-test code: 51 uses across the repo, 8 in internal/bot+combat; examples: bot/plan.go:115 MeleeTank (Paladin||Barbarian), bot/routeguard.go:39 ImbueUseful (Barbarian||Paladin||Assassin), routeguard.go:587 `case d2.Amazon`, combat/gearcheck.go:84 `p.Class == d2.Amazon`, combat/druid.go:94-95 isDruid/isAssassin. A broader grep "class ==" gave 146 hits but most are monster/item class fields (false positives). docs/research/build-flexibility-audit.md (S, 2026-11-01, 147 lines) lists 29 findings; rows 1,2,3,6,29 marked fixed 2026-11-01; whether rows 7-9 (Static Field opener/fallback, Frost Nova crowd cast in combat) are still open was not rechecked (U).

## 6. Lane split as a coupling datum (V)

lanegraph.py (head dd520187b5, draft manifest, window since 2026-10-21):
- Commits by number of code lanes touched (commons/board ignored): 0 lanes 9,839 (61%), 1 lane 5,303 (32%), 2 lanes 881 (5%), 3+ lanes 106 (<1%). Commits per lane: bot 2,505, ops 1,772, lab 1,159, api 1,064, ship 376, core 309, ui 217. Co-lane pairs: api+bot 305, lab+ops 228, bot+core 194, bot+lab 129, bot+ops 123.
- Merged branches (first-parent) in the window: 2,647 code branches; 1,729 one lane, 107 one lane plus core, 811 touch two or more lanes besides core (the draft rule would split them): api+bot 221, lab+ops 207, bot+lab 115, bot+ops 107, bot+lab+ops 27. Per-lane containment: ui 108/123, bot 758/1290 (59%), ops 404/813, lab 224/599 (37%), api 177/463 (38%), ship 135/237, core 30/235.

botsplit.py (worktree ~/code/d2lod-wt/lanesplit, branch agent/lanesplit head fc081125f7, 5 ahead / 14 behind origin/main; ADR 0045 proposes splitting lane bot into bot and hero; script run with --since 2026-11-20):
- Size: bot lane 2,046 files, 42 internal packages; hero lane 918 files, 37 packages.
- Import edges: bot->bot 61, bot->hero 27, hero->hero 58, hero->bot 12. The 12 hero->bot edges: combat->admit, combat->arbiter, combat->journal, combat->ladder, combat->nav, gear->plandata, hotkeymap->agency, loadoutwords->unlock, resource->plandata, town->ladder, town->leveler, town->plandata. 27 bot->hero edges mean the proposed "bot" side depends on hero more than the reverse (2:1).
- Merged branches since 2026-11-20: bot only 518 (60%), hero only 133 (15%), both 208 (24%). Cards (all statuses): bot only 679, hero only 205, both 308 (30% of lane-touching cards span both). Open lane-bot cards: move to hero 107, stay 249, mixed 121, other 57. So even the best-fit split leaves roughly a quarter of branches and cards crossing the line; the coupling is structural (shared Runner/goal.go cluster), consistent with the import data above.

## 7. Observations (max 10)

1. Size is concentrated: internal/bot, internal/watch, cmd/d2bot and internal/combat are 25% of 390k prod lines; internal/bot alone grew 2.75x in 50 days (11.1k -> 30.5k), combat 2x (V).
2. internal/bot is a breadth monolith: 838 methods on one `*Runner` (166-line struct) over 111 files and 62 package vars; only 3 functions exceed 150 lines. The mass is many small hooks, not a few huge functions (V).
3. A tight co-change cluster sits inside internal/bot (goal, runner, loop, observe, task, questboard, routeguard); goal.go is touched by 149 commits and named in 77 cards' owns, and 25 merge commits carry hand-resolved diffs on it (V). Hot-file integrator rule already exists in AGENTS.md (S).
4. A "bot fix" is small (median 2 prod files, 1 package) yet lands in the same 5 files (observe, runner, goal, task, loop) in about 70% of bot fix commits (V: 11+10+10+8+6 touches over 62 commits); frequency, not change size, drives collisions.
5. The tuning surface is 575 registered knobs in 18 groups (bot 123, combat 84, resource 82, town 71), plus 7 precedence layers and about 186 env var names; the knobdump heuristic shows 58 knobs with no field reader and 233 with a single reader; docs/knobs.md says no knob has a recorded live A/B (S). Whether knobs affect run quality was not assessed here.
6. internal/bot depends on internal/watch (the 30k-line web view/API package) and internal/api; the lane draft flags bot->api 3 and bot->lab 2 as layer violations (V). The runtime brain and the dashboard are not separated by package boundary.
7. The cmd/d2bot wiring trio (d2dbackend.go, live.go, ladder.go) co-changes 37 to 65 times and runD2D is 451 lines; cmd/d2bot imports 101 packages (V). The composition root holds substantial logic (21k prod lines).
8. Build flexibility: skill ids are data (only internal/d2/skills.go has numeric literals), but class constants appear in 51 places and Sorceress skill names as strings in about 12 files; the 2026-11-01 audit rows 7-9 (combat) were not rechecked (V/U).
9. Global mutable state is moderate: 45 init(), 399 map/slice/pointer/sync package vars, four sync.Map/atomic singletons in internal/bot including one keyed by *Runner (routeguard.go:446) (V).
10. The lane split datum (ADR 0045, bot vs hero) cuts 24% of merged branches and 30% of cards across the line and has 27 bot->hero vs 12 hero->bot import edges, so it reduces but does not remove cross-lane coupling; the lane draft puts 59% of bot-lane branches fully inside the lane (V).

Missing / not done: runtime behavior of knobs (how many are actually exercised in a run), whether package var maps are read-only tables, test run times, build times, internal/watch's real coupling to bot (types vs behavior), lines per function for tests.
