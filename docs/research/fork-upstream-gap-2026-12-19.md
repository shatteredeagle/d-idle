# Fork against upstream main: the gap of both lab lines, 2026-12-19

> status: current, 2026-12-19 (card forkgap, TASK-75170). Refreshes [priorart/fork-patch-direction-map.md](priorart/fork-patch-direction-map.md) (2026-12-17); that doc's patch classes A/B/C still stand and are not repeated. Docs only. Read-only on the private d2d fork on the lab worker host. The one write there: `git fetch upstream --no-tags` (the remote existed; it moved only `refs/remotes/upstream/*`; no local branch, tag, worktree, commit or push). Everything else is `git rev-list`, `git merge-base`, `git diff --shortstat`, `git grep` and `git merge-tree --write-tree` (writes objects, no refs). No build, no game. Tags: **V** = read or run this session (command said); **I** = inferred (reason said); **U** = not checked.

## 0. Answers in short

- Upstream main is `d33115827` (2026-12-19), V run (`git log -1 upstream/main` after the fetch).
- **There are two lines and they are very different distances from main.** The deployed lab line (`didle/line-20261209`, tip `e882f88bd`, 2026-12-09) is **3,008 commits behind**, with 5 conflict files. The scenario-runner line (tip `b7887427d`, 2026-12-19) is only **618 behind**, with **1 conflict file, 1 hunk**. The reason (V run, `git merge-base --is-ancestor`): the scenario-runner line already contains the deployed line and already merged upstream main of 2026-12-17 (`d4533c915`) into it, so its merge base moved from 4fae3e750 to d4533c915. Merging main into the scenario-runner line is a small job; merging into the deployed line is the big one and is not needed if the lab moves to the scenario-runner line.
- The Tyrael door pick (`29e0d5786`) is on the deployed line's Tyrael branch only. It is **not** in the scenario-runner line (V run, `is-ancestor` false). Main already has its own start of that door (section 2).
- Upstream main still has **no scenario runner, no lockstep clock and no devctl CMake option** (V, grep, section 3). So none of our A-class patches has an upstream twin to collapse into yet.
- A merge changes the engine. Every measured result so far (T1 to T7, T6 stretch, the Tyrael drill, all drill and soak evidence) was taken on a pre-merge build and is **void for the merged build until it is rerun** (section 6).

## 1. The numbers (criterion 1)

All V run in the fork checkout on the lab worker host, against `upstream/main` = `d33115827`. "Ours" = non-merge commits reachable from the tip and not from upstream main (`git rev-list --count --no-merges upstream/main..<tip>`). Files and lines = `git diff --shortstat <merge-base> <tip>` (our side of the merge only).

