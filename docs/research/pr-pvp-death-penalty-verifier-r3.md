# Independent verifier: PvP / pet death takes no experience (fork branch fid/pvp-death-exp-r3)

> status: current, 2026-12-22 (Opus verifier, card pvpdeath3 TASK-75340). Verdict on the candidate in [pr-pvp-death-penalty-evidence-pack.md](pr-pvp-death-penalty-evidence-pack.md) and its body `docs/upstream/bodies/pvp-death-penalty-body.md`. Own reads and own harness choices (seed 3, 100,000 cases, all seven columns compared separately, purse difference checked against the pile). Read-only on the fork; nothing pushed or posted.

**Verdict: GO WITH FIXES** for the claim and the code. Posting stays blocked by gates outside this report: the open-PR cap (7 open by the account, `gh pr list --author @me --state open`, cap 3) and the "nothing else moved" gate (fix 6).

## Attempts to break the claim

| # | Attempt | Result | Tag |
|---|---|---|---|
| A1 | Disassembly of `FUN_00535ab0` (0x535ab0..0x535ae9) | null killer -> 0x535add (experience); `[edi]==0` -> 0x535ae5 (skip); `FUN_0058f0d0` 0 -> experience; `[eax]==0` -> skip. Matches the claim and the body table exactly. | V read, `disasm.py 535ab0` on the worker host |
| A2 | Disassembly of `FUN_0058f0d0` | returns 0 unless the unit is type 1 with `[+0x14]` -> `[+0x28]` record whose `+0x28` is non-zero; then `FUN_00552f60` with type `+0x2c`, id `+0x30`. So an object (type 2) or missile (3) killer takes the penalty. | V read, `disasm.py 58f0d0` |
| A3 | Does d2d's "no killer" collide with kind 0? | `Hero::Striker` defaults to `kind = -1` (`fight.hpp:322`); `actor->killer = std::exchange(actor->struck_by, {})` (`fight/setup.cpp:994`). A death with no striker is -1, not 0: no false skip. | V read |
| A4 | Monster id collision with a pet id (a wild monster misread as a pet, so a single-player Necromancer would skip the penalty) | pets and monsters share `spawning.next_monster_id` (`fight/setup.cpp:104`, `fight/summons.cpp:679`, `fight/deaths.cpp:643`); reset only in `new_game`. No collision found. | V read (S that no other id source exists: grep of `next_monster_id` only) |
| A5 | Can kind 0 carry the dying player's own id (kind 4)? | kind 0 is set from `player_blows` (`fight/tick.cpp:1296`, striker = `actor->id` of the striking hero, `strike.cpp:1704`) and from `-2 - 2*id` blows (`tick.cpp:1528`); both come from a hostile player's strike. Self not found. Reasoning in the pack is sound; the rule follows game.exe's type test regardless. | V read; unreachability S |
| A6 | Hireling as killer | `Fight::pet_owner` searches `hero->pets` only, not `merc`. A merc missile on a hostile player is credited to its owner as kind 0 (`land_on_player` uses `actor->id`; `missiles.cpp:1501..1503`), so the outcome equals game.exe's (hireling, owner type 0: skip). No merc melee on a player found. Not disclosed in the body (fix 3). | V read; "no merc melee" S |
| A7 | Purse-column mask justified? | Own seed 3 run, kinds 2 and 3: purse differs in 75,483 rows each and in every one `game purse - pile == d2d purse` (0 unexplained); bank, exp, told experience, goldlost and pile 0 differing. Kind 4: all seven columns 0 differing, no mask needed. | V run |
| A8 | Claim 0, own seed | seed 3, 100,000 cases, kinds 0..4: exp 0, told experience 0, all other columns 0 except the explained purse (A7). Game tells the corpse > 0 in 51,462 rows for kinds 0/1 and 0 rows for kinds 2..4; d2d the same. | V run |
| A9 | Pins compiled with asserts? | `tests/CMakeLists.txt` strips `NDEBUG` for the tests directory; `ctest -R '^test_death_penalty$'` passed after a rebuild of the target on tip `caea603c6`. | V read, V run |
| A10 | Mutants valid on r3 without a rerun? | The +/- lines of the claim commit `caea603c6` equal those of r2 `ed5db0bad` (components and tests), and the oracle commit `4e3dc15c6` equals `4387e4e0f`. The r2 mutant results carry over. Each mutant distinguishes at least one kind (pack phase 2 table); "owner test inverted" and "any monster" also flip kind 1, which the pins catch. | V read (`diff` of the hunks); mutants not rerun |
| A11 | Callers | `World::death_penalty` has one caller, `world/tick.cpp:716`. | V read |
| A12 | Authorship | both commits author `shatteredeagle` noreply, body ends `Agent: Claude Code`, no Co-Authored-By. Committer is `Claude <noreply@anthropic.com>`. | V read (`git log --format`) |

