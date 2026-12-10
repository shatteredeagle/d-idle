# decomp61b: independent verification of the Fire Hit to-hit PR candidate (2026-12-10)

> status: current, 2026-12-10 (card decomp61b, Opus verifier, read-mostly: no game, no Go change, no fork change, nothing pushed or posted). Verifies decomp61 (branch `agent/decomp61`, doc `docs/research/decomp61-fire-hit-tohit-2026-12-10.md`, pending merge, cited by name) under the PR proof standard and the decomp58c lesson (start at the real entry, include the calls the real caller makes first).

Tags: **V run** game.exe's own code run under the emulator, or a d2d build run here; **V read** disassembly or source read; **I** inferred; **U** unverified.

## 0. Verdict: VERIFIED WITH CHANGES

1. **The deviation is real for the first roll of a swing** (V read, V run). Fire Hit's start function `FUN_005cae40` rolls `FUN_0057ec10` at `0x5caed3` and runs the S1 overlay `FUN_005a4f50(unit, 8)` at `0x5caf08` only after, and only on a hit. Read at the instant of the roll (inside `FUN_0057d9b0`, `0x57dba2`, eax = stat 0x13 just fetched), from the think's entry `FUN_005dead0(game, unit, 14, 156, target, 0, 0)`: Normal Sand Raider 1 rolls with **213** (+ bonus 20), not 305. d2d (`s1_strike`) uses `to_hit_s1`: 305.
2. **The proposed one-line fix is wrong for Sand Raiders 6 to 10 (blocker for the PR as drafted).** Their Skill1 sequence is `seq_sandraiderflurry`, three event rows, not `seq_firehit` (one). Fire Hit's do function `FUN_005caf30` applies the queued record and then runs the start function again, so each later hit of the flurry is rolled by a new `FUN_005cae40` call, and the S1 overlay of an earlier hit is still on the unit (it is removed only when the mode ends). Measured (V run, section 2): roll 2 and roll 3 use **S1's rating (855) as soon as any earlier roll of the same swing hit**, A1's (513) only while every earlier roll missed. d2d today: S1 for all three; with decomp61's change: A1 for all three. Both are wrong for those rows; the fix overshoots (illustrative, section 3: 1.12 hits per flurry with the change against 1.22 in game.exe and 1.42 in d2d today).
3. **decomp61's "30 of 30 before, 0 after" is a static check** of the rating `s1_strike` returns against the first roll's rating; it never ran a swing on the d2d side and could not see the flurry's later rolls. Re-run here on the shipped line: section 4.
4. **The upstream test describes the old rule**: `tests/game/test_s1_strike.cpp` asserts `stats.to_hit == 90 + 20 + 3 * 10` (the S1 rating) for a Skill named `fire_hit` (V read). It still passes with the change (its Skill never sets `srvstfunc`, and its asserts are compiled out under NDEBUG; V run, section 4), so it is not a CI failure, but the PR must update it to the real rule.
5. Jab (`FUN_005db2d0`): overlay at `0x5db358` before the roll at `0x5db36c`; the instant read gives 126 for Scarab 1 (S1TH 95 > A1TH 94 at level 14, spawn value 125): d2d's S1 is right (V read, V run). Not touched.
6. Upstream has not fixed or changed it: `s1_strike` and its call site are byte-identical on upstream main (`c4a656da1`, 2026-12-10), the shipped line `didle/line-20261209` and decomp61's base `32caac44` (V read); no upstream PR mentions Fire Hit (gh search, read-only). The scratch change merges cleanly onto upstream main and onto the line (`git merge-tree --write-tree`, section 5).

