# PR candidate evidence pack: no experience penalty when a player or a player's monster kills (candidate, phase 1)

> status: current, 2026-12-22 (card pvpdeath5, TASK-75350: phase 5 below, the two-player gate; card pvpdeath4, TASK-75347; phase 4 applies the independent verifier's r3 fixes; phases 1 to 3 kept as history, their "fix not written" lines are superseded). Opened 2026-12-17 by card pvpdeath, TASK-74987, Sonnet. Found by the independent verifier of the death-corpse claim ([pr-death-corpse-verifier-r2.md](pr-death-corpse-verifier-r2.md), finding 2; [pr-death-corpse-evidence-pack.md](pr-death-corpse-evidence-pack.md) section 10.1). The numbers below are V run by this card in the emulator on the worker host (game.exe 1.14d's real code against d2d), no live game, nice 19 through the process wrapper, one job at a time. Fork work is on the private remote only; nothing is posted.

PROOF: complete (phase 6: six mutants V run on the r4 bytes (hunk-identical on r5, tip `7d0ff3054`), claim 0 and pr_guard V run on r4 and r5; was: incomplete after phase 5: the two-player gate is V run, base vs fix; open: a free PR slot and, if the verdict must say V run on the r4 bytes, the six mutants)
posted: 2026-12-22 as psi29a/d2decomped#1228 (branch fid/pvp-death-exp-r5, tip 7d0ff3054; opened under the standing go; body docs/upstream/bodies/pvp-death-penalty-body.md plus the Agent: Claude Code line)
posted: 2026-12-22 CodeRabbit comment 5020581202 (travel.cpp pet_owner after a portal): real, fixed in 0ed89ed3d (Striker::player_owned set in Fight::die, read by World::death_penalty; test_death_penalty pins it), branch tip 0ed89ed3d on the private remote and ghfork, replied on the thread
posted: 2026-12-22 CodeRabbit comment 5021137407 (travel.cpp:411, the snapshot also changed the gold branch): real, fixed in 850d5628e (gold keeps the penalty-time pet_owner lookup, only the experience share reads player_owned; test_death_penalty pins owner gone: purse 0, 15000 dropped, gold_lost 5000), branch tip 850d5628e on the private remote and ghfork, replied on the thread

Reason (phase 4): the fix exists (fork branch `fid/pvp-death-exp-r4`, private remote), claim 0 and parent counts are V run, pr_guard / presubmit / ctest are done (phase 3), the independent verifier gave GO WITH FIXES ([pr-pvp-death-penalty-verifier-r3.md](pr-pvp-death-penalty-verifier-r3.md)) and its fixes are applied below. Still open: the two-player "nothing else moved" gate (U whether the scenario loader places a second hero) and a free slot under the cap of three open PRs. (The phase 1 wording "the d2d fix is not written" and section 5's heading are history.)

## 1. The claim (one sentence)

In game.exe, `FUN_00535ab0` takes no experience penalty (it never runs `FUN_005359f0`) when the killer unit is a player or a monster whose owner is a player; d2d's `World::death_penalty` takes the experience and sets `exp_lost` (the corpse's share) on those deaths too.

## 2. The exact condition (game.exe `FUN_00535ab0`, V read: `disasm.py 535ab0`)

| Address | What it does (V read) |
|---|---|
| `0x535abf` | calls `FUN_005357d0`, the gold half, always first |
| `0x535ac4..0x535ac6` | no killer unit (a null): jumps to the experience call |
| `0x535ac8..0x535acb` | the killer's type word is 0 (a player unit): jumps past the experience call, so the penalty is skipped |
| `0x535acd..0x535ad6` | otherwise asks `FUN_0058f0d0` for the killer's owner; none: jumps to the experience call |
| `0x535ad8..0x535adb` | the owner's type word is 0 (a player unit): jumps past the experience call; skipped |
| `0x535add..0x535ae0` | the experience call, `FUN_005359f0`, reached only for no killer, a killer that is not a player with no owner, or an owner that is not a player |

