# Act 3 FetishAura: game.exe never applies it, d2d is correct by omission (2026-12-07)

> status: current. Closes risk #1 and D1 of [act3-monster-fidelity-2026-12-06.md](act3-monster-fidelity-2026-12-06.md) (F1, F3, B3 there). Card TASK-7701. No game run, no Go change, no fork change.

## 1. Verdict

**Not as described.** The audit read D1 as "game.exe puts an attack-rate state on the fetishes around a Fetish Shaman, d2d never does, so Flayer packs hit slower in d2d". Running game.exe's own `FUN_005ce670` (skill FetishAura, srvdofunc 111) in the emulator shows the function **applies the state to nobody**: its two filters contradict each other (section 3). d2d has no do-function for it and never casts it, which gives the same result. **No deviation, no PR candidate, no fork patch.** The audit's D1, its F1 / F3 verdict part "pack leader's FetishAura missing" and B3's "optimistic by D1" fall away (section 8 gives the replacement text).

## 2. Questions (Q1..) and what answers them

| Q | Answer | Address / source | Tag |
|---|---|---|---|
| Q1 | What does the skill row say? | Skills.txt `FetishAura` Id 177, srvdofunc 111, aurarangecalc ln12, Param1 10 (base stat mod), Param2 50 (duration per level), Param3 5 (stat mod per level), Param4 10 (base range, +2 per level); States.txt `fetishaura` id 25, stat `attackrate`, overlay `fetish_aura`; MonStats `fetishshaman1..8` Skill2 = FetishAura at Sk2lvl = rank (1 to 5) | D |
| Q2 | Which stat is "attackrate"? | ItemStatCost id 68 (`attackrate`, UpdateAnimRate 1), not stat 19 (to-hit) and not 93 (IAS). A plain spawned monster reads **100** on it (all 14 classes x 4 spots x 3 ranks x 3 difficulties) | D, V run |
| Q3 | What does the applier write when it works? | `FUN_0056ebe0(skill 177, level L, stat 0x44, state 0x19, 0)`: stat value = Param1 + (L-1) x Param3, duration = Param2 x L. With the filter patched open (Q5) a spawned fetish reads 100 -> **115 / 120 / 125** at FetishAura level 2 / 3 / 4 and state 0x19 on | V run (counterfactual) |
| Q4 | Which classes does the target filter pass? | `0x5ce71f..0x5ce735`: class id 0x8d..0x91 (141..145 = fetish1..5) and 0x18c..0x190 (396..400 = fetishblow1..5). Not bonefetish, not the shaman, not fetish6..8 (Nightmare/Hell ids 656+) | V read, V run (patched run: fetish1..5 and fetishblow2 take the state, bonefetish2/4, fetish6..8, fetishshaman3, zombie1, skeleton1 do not). The audit's "0x73 to 0x77" is the operand `0xffffff73` (minus 0x8d), not a class range |
| Q5 | Does it ever apply the state? | **No.** `FUN_005ce670` skips a unit when `FUN_00554200(caster, unit)` is non-zero (0x5ce714: `test eax,eax; jne` to the loop increment), and `FUN_005c3420(caster, unit)` returns 1 only when `FUN_00554200(caster, unit)` is non-zero (0x5c348c..0x5c349c: `neg; sbb; neg`). `FUN_00554200` is the same call with the same arguments both times (ecx game, edx caster, stack unit): 1 when `FUN_00650d70` (the alliance test) says not allied, 0 when allied or the same unit. So a unit is either skipped by the first test (hostile) or fails the second (allied). | V read; V run: natural game.exe 504 (shaman, unit) pairs, state 0 on every one; ally test forced to "hostile" 504 pairs (554200 = 1, 5c3420 = 1 on every one), state 0 on every one |
| Q6 | Is the contradiction the only blocker? | With one patch, the two bytes of the `jne` at 0x5ce716 replaced by `nop nop`, plus the hostile ally test, 72 of 168 pairs (the six fetish / blowgun classes x 4 spots x 3 ranks) get state 0x19 and the stat of Q3 | V run (counterfactual; emulator memory only) |
| Q7 | Does d2d cast it? | head `32caac4` (shallow clone, 2026-12-07): `components/game/ai.cpp:939` lists FetishAura among the skills no think casts ("auras"); no `kFetishAura` do-function; grep for `fetishaura` in components/ and apps/ finds nothing else | V read |
| Q8 | If it did work, would d2d's cadence already handle it? | `fa_rate.sh`: FUN_00623f50 (game.exe) vs the head's `test_mode_rates`, classes 142..144 and 397..399, A1, stat 68 = 100 / 115 / 120 / 125 / 150: **30 cases, 0 differ**; rate 256 / 294 / 307 / 320 / 384 (+15 / +20 / +25 percent attack speed) | V run |
| Q9 | Does anything else set state 0x19? | Skills.txt / MonStats / States.txt name `fetishaura` only in the FetishAura row, the Shaman rows and the state row (grep over the three tables). Callers of `FUN_0056ebe0` with state 0x19 other than `FUN_005ce670` were not scanned in the binary | D, U |

