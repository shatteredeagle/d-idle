> status: current, 2026-12-17. The independent verifier report on `fid/death-corpse-exp-r2` (tip `11d2bdc82`), attached verbatim below this line (an Opus verifier, own scratch build, read-only on the fork). The follow-up (branch r3, the pack and the body) is in [pr-death-corpse-evidence-pack.md](pr-death-corpse-evidence-pack.md), section 10.

# Independent adversarial verifier: fid/death-corpse-exp-r2 (tip 11d2bdc82)

Verifier: Opus, did not write the change. 2026-12-17. Read-only on the fork; built in a scratch worktree (wt-verif-dc2, detached at 11d2bdc82, Release, ninja test_death_penalty), removed afterwards. Every job ran through tools/agentrun.sh (agent verif-dc2) at nice 19, one at a time; the worker-host load stayed between 16 and 31. game.exe sha256 631066c1...adaaf (matches the emulator's SHA256SUMS).

## Verdict: GO WITH FIXES

The claim holds (V run, V read). Not ready to post until fix 1 is done.

## Numbers reproduced (V run)

`death_penalty.py gen 120000 {1,7}` -> `game` -> `test_death_penalty --death-penalty | grep | diff | grep -c '^<'`. Both game.tsv files have 120,000 lines; the generator prints `DeathExpPenalty per difficulty (row +4): {0: 0, 1: 5, 2: 10}`.

| Tree / mutant | seed 1 | seed 7 | pins |
|---|---|---|---|
| claim (11d2bdc82) | 0 | 0 | rc 0 OK |
| d1 parent rule (same line as 85ea57c85) | 31,792 | 31,750 | abort |
| d2 always the loss | 31,838 | 31,776 | abort |
| d3 `>` to `>=` | 0 | 0 | pass |
| d4 `- low - 1` | 31,792 | 31,750 | abort |
| d5 `- low + 1` | 39,649 | 39,482 | abort |
| v6 (mine) `> low + 1` | 7,716 | 7,683 | **pass** (only the compare catches it) |
| v7 (mine) drop the `max(...,0)` | 0 | 0 | pass |
| v8 (mine) `> low - 1` | 0 | 0 | pass |
| v9 (mine) `min(loss, max(exp-low,0))` | 0 | 0 | pass |

Judgement:
- d3 and v8 are truly equivalent. When exp - loss == low, both branches give `loss`. game.exe uses `ja` (strict, 0x535a65), so `>` is the literal reading.
- v9 is an algebraically identical rewrite.
- v7 is equivalent only inside the generator's domain (exp >= low); see finding 4.

## Attempts to break it

1. **Read game.exe's own code** (`disasm.py 5359f0`, `535ab0`). The rule at 0x535a61..0x535a6f: e = exp - loss; if e >u low then told = loss; else told = exp - low (`jns`, otherwise 0) and exp = low + 1. loss = u32(pct * span) / 100, skipped when 0; level <= 1 is skipped. The d2d line matches this in the domain. A u32 wrap of exp - loss needs low < loss, which no level >= 2 has (level 2: low 500, loss <= 100). Result: no counterexample.
2. **Does the oracle start at the changed function?** On the d2d side, yes: it calls `World::death_penalty` itself. On the game side it starts at FUN_00535ab0, the entry that matches `death_penalty` (gold and experience), and runs FUN_005359f0 for real. Hooks: FUN_00535510 (drop), FUN_0058f0d0 (owner, forced to 0), FUN_005531c0 and FUN_005391e0 (only the EDX argument is captured). None of them hides the claimed arithmetic. **Pass.**
3. **Caller with unlisted behaviour (a real break, outside the line).** The oracle's default passes a null killer. I re-ran 2,000 cases of seed 1 with killer type 0 (a player) and with a monster whose owner (FUN_0058f0d0) is a player:

   ```
   player: 2000 cases, corpse told >0 in 0, experience changed in 0
   monster-no-owner: 2000 cases, corpse told >0 in 1028, experience changed in 1020
   pet-of-player: 2000 cases, corpse told >0 in 0, experience changed in 0
   ```

   FUN_00535ab0 skips FUN_005359f0 entirely on a death by a player or a player's pet (0x535ac4..0x535adb). d2d's `death_penalty` runs the experience block before its own `by_player` check, so it takes experience and sets `exp_lost` (fed to the corpse, travel.cpp:441) on PvP and pet deaths (V read travel.cpp 379..411; PvP is modelled: `by_player`, `pet_owner`, tick.cpp:714). The claim's line is right whenever the block runs; game.exe never runs it on these deaths. The pack's L5 ("a killing player not modelled by d2d") is wrong: d2d models it for gold.
4. **Generator domain.** exp is drawn from [low, high-1], and killer is none (killer=1 is never used in the documented commands). The cases exp < low and PvP / pet deaths are excluded. This is why v7 survives.
5. **"At most one point"** (V by algebra). In the changed branch, old = max(exp-low-1, 0) and new = max(exp-low, 0), which differ by 1 when exp > low and by 0 otherwise. This happens only for low < exp <= low + loss (the 5 / 10 percent band, Nightmare / Hell). d2d's return `told*75/100` moves by 0 or 1. Against game.exe's own return (L4, `(told/100)*75` above 1,048,576), one told point can move the return by 75. That is L4's deviation, not this claim's, but the body should not say "one point of returned experience" without that caveat.

## Findings

| # | Sev | Finding | Fix |
|---|---|---|---|
| 1 | **blocker (before push)** | All 3 commits have author AND committer `Claude <noreply@anthropic.com>`. The owner's commits on the fork are `shatteredeagle <26069301+shatteredeagle@users.noreply.github.com>` (V: git log). Commits 85ea57c85 and 9e10b1df6 also have no body and no `Agent: Claude Code` line, while the owner's earlier upstream commits carry one. The pack's gate 7 claim ("commits made on the noreply identity") is false. No Co-Authored-By found; bodies are within 3 lines. | Rewrite the author and committer to the owner's noreply identity, add `Agent: Claude Code` to each body, then re-run the differential on the new tip |
| 2 | medium | The PvP / pet-death path (attempt 3) is unlisted. d2d takes experience where game.exe does not. | List it under Limits, correct pack L5, and file it as its own candidate (separate claim and proof) |
| 3 | medium | The bundling decision. The contract's standing go (docs/contracts/upstream-pr.md, standing-go requirement) requires one claim per PR. Bundling with the 75 percent step (L4, V read only, no differential) would put the PR outside the standing go and wait on an unproven claim. | Post alone (the clean, proven, tiny claim). Make L4 its own PR once its differential exists |
| 4 | low | The generator excludes exp < low and non-null killers; v7 and the PvP path are invisible to it | Name the domain in Limits; optionally add `killer` 1 to the commands |
| 5 | low | The pin does not catch v6 (`> low + 1`); only the 120k compare does | Optionally add a pin at exp = low + loss + 1 |
| 6 | low | "At most one point" is true for told and for d2d's return, but not against game.exe's return above 1,048,576 (L4) | Add one sentence in the body |

Diff content: no game data, no decompiled listings, no secrets (V read of the full diff; addresses and FUN_ names only). Gates 4 (whole ctest) and the determinism hashes are not re-run by me.

## Stays U
- Whole ctest and det state hashes on r2.
- What FUN_005391e0 does with the told value beyond its argument (hooked).
- L4 (the 75 percent step).
- Joined-game (remote) deaths.