**Recommended fix shape (replaces decomp61 section 6):** per swing, Fire Hit rolls with A1's rating until a roll of that swing has hit, then with S1's. In d2d: a per-monster flag reset where `seq_done` / `seq_once` are reset (mode start, `ai.cpp` lines 1261 and 1365 on upstream main), set when a Fire Hit strike's to-hit roll succeeds, and `s1_strike` choosing `to_hit_s1` when it is set, `to_hit` (A1) when not. For `seq_firehit` rows (Sand Raiders 1 to 5, every Act 2 / Act 3 placement) this equals decomp61's one-liner; for the flurry rows (6 to 10, Act 5 Nightmare / Hell only, levels.txt `nmon*`) it is the only form that matches. Update `test_s1_strike.cpp` with two cases (first roll A1; after a hit S1) and say in the PR text which bit sets the flag (`FUN_0057ec10`'s bit 0; whether a blocked hit sets it is U, see section 6).

## 1. game.exe side, read (V read, `tools/emu/disasm.py` of the upstream emu checkout)

| Address | What | Order |
|---|---|---|
| `0x5cae8f` | attacker is a player (`[unit] == 0`): `FUN_005d7ea0`, a different path | monsters go on |
| `0x5caec4` | `FUN_006449f0(unit, skill, level, 0)`: the skill's to-hit as points | 1 |
| `0x5caed3` | `FUN_0057ec10(target, bonus)`: the to-hit roll | 2 |
| `0x5caede` | bit 0 clear (miss): skip to the builder, no overlay | |
| `0x5caf08` | `FUN_005a4f50(unit, 8)`: S1 overlay (rating, damage, elements), hit only | 3 |
| `0x5caf1c` | `FUN_0057dbf0`: build and queue the record | 4 |
| `0x57db93`..`0x57dba2` | in `FUN_0057d9b0` (monster branch of the roll): `FUN_00625480(unit, 0x13, 0)` = the attack rating read at the roll | |
| `0x5db343` / `0x5db358` / `0x5db36c` | Jab: bonus, then overlay (only when `[unit] == 1`, a monster), then the roll | overlay first |

Every caller of `FUN_005a4f50` in the image (linear sweep, `disasm.py --all`, `call 0x5a4f50`): `0x5a7d39` (the generic mode change, edx = the mode), `0x5caf08` (Fire Hit, after the roll), `0x5cebbd` (Smite: mode 5 then the roll at `0x5cebe4`; the other branch at `0x5ceba8` is a sure hit), `0x5cfcca` (Charge's do `FUN_005cf900`: after `0x5cfc21`, but that roll runs only for a player attacker; a monster's charge is flags 9, sure hit), `0x5d9c95` (Leap, mode 4), `0x5db358` (Jab, before the roll). So Fire Hit is the only monster skill whose roll comes before its own overlay. The other 30 callers of `FUN_0057ec10` roll with whatever overlay the mode set; a sequence (mode 14) sets none beyond the unit's own A1 state (instant read 213 = spawn value). There is no monster "Lightning Hit" or "Cold Hit" skill in 1.14d Skills.txt (D: grep of `skills.txt`); monster elemental melee rides the S1 / A2 mode overlays, which come before the roll. Answer to "why only Fire Hit": it is the only skill whose overlay follows the roll.

## 2. game.exe side, run (V run)

Own probe (`d61b_instant.py`, text in section 7; run from the upstream emu checkout as decomp61's `d61_run.sh` does; about 7 s a case). Start exactly as the think does: `FUN_005dead0(game, unit, 14, Skill1, target, 0, 0)`, then the event runner `FUN_005414d0` frame by frame. Only hook: `FUN_00554200` -> 1 (two monsters). Not hooked: the roll. A code hook at `0x57dba2` reads eax (stat 0x13 at the roll) and `[ebp+8]` (bonus); hooks at the return addresses `0x5caed8` / `0x5db371` read the roll's bit 0; target life is read around each frame.

- `sandraider1 0 4 300` (Normal, level 13, target defence 300): every swing `(f0 AR 213 bonus 20 hit 1)`, then `(f6 AR 305)` = the second record built after the event, never applied (seq_firehit has one event row). With defence 3000: a swing whose first roll missed rolls its f6 record at 213; one that hit, at 305. One life loss per swing, at frame 6.
- `sandraider6 0 6 300` and `0 6 3000` (Normal table level 33, AR A1 513, S1 855, bonus 70): rolls at f0, f6, f14, f25; life losses at f6, f14, f25 (three hits per flurry when they land). Swing 0 of the 3000 run: `f0 513 miss, f6 513 hit, f14 855 hit, f25 855 miss`; swing 2: four misses all at 513; swing 3: `f0 513 hit, f6 855, f14 855, f25 855`.
- `sandraider6 1 3 1500` (Nightmare, level 36, 1107 / 1845): same pattern (`f0 1107 miss, f6 1107 hit, f14 1845, f25 1845`).
- `scarab1 0 3 300` (Jab): rolls at f4 and f10 both at 126 (overlay first).
- decomp61's own game dump `d61_ar_game.py` re-run here: 72 lines, identical to `data/decomp61-ar-game.txt` on that branch (V run).

## 3. Who the change touches (D: monstats.txt / levels.txt of the patched stack; V run for the ratings)

Fire Hit (Id 156, srvstfunc 42) is carried only as Skill1 by `sandraider1`..`sandraider10`; no other row, no other slot. `srvstfunc 42` is Fire Hit only.

| Rows | Sequence | Event rows | Placed in | Game rule | decomp61 change |
|---|---|---|---|---|---|
| sandraider1..5 | `seq_firehit` | 1 | Act 2 sewers, harem, palace basements, Desert 4; Act 3 Kurast 4 (all difficulties) | A1 for the one applied roll | right |
| sandraider6..10 | `seq_sandraiderflurry` | 3 | Act 5 Ice Cave 1 / 2A, Temple 2, Baal Temple 1, Throne Room, `nmon*` only (Nightmare / Hell) | A1 until a hit in the swing, then S1 | wrong after a hit |

Illustrative hits per flurry (proven `FUN_0057d9b0` formula, bonus included, hero level and defence made up: I): Nightmare Sand Raider 7 (1107 / 1845, bonus 110) on a level 50 hero with 1500 defence: game 1.22, d2d today 1.42, with the change 1.13. Hell (4086 / 6810, bonus 150), hero 85, defence 6000: game 1.20, d2d today 1.42, change 1.09.

## 4. d2d side, rebuilt on the shipped line (V run)

The fork checkout here is on another branch, so the line was exported, not checked out: `git -C ~/d2d-lab/fork/src archive didle/line-20261209 | tar -x -C ~/.cache/decomp61b/line`; configured `cmake -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_BUILD_APPS=ON -DD2D_BUILD_TOOLS=OFF -DD2D_BUILD_TESTS=ON -DD2D_BUNDLED_FFMPEG=OFF`; built the six `tests/lib*_shared.so`, `tests/test_s1_strike` and `tests/test_monster_ai` at nice 19. Then decomp61's own differential pointed at that build: `tools/emu/d61_ar_run.sh OUT ~/mmtab ~/.cache/decomp61b/build` (game side re-run fresh), once as exported and once with decomp61's change applied to `components/game/ai.cpp` (`s1_strike`, the scratch file `~/.cache/decomp61/up/components/game/ai.cpp` diffs from `32caac44` only there).

Results (V run; line export `didle/line-20261209`, the same `s1_strike` text as upstream main):

| d2d build | `d61_ar_cmp.py` counts (68 cases, no d2d line for `act2guard3`) | `tests/test_s1_strike` | `tests/test_monster_ai` |
|---|---|---|---|
| line as shipped | A1 0, S1 0, bonus 0, **ROLL 30**, DMG_S1 0, DMG_after 0 | pass | pass |
| line + decomp61 change | A1 0, S1 0, bonus 0, **ROLL 0**, DMG_S1 0, DMG_after 0 | pass | pass |

So decomp61's counts reproduce on the shipped line. What they measure is the rating of the first roll only (`d61_ar_d2d` calls `s1_strike` once per row, no swing), which section 2 shows is right for rows 1 to 5 and for the first flurry roll of rows 6 to 10 only. `test_s1_strike` still passes with the change, even rebuilt with asserts on (`-UNDEBUG`; the Release and RelWithDebInfo test builds define NDEBUG, so its `assert`s are compiled out in CI): the test's `fire_hit` Skill never sets `srvstfunc`, so the changed branch is never taken. The test is not a CI blocker, but it then documents the old rule under the name Fire Hit.

## 5. Upstream state and rebase (V run)

- `git log upstream/main -S s1_strike -- components/game/ai.cpp`: last touched by `5eb169ae1` (header move) and `79fe1e599` (2026-11-03, the maintainer's "Fire Hit and Jab roll with the skill's to-hit", which added `test_s1_strike.cpp` asserting the S1 rating). Nothing after; the hunks are identical on `upstream/main` `c4a656da1`, `didle/line-20261209` and `32caac44`.
- Scratch clone (`git clone --shared`), commit of the change on `32caac44`, then `git merge-tree --write-tree upmain fix` and `... line fix`: both clean.
- `gh pr list -R <upstream> --state all --search "Fire Hit"`: no PR on this rule (read-only search).

## 6. What a maintainer would reject (findings, ranked)

- **Blocker: the flurry rows.** The one-liner makes Sand Raiders 6 to 10 roll later flurry hits at A1 when game.exe uses S1 after a hit (section 2). Fix shape in section 0.
- **Medium: the existing test.** `tests/game/test_s1_strike.cpp` (the maintainer's own, `79fe1e599`) asserts the S1 rating for a Skill it calls `fire_hit`; it passes either way (no `srvstfunc`, asserts off under NDEBUG), so a reviewer reads it as contradicting the PR. Set `srvstfunc = kFireHit` there and assert both rules.
- **High: the evidence named in the PR text.** "68 cases, 30 differ before, 0 after" compares a static rating, not a swing; the maintainer's standard (their oracle scripts) is a run of the real chain. Cite the instant read at `0x57dba2` from `FUN_005dead0` (section 2) and the three-roll flurry trace, not the table compare. Also say that the second record of `seq_firehit` (rolled at the event at the S1 rating) is built and dropped, so it does not matter.
- **Medium: which bit sets the flag.** Bit 0 of `FUN_0057ec10`; decomp61 Q5 saw a reducer after the roll (block at `0x57ece1` is the candidate). Whether a blocked roll leaves bit 0 set (and so applies the overlay) is U; d2d's `monster_blow` must set the flag on the same condition. One emulator case with a blocking target settles it before posting.
- **Low: comment wording.** The current comment above the call (`ai.cpp` "Fire Hit ... at the skill's to-hit (s1_strike)") needs the same correction; the draft's comment in `s1_strike` is fine for rows 1 to 5.
- Not a reason to reject but worth a line: the hit is decided at the swing's start in game.exe and at the event in d2d (decomp61 D2); the PR should not claim it fixes timing.

## 7. Probe text and commands

`d61b_instant.py` (run as `cp d61b_instant.py <upstream checkout>/tools/emu/ && cd there && D2_MPQ_DIR=... D2_PATCH_INSTALLER=... venv/bin/python d61b_instant.py TABLES MONSTER DIFF SWINGS DEFENCE`): spawn the monster with decomp61's rig (`mm_launch.G`, `g.unit`, target a zombie one cell away, its defence and life set: setup writes on a probe unit), hook `FUN_00554200` -> 1, `UC_HOOK_CODE` at `0x57dba2` recording `(eax, [ebp+8])` when `ebx` is the attacker, at `0x5caed8` / `0x5db371` recording `al & 1`, then per swing `e.call(0x5dead0, 14, sid, t, 0, 0, ecx=game, edx=unit)` and `FUN_005414d0` per frame until the mode leaves 14, reading the target's stat 6 before and after each frame. The script stays in the scratch directory (this card owns the doc only); its full text can be pasted into a follow-up card's `tools/emu`.
