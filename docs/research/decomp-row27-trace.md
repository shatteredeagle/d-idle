# Monster critical hit: upstream 8bcc0825a (FUN_005a5560) against game.exe 1.14d (decomp-queue row 27)

> status: finished 2026-12-26 (agent decomprow-27, Sonnet). Offline: game.exe 1.14d disassembly (upstream `tools/emu/disasm.py`) and one unicorn run of game.exe's own function. Nothing pushed or posted. Tags: V read (disassembly), V run (game.exe's code run under unicorn, compared with an independent model), D (MPQ table), S (upstream commit / earlier record, named), I (inferred), U (unverified).

route: both (read for the draw order, oracle for the function itself)

## Verdict

CONFIRMED. The upstream claim holds: one draw on the ATTACKER's seed per attack when the attacker is a monster whose MonStats Crit is > 0; a draw under Crit doubles the damage record; the draw is the last draw on the attacker's seed inside the record build. Two details the commit text leaves out (below, Q3 and Q4) are also right in d2d except for one open lead (D1).

## Q1 what FUN_005a5560 does (V read, V run)

- 0x5a5560 `ApplyDamageCritical` (D2MOO name via docs/research/data/d2-symbols-1.14d.tsv): ECX = attacker, EDX = struck unit, stack = damage record. Returns at once unless the attacker is a unit of type 1 (monster, `cmp [ecx],1` 0x5a556f), its MonStats row index (`[ecx+4]`) is in range, and the row byte +0xa6 (Crit, `0x5a55aa`) is non-zero. No draw otherwise (V read).
- The draw: `low' = low * 0x6ac690c5 + high` (64 bit), `high' = carry`, stored back to unit +0x20 / +0x24 (0x5a55b7..0x5a55d8); value = `low' % 100` (0x5a55d6..0x5a55e4); hit when value < Crit (`jae` 0x5a55ee). That is exactly the game's `rand(100)` of FUN_0045c390 / FUN_00472280 (V read of both).
- On a hit it doubles record fields +0x08, +0x10, +0x1c, +0x20, +0x24, +0x28 (0x5a55f0..0x5a5625; physical and the five elemental / poison fields), leaves the rest (lengths, +0x38, +0x4c) alone, sets hit class bit 0x10 when the high nibble of +0x60 is clear, and makes the unit state 0x36 entry via FUN_00621e40 only when the class had a high nibble (V read, asserted by the run below).
- V run: upstream's `tools/emu/monster_crit.py` (in commit 8bcc0825a; copied to a scratch dir, run with `nice -n 19` through `tools/agentrun.sh decomprow-27`) runs the real function over a planted MonStats table. 4,000 cases (`print 4000 31337`), exit 0: every case asserts field-by-field doubling, no change on a miss, a seed step only for a monster with Crit. My own independent model of the draw (seed step, `new_low % 100 < Crit`, new seed pair) agrees with game.exe's printed seed pairs in 4,000 of 4,000 cases (2,038 crits; 0 differ; cases with Crit 0 or a non-monster attacker leave the seed unchanged, as read).
- D: MonStats Crit is 5 on 550 of 735 rows (patched stack, `monstats.txt`, header `Crit`), blank on 185. Matches the commit's "5 % on 550 rows".

## Q2 where the draw sits in each attack path (V read)

Three call sites only (a scan of the whole .text for `call 0x5a5560`: 0x56ba5f, 0x57bd7a, 0x5ad884).