| Line | Tip, date | Merge base with upstream main, date | Behind main | Ours (non-merge) | Files, lines vs base |
|---|---|---|---|---|---|
| Deployed lab line `didle/line-20261209` (the lab's default binary link `d2d.current` names `line20261209-e882f88b`, V read `ls -l` of the fork bin folder) | `e882f88bd`, 2026-12-09 | `4fae3e750`, 2026-12-08 | **3,008** | 172 (186 with merges) | 132 files, +10,425 / -191 |
| Tyrael door build `didle/tyraeldoor-on-line20261209` (line plus one pick, not the default) | `29e0d5786`, 2026-12-13 | `4fae3e750`, 2026-12-08 | 3,008 | 173 | 134 files, +10,437 / -192 |
| `scenario-runner` (P5 build, the one T1 to T7 and the T6 reruns used) | `02536a4e3`, 2026-12-17 | `d4533c915`, 2026-12-17 | **618** | 199 | 165 files, +14,695 / -188 |
| `sr-sessiontick` (session-tick fix, `63100bb9e`) | `63100bb9e`, 2026-12-19 | `d4533c915` | 618 | 201 | 166 files, +14,846 / -188 |
| `sr-r3-levels` (R3 tooling, `b7887427d`; the scenario-runner tip today) | `b7887427d`, 2026-12-19 | `d4533c915`, 2026-12-17 | **618** | **206** | 167 files, +14,813 / -188 |

Notes (V run unless said):
- The scenario-runner line is a chain (V run, `rev-list --count`): `scenario-runner` (`02536a4e3`), then 2 commits (the P5 `--twice` tool `5051ddd36` and the session-tick fix `63100bb9e`) to `sr-sessiontick`, then 6 commits more (R3 tooling) to `sr-r3-levels`.
- The deployed line is an ancestor of `sr-r3-levels` (`git merge-base sr-r3-levels didle/line-20261209` = `e882f88bd`). The 206 ours = the deployed line's 172 plus about 34 scenario-runner commits (206 - 172; I, the Tyrael pick is the 173rd and is not on this line).
- The old map said 173 ours and 2,390 behind at 2026-12-17; 618 more upstream commits landed on the deployed line's base in two days (3,008 - 2,390 = 618, the same 618 that the scenario-runner line is behind: V run, the two counts agree).
- Overlap of files (V run, `git diff --name-only` both sides): deployed line touches 134 files, upstream changed 2,194 files since the base, **39 files overlap**; scenario-runner line touches 167, upstream changed 534 since d4533c915, **23 overlap**. The overlap is the set git has to merge textually (all auto-merged but the conflicts below).

## 2. Trial merges (criterion 2)

Method (V run): `git merge-tree --write-tree --name-only <tip> upstream/main`, then the conflicted blobs of the resulting tree read for their hunks. Exit 1 (conflicts) for every line. The result of a clean textual merge is not a build: **nothing was compiled or tested** (U whether any merged tree builds).

### 2.1 Deployed line (and its Tyrael build): 5 files, 8 hunks (Tyrael build: 6 files, 9 hunks)

The plain line `didle/line-20261209` conflicts in the same files except `act2.cpp`. Same set as the 2026-12-17 map, same counts (the 618 new upstream commits changed none of it: V run, same file and hunk counts as the map's section 5).

| File (hunks) | Our patch | Upstream change it collides with |
|---|---|---|
| `components/game/fight/strike.cpp` (2) | **A2 combat journal**: `journal.note(...)` calls for block, miss, hit in `Fight::strike` | Upstream's attack-event path: `raise_attack_event()`, `block_anim`, and `KillRecord` passed to `killed(...)` (a pet's kill raises event 9). Both sides rewrote the same three lines of the blow outcome |
| `apps/d2d/devctl/debug_level.cpp` (3) | `debug rooms up` verb (C1); `warps` verb with the click-point column (C2) | `rivers` verb added at the same spot (adjacent adds, hunk 1); main's `warps` verb comment and `warp_has_click_box` / `warp_click_spot` (hunks 2 and 3, the click-point maths we carry) |
| `components/game/world.hpp` (1) | `warp_click_point(const LevelWarp&)` declaration (C2) | Upstream's `warp_click_spot` and `warp_has_click_box` in the same place; resolve by taking main's two functions and calling them from our verb |
| `components/game/world/quests/act2.cpp` (1; Tyrael build only) | **B4 Tyrael door**: mode 1 then event 1 to mode 2, footprint out (`FUN_0059d050` tail) | Main starts the same door opening (`set_door_mode(..., 1, now_ms)` at 0x59d15c) with a tidier `find`. Whether main's door reaches mode 2 and clears the footprint is still U; one Tyrael drill answers it |
| `.github/workflows/ci.yml` (1) | fork CI and release picks (C10) | upstream changed its workflow |
| `docs/control_channel.md` (1) | verb docs of the fork | upstream's own edit of the same page |

### 2.2 Scenario-runner line (`scenario-runner`, `sr-sessiontick`, `sr-r3-levels`): 1 file, 1 hunk

Same result for all three tips (V run, each `merge-tree`): only `apps/d2d/devctl/debug_level.cpp`, one hunk. Our `debug rooms up` verb (C1) sits directly above upstream's new `rivers` verb; both added at one place, so the fix is keeping both blocks (V read of the hunk: ours ends with `add("rivers", ...` and upstream's side is the `rivers` header comment). No conflict in `strike.cpp`, `world.hpp`, `ci.yml` or `control_channel.md`, because the 2026-12-17 merge (`d4533c915`) already resolved them in the line (I, from the merge commits being in the line; the merged files are the same ones). `main.cpp` (the lockstep and scenario hooks, +126/-8 against d4533c915) auto-merges clean (V run), which says nothing about whether the hooks still sit at the right place in the loop (U).