## 3. The contradiction, in the code

```
005ce70d  mov edx, edi ; push esi ; mov ecx, game ; call 554200   ; hostile(caster, unit)
005ce714  test eax, eax ; jne 5ce75d                              ; hostile -> SKIP
...       class filter (141..145, 396..400)
005ce73d  call 5c3420(game, caster, unit)                          ; ... ends in hostile(caster, unit)
005ce742  test eax, eax ; je 5ce75d                               ; allied -> SKIP
005ce758  call 56ebe0 (caster, unit; skill, level, stat 0x44, state 0x19, 0)
```

`FUN_005c3420` first returns 0 for a unit whose class fails `FUN_0046c140(class, 2)` or that has state 0x20, or whose flag bits 1, 2, 3 of +0xc4 are not all set (alive, spawned), or that `FUN_005541b0` rejects; its last step is `hostile(caster, unit)`. This looks like a check copied from a curse-style skill ("enemies only") placed behind an allies-only first test. Whatever the origin, I did not see a path in the 0x5ce670..0x5ce782 body that reaches `FUN_0056ebe0` (V read, and V run in the two scenes above). Names and addresses only; no code is copied.

## 4. What was run (V run) and how to repeat it

Worker host, nice 19, started through `tools/emu/run-on-worker.sh` (agentrun), no game. Scene: `mm_launch.G` (booted Blood Moor game), a Fetish Shaman of rank 2 / 3 / 4 (FetishAura level = rank, as MonStats), 14 classes at 4 offsets each (fetish1..8, bonefetish2 and 4, fetishblow2, fetishshaman3, zombie1, skeleton1), every unit spawned with game.exe's `FUN_00555230`.

