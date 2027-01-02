# deadcode and staticcheck on the bot: adopt or skip (card deadcodeexp)

Date 2027-01-01. Probe, offline, on the worker host. Tags: V = measured by me in this run, S = secondary (doc or tool help), U = unverified.

## Verdict

Adopt `deadcode` as an advisory CI report (not a gate yet). Adopt `staticcheck` for U1000 plus SA checks, also advisory first. Both ran in seconds, need no go.mod change, and are permissively licensed. deadcode finds 9 of the 25 VETTED-DEAD candidates (7 fully, 2 partly) and staticcheck 0; neither marked a LIVE candidate dead for a wrong reason. What neither can see (fields, branches, data rows, knobs, struct members) is 16 of the 25, so the manual three-lens vet stays necessary for those.

## Setup (V)

- No go.mod or go.sum change: `git status` was empty before and after every run. Tools were installed with `go install` of a pinned package version into a scratch GOBIN. GOPATH, GOMODCACHE and GOCACHE all pointed at a scratch directory, so the shared Go cache was never touched. GOTOOLCHAIN=local, GOSUMDB default (sum.golang.org), GONOSUMDB unset, no `go clean`.
- Pins, both at least two weeks old (V: `go list -m -versions -json`): `golang.org/x/tools/cmd/deadcode, pinned v0.54.0` (tag 2026-12-09) and `honnef.co/go/tools/cmd/staticcheck, pinned v0.8.2` (tag 2026-10-12). Go 1.27.3 built both (staticcheck v0.8.2 accepts it).
- Build tags: the bot has only OS tags (`sys_linux.go` / `sys_other.go` in cmd/d2bot, plus `_unix`/`_windows` files elsewhere). The bot runs on Linux, so the default linux/amd64 is the right target. Windows-only files are invisible to both tools (a helper used only from a `_windows.go` file would read as dead; none was flagged for that reason).
- The 25 VETTED-DEAD items of the audit already partly merged (the dtdead-m* cards deleted MercDied, MercAliveGate, auraplan.go and more on 2027-01-01 evening). For an honest comparison the tools were run on the commit the audit describes (detached worktree at the last main commit before the audit file, removed afterwards), and again on current main for the numbers in the cost table.

## Vetting of the tools (V unless stated)

| Module | Version | Licence (read from LICENSE in the module cache) | Maintainer | h1 (sum.golang.org, checked by go install; `go mod verify`: all modules verified) |
|---|---|---|---|---|
| golang.org/x/tools | v0.54.0 | BSD-3-Clause | the Go team | h1:tT+OZzQ57B3lzu8qJEP7Wuw9EENlPGHJp/r5wQk2JYY= |
| honnef.co/go/tools | v0.8.2 | MIT | Dominik Honnef (single maintainer, long-running, widely used; S) | h1:+jPbCzuYxYrcoOvCecYUFDj+XJQRmzIhJmlbpps21Zk= |

Linked-in dependencies, all permissive: x/mod v0.44.0 (h1:hg0fDBZ88WVX4qybWUskhnZCKlW/QT+FsC6RL0a8DhQ=), x/sync v0.25.0 (h1:dJnifr0nMV8/SBnBvdo4eSGGnrc3O4FFx6IqvtLcmRs=), x/telemetry v20261209 (h1:XplrEqtxVjqv0/q3JqrSiNv3cZ2rnrDKYxmn4aVW0oM=) for deadcode (BSD-3-Clause each); x/tools v0.51.0, x/exp/typeparams (BSD-3-Clause) and BurntSushi/toml (MIT) for staticcheck. No non-permissive licence. x/telemetry is linked into deadcode; it only writes local counters unless telemetry is switched on (S), so set `GOTELEMETRY=off` in the CI script.

## Cost (V, nice 19, host load about 7 to 11, /proc/loadavg read before each run)