### 2.3 What upstream main has of the maintainer's machinery today (V, `git grep` and `git ls-tree` on `upstream/main`)

| Item | Result |
|---|---|
| Scenario runner | **Absent.** No file, class or target named scenario (`git grep -il scenario_runner|ScenarioRunner|struct Scenario|class Scenario` on apps, components, tests, docs: empty; the only tree names that match `scenario|lockstep|devctl` are the devctl files). It is still a design section only |
| Lockstep | **Absent** (`git grep -c -i lockstep` on apps and components: no hit). Our `apps/d2d/lockstep.cpp/.hpp` (A1) is ours alone |
| devctl CMake option | **Absent**: no `option(...DEVCTL...)` or `...SCENARIO...` in any CMake file; devctl stays a runtime flag, `components/devctl` is built always |
| Game clock | Present since 2026-12-09 (`rules::GameClock`, `components/rules/world/game_clock.hpp`, `tests/test_game_clock.cpp`, `docs/design/determinism.md`, `tests/game/test_world_determinism.cpp`; commits `3a1657ac4`, `ff4b28123`, `762219f65`). Wall reads still there: 27 `SDL_GetTicks` or `steady_clock::now` in apps and components, 13 in `apps/d2d/main.cpp` (unchanged since the 2026-12-17 map). New since then: lan host-tick time and missile clock offsets (2026-12-18, `97af32023`, `9695537b0`, `d3d02a9c6`) in the netgame code |
| Design docs | no change to `docs/design` since 2026-12-17 (V run `git log --since=2026-12-17 -- docs/design`: empty) |

So the A patches are in the same place as on 2026-12-17: A1 (lockstep) has no upstream home; A2 (combat journal) now collides in code (above); A3 (verbs) conflicts nowhere.

## 3. Ranked work (criterion 3)

Costs are mine (I), per person-hours of one agent or one lab operator, build time included where it is the long pole. The fork's full build on the NAS builder is a 45-minute timeout class job (V read `build-fork.sh`); the targeted test targets of the P5 proof were 245 to 448 s each (V read `sr-p5-proof.md`).

### 3.1 Cheap (own files, flags, or a hunk that keeps both sides)

| Item | Why | Hours |
|---|---|---|
| `debug_level.cpp` hunk 1 (`rooms up` next to `rivers`) | keep both blocks | 0.1 |
| `docs/control_channel.md`, `ci.yml` | text, take both | 0.3 |
| Everything auto-merged but in our own files (C1 `debug_lab.cpp`, C3 framefeed, C4 overlay, C5 to C8, scenario runner `components/scenario/*`, `apps/d2d/scenario_*`) | new files, no collision; U that they still compile against main's signatures (the 2026-12-17 merge took one round of call-site fixes per the map, section 4) | 1 to 2 for the build and first fixes |
| B-class patches (B1 itemgen 14 commits, B2 save writer) | already on main under other hashes; dropped by the merge, not rebased (map section 3) | included in the merge |

### 3.2 Risky (shared engine files)

| Item | Collision | Hours |
|---|---|---|
| **A2 combat journal in `strike.cpp`** (deployed line only) | two hunks against upstream's `raise_attack_event` and `KillRecord`; the journal notes must go where upstream raises its events, and the three journal verbs (`combatlog`, `skillstate`, `debug minions`) feed the bot's fight reads | 2 to 4 |
| **`world.hpp` / `debug_level.cpp` warp click point** (deployed line only) | take main's `warp_click_spot` and `warp_has_click_box`, re-point our `warps` verb column; the bot's navigation reads the click column | 1 to 2 |
| **Tyrael door (B4)** | pick vs main's own door start; needs one lab drill (recipe in `docs/probes/act2-tyrael-linux-2026-12-13.md`) | 0.5 to 1 plus the drill |
| **`main.cpp` hooks of A1 lockstep** (both lines) | auto-merges clean but 13 call sites sit around a loop that upstream's clock work touched (`GameClock`, 2026-12-09, and lan clock work 2026-12-18); a textual merge cannot say whether the step still gates the same frames | 2 to 4 for review and the T6 rerun; this is the real risk in the scenario-runner line (I) |
| Compile fixes after the merge (618 upstream commits, 2,194 files changed for the deployed line, 534 for the other) | signature and rename drift in files we use but do not conflict in | 1 to 3 (scenario-runner line); 4 to 8 (deployed line, 5x more upstream change) (I, from the one-round-per-upstream-round experience in the map) |