| Killer | game.exe | d2d (upstream `a1d3292c4`, V read of `travel.cpp`) | Tag |
|---|---|---|---|
| none (null) | runs the experience | runs it | V read; V run (0 of 120,000 differ) |
| a monster with no owner | runs it | runs it | V read; V run (0 of 120,000 differ) |
| a player (unit type 0), another player | **skips** | runs it | V read; V run (parent below) |
| a monster whose owner is a player (a pet, a summon, a hireling-like owned unit) | **skips** | runs it (`by_player` is computed after the experience block) | V read; V run |
| the dying player's own unit (type 0) | **skips** (the test is on the type word only) | runs it | V read; V run; whether d2d can produce such a death is U |
| a monster whose owner is a monster (an owner of type 1) | runs it (`[eax]` is not 0) | runs it | V read only (not in the oracle) |
| a party member / hostile flags | not tested here: the test is the killer's type, not the party | not applicable | V read |

`FUN_0058f0d0` (the owner lookup, V read): for a unit of type 1 it follows monster data `+0x14` then `+0x28` to a (type, id) pair and returns the unit found by `FUN_00552f60`; for a unit of any other type, or with no owner record, it returns 0. The gold half already follows the killer: upstream main has `d5b52a012` "a PvP death drops the loss and keeps the rest (FUN_005357d0)" (V read, `git log` of the upstream remote), and `World::death_penalty` computes `by_player` for the gold from `killer.kind == 0 && killer.id != actor->id` or a player owner (`Fight::pet_owner`). That flag excludes the dying player itself; the experience test in game.exe does not.

## 3. Upstream state (V read, `git fetch` of the upstream remote, read-only)