Harness hygiene note: the test binary on the worker host (`build/tests/test_death_penalty`, 22:28) was older than `travel.cpp` (22:36, restored after the parent run), so it was the parent build until this run rebuilt it. Results in the pack were taken before that; anyone rerunning must rebuild the target first (the body's "How to re-check" does).

## Fixes (numbered)

1. **(medium) Stale oracle docstring.** `tools/emu/death_penalty.py` still says "hooked are ... FUN_0058f0d0 (a monster's owner: none)". For kind 3 the hook returns a player block. Rewrite as "FUN_0058f0d0 (a monster's owner: none, or a player block for killer 3)".
2. **(medium) The mask is wider than needed.** Kind 4 matches on all seven columns (A7), so the mask applies to kinds 2 and 3 only. In the body, say kind 4 is compared on all columns, and give the check: on kinds 2 and 3 the purse difference equals the pile in every differing row (75,483 of 100,000 on seed 3).
3. **(medium) Hireling limit missing.** The checklist says the presubmit siblings WARN (it lists "not merc") is answered in the body; the body has no merc line. Add: "A hireling's own blow on a player is not a case: d2d credits a hireling's missile on a player to its owner (killer kind 0), so both skip; `Fight::pet_owner` does not list hirelings."
4. **(low) The d2d side of kind 3 is the victim's own pet.** `test_death_penalty.cpp` puts the pet on the dying hero's list (one hero in the test world), while the game side uses a separate owner block. The experience outcome is the same (any player owner skips). Say so in the body's harness sentence.
5. **(low) `FUN_0058f0d0` chain.** Body row: "follows monster data `+0x14`, `+0x28` to a record; with `+0x28` set, looks up type `+0x2c`, id `+0x30` (`FUN_00552f60`)".
6. **(high, gate) Nothing else moved.** The contract makes this a MUST. A two-player scenario is not needed for the minimal form: run the existing single-player d2ddet scripts on base and fix binaries (expected identical, since no kind-0 or pet killer arises there) and record it; keep the two-player gate as a Limits line. The coordinator decides whether the minimal form is enough; until then `PROOF: incomplete` stands.
7. **(low) Pack status lines are stale.** The pack's line 7 "Reason" and section 5 still say the fix is not written; update the header and Reason to phase 3 and add this report.

## Limits and body text

The body's claim, address table and Limits are true as far as A1..A12 reach, apart from fixes 2..5. No overclaim found: the reachability limit for kind 4 is worded as a limit; the object killer is tagged U and agrees with A2 (object type 2 takes the penalty in both). Open PR #1205 also edits `world/travel.cpp` (`take_corpse_items`, a different hunk): no textual conflict expected (S).

## Commands run (worker host, nice 19, one job, through the process wrapper)

`ninja -C build -j4 test_death_penalty`; `ctest -R '^test_death_penalty$'`; `disasm.py 535ab0`, `disasm.py 58f0d0`; `death_penalty.py gen 100000 3`; for k in 0..4 `death_penalty.py game` and `test_death_penalty --death-penalty`, compared per column with `paste` + `awk`. The 1-minute load was under 30 at the start and rose to about 48 from other work during the run.

## Files read

Fork (tip `caea603c6`): `components/game/world/travel.cpp`, `components/game/fight.hpp` (Striker), `components/game/fight/setup.cpp`, `fight/tick.cpp` (pet_owner, hurt_side, blows), `fight/strike.cpp` (land_on_player, pet_hits_player), `fight/missiles.cpp` (player_missile_hits), `fight/summons.cpp`, `fight/deaths.cpp` (ids), `world/tick.cpp` (caller, killer_name), `tests/game/test_death_penalty.cpp`, `tests/CMakeLists.txt`, `tools/emu/death_penalty.py`, both commits. This repo: the pack, the body, `docs/contracts/upstream-pr.md`, `docs/d2-1.14d-memory.md` (unit `dwType` at +0x00), card TASK-75340. Upstream (read-only): PR list, PR #1205 file list and diff.