### 3.3 Recommended order

1. **Merge upstream main into `sr-r3-levels` first** (not a replay; the line is already a merge of main, so it is the same method as last time). One trivial hunk. Then build the whole fork and run the fork's own tests. This line is the one the proof was built on and is where every future fix is going, so its drift is the cost to keep low; at 618 commits it is about 3 days of drift. **Merge-and-build: 2 to 4 hours.**
2. **Rerun the proof that depends on the engine** (section 4) on that merged build before anything is declared green again.
3. **Do not merge into the deployed line.** Move the lab's default link to a build of the merged scenario-runner line once step 2 passes (the deployed line is an ancestor of it, so nothing is lost; the Tyrael pick is the one thing to carry: cherry-pick `29e0d5786` or take main's door after one drill). If the lab must stay on `didle/line-20261209` for some reason (U), the merge costs **8 to 14 hours** with A2 and the warp click verbs hand-ported, and it would still lack the scenario runner.
4. A cadence: merge main into the scenario-runner line every few days. The cost that grows is the call-site ports (map section 4, point 3); 618 commits with one trivial conflict shows the line is cheap to keep up if it is merged often.

## 4. Proof rerun after a merge (the merge invalidates earlier evidence)

A merge changes `World`, `Fight`, the clock and the devctl surface, so every number measured on the pre-merge binary (sha256s in `sr-p5-proof.md` and `sr-p5-t6-rerun2.md`) stops describing the shipped engine. Rerun, in this order (the shortest first; stop at the first red; the tiers are as defined in [../probes/sr-p5-proof.md](../probes/sr-p5-proof.md)):

| Tier | What | Time (I, from the runs' own log lines) |
|---|---|---|
| Build | fork build, `scenario-run`, `d2ddet`, the test targets `test_world_determinism`, `test_sr_p3_statehash`, `test_sr_p2_runner` | 0.5 to 1 h (the P5 test build took 448 s; a full builder build is longer) |
| T1 | `scenario-run --twice` (same scenario twice in one process, heap shifted, clock origin moved) | minutes |
| T2, T3 | five-process repeat and the first-difference localisation (ten files, `checkpoint_every` 1) | 0.5 h |
| T4 | repeat under load (`p5-load.sh`, 10 burners); the second day (`sr-p5-t4-day2.md`) is a calendar step, not hours | 0.5 h, plus one day for the second pass |
| T5 | tiers (world against session) | 0.3 h |
| T7 | perturbation builds (stack fill build 271 s, shifted heap); MemorySanitizer was never usable, so stays partial | 1 h |
| T6 | five same-seed full-bot runs, 12,000 virtual ticks (rerun 2: 5 runs, three at once) | 1 to 1.5 h |
| T6 stretch | 60,000 ticks, six runs, one d2d at a time (`sr-p5-t6-stretch3.md`) | 3 to 5 h |
| Drills | the Tyrael drill (B4), one navigation drill, one combat drill on the merged binary (the A2 journal and warp click verbs ride on them) | 1 to 2 h |

**Total**: merge and build 2 to 4 h (scenario-runner line), proof T1 to T7 about 4 to 6 h, T6 stretch about 3 to 5 h more, drills 1 to 2 h; **about 10 to 17 hours of lab time for the scenario-runner line, mostly waiting on runs, and the T6 stretch is the optional part**. For the deployed line add the 8 to 14 hours of section 3.3 point 3 before any of it. These are my estimates (I), not measured; the elapsed ticks of the previous reruns are the only anchor.

## 5. What this doc did not settle

- U: that either merged tree builds or passes the fork's tests (nothing was built).
- U: that the lockstep `main.cpp` hooks still gate the same frames after upstream's clock changes (only a T6 rerun says).
- U: whether main's Tyrael door reaches mode 2 and clears the footprint (one drill).
- U: whether the lab can leave `didle/line-20261209` (which bot or drill still names the old binary).
- Fork state: nothing changed except the remote-tracking refs of `upstream`; no throwaway worktree was made, so none to remove; the scratch scripts I put in the worker host's temp folder are deleted.
- No glossary term is missing; no ADR text is proposed.