| step | command | result |
|---|---|---|
| natural | `tools/emu/run-on-worker.sh --ttl 900 fa_aura.py DIFF nat` (DIFF 0, 1, 2) | 168 pairs per difficulty, **0 state applied**; the shaman's own flag 0x40 is set (the function ran past its area scan) |
| hostile | `... fa_aura.py DIFF host` (hooks only the ally test `FUN_00650d70` to "not allied") | 168 pairs per difficulty, 554200 = 1 and 5c3420 = 1 on all, **0 state applied** |
| counterfactual | `... fa_aura.py DIFF patch` (hostile plus the `jne` at 0x5ce716 nopped) | difficulty 0 and 2: 72 of 168 pairs take the state, values 115 / 120 / 125 by rank |
| rate | `tools/emu/run-on-worker.sh --ttl 900 fa_rate.sh OUT` (needs the head's `mode_rates.py` and `t2/mode_rates`, as `mf3_modes.sh`) | 30 cases, 0 differ |

Totals: 1,008 natural plus hostile pairs, all 0. The harness is deterministic (one function, no random draw), so a bigger case count adds nothing; the brief's 3,000 is not run (the Act 1 think replays are random-draw harnesses, this is not). Check that it can fail: the patched run applies the state to 72 pairs and the 15 / 20 / 25 values match Q3's formula.

Hooked (inputs, not the claim): the ally test in the hostile and patched runs, the emulator's own stubs. Patched only in emulator memory. Fork checkout untouched.

## 5. Deviation list (D1..)

| id | game.exe | d2d head | tag | differential |
|---|---|---|---|---|
| D1 | FetishAura applies state 0x19 to nobody (Q5) | no do-function, never cast | V read, V run: equal effect (none) | yes: `fa_aura.py`, done (all-zero both ways) |
| D2 | The shaman's cast of FetishAura: whether game.exe's think casts it, plays the SC animation and sets the unit flag 0x40, while d2d "stands" (`ai.cpp:939` makes it uncastable) | stands | U (think replays count 0 of 6,000 differ at the act level, so the choice is the same; the frames of the cast are not compared) | to build: run the Fetish Shaman think in game.exe (the `mon_ais_act1.py` harness) and count the A2/SC mode the shaman enters with skill 177, versus d2d's stand; the oracle is the mode and frame count of the cast |

## 6. Bot findings (B1..), described not changed

| id | finding | where | tag |
|---|---|---|---|
| B1 | The audit's B3 ("Flayer Jungle gates and kill rates are optimistic by D1, no pack buff") is wrong for the FetishAura part: there is no pack buff in game.exe. D3 (mana, stamina, stun side parts) and the Mosquito strike stand | `docs/research/act3-monster-fidelity-2026-12-06.md` B3, `internal/task/act3.go:182-183` | V run, I |
| B2 | No bot rule models a fetish aura; none is needed | `internal/combat` (nothing found by grep for fetishaura) | V read |

## 7. PR candidate

**No PR candidate.** The deviation is not a deviation: d2d's behaviour (no effect) equals game.exe's. Nothing in the fork checkout, nothing to push, no upstream post. If someone wants the aura "fixed" as a game improvement, that is a design change, not parity (the tiebreaker "do what the original game does" says leave it).

## 8. Matrix and audit cell updates (proposed text)

- act3-monster-fidelity-2026-12-06.md section 1 item 7, D1: replace with "FetishAura (do 111) is dead code in game.exe: its filters contradict (fetishaura-trace Q5, V run); d2d matches by omission. No deviation." Section 4 F1 and F3: drop "FetishAura missing (D1)"; F3 verdict stays DEVIATES only if another open item remains (Inferno record, Resurrect2 outcome are U, so F3 becomes UNTESTED). Section 8 D1: "none, closed by fa_aura.py". Section 10 B3: remove "by D1". Section 11 rank 1: the pack buff is not a damage multiplier; rank 1 becomes L7 fight loop and D3.
- act3-monster-fidelity chart (`data/act3-fidelity-chart.json`, generated by `tools/research/act3_chart_gen.py`): F1 and F3 cells "pack leader's FetishAura missing" removed; this card does not edit them (not in its owns); the coordinator regenerates.
- upstream-issue-drafts-2026-12-06.md line 90 and 99: the draft title and the FetishAura bullet must not be posted; replace by "FetishAura: game.exe's own function applies nothing; no issue".

## 9. Drill recipe for the fork verbs (not run)

Lab binary only, one agent, no game window (docs/forkdbg.md, docs/d2d-fork.md, docs/forkcheats.md):
1. `debug spawn fetishshaman2 1`, `debug spawn fetish2 3`; `dump` the fetishes' states every 25 frames while the shaman acts: d2d expects none (Q7).
2. On the lab Wine game (U, only if D2 above is worth it): watch the shaman in a Flayer Jungle fight for its SC cast (mode and frame count) and read the fetishes' stat 68 with `d2cheat` read-only: expect it stays 100 (Q5). A rise to 115..125 would refute Q5 (the emulator model of the ally test would be wrong).
3. Count A1 swings per 100 frames on a held hero with and without the shaman: expect equal.

## 10. Dead ends and open

- The client side (`cltdofunc` 53, overlay `curseeffectred` / `fetish_aura`) was not read; it is cosmetic.
- Other callers of `FUN_0056ebe0` with state 0x19 were not scanned (Q9, U); the tables name the state nowhere else.
- The emulator models the alliance test `FUN_00650d70` as game.exe's own code (natural run) and as a hook (hostile run); a real hostile pair in game.exe (a player pet vs a fetish) was not constructed: the contradiction does not depend on which pair, since both tests take the same arguments (V read).
- Glossary: no missing term.

## 11. Shared-file lines for the merger

None needed; the card (TASK-7701) carries title, result and owns.
