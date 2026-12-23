# Evidence pack: fid/pierce-miss-r1, a failed to-hit roll leaves a Pierce row's missile flying (P11)

> status: REFUTED (verifier NO-GO, 2026-12-23). The claim that game.exe does not end a missile after a failed to-hit roll is wrong: game.exe ends it (FUN_005adf10 returns 2, the caller then calls FUN_00555600). The pack's `dead` field read 0x620bb0, a unit-room getter, and the harness dropped the return value, so the 61.7k parent diffs are a harness artefact. Do not post fid/pierce-miss-r1. Details: docs/upstream/verifier-pierce-2026-12-23.md; follow-up: card pierceharness, corrected live expectation: docs/probes/r5pierce-corrected-expectation.md.
> status (original, superseded by the line above): current (agent piercepack, 2026-12-23). Offline only (emulator on the worker host, no game, no live d2d). Nothing posted, branch on the private remote only. Standard: docs/process/upstream-pr-standard.md; contract docs/contracts/upstream-pr.md.

## Verdict

**PROOF: incomplete.** Two things were settled:

1. **P11 as written ("pierce rows follow the last-unit rule") is already done upstream.** Upstream main has `c335bb4fb` (2026-11-20, "a piercing missile passes only the unit it struck last (FUN_005a8730)"): `last_unit_rule()` no longer tests Pierce, and its unit test strikes two monsters in turn. The 2026-12-17 inventory rows (pack-inventory section 5 row 5, pr-queue row 5) are stale. This pack's harness also covers that rule against game.exe (below): 0 mismatches after the fix on the `struck` field of 508,923 contacts, so no deviation there. The queue note "P11 U / no deviation" holds for the last-unit rule only.
2. **A different, real deviation exists in the same function.** game.exe's FUN_005adf10 does not end a CollideKill missile whose attack-rating roll failed; d2d (`Fight::skill_missile_hits`) ends every CollideKill missile after its strike, hit or miss. Arrows and javelins that miss a monster vanish in d2d and fly on in game.exe.

## Claim

A Pierce row (arrows, javelins, throwing weapons: 28 rows qualify, listed by `tools/emu/pp_rows.py`) with ToHit and CollideKill, no hit function, no damage function, no explosion, no NextHit: when its to-hit roll (FUN_0057d9b0) fails, the missile is not ended; the pierce charge and the last unit are taken before the roll as for a hit.

## Chain (every link V run unless said)

| link | what | tag |
|---|---|---|
| FUN_005adf10 0x5adf9d..0x5adfae | NextHit state test, FUN_0064a470 (not the last unit), FUN_0064a400 (last unit := this one), before anything else | V read + V run |
| 0x5adff0..0x5ae02e | owner stat 0xa6 or 0x9c non-zero and the row Pierce: FUN_005ada80, missile stat 0x148 over 0 is decremented and the result becomes 2 (fly on), else 3; this is BEFORE the to-hit roll, so a miss costs a charge | V read + V run (pp_arrow.py, `left` field) |
| 0x5ae04c..0x5ae0c7 | row byte +0x18b (ToHit) set: FUN_0057d9b0; zero (miss): FUN_005adb00, event 0x5c0c30, AlwaysExplode (+0x18c) path, else `return 2` at 0x5ae0c7 without reaching 0x5ae193 | V read + V run (`dead=0` on every miss) |
| 0x5ae193..0x5ae1d2 | CollideKill (+0x186) and result bit 1: the missile's end (0x620bb0 and after) | V read + V run |
| d2d `skill_missile_hits` (missiles.cpp, upstream 4c5eb09ce) | after `strike` it spends a charge (`--missile.pierce`) else `return collide_kill`; the to-hit outcome never reaches it | V read + V run (before: 61,695 of 100,000 cases) |
| the to-hit roll itself (FUN_0057d9b0 vs `hit_chance`) | hooked in the replay: the d2d outcome of each contact is fed to game.exe, so the roll is NOT part of this claim | S (existing to-hit proofs), not re-proved here |
| charge count at launch (FUN_0059f940) | d2d's `seed_pierce` real, its count handed to game.exe as the missile's stat 0x148 | S (pierce_charges.py, merged) |