| Path | Site | Draw order on the attacker's seed | Draw when |
|---|---|---|---|
| Monster melee (and any record built by FUN_0057b7d0) | 0x57bd7a, last call of FUN_0057b7d0 (`DAMAGE_CalculateOffensiveDamage`), then FUN_00535e20 | to-hit FUN_0057d9b0 (0x57ec10 -> 0x57eccd), [block / avoid on the DEFENDER's seed FUN_0057dfb0], physical roll FUN_0057b420 (rand on attacker +0x20, 0x57b5f7), crushing / deadly style rolls (0x57b8d5..0x57b91b), item-element rolls, the record's seed step at 0x57bc47 (see D1), then the crit | only when FUN_0057dbf0 calls FUN_0057b7d0: it needs record bit 0 (hit) and none of the miss / block / dodge bits (0x57dc19..0x57dc28, mask 0x8380). So: on a hit, never on a miss or a block |
| Monster missile hit on a unit | 0x5ad884 in FUN_0005ad730 (called by FUN_005adcd0 from FUN_005adf10, and FUN_0057e090 area damage at 0x57e203) | missile's own seed (FUN_0045c390 at 0x5ad7df), defender's seed (block FUN_0057dfb0 at 0x5ad806), then the crit on the OWNER's seed | after the block flags are set, unconditionally: a blocked or dodged missile still takes the draw. A to-hit miss never reaches FUN_005ad730 (FUN_005adf10 exits on a failed FUN_0057d9b0 at 0x5ae076 before FUN_005adcd0) |
| Skill damage to a target (record built elsewhere) | 0x56ba5f in FUN_0056b9c0 (`SKILLS_ApplyDamageToTarget`) | block FUN_0057dfb0 (0x56ba0d), then the crit | once per target, after block, whenever the record's flag word (+4) is non-zero (0x56b9f4); death blasts and corpse blasts go this way (S: the commit lists them) |

After the crit in FUN_0057dbf0 the only calls are FUN_0057c1e0 (defensive reduction), the life-total test, FUN_0057ca80. I read FUN_0057c1e0's callee list: no call to the three rand functions (0x45c3e0 / 0x45c390 / 0x472280); FUN_0057c6c0 and FUN_0057cee0 have none on the attacker's seed in the read range (the only rand sites in the same address block belong to the defender's hit recovery, FUN_0057cb00 at 0x57cb95 / 0x57cbbb, and equipment wear 0x57d484). One caveat, U: FUN_0057c1e0 calls the event dispatcher FUN_005c0c30 (0x57c2fc); an event handler could draw. So "last draw of the attack on the attacker's seed" is V read for the record build, U for everything after it.

## Q3 d2d's version (S + V read of the fork source at 8bcc0825a)

- `rules::monster_crit(chance, seed)`: `chance > 0 && seed(100) < chance` (combat.cpp). Equals Q1 (the same LCG; upstream's own test `tests/test_monster_crit.cpp` compares it to the .inc of game.exe rolls).
- Melee, `monster_blow`: builds the plain record, returns it unless it hit, draws the crit on the attacker's seed, and when it lands rebuilds the record from the saved seeds with the damage fields times 2 before the struck unit's reductions. Matches the table above (draw only on a hit, doubling before FUN_0057c1e0).
- Missile (`monster_blow(.., missile=true)`): draws on hit, block and dodge; none on a to-hit miss. Matches FUN_005ad730. Pet and merc blows (`player_blow`) and blasts (`suicide_blast`, `fire_blast`, per foe in reach) use the same helper; the commit marks them "FUN_005ad730" (blasts really go through 0x56ba5f / 0x57e203; same rule).
- Oracle quality: the .inc has 60 cases of game.exe's function (S, upstream); my 4,000-case run (V run) extends it. No end-to-end differential of a whole attack exists.

## Q4 the bot's model

No monster crit anywhere: `internal/combat/danger.go:72` (`HitDamage`) and the cast guard's incoming damage (`internal/resource/castguard.go`, fed from it) use the monster damage range once per hit. Real mean damage per hit is x1.05 on a Crit-5 monster (5 % of hits doubled), maximum single hit x2. B1 below.

## Deviations (d2d against game.exe)

| id | Rule in game.exe | d2d | Tag | Differential |
|---|---|---|---|---|
| D1 (lead, not a claim) | FUN_0057b7d0 takes one seed step on the attacker's seed in every record build at 0x57bc47 (`lea ecx,[edi+0x20]; mov edx,1; call 0x45c3e0`, i.e. a rand(1) that returns 0; on the straight-line path 0x57bc2f..0x57bc64, no branch skips it: jumps to 0x57bc2f only come from 0x57bc14) | no matching step in `monster_record` (read of the commit's combat.cpp: draws are to-hit, damage, element chance, element roll; no rand(1)); I did not search all of d2d for it, so it may live elsewhere | V read (game.exe), I (d2d) | possible: run FUN_0057b7d0 for a type-1 attacker with zeroed stat getters (hook FUN_00625480 / FUN_00625500 as `monster_crit.py` hooks FUN_00621e40) and count seed steps against d2d's `monster_blow`; oracle = the attacker's seed pair after the record. This shifts every later draw of that monster, so it matters for state-hash parity, not for damage distributions UPDATE 2026-12-31: Q1 of monster-record-seedstep-d1-trace.md: absent in d2d at e661326e2 (V read of the whole tree); no run of FUN_0057b7d0 counting seed steps exists (U) [source monster-record-seedstep-d1-trace.md] |
| D2 | the crit is drawn as the last step of the record build | same order | V read | none needed (clean) |

No PR candidate: the crit itself matches; D1 is unproven (no run of FUN_0057b7d0, no d2d-side check) and a PR would need the existing-harness proof the contract requires.

## Findings for the bot

- B1 (U, small): `internal/combat/danger.go:72` `HitDamage` and the portal / chicken guards ignore the 5 % doubled hit; worth about +5 % expected damage per hit on the 550 Crit-5 rows (all of them for the early monsters), x2 worst case per hit. A 1-hit-from-death margin (`internal/resource/castguard.go`, `LifeFrac`) should treat the worst single hit as 2 x max, not 1 x max. Not changed.

## What the drills and the fork baseline should expect

- The fork rebase's changed state hashes on 8bcc0825a are explained: one more seed step per monster attack with Crit > 0 on the attacker's seed (and per blast target). The new baseline matches game.exe on the crit itself. If the hashes should ever be compared with game.exe's, D1's step at 0x57bc47 is the next known difference.
- A monster with Crit 5 doubles 1 hit in 20 (rand(100) < 5), only on hits; a drill that logs hit damage of one monster type over 400 hits should see the maximum equal to 2 x the range top about 20 times.

## Drill recipe (lab, forkdbg verbs; not run)

1. Spawn a Fallen (Crit 5, patched stack) next to a character with 10,000 life and no resistances; read the monster's seed (`debug seed` verb of docs/forkdbg.md) before and after one swing: expect two steps on a hit with crit-0 control (to-hit + damage) plus the rand(1) step D1 plus one crit step; on a miss one step.
2. Log the damage of 400 hits from one Crit-5 type: about 20 are doubled (every value above the plain range top is a crit); the same with a Crit-blank row shows none.

## Matrix updates

None of the sorc matrices carries a monster-crit row. Proposed line for `docs/research/monster-attack-trace.md` Q1 table: "Crit (MonStats, 550 rows at 5): one attacker-seed draw per hit after the physical and element draws, record doubled before the reductions (V read FUN_0057b7d0 end, FUN_005ad730 0x5ad884; V run FUN_005a5560 4,000 cases, decomprow-27)".

## Glossary (missing terms for the coordinator)

"attacker seed" (unit +0x20 / +0x24 LCG pair), "record" (the 0x70-byte damage record built by FUN_0057b7d0).
