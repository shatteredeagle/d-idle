> status: current, 2026-12-17. The independent verifier report on `fid/monster-block-r3` (tip `7d3516264`), attached verbatim below this line (an Opus verifier, own scratch build, read-only on the fork). The follow-up (branch r4, the pack and the body) is in [pr-monster-block-evidence-pack.md](pr-monster-block-evidence-pack.md), section 14.

# Independent adversarial verification: monster block gate, fid/monster-block-r3 (tip 7d3516264)

Verifier: vmb3 (Opus), 2026-12-17. I did not write the change. Read-only on the fork (no commit, push or branch move; branch tip still 7d3516264 after the run). Own scratch worktree `wt-vmb3` (detached), built Release, removed afterwards. No live game, no d2d app instance. Every job ran through `tools/agentrun.sh vmb3 --ttl N` at nice 19, one at a time (host load 18 to 27). Tags: V run, V read, D (table data), S (another doc), I, U.

## Verdict: GO WITH FIXES

I could not break the claim. The numbers reproduce exactly. m14 is caught and m18 is equivalent, and neither is a hole in the proof. Two attacks that went outside the oracle's input space found no counterexample. The fixes are hygiene and body text. The rule itself needs none.

## (a) Numbers reproduced (V run, on my own build of the tip)

| Check | Command (in tools/emu, emu env.sh, D2_BUILD = my build) | Output | Pack expected |
|---|---|---|---|
| claim | `monster_block.py gen > c.tsv; game c.tsv > g.tsv; test_monster_block --monster-block c.tsv \| grep -E '^[0-9]+ -?[0-9]+$' > d.tsv; compare` | `compare: 2469 cases (93 rows the emulator cannot spawn skipped, 300 where game.exe lets the monster block), d2d differs from game.exe in 0`, rc 0 | same |
| parent (572644d75 alone, rebuilt in the same tree) | same, d2d side from the parent build | `d2d blocks where game.exe does not: 195`, `game.exe blocks where d2d does not: 33`, `... differs from game.exe in 228`, rc 1 | 228 (195/33) |
| room control | `MB_SPOT=5 ... game c.tsv > g5.tsv; compare c g5 d` | differs in 0, rc 0; g5.tsv is byte-identical to g.tsv | 0 |
| codes | `monster_block.py codes` | `codes: 659 item codes, 24 shields in game.exe, 0 where the type column disagrees` | 659/24/0 |
| cap | `monster_block.py cap` | 0,1,74,75,75,75,75 for 0,1,74,75,76,90,200 | same |
| pins | `test_monster_block` | `ok`, rc 0; without D2_MPQ_DIR: `SKIP: no d2data.mpq ...`, rc 77 (the verify43 F2 fix holds) | ok |

## (b) Mutants (V run, same runner: edit, rebuild test_monster_block, pins, compare, restore)

| Mutant | Pins | Compare | Judgement |
|---|---|---|---|
| m0 control (unchanged) | ok rc 0 | 0 | runner sound |
| m14 `!text("NoShldBlock").empty()` | abort rc 134 (pin line 135) | 1,560 | **caught**. Cause (V read): d2d reads MonStats from the 1.14d .bin (`Tables: 72 read from their .bin`; `bin_columns.inc:2561` makes NoShldBlock a bit field, bit 26 at +0xc), so an empty .txt cell comes out as "0", never as "". verify43's "equivalent" held for the .txt reading only. The body is wrong about this. |
| m18 `type == shie \|\| type2 == shie` | ok rc 0 | 0 | **equivalent on the shipped tables, not a hole.** It built and ran cleanly here; the mbrun segfault came from their reconstruction, not from the claim. game.exe reads only the primary type word +0x11e (V read 0x62267e, S trace), and no layer-7 code has type2 `shie` without type `shie` (0 differ). |

m15 to m19: these are reconstructions (S). m15 gives 228, the same as m1, so it is a plausible text. m16/m19 (torch as shield) gives 24; with m10/m11 that makes 24 consistent. m17 (four code names) is equivalent on the data. They are faithful enough for a kill table, but say "reconstructed" in the body.

## (c) Oracle attack