## Differential (V run, d2d-real against game.exe's own code)

- d2d side: fork branch `fid/pierce-miss-r1`, `tests/game/test_pierce_miss.cpp` (`--pierce-miss SEED N`): the REAL `Fight::launch` (seed_pierce), `Fight::skill_missile_hits`, `strike`, the owner's seed for the to-hit roll, real MPQ data (1.14d tables), a monster kind with Block 0 (a block is not a miss and stays outside the claim). Per case: one of the 28 rows in turn, 2..5 standing monsters, owner pierce 0 / 15 / 40 / 60 / 100 / 200 split over skill_pierce and item_pierce, 3..8 scripted contacts (units chosen at random, the same unit again one time in four), the struck unit, hit or miss, spent or not, charges left per contact.
- game.exe side: `tools/emu/pp_arrow.py` in this repo (the fork carries the same file as `tools/emu/pierce_miss.py`): per contact the filter at 0x5a8850 (FUN_005a8730) and FUN_005adf10 run for real; hooked and not the claim: owner, hostility, stat getters and setter (one dict), the to-hit roll (outcome from d2d), state store, hit event, damage roll (counts the hit), apply, the missile's end.
- Compared: every `S` line (`struck`, `hit`, `dead`, `left`), byte for byte.

| run | cases | contacts | mismatching contacts |
|---|---|---|---|
| parent (upstream 4c5eb09ce) seed 1 | 100,000 | 296,714 | **61,695** (one per case, 61,695 cases) |
| parent seed 7 | 100,000 | 296,604 | **61,734** |
| fix `a95f4eceb` seed 1 | 100,000 | 508,923 | **0** |
| fix seed 7 | 100,000 | 508,988 | **0** |

Every parent mismatch is the same: the game side has `dead=0`, d2d has `dead=1`, on a miss (`hit=0`); nothing else differs in any field (classified over the 2,000-case runs: 1,294 of 1,294). The fix run sees more contacts because the missiles now live on. That the `struck`, `hit` and `left` fields agree on all 1.02 million after-fix contacts is also the V run for "Pierce rows follow the last-unit rule" and "a charge is spent a struck unit, hit or miss".

Boundary coverage is by construction: every qualifying row, owner chance 0 and 200 (cap), charges 0 / more, repeated and alternating units. Case space is the product of those draws (not enumerable; the random run is the proof, > 100,000 cases twice).

Mutants (fix mutated, seed 1, 20,000 cases, tools/emu/pp_run.sh):

| mutant | result |
|---|---|
| M1 miss ends the missile again (= the parent rule) | killed: 12,346 mismatches |
| M2 charge not spent on a miss | killed: 55,446 |
| M4 `missed` counts a block too (`!blow.hit` only) | **equivalent in this harness (0)**: the harness uses a Block 0 monster; blocks are not covered (limit L3) |
| M5 a miss forgets the last unit | killed: 90,514 |

## Change (fork, 9 lines of code plus the test)