| Run | Wall | Peak RSS | Output |
|---|---|---|---|
| go install deadcode / staticcheck (cold, with downloads) | 7 s / 4 s | 0.3 GB | module cache plus tool builds about 0.35 GB |
| `deadcode ./cmd/d2bot` | 2.2 s | 1.4 GB | 1142 lines at the audit commit, 1139 now |
| `deadcode -test ./cmd/d2bot` | 2.2 s | 1.5 GB | 970 lines |
| `deadcode ./cmd/...` (all 79 mains) | 2.2 s | 1.6 GB | 646 lines |
| `deadcode -test ./...` | 5.2 s | 3.8 GB | 103 lines |
| `staticcheck ./internal/bot ./internal/combat ./internal/town`, cold cache | 11 to 12.5 s | 0.8 GB | 55 lines |
| same, warm cache | 0.2 s | 0.06 GB | same |

Scratch disk after every run: about 0.95 GB, almost all of it the Go build cache of the type-checked repo (the full `-test ./...` run added most of it). Neither tool compiles the code, so a CI job that already has a warm cache pays seconds. Several runs at once are not needed.

Caveat found: `deadcode -test` adds only the tests of the packages named on the command line. `-test ./cmd/d2bot` therefore changes little (1139 to 970); to count a test as a use, name the packages with `./...`.

## deadcode against the audit (V, at the audit commit)

deadcode reports unreachable functions and methods only, by rapid type analysis from the roots. Fields, constants, types, branches, JSON rows and knobs are invisible to it. Counts use `deadcode ./cmd/d2bot` (tests not roots), which is the same question the audit asked: dead in production, maybe alive in tests.

- VETTED-DEAD found: 9 of 25. Fully: M3-10 DrinkReads, M4-1 MercDied, M4-2 MercAliveGate, M4-3 auraplan.go (DefaultAuraPlan, AuraPlan, PlanStep.String, AuraPlanData.hire), M5-5 PlanBuys wrapper, M5-6 ChooseGear wrapper, M7-1 unlocks.go (LoadUnlocks, WrapRule, FreeChoices, ChooseFree, Plan, and the rest of the file). Partly: M4-16 (MercTypeLabel flagged, the Pick and RowPicker members are fields), M4-18 (FakeAct2Env.HireMerc and the Act2Runner methods flagged, the step-table entry KHire is data).
- Missed: 16 of 25. By kind: fields and struct members (M4-4 HaveTP, M4-5 Knobs.Auto, M4-6 seen, M4-7 BowOrJavelin, M5-1 GearTier, M7-2 ActiveTable, M7-7 LadderOnly), branches inside live functions (M1-1, M4-8), data rows and structs (M1-3, M2-1, M1-4 and M3-5 for the same SafetyModes item), comment-only (M6-15), and two real functions that RTA keeps reachable: M4-11 HireStep (reachable through an interface or function-valued field that only tests assign) and M7-3 Store.ClearBuild (the type is converted to an interface that lists it, so every method counts). That is the known blind spot: deadcode is conservative about interface methods.
- LIVE candidates marked dead: 0 wrong. Two LIVE items contain functions deadcode flags (a token match of the 112 non-dead items against the 1142 names found only these): M5-2 SecondWeaponFor (a parked dark-launch row, so the audit kept it as an owner decision), M5-3 resource.PlanBuys, PricesAt, DefaultPrices (the audit itself says test-and-sim-only). Every flag agrees with "dead in the bot binary"; the audit called them LIVE for data, contract or owner reasons, which a call graph cannot see. So the tool's false positives are the reverse of the worry: it does not see data-driven uses, so a function called only through JSON or reflection would be flagged (none found among the spot checks), and it does not see owner or contract reasons to keep code.
- Anything new and plausible: yes. 1139 functions are flagged from `./cmd/d2bot` alone, but most are whole library packages that other binaries use (internal/scenario 258, internal/launch 82, internal/journal 59), so the raw list is not usable. The useful list is `deadcode -test ./...`: 103 functions dead from every main and every test. Spot check of 10 candidates by `git grep` for non-comment uses, at the audit commit: stopAtVirtual, lootRulesAPI, ElSideHit, LeaveWithMercDown, HireCost, FillScore, isMercClass, castBlockedBool, SkillCap and TableViolations (SkillCap is used only by TableViolations) are all comment-only or self-referencing. Verdict: 10 of 10 plausible dead, none of them in the audit's 150. Some (HireCost, FillScore) are documented as "for the day a source exists", so owner intent still applies. Method names such as Clock.Now or Server.Listen in the 103 cannot be checked by name grep and are where to expect noise (an implementation of an interface that nothing calls).

