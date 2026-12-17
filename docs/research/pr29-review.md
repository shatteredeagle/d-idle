# Review of community PR 29 (player block recovery differential, D2), draft for the owner

> status: current (card pr29review, TASK-74867, 2026-12-17). Docs only. Nothing was posted to GitHub: no comment, review or approval. The PR was read with `gh pr view 29` and `gh pr diff 29` (read only). Contributor: GitHub handle `chuckado` only.
> Author: Claude (agent pr29review). Tags: V read = read in a file this run, V run = observed running, U = not checked.

PR 29 adds `docs/research/playerdef-diff-block.md` (110 lines) and `tools/emu/playerdef_blk.py` (228 lines), one commit, trailer `Agent: Antigravity`. It reports a differential of player block recovery ticks (D2 of `docs/research/playerdef-trace.md`): game.exe 1.14d's `FUN_00623f50` (mode 9, entered at `0x624020`) and `FUN_005539b0`, run in Unicorn through upstream `emu.py`, against a Python port of d2d at `d4533c915`; 200,000 cases (seeds 20261104 and 20261105).

## 1. Files read

- PR: `gh pr view 29`, `gh pr diff 29` (both new files in full).
- `docs/research/playerdef-trace.md` (D2 row, section 6 item 2, R6, K10), `docs/research/playerdef-diff-20261104.md`, `docs/research/playerdef-diff-resist-dr.md` (header), `docs/upstream/drafts/hitrec-modes.md`, `docs/upstream/bodies/hitrec-modes-body.md`, `docs/upstream/verifier-p03-p05-2026-11-14.md` (line 92), `docs/upstream/verifier2-p03-2026-11-14.md`.
- `tools/emu/block_len.py`, `tools/emu/playerdef_resist_dr.py` (header and import), `tools/ci/check.sh`, `AGENTS.md` (community rules), `lanes/decomp/CLAUDE.md`.
- d2d source, read only, under the lab scratch checkouts (`components/rules/combat/combat.cpp`, `combat.hpp`, `components/game/fight/setup.cpp` of a 2026-12 tree that carries `block_rate`). Also `tools/emu/emu.py` exists in those trees (not opened).

## 2. Claims table