`Fight::strike(Missile&, ...)` returns `bool` (a ToHit row's roll failed: `info->to_hit && !blow.hit && !blow.blocked`); `skill_missile_hits` ends with `return collide_kill && !missed` after the pierce branch (charge first, as game.exe). Files: `components/game/fight.hpp`, `components/game/fight/missiles.cpp`, `tests/game/test_pierce_miss.cpp`, `tools/emu/pierce_miss.py`, `tools/emu/README.md` row. `tools/pr_guard.py upstream/main`: 0 FAIL, 0 WARN. Branch `fid/pierce-miss-r1` tip `a95f4eceb` on upstream `4c5eb09ce`, pushed to the private remote only.

## Limits (listed, not folded in)

- L1 Rows with a hit function or explosion (exploding / freezing / immolation arrows 4 and 9, plague javelin 2 and 3, lightning fury 20, exploding / ice javelin 44) and AlwaysExplode: on a miss game.exe skips the hit function (0x5ae0e6 is reached only on a hit) while d2d's burst branches precede the new check. Not in the claim; needs its own differential.
- L2 NextHit Pierce rows (Multiple Shot, Strafe): a miss calls FUN_005adb00 (state 0x56) in game.exe; d2d's NextHit branch is a separate path. Untested.
- L3 A block: game.exe decides it in the damage apply after the end decision (so a blocked arrow ends); the harness excludes blocking monsters (M4 equivalent). The rule `!blow.blocked` is V read only.
- L4 Other callers: `plain_missile_hits` (a merc's plain arrow; it returns true after any strike) and `player_missile_hits` (PvP) have the same shape; not changed, not tested. Likely the same deviation for the hireling archer (I).
- L5 The to-hit roll and the hit chance are fed from d2d; their equality is not re-proved (S).
- L6 A monster's own pierce rows (skeleton archers use the same flags) are outside the player-skill path used here.

## Why PROOF is incomplete

- R1 No independent verifier report yet (contract: a second pass by the Opus reviewer, not run).
- R2 One U: that real play shows the same (arrow passes a monster it missed, then hits the next). Lab card draft below.
- R3 `test_pierce_miss` reads the build's libraries at run time; the reproduce commands below build parent and tip separately.

## Reproduce (worker host)

```
cd <fork>/wt-piercemiss && git checkout 4c5eb09ce   # parent, then a95f4eceb (tip); cmake -DD2D_BUILD_APPS=ON -DD2D_BUILD_TOOLS=ON, ninja test_pierce_miss
bash tools/emu/pp_run.sh <build>/tests/test_pierce_miss 1 100000 <outdir>   # in the d2lod-bot repo; prints "mismatching contacts N"
cd <fork>/tools/emu && set -o pipefail; ../../build/tests/test_pierce_miss --pierce-miss 1 2000 | grep -E '^(C|X|S)' > d2d.txt && uv run python pierce_miss.py d2d.txt > g.txt && grep '^S' d2d.txt | diff g.txt -
```

## Lab card DRAFT (not filed; lane-lab)

Question: does an arrow that fails its to-hit roll keep flying in the live game, and does d2d (the lab binary built from the tip) match? Setup: an Amazon with a bow, a throwaway character, three Fallen (or any Block 0 kind) in a line 4 to 10 subtiles apart, `debug stat` raising a monster's defense so the hit chance is low (U: which verb sets monster defense; otherwise take the natural miss rate). Run: shoot a plain arrow 100 times at the first monster with `debug missiles` sampled each tick. Look for: a missile still listed after a "miss" line on the first monster and a later hit line on the second. Expected on the parent lab binary: the arrow disappears at the first monster after a miss; on the tip and in the real game it continues. Needs the fork verbs of docs/forkdbg.md; running a game is not part of this pack.

## Bot findings

None new: the bot does not model arrow pass-through or pierce charges (grep of `internal/` finds neither). B3 of docs/research/skamazon-trace.md (Pierce points in the multishot plan) predates upstream's charge change and was not re-read here (U).

## Matrix cell update (proposed text)

docs/research/sk-missile-trace.md and docs/research/skamazon-trace.md: add "D: a failed to-hit roll leaves a CollideKill missile flying (FUN_005adf10 0x5ae0c7), d2d ends it (V run, 61,695 of 100,000 cases; local candidate fid/pierce-miss-r1)". docs/decomp-queue.md note of 2026-12-22 and pack-inventory row 5 / pr-queue row 5: "P11 last-unit rule merged upstream c335bb4fb; the open P11 item is the miss path, pack docs/research/pr-pierce-evidence-pack.md".

## Posted log

Not posted.
