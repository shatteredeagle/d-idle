# PR candidate evidence pack: monster block gate (fid/monster-block-r4, re-authored from r3, rebased from r2)

> status: current, 2026-12-17, updated by card mbrun (TASK-74962): section 13 holds the V runs of the rebase r3; sections 1 to 12 are the first pack (card monsterblock, TASK-74942, docs only) and are kept as written, with the rows section 13 supersedes marked. Nothing pushed, posted or commented; no game, emulator or build was run for this pack, so every number below is copied from the file named in its row (tag S) and none is a V run of this card. What I did run: read-only `git` queries on the private fork checkout (V read; its `upstream/main` ref is 2026-12-11 `7d2e71db1`, not fetched today, so "current main" below means that ref). Sources: [decomp43-monster-block-trace.md](decomp43-monster-block-trace.md), [decomp43-monster-block-verify.md](decomp43-monster-block-verify.md), [decomp44-monster-block-r2.md](decomp44-monster-block-r2.md), body [../upstream/bodies/monster-block-body.md](../upstream/bodies/monster-block-body.md), inventory `docs/upstream/pack-inventory-2026-12-17.md` (branch agent/packinv).

PROOF: complete

Verdict 2026-12-17 (card gatepack, sections 14.4 and 15): `PROOF: complete` for the claim as scoped by its Limits. Every item of the pack's own list is closed: the differential (0 of 2,469, parent 228), the independent verifier (GO WITH FIXES, all applied, r4 re-authored with the tree unchanged), `pr_guard` 0 and 0 on the current upstream main, one claim, the whole-ctest baseline (the same 20 tests fail on clean main), L7 run (V run, the act index by hook: tag I), and "nothing else moved" by the scenario-runner gates (GO for the melee path at Normal, 14.4; GO for the bow path at Normal, 14.5; same-binary pairs identical in both). Left as disclosed Limits, not closed: Nightmare and Hell, the other NoShldBlock rows, thrown weapons, which of the two missile call sites the arrows used, a seed sweep, the session tier, other hosts (14.4, 14.5). Gate 8 of the standard (spacing, one open bundle) is the owner's check at push time: the count command is in section 15.

Update 2026-12-17 (section 14.3, V run): L7 is run: game.exe's real Act 2 branch (`FUN_00664860`, `0x664860..0x66490b`) gives the same block chance as the Act 1 run in all 2,469 cases and r4 equals it (0 differ), with the act index supplied by a hook (tag I for "the act index is the only act-dependent read on this path"). What is still open for `PROOF: complete`: the determinism hashes (lab card detmb, TASK-74979, section 14.1) and that I caveat.

Earlier update 2026-12-17 (section 14.2, V run): the whole ctest on clean main and on r3 fails the same 20 tests (host baseline); nothing is ours.

Update 2026-12-17 (section 14): the independent verifier (Opus, report [pr-monster-block-verifier-r3.md](pr-monster-block-verifier-r3.md)) says GO WITH FIXES on r3; the fixes F1 to F3 are done (branch `fid/monster-block-r4`, tip `87b31853b`, same tree as r3; body updated), F4 and F5 are wording. Still missing for `PROOF: complete`: the determinism hashes; L7 was run later (section 14.3). Section 14 has the table.

Earlier update 2026-12-17 (section 13, V run): the rebase onto upstream main `d4533c915` exists on the private remote as `fid/monster-block-r3` (tip `7d3516264`); claim 0 of 2,469, parent 228, control 0; gates 1 and 2 now hold on the current base except L6 and L7. Remaining for PROOF: complete: see the list at the end of section 13.