## staticcheck (V)

Command: `staticcheck ./internal/bot ./internal/combat ./internal/town`. Default set on the audit commit: 55 findings: 25 U1000, 20 SA4006, 6 SA4000, 2 ST1005, 2 S1016 (style, ignored). With `-checks 'SA*,U1000'`: 25 U1000 + 20 SA4006 + 6 SA4000 + 1 SA9003 (52).

- U1000 (unused, unexported): 25 with tests, 40 with `-tests=false` (the 15 extra are unexported code used only by tests, a direct "dead in production" list). Examples: castBlockedBool, anyElite, anyDanger, inFiringSpot, Runner.markProgress, Runner.tripDue, Runner.bossTripHeld, bestFarm, worthFloor, routeOrder, solveShadow, and unused struct fields (stuckAt, corpseTry, lastPoints, lastRep, stayStart, lastDisarm). It sees fields and constants, which deadcode cannot, but only unexported names: exported dead functions (MercDied and the like) are not reported. VETTED-DEAD found: 0 of 25 (each item is either exported or an in-use-by-write field). Its new finds are real and cheap: 25 in three packages.
- SA4006 (value never used, the ineffassign class): 20, 18 in tests. Two in production: internal/combat/necro.go:289 (`p = snap.Player`, result unused) and internal/town/shop.go:1397 (`gain` closure that only returns 0; a stub). Both look real and minor.
- SA4000 (identical operands): 6, all in tests, all calls with side effects (`parkStep(x) || parkStep(x)`), so false positives here.
- SA9003 (empty branch): 1, internal/bot/plan_test.go:141.
- Not run for this card: the rest of internal/. Expect linear scaling; the three packages are the largest of the bot.

## Recommendation

Adopt both as advisory, in this order.

1. `deadcode` report, `tools/ci/` script (step 2, not written in this card):
   `GOTELEMETRY=off GOTOOLCHAIN=local go run golang.org/x/tools/cmd/deadcode, pinned v0.54.0 -test ./... | sort > /tmp/deadcode.now`, then `comm -13` against an allow-list file, failing only on lines not in it. Use `-test ./...` (103 lines today), not `./cmd/d2bot` (1139, mostly shared libraries).
2. staticcheck: `go run honnef.co/go/tools/cmd/staticcheck, pinned v0.8.2 -checks 'SA*,U1000' ./internal/... ./cmd/...` (add `-tests=false` for the production-only view). Whole-repo cost not measured (U); three packages took 12 s cold.
3. Expected cost: under 30 s and under 4 GB on the worker host, a minute with downloads on a cold runner; nothing is added to the repo's module files because `go run` of a pinned version does not read them (the pin lives in the script and in the new row of docs/process/dependencies.md, step 2).
4. False positives: keep `tools/ci/deadcode-allow.txt` with one `path: func` line per accepted finding (no line numbers, so edits do not invalidate it), each with a reason (interface implementation, dark-launch, documented "for a later source"). The script fails on any new line and on a stale allow entry. Fields, branches and data rows stay with the manual vet; the tool replaces only the function-level part (9 of 25 candidates) and gives new finds (103 plus 25 U1000).
5. Do not make either a merge gate before the first allow-list is reviewed; the run-to-run output is stable (same counts at two commits a few hours apart: 55 / 42 / 52 lines both times).

Not done here: the tools/ci script, the dependencies.md rows, any deletion.