| # | Claim in the PR | Evidence | Tag |
|---|---|---|---|
| C1 | `combat.cpp:614` says "Negative FBR: not read (U)" | The same comment exists in the local tree, but at `combat.cpp:609` (the comment block 607-609, `block_rate` 610-612, `block_ticks` 614-617). `d4533c915` is not an object in any local checkout (`git cat-file` fails; several scratch trees are not git repos), so the exact line numbers cannot be matched. A shift of 5 lines between trees is normal. | text V read, line numbers U |
| C2 | `block_rate` is `std::max(speed * (50 + effective_speed(fbr) + (holy ? 50 : 0)) / 100, 1)` (signed) | Local `combat.cpp:610-612`: identical text. | V read (local tree) |
| C3 | `block_ticks` = `max((frames*256-1)/rate, 1) + 1` | Local `combat.cpp:614-617`: identical. | V read |
| C4 | Wired at `setup.cpp:809-811` | Local `setup.cpp:809` calls `block_ticks(anim.frames, anim.speed ? anim.speed : 256, fbr, state_of("holyshield") != nullptr)`; line number matches. | V read |
| C5 | `effective_speed` at `combat.hpp:140`, `get_hit_rate` at `combat.cpp:584-588`, `tick.cpp:1377` | Local `combat.hpp:138` (it has a `cap` parameter, default 120, the same result for the default); `get_hit_ticks` is at 600-605 locally, so `get_hit_rate` lies above that; I did not open `tick.cpp`. | line numbers U |
| C6 | Standard FBR (>= 0): d2d `d4533c915` has 0 rate and 0 tick diffs against game.exe in 160,000 cases | The d2d arm is a Python port, and the game arm needs the MPQs, `unicorn` and upstream `emu.py` at the pin; not run here (no game data on this box, nothing heavy). Consistent with our own V run: `docs/upstream/drafts/hitrec-modes.md` line 19 has the compiled `test_hit_recovery --block-length` at 0 of 34,314 against the closed form, on domain FBR 0..300. | V run by the contributor, not reproduced here; consistent with S |
| C7 | Old `speed_frames` has 126,733 tick diffs of 160,000 | Matches the direction of `playerdef-trace.md` D2 (S, numbers were U there). First case checked by hand: frames 12, speed 240, fbr 0: rate 120, `(12*256-1)/120 = 25`, +1 = 26, as stated. | V by arithmetic on one case; the count not reproduced |
| C8 | Negative FBR: game.exe takes unsigned 32-bit product, `/100`, clamp `0x7fff`, so factors below 0 give rate 32767 and 2 ticks | Arithmetic of the port checked: speed 345, fbr -50: effective -85, factor -35, unsigned product 42,949,552, `/100` over the clamp, rate 32767, ticks `max((9*256-1)/32767,1)+1 = 2`. This confirms the PR's example, not that game.exe does it. Our drafts say only "U for game.exe's unsigned wrap" (`hitrec-modes.md` line 27; `verifier-p03-p05-2026-11-14.md` line 92). | V run by the contributor, not reproduced; port arithmetic checked |
| C9 | Negative FBR is "unreachable in vanilla play" | No evidence given. Stat 102 can in principle be negative only through some item or curse source; not checked in the MPQ tables. | U (should be tagged I or U) |
| C10 | The proposed fix with `if (rate <= 0) return 1;` matches game.exe | The PR's `d2d_fixed` returns early when `product // 100 == 0`, i.e. `speed * factor < 100` (not only when the factor is 0). That is reachable at one point of the domain: fbr -35 (`E(-35) = -49`, factor 1), non-holy, speed 64..99. Holy gives factor >= 2 (`E(-54) = -98`) and speed >= 64, so rate >= 1. The generator hits that point almost never (fbr -35 only through the one `randint(-119, -1)` slot, speed < 100 only through the 30 % uniform draw: about 0.2 expected cases per seed, so essentially unsampled). The 1 tick there is carried over from `get_hit_ticks`; whether game.exe guards a rate of 0 or divides by it is UNVERIFIED. | U |
| C11 | `fbr == -120` excluded (divide by zero in `FUN_00621740`) | Stated as a limit; `effective_speed` has the same guard in d2d (`speed != -cap`). What game.exe does at -120 (a crash or a trapped divide) is not tested. | U (stated honestly) |
| C12 | Hooks stub only stat 102 and state 0x65; `(frames, speed)` passed directly | Stated in section 7 of the doc; same pattern as `block_len.py`. | V read |

## 3. Consistency with our docs

- `playerdef-trace.md` D2 (S/U): the PR upgrades the numbers to a native run and agrees on the shape (50 + E(FBR) + 50 with Holy Shield). No contradiction. D2 was already fixed upstream by our own `hitrec-modes` PR (`block_rate` / `block_ticks`; its draft says negative FBR is outside the run and floors at 1, U). The PR's "D2 closed in d4533c915" is therefore a re-verification of our work, on a wider domain (speed 64..512, frames 2..12, FBR 0..300).
- The PR's item "D2b" (negative FBR: wrap to rate 32767) is new and is the one claim that changes a rule; it is the same unsigned wrap `get_hit_rate` already carries. If true it is a sub-case of our U in `hitrec-modes.md` line 27.
- The PR doc says `playerdef-diff-20261104.md` and `playerdef-diff-resist-dr.md` precede it; both exist. The last one has the same author header and the same game.exe SHA; consistent.
- `playerdef-trace.md` R6 (live drill for D2) is referenced as unchanged; fine.

## 4. Harness, CI and hygiene

- Needs files outside the PR: `emu.py` from upstream `psi29a/d2decomped` at the pin (on `PYTHONPATH`), `unicorn`, game.exe and the MPQ directory. Our repo has no `tools/emu/emu.py`; sibling harnesses (`playerdef_resist_dr.py`) use the same `import emu` pattern, so this matches the existing convention. Not self-contained, which is expected.
- CI: no Go or `tools/ci/check.sh` step runs `tools/emu/*.py` (grep of `tools/ci/check.sh` and the workflows finds only listed `tools/*` checkers); the import of `emu` is inside `main()`, so merely compiling the file does not fail. `gamecode_guard.sh` is clean per the PR; the doc has `FUN_` names, addresses and one-line formulas, no listings (V read of the diff).
- Hygiene: my grep of the diff for home paths, IPs, `.lan`, mail addresses, tokens and keys found nothing. The game.exe SHA256 is a hash of a public build, not a secret. The author header names a first name next to the handle; I do not repeat it.
- Community rules (`AGENTS.md`): own identity (not `Claude`), `Agent: Antigravity` trailer present, `Author:` header present in the doc, tags V / U present and the compiled d2d probe marked U. Small gap: C9 has no tag, and the doc uses its own V-read definition (reading upstream d2d source), which is acceptable.