- **Start point (V read, my own capstone disassembly of 1.14d game.exe).** The oracle calls FUN_00622720 natively. The PR changes Monster::target(...).block, and that function is game.exe's counterpart. I checked one level higher, at the caller FUN_0057dfb0: it calls 622720(defender, [game+0x70]). The 2nd argument is read only on the player path (0x6227d7), so the oracle's 0 is harmless. The running /3 applies only to unit type 0 (0x57dffc `cmp [esi],0`). The roll is the defender's seed mod 100. **No mBL or mode check sits between the chance and the roll**, so the m9 alternative ("mBL ANDed") is ruled out at the caller. Callers of 57dfb0 are 0x56ba0d (passes can-block 0), 0x57ece8 (melee) and 0x5ad806 (missile). The remaining caller of 622720, 0x4a720c, is client side.
- **d2d callers (V read).** player_blow divides by 3 only for players (combat.cpp:1207). defender_rolls divides by 3 when `running`, but a monster Foe is built with `moving` only (units.hpp:569; `running` stays false), so it does not divide. Fight::target_of starts from Monster::target (missiles.cpp:2218). block_anim enters "BL" only when the row has BL timing (ai.cpp:4067), so a Mephisto block plays no missing animation. I found no caller that behaves differently beyond the claimed value.
- **Attack 1, outside the oracle (V run).** Can a champion, unique, superunique or minion mod move stat 20, which game.exe reads and d2d takes from ToBlock? I ran `boss_level.Game` (game.exe's FUN_00573cb0 + FUN_005a2120) over every row x difficulty x {plain, 5 champion kinds, s, m, 13 single unique mods} with my own script: `boss-block: 36624 units, 0 where a boss kind/mod moves stat 20 from the plain unit's, 1545 plain row x difficulty with stat 20 > 0` (the last count shows the probe is not vacuous). D: MonProp (13 rows) and MonUMod (43) have no block prop; the only skill with a `toblock` aurastat is Holy Shield (pal). Mod combinations: I.
- **Attack 2, MonEquip (D).** None of the 45 rows equips a shield (claws, spears, armour, jewellery). This settles the shield half of L6 by data.
- **L7 Act 2 (D).** BaseId 0 rows (skeleton1 to 8) have SHv `nil,buc,lrg,kit,sml`. The Act 2 table is `'',buc,lrg,kit,sml` (S, mb_act2.py), which matches entry by entry. BaseId 0xaa rows (sk_archer*) have no SHv. The outcome is equal by data, but a unit run is still U.
- **Determinism hashes:** not run. det.py uses pkill and starts d2d app instances, which is outside my rules. **U.**

## (d) Scope and hygiene

- One claim, 8 files, +399 -3. `pr_guard.py d4533c915 HEAD`: `0 FAIL, 0 WARN` (V run). No listings, no data files and no secrets in the diff (V read). The pins are non-vacuous: NDEBUG is stripped in tests/CMakeLists.txt:5-9, and m14 aborts them.

## Findings

| # | Sev | Finding | Fix |
|---|---|---|---|
| F1 | high | Authors are mixed: 572644d75, dc42cab02 and 0d20df75c are authored by the owner's GitHub noreply identity, but db69a392c and 7d3516264 are **authored by `Claude <noreply@anthropic.com>`**, and all five have Claude as committer (V run git log). AGENTS.md says a community PR never authors a commit as Claude. verify43 saw a uniform identity on r1. | Fold db69 and 7d35 into 572644d75/0d20df75c (they touch only the test and monster_block.py) and re-author with the owner identity. Check that the tree hash equals 7d3516264's, so the numbers stand. |
| F2 | medium | The body is stale for r3. It says "Three commits". It says m14 is equivalent ("column holds 1 or nothing"), which is false: m14 is caught (1,560, abort). It says the mutants "were run on the pre-rebase tree; the rule lines did not change in the rebase", but r3 re-applied the rule by hand in ai/units.hpp. | Rewrite the mutant paragraph from 13.2 plus this report, and fix the commit count after F1. |
| F3 | medium | Limits leave out: unique/champion units and MonEquip (now V run/D, worth one line), monsters made outside spawn_monsters (D3), player pets still never block (D6, verify43's suggested line), determinism hashes not run. | Add these lines. |
| F4 | low | The pins skip in upstream CI (no MPQs), and the oracle is not in the oracle recipes (verify43 F6). | Mention only if asked. |
| F5 | low | The room control is trivially 0: g5 is byte-identical to g. It shows room independence but no extra power. | Wording only. |

## Still U

Determinism state hashes; a whole-ctest baseline on main (pack 13.5 item 1); an Act 2 unit run (L7); the layer-7 look pick for boss and minion spawns (D3); mod combinations (I).