Reason as first written (gates of docs/process/upstream-pr-standard.md section 7 that fail): gate 1 and 2 hold on the OLD base only (r2 sits on upstream `c1b38311`, 2026-11-20; the numbers were never rerun on a current base); gate 4 (their tests green) has no result (the full ctest was "queued", never read); gate 5 (the verifier's mutants m1 to m19 ran on r1, not on r2, and not on a rebase); gate 2 also fails on U links L5 to L7 below. Detail in section 6.

## 1. The claim (one sentence)

A monster that is hit blocks, in game.exe, only through gate A (MonStats `NoShldBlock`) or a layer-7 shield look, with `ToBlock` capped at 75 (`FUN_00622720`, `FUN_006225f0`, `FUN_00664860`); d2d lets every MonStats2 `mBL` row block.

## 2. What exists

| | |
|---|---|
| Fork branch | `fid/monster-block-r2`, three commits `8b1c4cd2` (oracle), `fddcba54` (claim), `32e23986` (finish), on upstream `c1b38311` (2026-11-20); on the private remote (V read: remote branch list) |
| Distance to current main | 2,700 commits behind the 2026-12-11 ref (V read: `git rev-list --count`) |
| Moved under the claim (V read, `git grep` on that ref) | `Monster::target` left `components/game/ai.hpp` (now 426 lines, was 1,473) for `components/game/ai/units.hpp:511..517`; the line is still `type_info.can_block ? per_difficulty.to_block : 0`, i.e. **the parent rule is still there: the deviation is not fixed upstream**. `gear_res` is there. `NoShldBlock` is only a column name in `bin_columns.inc`; no `shield_code`, no `block_chance`. The look pick is `ai.cpp:3553..3563` (`rules::monster_look`, `monster.npc.comp[layer]`) |
| Upstream state of the claim | not posted; no merged PR with this claim (V read: no commit in `git log upstream/main` with "block" and a monster rule) |
| Oracle files | `tools/emu/monster_block.py`, `tests/game/test_monster_block.cpp`: not on upstream main (V read: `git ls-tree`) |

The rebase is no longer "one trivial conflict" (verify43 F1): the claim edits a function that has moved to another file, and `Monster::target` is built there from `type_info.can_block`. Re-applying means moving the `block_chance` call to `ai/units.hpp`, re-checking that `GameData::shield_code` (uses `item_pieces`, still at `gamedata.hpp:103`) and `MonType::no_shield_block` (load in `gamedata_load.cpp:277`) still fit. Estimated small, but it is a new commit set: I.

## 3. Proof summary (all S, copied from decomp44 section 2 and the body)

An emulator differential: game.exe's own `FUN_00622720`, called natively on every spawnable MonStats row x difficulty x shield-list entry (spawned with the real spawner `FUN_00555230`, the list entry written to monster data `+0xb`), against d2d's real `make_monster` and `Monster::target(...).block` for the same cases. The case space is the whole row space (under the contract's 100,000, so exhaustive is the route).

| Check | Cases | Differ | Source |
|---|---|---|---|
| parent (oracle commit alone) vs game.exe | 2,469 | **228** (195 d2d blocks, game.exe does not; 33 the reverse) | decomp44 s2 (V run, 2026-11-20) |
| claim vs game.exe | 2,469 | **0** | same |
| room control `MB_SPOT=5` | 2,469 | 0 | same; also verify43 s3 |
| all 659 item codes, shield test | 659 | 0 disagree (24 shields) | decomp44 s2, verify43 s3 |
| cap, Mephisto stat 20 = 0,1,74,75,76,90,200 | 7 | game.exe 0,1,74,75,75,75,75 | same |
| skipped, not spawnable (31 placeholder rows) | 93 | n/a | body Limits |

Mutants: on r1, 14 of 14 non-equivalent mutants of the trace's list (m1 to m13, m15) and 3 of 3 extra ones (m16, m17, m19) abort the pins; m14 and m18 are equivalent on the shipped tables (verify43 s4, V run on r1). The two cap mutants (m5, m6) are caught by the cap pins only. **Not rerun on r2** (decomp44 s2).

Statistics: none used (gate 3 passes by absence).

## 4. Commands a reviewer can paste (from the body; worker host with game data and the emulator environment)

```sh
python3 tools/pr_guard.py upstream/main HEAD
cd build && ninja test_monster_block && cd ../tools/emu && uv sync
set -o pipefail
uv run python monster_block.py gen > /tmp/c.tsv
uv run python monster_block.py game /tmp/c.tsv > /tmp/g.tsv
../../build/tests/test_monster_block --monster-block /tmp/c.tsv | grep -E '^[0-9]+ -?[0-9]+$' > /tmp/d.tsv
uv run python monster_block.py compare /tmp/c.tsv /tmp/g.tsv /tmp/d.tsv   # parent: differs, exit 1; claim: 0, exit 0
uv run python monster_block.py codes && uv run python monster_block.py cap
../../build/tests/test_monster_block
```

Expected on a correct rebase: claim compare 0 of 2,469 (the case count may change if the tables did; say so), the parent (oracle commit alone, rebased) 228, pins ok, rc 0.

## 5. Callers and what else the change touches (V read, verify43 s7; line numbers were r1's)

- Producer: only `Monster::target` produces `Target::block`. Readers: `player_blow`, `monster_blow`, and the Confuse / Attract path that turns a monster into a foe (`fight/tick.cpp`); in game.exe all ask `FUN_00622720` of the struck monster, so the claim applies uniformly (S/I: `FUN_0057dfb0` is the shared caller). Line numbers moved with the refactor: re-list on the rebase (U).
- Mercenaries: `fight/merc.cpp` computes block from gear, not through `Monster::target`: unchanged (merc.cpp:129 still does, V read on the ref).
- Player pets get no block in d2d at all (`pets.cpp`): unchanged; this is the separate deviation D6 of [decomp44-pet-block-trace.md](decomp44-pet-block-trace.md) (I, no PR).
- Monsters made outside `spawn_monsters` (minions, uniform pick over the list): the block follows that pick; whether game.exe's pick matches is decomp43 D3 (U).
- Unique and champion units, MonEquip shields: not in the oracle (see L6).

## 6. Chain links and gates

| # | Link | Tag | How to settle if not V run |
|---|---|---|---|
| L1 | `FUN_00622720` monster branch: gate A (`record+0xf & [0x6ce270]`), else `FUN_006225f0`, cap 75 | V read (decomp43, re-read by verify43) and V run (oracle calls the function natively, 2,469 cases) | none needed |
| L2 | `FUN_006225f0`: four-class jump table (243, 310, 333 open; 359 closed), then `FUN_00664860(unit,7,idx)`, torch list, item word `+0x11e` == 2 | V read (verify43 decoded the table) and V run | none needed |
| L3 | gate A = MonStats `NoShldBlock` column | D: all 734 rows agree with bit 26 (decomp44 body) | none needed |
| L4 | d2d side: `Monster::target(...).block` and the shield test | V run on r1/r2 base (0 of 2,469) | rerun on rebase (card 1) |
| L5 | the shield index in d2d (`npc.comp[7]` from `monster_look`) equals game.exe's per spawn | **U** (body Limits: "the existing population port's claim, not re-run"); the oracle sets the index on both sides, so it cannot show this | card 3; the claim stays correct for any index, but the player-visible block rate depends on it, so the PR must say so |
| L6 | MonEquip shields changing layer 7 in game.exe; unique/champion stat 20 | **U** (verify43 s7) | card 4 |
| L7 | Act 2 BaseId 0 rows use the table at `0x7489a8` | V read agrees with the MonStats2 list (D); **V run in section 14.3**: game.exe's Act 2 branch run natively (act index hooked), 0 differ of 2,469; I for "the act index is the only act-dependent read" |
| L8 | 31 placeholder rows | narrowed limit: they have no shield list and no `NoShldBlock` (D) | none |
| L9 | rebased code is the same rule | **U** until card 1 | card 1 |

Gates (standard s7): 1 differential: pass on the old base, not rerun: **fail until card 1**; 2 addresses: **fail** (L5, L6, L7, L9 are U; pr_guard 0/0 was run on r2's old base only); 3 statistics: pass (absent); 4 scope and tests: one claim, three commits pass; full ctest **not read** (decomp44 s4 "queued"): fail; callers listed above: pass; 5 verifier: report exists (verify43, Opus) but for r1; fixes applied in r2; mutants not rerun; no pass on the rebase: **fail**; 6 limits: written in the body: pass (needs the L5 to L7 lines refreshed); 7 their rules: body has `Agent: Claude Code` and three commits by the noreply identity (V read r2 commits, authors shown by `git log`): pass; 8 spacing: one fidelity slot; open #855 is a feature: pass.

## 7. Verifier verdict

Attached: [decomp43-monster-block-verify.md](decomp43-monster-block-verify.md), GO WITH FIXES (Opus, 2026-11-20, on r1). F1 (rebase), F2 (skip code), F3 (commit count), F4 (mutant paragraph), F5 (jump table wording), F7 (integer compare) applied in r2 (decomp44). F6 left optional. Absent: any verdict on a rebased tree; so the verdict does not cover what would be posted.

## 8. Residual risks and limits (for the body)

1. L5 to L7 above (the shield pick, MonEquip, Act 2 run).
2. The effect size is real but narrow: Fallen, skeleton, Corrupt Rogue without a shield stop blocking (9 to 49 percent by row at the old rule), Mephisto, the Unravelers, Andariel and Duriel start to (decomp44 body, "In play").
3. The pets question (D6) and the minion pick (D3) are outside the claim.
4. The new base may have changed the rest of the fight path (14 or more AI PRs landed since); card 1 covers it by the same compare, but the det state hashes ("nothing else moved") have not been run (U).

## 9. Recommendation

**No-go today; do not ask for a go.** The claim is still unmerged and still true on the ref I read, so it stays rank 1, but it is a rebase plus three small proofs away. Order: card 1 (rebase and rerun), card 5 (second verifier on the rebased tree, mutants rerun), then ask. The narrower claim ("gate A only", `NoShldBlock`) needs no L5 link at all: 45 of the 228 differ rows are gate A alone (mutant m2), and a PR for it could go first if the owner wants a smaller claim. That is I: the count is the m2 mutant's compare, not a separate before/after run.

## 10. Unrun commands (each needs the owner's own go; no agent pushes or posts; nothing here was run)

```sh
# after the rebase branch fid/monster-block-r3 exists and the cards pass
git -C <fork checkout> push <private remote> fid/monster-block-r3
git -C <fork checkout> push <upstream fork remote> fid/monster-block-r3
gh pr create --repo psi29a/d2decomped --head <user>:fid/monster-block-r3 --title "Monsters block only with NoShldBlock or a shield look (FUN_00622720)" --body-file docs/upstream/bodies/monster-block-body.md   # body refreshed for r3; contains "Agent: Claude Code"
```

## 11. Lab differential cards drafted (to the lab lane; none exists yet)

1. **monsterblock-rebase** (emu, worker host with game data). Scenario: apply the claim to current upstream main (`Monster::target` in `ai/units.hpp`), build `test_monster_block`, rerun `gen`, `game`, d2d output, `compare` for claim and parent. Expected: game side byte-identical to the stored `game.tsv` (game.exe did not change), claim 0 of N, parent 228 of N, room control 0, pins rc 0, `pr_guard` 0/0, full ctest line recorded. Evidence line: the compare outputs and the ctest `tests passed` line.
2. **monsterblock-act2** (emu). Scenario: bring an Act 2 level up in the emulator (the blocker named in decomp44 body Limits) and run `FUN_00622720` on a BaseId 0 row there. Expected game.exe: same chance as the MonStats2 layer-7 list says; d2d: the same on the rebase. Evidence line: rows run and 0 differ, or the reason the level cannot start (then L7 stays a limit).
3. **monsterblock-look** (emu, bigger): run `FUN_005739d0` (the look pick) against `rules::monster_look` for every row with a shield list over many seeds. Expected both sides: same layer-7 index per seed. Evidence line: cases and mismatches. Settles L5; if the existing population port already has such a differential, cite it instead (U: not searched for this pack).
4. **monsterblock-equip**: list which MonEquip rows (monequip table) carry a shield and whether game.exe changes `+0xb` when it equips them; read of the table (D) plus one emulator run of the equip step. Settles L6.
5. **monsterblock-verify2** (verifier, Opus, own harness): rerun mutants m1 to m19 on the rebased tree and check commit hygiene. Expected: 17 non-equivalent abort the pins, m14 and m18 equivalent.

## 12. Bot findings and matrix text (not changed)

- Bot: B1 `internal/data/monsters.go:71,179` loads `ToBlock` per difficulty and nothing reads it (V read: `grep -rn "\.ToBlock" internal cmd` outside tests finds only the load). So the bot never models a monster's block; the claim changes no bot behaviour, and a future model must apply the two gates (NoShldBlock, layer-7 shield look), not `ToBlock` alone (the table value is only the number when a gate opens). Described, not changed.
- Matrix row (proposed, for the combat matrix): `monster block | game.exe: NoShldBlock bit or layer-7 shield look, cap 75 (FUN_00622720) | d2d: any mBL row, deviation open (D, 228 of 2,469 differ), fix on fid/monster-block-r2, PROOF incomplete`.


## 13. Reruns on the rebase (card mbrun, 2026-12-17; V run unless marked)

Setup: the emulator environment on the worker host (game.exe 1.14d under the emulator, MPQ data), no live game. The fork branch `fid/monster-block-r3` is on the private remote only, five commits on upstream main `d4533c915` (2026-12-17): `572644d75` oracle, `dc42cab02` claim, `0d20df75c` finish, then two lint-only commits made after the first proof, no behaviour change: `db69a392c` (an unused counter dropped in `monster_block.py`, `#include <algorithm>` in the test) and `7d3516264` (`#include <ai/units.hpp>` in the test for `Monster`, a clang-tidy include-cleaner finding). The first proof ran on `0d20df75c`; sections 13.1, 13.3 and 13.4 were rerun on `db69a392c` and, for the compare, pins and ctest, again on the tip `7d3516264`, with the same results; `fid/monster-block-r2` is untouched. The rebase had two conflicts: `ai.hpp` (the file was split; the claim's `block_chance` and its call in `Monster::target` were applied by hand in `components/game/ai/units.hpp`) and the `tools/emu/README.md` table (rows merged). The parent compared below is the oracle commit alone on main (`572644d75`), built apart. Builds: Release, `test_monster_block` and the MPQ tool only.

### 13.1 The differential (replaces the S rows of section 3)

Commands, same on `0d20df75c`, `db69a392c` and `7d3516264` (in `tools/emu` of the branch, emulator environment loaded; the d2d side is `build/tests/test_monster_block`):

```sh
set -o pipefail
python monster_block.py gen > c.tsv                         # 2,469 cases
python monster_block.py game c.tsv > g.tsv                  # game.exe's FUN_00622720, 2,469 lines
build/tests/test_monster_block --monster-block c.tsv | grep -E '^[0-9]+ -?[0-9]+$' > d.tsv
python monster_block.py compare c.tsv g.tsv d.tsv
MB_SPOT=5 python monster_block.py game c.tsv > g5.tsv       # room control, then compare c.tsv g5.tsv d.tsv
python monster_block.py codes ; python monster_block.py cap ; build/tests/test_monster_block
```

| Check | Result (output line) | Tag |
|---|---|---|
| claim (r3 tip) vs game.exe | `compare: 2469 cases (93 rows the emulator cannot spawn skipped, 300 where game.exe lets the monster block), d2d differs from game.exe in 0` | V run |
| parent (oracle commit `572644d75` alone, on main) | 228 differ: 195 where d2d blocks and game.exe does not, 33 the reverse (same case count line) | V run |
| room control, `MB_SPOT=5` | same line, differs in 0 | V run |
| `codes` | `659 item codes, 24 shields in game.exe, 0 where the type column disagrees` | V run |
| `cap` (stat 20 = 0, 1, 74, 75, 76, 90, 200) | game.exe 0, 1, 74, 75, 75, 75, 75 | V run |
| pins (`test_monster_block`, no argument) | `ok`, rc 0 | V run |

The case count and the game side did not move since 2026-11-20 (2,469, 93 skipped, 300 blocking), so the tables did not change under it.

### 13.2 Mutants of the claim on r3 (own runner; V run on `0d20df75c`; not rerun after the lint commits, which do not touch the claim code)

One text change on a copy of the r3 tree, the test unit rebuilt (the NoShldBlock loader mutants rebuilt the loader unit), pins run, compare of the 2,469 cases. "Differ" is the compare's count; "pins" is the exit of `test_monster_block` with no argument (abort = caught).

| Mutant | Differ of 2,469 | Pins |
|---|---|---|
| m1 parent rule (`mBL` only) | 228 | abort |
| m2 gate A dropped | 45 | abort |
| m3 gate B dropped | 255 | abort |
| m4 no gate | 1,560 | abort |
| m5 cap removed | 0 | abort (cap pins only) |
| m6 cap 74 | 0 | abort (cap pins only) |
| m7 difficulty ignored | 30 | abort |
| m8 layer 6 for layer 7 | 255 | abort |
| m9 `mBL` ANDed in | 33 | abort |
| m10 shield by the `component` column | 24 | abort |
| m11 any item code is a shield | 24 | abort |
| m12 gate A read from the `boss` column | 49 | abort |
| m13 `shld` for `shie` | 304 | abort |
| m14 `NoShldBlock` read as any non-empty value | **1,560** | abort |
| m15 gate A only together with `mBL` (reconstruction) | 228 | abort |
| m16 the torch code as a shield (reconstruction) | 24 | abort |
| m17 gate B by four code names buc, sml, lrg, kit (my own version, not the old m17 text) | 0 | pass |
| m18 gate B also by `type2 == shie` (reconstruction) | not obtained here | my reconstruction segfaulted the pins (rc 139); the verifier's own text builds, passes and differs in 0: **equivalent on the shipped tables** (section 14) |
| m19 gate A read from `primeevil` (reconstruction) | 13 | abort |
| control: claim unchanged, rebuilt through the same runner | 0 | rc 0 |

Reading it:
- m1 to m13 follow the list of the first pack; **m15 to m19 are my reconstructions** of mutants the pack names without text, so only their numbers, not their identity with the verifier's, stand.
- **m14 is NOT equivalent here** (the first pack, from verify43, called it equivalent on the shipped tables): with the loader's `text()` it differs in 1,560 cases (the same count as "no gate") and aborts the pins. Either the empty cell is read as a non-empty string by `text()` on this base, or the old mutation text was different; U which. The claim itself is unaffected (control 0).
- m14: the verifier found the cause (V read): d2d reads MonStats from the compiled `.bin`, where an empty cell is `0`, never an empty string, so "non-empty" is always true and the mutant opens every row; the earlier "equivalent" held for the `.txt` reading only.
- m17 of mine passes because the four codes cover every layer-7 look code that occurs in the 2,469 cases: equivalent on the shipped tables for that text only. m18: the segfault was my reconstruction's, not the claim's; the verifier ran it clean (equivalent, section 14).

### 13.3 L5: the shield pick in d2d equals game.exe's (V run; the link to the claim is I)

The existing differential `tools/emu/unit_seed_init.py` runs game.exe's real look pick `FUN_005739d0` (inside `FUN_00573cb0`) and compares the sixteen component bytes of the unit (unit data `+4`; layer 7 is byte `+0xb`, the byte the block oracle writes) with d2d's `make_monster` (`rules::monster_look`). Run on the r3 build (`build/tests/test_unit_seed_init`, `diff` of the two files):

| Run | Cases | Rows differing |
|---|---|---|
| `gen 20000 7` (every row x difficulty, then 20,000 random) | 21,750 | 0 |
| `gen-region 20000 7` (the look inside a level region, `FUN_00547bc0` first) | 21,750 | 0 |

So the per-spawn pick of the layer-7 index is the same on both sides (V run). That `Monster::block_chance` reads exactly that byte (`npc.comp[7]`, set from `monster_look` in `ai.cpp`) is read, not run end to end: **I**. L5 moves from U to V run + I.

### 13.4 Checks of the branch (V run)

Run by card mbrun, 2026-12-17, on the worker host through the process wrapper at nice 19, one job at a time (load 16 to 40); base `upstream/main` = `d4533c915`. The gates were first run on `0d20df75c`, which gave `presubmit: 3 FAIL`; the lint commits `db69a392c` and `7d3516264` fixed the two that belong to the branch; the table is the run on the tip `7d3516264`.

| Check | Command | Result |
|---|---|---|
| pr_guard | `python3 tools/pr_guard.py upstream/main fid/monster-block-r3` | `pr_guard: 0 FAIL, 0 WARN against upstream/main` |
| presubmit --quick | `python3 tools/presubmit.py --quick --base upstream/main -C <checkout>` | `presubmit: 1 FAIL, 4 WARN`: the one FAIL is the gcc array-bounds error in `tests/test_d2s.cpp:425` (below) |
| ctest, the two targets | `ctest -R '^test_(monster_block\|unit_seed_init)$' --output-on-failure` | `100% tests passed out of 2` |
| ctest, whole tree | `ninja -j6 -k 0` then `ctest -j4` in the build dir (one build job, load under 40) | `98% tests passed, 20 tests failed out of 950` (below) |

The remaining FAIL, `test_d2s.cpp:425:28 error: memset offset [0, 3] is out of the bounds [0, 0] [-Werror=array-bounds=]`, is **the same FAIL on main**: a GCC 16 compile of that file with the presubmit's flags (`-Wshadow -Wconversion -Wno-sign-conversion -Werror`) on a clean checkout of upstream `d4533c915` (a detached worktree of that commit, its own build directory) fails on the same line with the same message, and the same FAIL shows on the death-corpse branch (V run). The branch does not touch the file; not fixed.

The four WARNs, answered: ruff BLE001 and "error-path" at `monster_block.py:93` (the broad `except` makes the oracle print `-2` for a row it cannot spawn; the compare line then counts "93 rows the emulator cannot spawn skipped", so the failure does surface); "siblings" (monster only: pets and the merc do not go through `Monster::target`, section 5); the `--quick` build skip.

Whole ctest, 950 tests, 20 not passing, none of them a test of this claim:
- `test_d2s` (Not Run): not built, the baseline gcc error above;
- `test_mpq` (Failed): `filesystem error: cannot copy file: Permission denied ... /tmp/test_mpq_damaged.mpq`, a stale file of another user on the worker host (environment, V run of the message; rerun on its own gives the same);
- 18 tests of the `d2d` application and its quest and pad scripts (`smoke_d2d`, `coop_d2d`, `quests_act1` to `quests_act5` and others) Not Run: the application binary was not built in this build directory (U: not investigated why; the build had stopped on the `test_d2s` error and I did not build the application targets).
`test_monster_block`, `test_unit_seed_init` and the other game tests passed; 26 were skipped by their own rule. So the whole-tree result is not a clean 100 percent; section 14.2 shows the same 20 on clean main.

### 13.5 What is still missing for `PROOF: complete`

`PROOF: complete` (see the head of this pack). What was left, each item with its state:

1. ~~The whole-ctest baseline on main~~: done, section 14.2: the same 20 tests fail on `d4533c915`, none is ours.
2. ~~Det state hashes~~: done by the scenario-runner gate, 14.4 (melee, Normal; the rest is in the Limits).
3. ~~An independent verifier report on r3~~: done, GO WITH FIXES, section 14; a second look at the r4 re-authoring is the tree-hash check in F1 (V run).
4. L6: the shield half is settled by data and no mod moves stat 20 (section 14); mod combinations are I. Nothing to run unless the verifier's attack is to be widened.
5. ~~L7 (Act 2 BaseId 0 rows)~~: run, section 14.3. What is left of it is the tag I there (the act index supplied by a hook, not a brought-up level) and its lab card draft.
6. Optional: split the narrower claim (gate A only; 45 of the 228 rows are gate A alone, m2) as a first PR.

## 14. Independent verification of r3 and the fixes (card mbrun3, 2026-12-17)

Verifier: an Opus agent with its own scratch build, read-only on the fork, every job at nice 19 through the process wrapper, no game, no d2d instance. Report, verbatim: [pr-monster-block-verifier-r3.md](pr-monster-block-verifier-r3.md). Verdict **GO WITH FIXES**: the claim reproduced exactly (0 of 2,469; parent 228 = 195 + 33; control 0; codes 659 / 24 / 0; cap line; pins ok, and rc 77 without game data), m14 caught, m18 equivalent, two attacks outside the oracle's input space found nothing: 36,624 boss, champion and unique units over every row and difficulty, 0 where a mod moves stat 20 (V run); none of the 45 MonEquip rows equips a shield (D). No mBL or mode check sits between the chance and the roll in the caller `FUN_0057dfb0` (V read). `pr_guard` 0 and 0.

| # | Sev | Finding | Fix | Status |
|---|---|---|---|---|
| F1 | high | commits 4 and 5 (the lint commits) authored by the Claude identity; all five committed by it | new branch `fid/monster-block-r4` on the private remote: the two lint commits folded into the finish commit, the three commits re-authored and re-committed as the owner's noreply identity of the first three, bodies at most 3 lines, last line `Agent: Claude Code`, no `Co-Authored-By`; r3 untouched. Tree check (V run): `git rev-parse fid/monster-block-r3^{tree} fid/monster-block-r4^{tree}` gives `d41281baab3784aa76ddd999f047c79f89786f99` twice, so every number above stands for r4; `pr_guard` on r4: 0 and 0 | done; r4 tip `87b31853b` (commits `f98a367ac`, `bc94582a9`, `87b31853b`) |
| F2 | medium | body stale: three commits, m14 "equivalent", "the rule lines did not change in the rebase" | body rewritten: commit list, mutant paragraph (m14 caught with its cause, m18 equivalent, m15 to m19 reconstructions) | done (`docs/upstream/bodies/monster-block-body.md`) |
| F3 | medium | Limits missing uniques and champions, MonEquip, D3, pets, determinism, CI skip | one line each added; the look-pick differential cited (21,750 + 21,750, 0 differ) | done |
| F4 | low | the pins skip in upstream CI without MPQs; the oracle is not among the oracle recipes | stated in the body Limits | done (wording) |
| F5 | low | the room control is byte-identical to the main run | the body says it shows room independence and adds no power | done (wording) |

L6 is now: shield half settled by data (no MonEquip row equips a shield) and no mod moves stat 20 (V run); mod combinations remain I. L7: equal by data (BaseId 0 rows' list and the Act 2 table match entry by entry, D) and now run in the emulator (section 14.3).

### 14.1 "Nothing else moved": the live-bot determinism hashes (not run; replaced by the scenario-runner gate, 14.4)

What exists (V read): `tools/d2ddet/pair.sh` runs the full bot twice with the same seed and a fresh character on the lab binary (lockstep, managed by the bot), journals every command and a checkpoint hash every 250 ticks, then `cmd/d2ddet` compares the journals (`docs/d2d-determinism.md`). It needs a live d2d application instance with a running bot, a slot (`d2dslot.sh`) and the lab lock. The verifier read the harness as using `pkill`; my grep of `tools/d2ddet` and `cmd/d2ddet` finds none (the slot scripts outside this repo may), but either way the run is a live game instance, which decomposition agents may not start. A hash-only mode without a game does not exist (V read: the hash is over the replies of `dump` and `monsters` of a running game). The harness also compares two runs of ONE binary: to compare main with r4 it needs the lab patch set (the lockstep clock, `dump`) built on each of `d4533c915` and the r4 tip, then `D2D_BIN` set per run. So: **not run, no allowed way**; this is the card draft for the lab lane:

- Title: `detmb: determinism hashes of upstream main d4533c915 versus fid/monster-block-r4`.
- Scenario: build the lab binary twice from the same patch set, once on `d4533c915`, once on r4 (tip `87b31853b`); run `tools/d2ddet/pair.sh` as set B against set A of the other binary, same seed (the lab's standard campaign seed), at least 50,000 ticks, a fresh Sorceress, N = 2 per binary; compare the journals with `cmd/d2ddet`.
- Expected: within one binary the pair is equal (the harness's own sanity check); between the two binaries the checkpoint hashes are equal up to the first tick at which a monster of a row the claim changes (a Fallen without a shield, a skeleton, a Corrupt Rogue, Mephisto and the NoShldBlock rows) is struck by the player or the merc and the block roll applies; from there only the fields the claim changes may differ (the block roll's outcome, and what follows from it: life, experience, position). A divergence before any block roll, or one that persists in a field no block outcome reaches, falsifies "nothing else moved".
- Evidence line: the two binaries' commit hashes, the seed, the ticks, the four journal names, the `cmd/d2ddet` verdict lines, and the first differing tick with the unit and the block roll that caused it.
- Cost: two games of the lab slot pool, about 15 minutes each; exclusive resources `d2d-lab-binary` and `instance` of the lab lane.

### 14.2 Whole ctest on clean main versus r3 (V run)

Commands, the same on both trees (a build directory each, Release, the emulator's game-data environment set, nice 19 through the process wrapper, one build job at a time, load 25 to 35, no live game, the application not started): `ninja -j6 -k 0` then `ctest -j4`. Main is a detached worktree of upstream `d4533c915` with a fresh build directory (the build took about 50 minutes at that priority); r3 is the tree of the tip `7d3516264`, which is also r4's tree.

| Tree | Result line | Not passing |
|---|---|---|
| clean main `d4533c915` | `98% tests passed, 20 tests failed out of 949` | 20 |
| r3 / r4 tree | `98% tests passed, 20 tests failed out of 950` | 20 |

The 950th test is `test_monster_block`, the one this change adds; it passes (`Passed 0.89 sec`). The two lists of the 20 failing tests, sorted by name and compared with `diff`, are **identical** (status and name): `test_d2s` (Not Run: the gcc array-bounds error stops its build, the same error as in 13.4), `test_mpq` (Failed: `Permission denied` copying to a stale file under the temp directory that belongs to another user, an environment fault), and the 18 application tests (`smoke_d2d`, `coop_d2d`, `coop_lobby_d2d`, `keyboard_bindings_d2d`, `pad_*_d2d`, `touch_*_d2d`, `quests_act1` to `quests_act5`) Not Run because the application binary is not built when `ninja -k 0` stops on the `test_d2s` error. Both trees skip 26 tests by their own rule. No test passes on main and fails on r3, so nothing in the whole ctest is ours. Gate 4 reads: the tests that can run pass, and the 20 that cannot are the baseline of this host.

### 14.3 L7: the Act 2 branch run in the emulator (V run, card mbrun5; findings of a separate job)

**What the earlier runs spanned.** The 2,469 cases cover the rows of all acts, but `monster_block.py game` spawns every unit in an Act 1 room (Blood Moor), so game.exe's Act 2 branch was never taken in them; the look-pick differential (13.3) does not touch it either. L7 was therefore open.

**Dead ends (V run, recorded so nobody repeats them).** `tools/emu/mb_act2.py 41` (an Act 2 level brought up by the emulator's level builder) stops with `emu fault at 0067c581: Invalid memory read` and `level 41 could not be brought up`; `mb_act2.py 40` ran more than 13 minutes with no output and was stopped by its time limit. A real Act 2 level is out of reach for this harness today.

**The run that works, with no level bring-up.** The Act 2 branch is in `FUN_00664860` (V read, own disassembly of `0x664860..0x66490b`): for a monster whose MonStats BaseId word is 0 (the skeleton family) or `0xaa` (the archers) it asks `FUN_006427f0` (the level's act index, reached through `0x620bb0` and `0x61a1b0`) and, when that is 1 (`cmp al, 1` at `0x6648d7`), takes the variant code from the tables at `0x7489a8` (BaseId 0) or `0x748a18` (`0xaa`) instead of the MonStats2 list. The probe is the unchanged `monster_block.py game` with one extra hook installed after the game boots: `FUN_006427f0` (one stack argument) returns a fixed value, 1 for Act 2 and 0 for the control. The units still stand in the Act 1 room; game.exe's own `FUN_00622720`, `FUN_006225f0` and `FUN_00664860` run natively. The hook script is a scratch file and is not in the repo (it is about 25 lines: subclass the game launcher, call the emulator's `hook(0x6427F0, fn, 1)`, then call `monster_block.game`).

Command shape (worker host, game data and the emulator environment set; nice 19, one job; `c.tsv` is the 2,469-case file and `d.tsv` the d2d output of 13.1):

```sh
python l7_probe.py c.tsv 1 > g_act2.tsv     # hook returns 1: Act 2
python l7_probe.py c.tsv 0 > g_ctrl.tsv     # hook returns 0: control, must equal the plain run
diff g.tsv g_ctrl.tsv  | grep -c '^<'       # differing cases, control
diff g.tsv g_act2.tsv  | grep -c '^<'       # differing cases, Act 2 against the plain Act 1 run
python monster_block.py compare c.tsv g_act2.tsv d.tsv
```

| Check | Result | Tag |
|---|---|---|
| the hook was reached (the gate of the branch) | `# act hook calls 1546` | V run |
| control (hook returns 0) against the plain Act 1 run | 0 differing cases | V run |
| Act 2 run against the plain Act 1 run | **0 differing cases** | V run |
| Act 2 run against d2d on r4's tree | `compare: 2469 cases (93 rows the emulator cannot spawn skipped, 300 where game.exe lets the monster block), d2d differs from game.exe in 0` | V run |
| negative control: with the hook at 1, the Act 2 table's layer-7 entry 1 (`buc`) overwritten in emulator memory by `lit` | 24 cases differ (`276 where game.exe lets the monster block`, `d2d differs from game.exe in 24`) | V run |

The negative control shows the run is not vacuous: the Act 2 table is the one read, so the 0 above is the table's content (`'', buc, lrg, kit, sml` on layer 7) giving the same chance as the MonStats2 list. The archers (BaseId `0xaa`) have no shield list, so their branch changes nothing.

**Answer.** For every spawnable row, the Act 2 skeleton family included, game.exe's Act 2 branch gives the same block chance as the Act 1 run, and r4's `Monster::target(...).block` equals it in all 2,469 cases (0 differ). L7 moves from U to V run.

**Caveat (I).** The act index was supplied by a hook, not by a brought-up Act 2 level: "`FUN_006427f0` is the only act-dependent read on this path" is from my read of the disassembly of `0x664860..0x66490b`, not shown by a run in a real level. The units also stand in an Act 1 room, so any other act-dependent state of the room is not exercised.

**Lab/emu card draft (removes the caveat; not run).** Title `l7act2: monster-block chance in a real Act 2 level`. Scenario: fix the Act 2 level bring-up fault of the emulator harness (the fault at `0x67c581`, an unmapped read while the level builder runs for level 41; level 40 does not finish), then run `mb_act2.py 41` and `monster_block.py game` with the units spawned in that level. Expected: the same 2,469 results, 0 differ, and `mb_act2.py`'s block chances equal for Act 1 and Act 2 levels. Evidence line: the level id, the compare line, the hook-free run.

### 14.4 "Nothing else moved": the scenario-runner gate (V run by the lab, card srgate; replaces 14.1)

The live-bot pairs of 14.1 are not used. The lab ran the scenario runner (world tier, `scenario-run`, per-section state digests after every checkpoint) on three binaries built the same way from one lab base `c53141a5e` (the scenario loader gained `hero.difficulty`, `--sections`, `--units`): the base, the base plus the three r4 claim commits (`gate-mb-r4`, tip `536a941bc`, 8 files, 399 insertions, 3 deletions: the same 8 files as r4) and the base plus the two death-corpse commits. Full record: `docs/probes/sr-gate-monster-block-death-corpse.md` (branch `agent/sr-gate`). Every same-binary pair (21 run pairs: 7 scenario files x 3 binaries, each run twice) was byte-identical.

| Scenario file | Result against the base (V run) |
|---|---|
| `mb-controls`: 20 zombies, 40 hero swings, 11 seeds (779 to 789) | identical for the whole run on every seed (no affected row, no change) |
| `mb-andariel`: Andariel alone (a NoShldBlock row, Normal: no block in the claim at Normal either) | identical for the whole run |
| `mb-affected`: 15 Fallen, 15 skeletons, 10 Corrupt Rogues, 80 swings, seed 777 | first changed state is the struck affected monster (unit 26, a `fallen1`, at the tick of the blow, no event differs); next change unit 42 (a skeleton), then `rng`, `ground`, `gr.items` (one extra drop line, from that monster's seed); **no hero section (`pl.*`) differs at any tick** |
| `mb-affected` seeds 779 and 790 | visible effect: the base blocks 3 times (Fallen units), the arm 0; the hero's state first differs one tick after the first changed block line |
| `mb-bosses`: Mephisto and Andariel | first change at tick 64, Mephisto only (the claim rolls a 20 percent block for him at Normal that the parent does not); his later damage differs (57 against 62), then the hero by cascade; Andariel only at tick 304, by cascade (hence her own file above) |

Reading: in every file the first divergence is a hero blow on an affected row; the changed values are that monster's state and loot and, later, what the different timing brings; no control row ever moved. The same arm run on the death-corpse files and the death-corpse arm on these files are identical to the base (one claim per arm). Gate verdict of the lab: **GO for the melee path at Normal**.

**Not covered by this first gate (so not claimed here; the missile path was run afterwards, 14.5):** the missile block path (the scenario loader then had no `set_skill` / `equip`, so no missile scenario existed), Nightmare and Hell for the block claim, the other NoShldBlock rows (Unraveler, Duriel, Doom Knight, Baal crab, Ubers), the session tier of the scenario runner (`d2d --scenario` refuses `hero.difficulty`; the death files run in the world tier only), other hosts and other builds (one host, one build per branch). These go into the body's Limits.

### 14.5 The missile path: the second gate (V run by the lab, card srnext; docs/probes/sr-next.md, branch `agent/sr-next`)

PR #1142 (this claim) is open upstream. The lab added two scenario setup ops, `set_skill` and `equip` (fork branch `scenario-runner`, tip `02536a4e3`), and built a second pair of binaries: `gate2-base` (that tip) and `gate2-mb-r4` (`d359db441`, the base plus the three r4 claim commits, 8 files, 399 insertions, 3 deletions, the same 8 files as r4). World tier, Normal difficulty, map seed 12345, one seed per file (777 or 779); every same-binary pair was identical (run twice, serially, all exit 0).

| File | Result base against r4 (V run, as the record states it) |
|---|---|
| `mb-bow-controls`: Amazon level 30, short bow `sbw` plus quiver `aqv`, 20 `zombie1`, 40 attacks | identical for the whole run (114 events, no block line) |
| `mb-bow`: the same Amazon, rng 777, 12 `fallen1`, 12 `skeleton1`, 8 `corruptrogue1`, 82 plain attacks 40 ticks apart, 3320 ticks | differs on affected rows only: 215 events and 6 block lines in the base, 212 and 5 in r4. First differing checkpoint tick 28 (27 ticks run), section `mon.44` only (a `corruptrogue1` killed by the arrow in both runs: the claim rolls a block draw the parent does not, so the monster's seed moves although no block was reported); next `mon.35` at tick 98; at tick 218 `rng`, `ground`, `gr.items` (r4 shows an extra drop line); `missiles` from tick 256. First changed event: tick 298, unit 34 (`skeleton1`), a different damage roll; first changed block outcome: the same unit at tick 337, base `hit` and `kill`, r4 `block`. Hero sections: `pl.unit` first differs at tick 338, `pl.timers` at 649, `pl.id` at 897; **no `pl.*` section differs before the first changed outcome** |
| `mb-missile` and `mb-missile-controls` (Fire Bolt, `set_skill` 36, Sorceress, same monsters / 20 zombies) | identical, base and r4, on affected and control rows; no block line in either log, so the spell path is not blockable in this run (consistent with the claim, which names the physical missile call sites) |
| `dc-band`, `dc-mid` (the death files of the other claim) | unchanged by the new ops: byte-identical to the first gate's run, `died: 3` and `died: 315` |

The base `missiles` section takes 695 distinct values over the 3,320 ticks, so arrows fly (V). Lab verdict: **GO for the bow path, with the same limits as the melee GO.**

**Limits after both gates (not claimed):** Nightmare and Hell for the block claim; the other NoShldBlock rows (Unraveler, Duriel, Doom Knight, Baal crab, Ubers); thrown weapons; which of the two missile call sites (`missiles.cpp` 1531 and 1629 in the fork's tree) the arrows used (the runner reports events, not call sites: U); a seed sweep (one seed per file here, 777 and 779; the first gate's extra runs covered melee only); the session tier (`d2d --scenario` refuses `hero.difficulty`); the shield-look choice as a separate field (the existing seeds already show both looks, per the lab record); other hosts and other builds (one host, one build per branch); the lab base is not claim-free upstream. Not an earned run: a mechanics comparison of two builds.

## 15. Re-check against current upstream main, hygiene, and the prepared commands (card gatepack, 2026-12-17)

**Main moved.** `git fetch` of the upstream remote (read-only) shows upstream `a1d3292c4` (5 commits since `d4533c915`, the missile-hit ports of #1139). Files changed on both sides: `components/game/ai/units.hpp` (a one-line field in `struct Missile`, far from `Monster::target`) and `tools/emu/README.md` (another table row). `git merge-tree --write-tree upstream/main fid/monster-block-r4` succeeds with no conflict (V run), so no rebase branch is needed. `python3 tools/pr_guard.py upstream/main fid/monster-block-r4`: `pr_guard: 0 FAIL, 0 WARN against upstream/main` (V run). The merged tree was not rebuilt and not re-compared (U: the five commits are missile ports; the claim code and the oracle did not change).

**Commit hygiene (V run, `git log` on r4 over `upstream/main..`).** Three commits `f98a367ac`, `bc94582a9`, `87b31853b`: author and committer are the owner's noreply identity on all three, no `Co-Authored-By`, each body is one paragraph (at most 3 lines) ending `Agent: Claude Code`. The diff against `upstream/main...r4` is 8 files, 399 insertions, 3 deletions (`ai/units.hpp`, `gamedata.hpp`, `gamedata_load.cpp`, `montypes.hpp`, `docs/research/re/combat.md`, `test_monster_block.cpp`, `tools/emu/README.md`, `monster_block.py`): code, a test, an emulator script and a research doc; no game data and no decompiled listings (addresses and `FUN_` names only; `pr_guard` checks the same).

**Commands to open (NOT RUN; the owner runs or approves each).** Check the spacing first (gate 8: at most one open PR per topic bundle):

```sh
gh pr list --repo psi29a/d2decomped --author @me --state open        # the count: gate 8 needs it to allow one more
cd ~/d2d-lab/fork/src                                                 # the fork checkout on the worker host
git log upstream/main..fid/monster-block-r4 --format='%h %an <%ae> | %cn <%ce>'    # all three: the owner's noreply identity
git push ghfork fid/monster-block-r4                                  # the owner's public fork remote, never the private remote's PR branch
gh pr create --repo psi29a/d2decomped --base main --head shatteredeagle:fid/monster-block-r4 \
  --title "Monsters block only with NoShldBlock or a shield look (FUN_00622720)" \
  --body-file docs/upstream/bodies/monster-block-body.md              # copy the file to the worker host first; the body ends with "Agent: Claude Code"
gh pr checks <n> --watch                                              # then answer threads; review fixes in one push
```

posted: 2026-12-17 PR #1142 opened https://github.com/psi29a/d2decomped/pull/1142 (head shatteredeagle:fid/monster-block-r4, 87b31853b) go: standing go (owner decision 2026-12-17, docs/decisions.md); the gh pr create itself was run by the owner after the permission classifier blocked the agent twice

## CodeRabbit round 1 on #1142 (2026-12-17, V run)

Two inline comments (tests/game/test_monster_block.cpp: calls inside assert at 109, 135, 141; variant narrowed before validation at 127), both valid and fixed in one commit `9f73188b6` on `fid/monster-block-r4` (on top of `87b31853b`): the asserts take a stored result, the oracle reads difficulty (0..2) and variant (0..255) through `case_input.hpp`, `read_cases` uses the same bound; the `0 skeleton1 0 4294967297` line and a difficulty of 3 are rejected (rc 1). After the fix: pins ok, compare 2,469 cases (93 skipped, 300 blocking) d2d differs in 0, `pr_guard` 0 FAIL 0 WARN, `presubmit --quick` 1 FAIL (the baseline gcc `test_d2s` error), 4 WARN (as before).

posted: 2026-12-17 pushed `9f73188b6` to `fid/monster-block-r4` on the owner's fork (87b31853b..9f73188b6) go: standing go (owner decision 2026-12-17, AGENTS.md: fix and answer CodeRabbit on our open PRs)
posted: 2026-12-17 replied on https://github.com/psi29a/d2decomped/pull/1142#discussion_r4970801261 and https://github.com/psi29a/d2decomped/pull/1142#discussion_r4970803269 (both CodeRabbit threads) go: standing go