## 5. Findings

1. No factual error found in the standard-FBR result; it agrees with our compiled-d2d V run.
2. The negative-FBR claim is plausible and the port arithmetic checks, but it is the contributor's emulator result; I did not reproduce it (no game data, no unicorn, nothing heavy). An independent run of `playerdef_blk.py 100000 20261104` on the worker host would settle it (a lab job, needs the owner's go for the host).
3. Line numbers cannot be matched to `d4533c915`; the text matches a later-or-similar tree. Ask the author to confirm them at the pin (cheap).
4. "Unreachable in vanilla play" needs a tag (I) or a source.
5. The proposed `rate <= 0` branch is reachable only at fbr -35, non-holy, speed 64..99, and essentially unsampled by the harness; its 1-tick result is UNVERIFIED on game.exe. The PR should say so or add a hand case there (a targeted lab run is card pr29run, TASK-74875).
6. No bot finding is added (the bot has no block model, B3 of `playerdef-trace.md`).
7. Matrix cell proposal: `playerdef-trace.md` D2 row, "U (numbers)" becomes "V run (community PR 29, native, 160,000 cases) for FBR >= 0; negative FBR: V run by the contributor, not reproduced here".

## 6. Draft review text (for the owner; NOT posted)

Recommendation: approve with small asks (comment-only changes, no code change needed).

> Thanks, this is a clean differential and it agrees with our own compiled check on the standard range (0 of 34,314 against the closed form). I read both files, the harness imports `emu` the same way our other `playerdef_*` scripts do, and nothing in the diff trips the game-code or leak guards. Small asks before merge:
> 1. Please confirm the line numbers cited for `combat.cpp` and `setup.cpp` at `d4533c915`; I could only match the text, not the numbers, against the trees I have.
> 2. "Unreachable in vanilla play" for negative FBR has no source; please tag it I (inferred) or cite where stat 102 can go negative.
> 3. Please note that the `rate <= 0` branch of the proposed fix is reachable only at fbr -35 (non-holy, speed 64..99) and the harness almost never samples it, so the 1-tick result there is carried over from `get_hit_ticks` and not shown on game.exe. A hand case for that point would settle it.
> 4. The negative-FBR wrap is the interesting new claim; we have not reproduced it yet and will run the harness on our side before treating D2b as settled.

## 6b. Ready-to-post GitHub review comment (comment-only; NOT posted, the owner decides)

> Thanks for this, it is a clear differential. On the standard range (FBR 0..300) it agrees with a separate check we ran against the closed form (0 of 34,314 differences), the harness uses the same `emu` import pattern as the other `playerdef_*` scripts, and nothing in the diff looks like game code or private data. The negative-FBR wrap (D2b) is the interesting new claim; we have not reproduced it yet. A few small asks, none of them blocking the research:
>
> 1. Could you confirm the line numbers cited for `combat.cpp` and `setup.cpp` at `d4533c915`? The quoted text matches what we see, but the numbers differ by a few lines in the tree we compared (for example the "Negative FBR: not read" comment).
> 2. "Unreachable in vanilla play" for negative FBR has no source. Please mark it as inferred, or cite where stat 102 can go negative.
> 3. In the proposed fix, `rate <= 0` is reached only when `speed * factor < 100`. In the tested domain that is fbr -35, no Holy Shield, speed 64..99, and the generator almost never samples it. Please say so in the doc, or add a hand case there, since the 1-tick result is carried over from `get_hit_ticks` and not shown on game.exe.
> 4. The `fbr == -120` exclusion is stated honestly; it would help to say that game.exe's behaviour at that value is untested.
>
> We plan to re-run the negative-FBR arm on our side before treating D2b as settled. Thanks again.

## 7. Not checked

The emulator run itself (needs game data, `unicorn`, upstream `emu.py`); `tick.cpp:1377`; the exact tree at `d4533c915`; whether game.exe traps at `fbr == -120`; stat 102 source reachability.