Upstream `a1d3292c4` (2026-12-17): `World::death_penalty` still runs the experience block first, unconditionally (the text of the function on that ref begins with `actor->exp_lost = 0;` and the loss, before `by_player`). `git log` of the upstream remote finds the gold-side PvP commit above and nothing that skips the experience. No merged or open PR for this known to me (the open ones are #1142 and #1143, ours, about other claims; U for pull requests I cannot list: `gh pr list --repo psi29a/d2decomped --search "death penalty"` is the check, not run).

## 4. The differential (oracle extension, fork branch `fid/pvp-death-exp-r1`, tip `4387e4e0f`, on the private remote)

Built on `fid/death-corpse-exp-r3` (the death-corpse oracle, #1143), one commit by the owner identity: the killer argument of `tools/emu/death_penalty.py game` and of `build/tests/test_death_penalty --death-penalty CASES KILLER` takes the same number on both sides: 0 none, 1 a monster without owner, 2 another player, 3 a monster a player owns, 4 the dying player itself. Game side: the killer pointer is a null, a type-1 block, a type-0 block, the same type-1 block with `FUN_0058f0d0` hooked to return a type-0 block, or the dying unit; hooked otherwise as before (`FUN_00535510`, `FUN_005531c0`, `FUN_005391e0`). d2d side: `World::death_penalty` itself, with `actor->killer` set to `{1, id}` (kinds 1, 3), `{0, other id}` (2) or `{0, own id}` (4), and for kind 3 a pet with that monster id on the dying hero's list (`Fight::pet_owner` finds it).

Commands (in `tools/emu` of the branch; the d2d binary built from it; `cases1.tsv` is `death_penalty.py gen 120000 1`, 120,000 cases: classes 0..6, difficulties, levels 1..99, experience from the level's start; the same file for every kind):

```sh
set -o pipefail
for k in 0 1 2 3 4; do
  uv run python death_penalty.py game cases.tsv $k > game_k$k.tsv
  ../../build/tests/test_death_penalty --death-penalty cases.tsv $k | grep -E '^c[0-9]+( -?[0-9]+){6}$' > d2d_k$k.tsv
  diff game_k$k.tsv d2d_k$k.tsv | grep -c '^<'          # rows that differ
done
```

### Parent counts (V run; the d2d side is the unchanged parent, upstream main plus the death-corpse commits)

| Killer kind | Cases | Rows differing (all columns) | Rows differing in the experience column | Rows differing in the corpse's told experience | Rows where game.exe tells the corpse > 0 | Rows where d2d tells it > 0 |
|---|---|---|---|---|---|---|
| 0 none | 120,000 | 0 | 0 | 0 | 62,315 | 62,315 |
| 1 monster, no owner | 120,000 | 0 | 0 | 0 | 62,315 | 62,315 |
| 2 another player | 120,000 | 108,138 | 62,393 | 62,315 | **0** | 62,315 |
| 3 monster owned by a player | 120,000 | 108,138 | 62,393 | 62,315 | **0** | 62,315 |
| 4 the dying player itself | 120,000 | 70,172 | 62,393 | 62,315 | **0** | 62,315 |

So game.exe tells the corpse nothing on all 120,000 deaths of kinds 2 to 4 and leaves the experience alone; d2d takes it in 62,393 of them (every case where the penalty applies: the Nightmare and Hell deaths with a loss) and tells the corpse in 62,315. The same 62,315 rows are the ones where both sides agree for kinds 0 and 1 (the claim of #1143 is in the parent, so those rows are 0 differing). The pins of the test (no argument) pass on this tree.

**Harness limit (disclosed, not a deviation).** The gold column differs in 90,442 rows of kinds 2 and 3 and in none of kind 4. Cause (V read of the numbers: gold lost and the pile agree, 0 differing, only the purse left differs): on a player kill game.exe's `FUN_00535510` takes the dropped loss off the purse itself, and the oracle hooks that function (it only records the amount), so the game side keeps the whole purse. This is an artifact of the hook, not a d2d deviation (upstream `d5b52a012` and the bot-free pins already cover the PvP gold). Phase 2 must either make the hook subtract the amount or compare only the experience columns for kinds 2 to 4; the experience columns are what this claim is about.

## 5. The fix in d2d (in words; written in phase 2, see phase 2 to 4)

In `World::death_penalty` (`components/game/world/travel.cpp`): decide first whether the killer is a player or a player's monster, for the experience with game.exe's test (the killer's type is 0, whoever it is, the dying player included, or the killer's owner is a player: `Fight::pet_owner`), and run the experience block (loss, `exp_lost`, the new experience) only when it is not. When it is, `exp_lost` stays 0, so the corpse (`make_corpse`) is told nothing. Keep the gold half exactly as it is (its own flag excludes the dying player). One claim, one commit for the rule plus pins (a player kill, a pet kill, a monster with no owner), on top of the oracle commit; the death-corpse claim (#1143) is a different claim and a different PR, so this one is posted after it is merged, or rebased on it.

## 6. Chain links

| # | Link | Tag |
|---|---|---|
| L1 | the skip condition in `FUN_00535ab0` (killer type 0, or owner type 0) | V read (disassembly above) and V run (kinds 2 to 4: 0 of 120,000 told) |
| L2 | `FUN_0058f0d0` returns a unit of type 0 for a pet of a player | V read; the oracle hooks it, so the real lookup is not run (U for the lookup itself; the pet's owner record is the game's, outside this claim) |
| L3 | d2d's `Fight::pet_owner` finds the owner of a pet for the killer id | V read (`fight/tick.cpp`), used on the d2d side of kind 3 |
| L4 | the parent d2d takes the experience on these deaths | V run (parent counts above) |
| L5 | d2d can produce a death with a player killer or a pet killer | V read (`test_pvp_world.cpp` builds `killer.kind == 0`; the slain message names a pet's owner); in a live game it needs two players (PvP) or a hostile owner's pet |
| L6 | a death by the player's own unit (kind 4) can happen in d2d | U (no source found; the fix follows game.exe's type test regardless) |
| L7 | other callers of the experience block | V read: `World::death_penalty` is the only d2d caller (`tick.cpp:713`) |

## 7. What is missing for `PROOF: complete`

1. The fix commit and the "claim 0" run: the five kinds, 120,000 cases (and a second seed), experience columns for kinds 2 to 4, all columns for 0 and 1; the gold hook limit above resolved (hook subtracts the pile, or the columns are masked); mutants of the new condition (drop the owner test; drop the player test; include or exclude the self case; run the block before the test).
2. `pr_guard`, `presubmit --quick` (baseline gcc `test_d2s` FAIL only), the death-penalty ctest target, and a whole ctest once.
3. An independent verifier report on the fix branch (own harness).
4. A "nothing else moved" gate: the scenario runner needs two player heroes (one kills the other, or a pet kills its owner's enemy player); the lab record `docs/probes/sr-gate-monster-block-death-corpse.md` used one hero. Lab/runner card draft below (U whether the world tier can place a second hero).
5. The spacing check (open PR count) and the decision whether this waits for #1143.

**Lab/runner card draft (not run).** Title `pvpgate: nothing else moved when a player kills a player`. Scenario: a world-tier file with two heroes (or a hero and a hostile player the loader can create), the first kills the second inside a band where the parent would take experience (Nightmare, experience just over a level start), 600 ticks. Expected: the base binary and the fix binary identical up to the death; at the death only the section that holds the experience lost and the corpse record differs, and the dying hero's experience is unchanged in the fix binary; a monster kill file stays identical in both. Evidence line: the binaries' commits, the file names, the `H` / event differences and the first differing tick. If the loader cannot place a second hero, a pet-kill file (a hero whose pet is a hostile player's) is the fallback; if neither can be set up the card needs a loader change first.

## 8. Bot findings and matrix

None for the bot: the bot never fights players in its builds; a PvP death is not modelled in `internal/` (U: not grepped for this pack). Proposed matrix row (combat, death): `death experience penalty | game.exe: skipped when the killer is a player or a player-owned monster (FUN_00535ab0 0x535ac4..0x535adb) | d2d: taken on every death, deviation open (parent: 62,393 of 120,000 cases take experience that game.exe leaves), oracle on fid/pvp-death-exp-r1, PROOF incomplete`.

Proposed row for the pack inventory (shared file, not edited by this card): `PvP / pet death: experience penalty skipped | fid/pvp-death-exp-r1 (oracle only, tip 4387e4e0f; fix not written) | readiness: claim and parent counts V run; fix, verifier and a two-player gate missing`.

## Phase 2 (2026-12-17, V run in the emulator unless noted)

**Fork branch** `fid/pvp-death-exp-r2` (private remote), tip `ed5db0bad`: the three death-corpse commits of #1143 (`9018d625d`, `18b52e092`, `0fa600e28`), then the oracle killer kinds (`4387e4e0f`), then the claim (`ed5db0bad`). All commits carry the owner noreply identity and `Agent: Claude Code`. It is stacked on #1143's tip because the oracle files and the changed function come from there; once #1143 merges it is rebased onto upstream main and the three commits are dropped.

**The claim in the code.** `World::death_penalty` decides the skip before the experience block with game.exe's test: killer kind 0 (any player, the dying one included), or a player owner found by `Fight::pet_owner`. The gold flag is unchanged. One pin per killer kind.

**Compare.** For killer kinds 2 to 4 the purse column is left out (`cut -d' ' -f1,3-7` on both files): the oracle hooks `FUN_00535510`, which in game.exe takes the dropped gold off the purse, so it shows a gold difference that is not a d2d deviation. The README row and the `death_penalty.py` docstring say so.

| Run (120,000 cases each) | Kind 0 | Kind 1 | Kind 2 | Kind 3 | Kind 4 |
|---|---|---|---|---|---|
| Parent, seed 1 (differing rows) | 0 | 0 | 70,172 | 70,172 | 70,172 |
| Claim, seeds 1 and 7 | 0 | 0 | 0 | 0 | 0 |

Kinds: 0 none, 1 ownerless monster, 2 another player, 3 player-owned monster, 4 the dying player itself. All five pins pass on the claim. Mutants of the decision (seed 1; differing rows for kinds 0, 1, 2, 3, 4; each aborts the pins): player test only 0, 0, 0, 70,172, 0; player-owned monster test only 0, 0, 70,172, 0, 70,172; skip for any monster killer 0, 70,172, 70,172, 0, 70,172; the dying player excluded as the gold flag does 0, 0, 0, 0, 70,172; no skip (the parent rule) 0, 0, 70,172, 70,172, 70,172; owner test inverted 0, 70,172, 0, 70,172, 0. The restored control passes. `pr_guard`: 0 FAIL, 0 WARN against upstream main and against `fid/death-corpse-exp-r3`.

**Self-kill (kind 4).** By reading, d2d sets the striker `{0, id}` only from a hostile player's strike (`fight/tick.cpp` lines 1216 and 1444), never from the dying player's own id (I, inferred from the code, not run). The fix still follows game.exe's type test; the PR body keeps it as a documented limit.

**Deferred (lab load; resume when the 5-minute load is under 20 or after 09:00 on 2026-12-18):** `presubmit --quick` on the claim branch (expect 1 FAIL, the baseline gcc `test_d2s` error) and the death-penalty ctest target.

**Still missing for `PROOF: complete`:** (1) the two items above; (2) the independent Opus verifier report; (3) the two-player gate in the scenario runner (whether the loader can place a second hero is U; the lab card draft in this pack covers it); (4) #1143 merged, then a rebase onto upstream main with the three commits dropped and the counts rerun; (5) a free slot in the cap of three open PRs. `PROOF: incomplete`.

## Phase 3 (2026-12-22, card pvpdeath3, V run in the emulator, nice 19, one job at a time)

**Fork branch** `fid/pvp-death-exp-r3` (private remote only), two commits on upstream main `84a40e88c` (after #1143 merged): the oracle killer kinds (`4e3dc15c6`) and the claim (`caea603c6`). Cherry-picked from `4387e4e0f` and `ed5db0bad` with no conflict; owner noreply identity, `Agent: Claude Code`, no Claude trailer. The three death-corpse commits are dropped.

**Claim 0** (rebuilt `test_death_penalty` on r3; `death_penalty.py game` vs `--death-penalty` with the purse column masked for kinds 2 to 4): seeds 1 and 7, killer kinds 0..4, 120,000 cases each, rows differing 0 in all 10 runs.

**Parent** (r3 with `travel.cpp` restored to upstream main, test rebuilt, seed 1, purse column masked): kinds 2, 3, 4 differ in 70,172 rows each (same as phase 2). Kinds 0 and 1 not rerun on the parent (U; 0 in phase 2).

**Checks.** `pr_guard` against upstream main: 0 FAIL, 0 WARN. `presubmit --quick --base upstream/main`: 1 FAIL (the baseline gcc `test_d2s.cpp:425` array-bounds error), 2 WARN (siblings: unit kinds, answered in the PR body; build skipped by --quick). `ctest -R '^test_death_penalty$'`: passed. The full ninja build also failed `apps/d2d/ui.cpp.o` (untouched file, cause not examined: U). Pins: the death-penalty ctest covers them.

**Not rerun on r3 (load on the worker host):** the six mutants (phase 2 results stand for the same decision text, V run on r2; U for r3 byte identity of the hunk, `git cherry-pick` applied it clean).

**Still missing for `PROOF: complete`:** independent Opus verifier on r3 (own harness); the two-player gate in the scenario runner (U whether the loader places a second hero); free PR slot. `PROOF: incomplete`.

## Phase 4 (2026-12-22, card pvpdeath4, TASK-75347: the independent verifier's fixes 1 to 7)

Verifier report: [pr-pvp-death-penalty-verifier-r3.md](pr-pvp-death-penalty-verifier-r3.md) (Opus, own harness, seed 3, 100,000 cases; verdict GO WITH FIXES; its A1..A12 and the V read / V run tags stand as written there). What was done:

| Fix | Applied |
|---|---|
| 1 oracle docstring | fork branch `fid/pvp-death-exp-r4`, one new commit `ffd5ffccf` on top of r3's tip `caea603c6` (docstring only: "FUN_0058f0d0 (a monster's owner: none, or a player block for killer 3)"); owner noreply identity, `Agent: Claude Code`, no Claude trailer; pushed to the private remote only. The claim hunk and the pins are the r3 bytes, unchanged. |
| 2 mask | the body now says kind 4 matches on all seven columns and only kinds 2 and 3 mask the purse, with the pile check (75,483 of 100,000 rows on seed 3, 0 unexplained; V run by the verifier, A7). The re-check commands diff kind 4 whole. The earlier phase 2 and 3 lines of this pack that mask kinds 2 to 4 are history; kind 4 masked there is a wider mask than needed, not a wrong count. |
| 3 hireling | Limits line added to the body (a hireling's missile on a player is credited to its owner, kind 0, so both skip; `Fight::pet_owner` does not list hirelings): V read by the verifier (A6); "no hireling melee on a player" S. |
| 4 kind 3 d2d side | the body's harness sentence says kind 3 puts the pet on the dying hero's own list on the d2d side and uses a separate owner block on the game side; same outcome. |
| 5 `FUN_0058f0d0` chain | body row now: monster data `+0x14`, `+0x28` to a record; with `+0x28` set, type `+0x2c`, id `+0x30` (`FUN_00552f60`). Tag V read (verifier's disassembly A2, `disasm.py 58f0d0`). The real lookup is still not run (the oracle hooks it): U. |
| 7 stale lines | header, `Reason` and the section 5 heading updated; this phase added. |

Mutants: the six mutant counts of phase 2 were run on the r2 bytes; the r3 and r4 claim hunk has the same text (verifier A10, V read of the diff hunks). They are UNVERIFIED on the r4 bytes (not rerun); the body says so.

**Fix 6, the minimal "nothing else moved" run (V run, scenario runner, world tier, single player).** Not d2ddet (that is the bot journal comparer and needs a game slot); the existing scenario runner files of [sr-gate-monster-block-death-corpse.md](../probes/sr-gate-monster-block-death-corpse.md) were used, on two binaries built on the worker host (`cmake ... -DCMAKE_BUILD_TYPE=Release -DD2D_WERROR=OFF -DD2D_BUNDLED_STORMLIB=OFF`, `ninja -j4 scenario-run`, nice 19, one job through the process wrapper, 1-minute load under 30 at the start):
- base: the existing `gate-dc-r3` build (scenario-runner tip plus the two death-corpse claim commits; the parent of the pvp claim, tip `178f4efed`).
- fix: that tree plus only the `travel.cpp` hunk of `caea603c6` (private branch `gate-pvp-r4`, tip `42e30a772`, pushed to the private remote). The scenario-runner base is older than upstream main, so the whole r3 branch does not apply; the one function that changed is the same hunk (the claim commit's other files are tests and docs).
- Files: `dc-band` (Nightmare, hero dies to 12 zombies inside the loss band), `dc-mid`, `dc-normal`, `mb-controls`, `mb-andariel`; each run twice per binary, `scenario-run FILE --sections --events OUT`.

Result: for all five files the `H` lines with every section digest, the event file and the `done` line are identical between base and fix, and run 1 equals run 2 on each binary (10 file-binary pairs, rc 0). The event file hashes equal the ones recorded in the sr-gate record for `dc-band` (`45cbb041...`, 4 events, the zombie kill) and `mb-controls` (`39471d00...`, 28 events). So a death by an ownerless monster (killer kind 1) and a run with no death move nothing; this is the expected result, since no kind 0 or pet killer arises in a single-player scenario. Limits: it does not exercise a player or pet killer (the two-player gate stays open: U whether the loader places a second hero), one host, one build per binary, Release, the world tier only. Whether this minimal form is enough for the contract's "nothing else moved" is the coordinator's decision; until then `PROOF: incomplete` stands.

Still open: the two-player gate (or the coordinator accepting the minimal form), a free slot under the cap of three open PRs, and a rerun of the six mutants if the verdict must say V run on r4 bytes.

## Phase 5 (2026-12-22, card pvpdeath5, TASK-75350: the two-player "nothing else moved" gate, V run)

Record: [../probes/sr-gate-pvp-death-exp.md](../probes/sr-gate-pvp-death-exp.md). Answer to the phase 4 open item: the scenario loader could not place a second hero (nor a hostile relation, a player target or a skill level); four gate-only additions on private fork branches `gate-pvp5-fix` (`c1ac9c302`) and `gate-pvp5-base` (`aabfad9bd`) close it (ops `join` and `hostile`, `unit_type` on `skill`, the `S` read-out; no game rule changed; N1 to N9 in the record).

| Killer | Victim experience base | fix | Everything else |
|---|---|---|---|
| kind 2, a player (Fire Bolt) | 7879 to 7876 | 7879 | `H` equal before the death; after it only `players` differs (`pl.unit`, `pl.own`); events equal |
| kind 3, a player's pet (Spirit Wolf, 20 hurts by the wolf) | 7879 to 7876 | 7879 | same |
| kind 1, 12 zombies (control) | 7879 to 7876 | 7879 to 7876 | every `H` line, event file identical |

Twice per binary and scenario, run 1 equals run 2 (12 runs, rc 0). The oracle on the same input (game.exe's `FUN_00535ab0`, `death_penalty.py game`, kinds 0 to 4): 7876 for kinds 0 and 1, 7879 for kinds 2 to 4. Limits stated in the record: the hostile relation is set by the loader, not by the game's declare path (town, level 9); the player killer is a spell, because a melee swing of a player on a player never lands in the world tier (N6, U); one host, Release, world tier, one seed per file.

Claim wording: unchanged (player or player's monster). The minimal single-player gate is not needed to narrow it; the two-player gate exists. PROOF stays `incomplete` only for the PR slot and the optional mutant rerun on the r4 bytes (coordinator's call).

## Phase 6 (2026-12-22, card pvpdeath6, TASK-75365, V run in the emulator, nice 19, -j4, one job at a time)

Bytes: fork branch `fid/pvp-death-exp-r4`, tip `ffd5ffccf` (3 commits on upstream main `84a40e88c`; upstream main has since moved to `acc0a953c`, see the r5 block below), built in a throwaway detached worktree (Release, `D2_WERROR=OFF`), each mutant a temporary one-line edit of the `player_unit_killer` line in `World::death_penalty`, never committed, restored after each (0 dirty files), nothing pushed. Method as phase 2: 120,000 cases, killer kinds 0..4, differing rows per kind (`death_penalty.py game` vs `test_death_penalty --death-penalty`), purse column masked for kinds 2 and 3 only (kinds 0, 1, 4 compare all seven columns), mutant runs on seed 1, the unchanged control on seeds 1 and 7; "aborts" is the pins (`test_death_penalty` with no argument) returning nonzero.

| Run | Kind 0 | Kind 1 | Kind 2 | Kind 3 | Kind 4 | Pins |
|---|---|---|---|---|---|---|
| control r4, seed 1 | 0 | 0 | 0 | 0 | 0 | pass (rc 0) |
| control r4, seed 7 | 0 | 0 | 0 | 0 | 0 | |
| mA player test only | 0 | 0 | 0 | 70,172 | 0 | abort |
| mB owner test only | 0 | 0 | 70,172 | 0 | 70,172 | abort |
| mC skip for any monster killer (`kind == 1`) | 0 | 70,172 | 70,172 | 0 | 70,172 | abort |
| mD dying player excluded as the gold flag does | 0 | 0 | 0 | 0 | 70,172 | abort |
| mE no skip (the parent rule) | 0 | 0 | 70,172 | 70,172 | 70,172 | abort |
| mF owner test inverted | 0 | 70,172 | 0 | 70,172 | 0 | abort |

All six counts equal the phase 2 counts on the r2 bytes (including kind 4 compared on all columns). A first mC form (`kind == 0 || kind == 1`, skip for every killer) was also run: 0, 70,172, 0, 0, 0 and the pins abort; it is a different mutant than phase 2's mC and is not in the table. Other runs on r4 bytes: `pr_guard` (`tools/pr_guard.py upstream/main`) 0 FAIL, 0 WARN; `ctest -R '^test_death_penalty$'` passed (after rebuilding the restored source: the first ctest ran the stale mutant binary and aborted, which is the pins doing their job).

Not rerun on r4: `presubmit --quick` (phase 3, V run on r3: baseline-only FAIL; r4 adds one docstring-only commit to a Python oracle file, U that it changes nothing there, I expect 1 FAIL).

PROOF: complete (claim 0 on r4 seeds 1 and 7, six mutants abort on the r4 bytes, pr_guard 0/0, presubmit baseline-only FAIL (r3, phase 3), verifier r3 fixes closed (phase 4), two-player gate done (phase 5)). Not part of the verdict: a free slot under the cap of three open PRs.

### r5: the same three commits on upstream main `acc0a953c` (#1218 rite-exp merged), card pvpdeath6, V run

Fork branch `fid/pvp-death-exp-r5` (private remote only, never the GitHub fork), tip `7d0ff3054`: cherry-picks of `4e3dc15c6` -> `535e2fb6b`, `caea603c6` -> `bb1e9c240`, `ffd5ffccf` -> `7d0ff3054`; owner noreply identity, `Agent: Claude Code`, no Claude trailer. One conflict, the `tools/emu/README.md` death-penalty row (upstream added the Rite of Passage and corpse-award rows next to it): resolved by keeping both. `git range-diff 84a40e88c..ffd5ffccf upstream/main..HEAD`: commits 1 and 3 identical (`=`), commit 2 differs only in the README context; `travel.cpp` and `test_death_penalty.cpp` hunks are identical, so the six mutants are hunk-identical to the r4 run above (V, range-diff) and were not rerun on r5.

On the r5 bytes (rebuilt, Release, nice 19, -j4, one job; the 1-minute load was 32 when the job began, 36 during it, above the 30 rule: noted): claim 0 seeds 1 and 7, kinds 0..4, 120,000 cases each, rows differing 0 in all 10 runs (purse masked for kinds 2 and 3 only); pins pass; `ctest -R '^test_death_penalty$'` passed; `pr_guard upstream/main` 0 FAIL, 0 WARN. The r4 mutant table above stays the evidence for the claim hunk.

Beside #1218's award path (V read, `travel.cpp`): the new code is in `World::take_corpse_items` (`corpse.exp != 0` -> `rules::gain_exp`, 0x57fbb6), not in `death_penalty`. It needs no killer test of its own: a death by a player or a player's monster now leaves `exp_lost` 0, `make_corpse` is told 0, so `corpse.exp` is 0 and the award does not run, which is game.exe's result (the corpse is told nothing, stat 13 stays 0). No other caller of the experience block (L7).

PROOF: complete on r5 (tip `7d0ff3054`), same conditions as above.
