# Boss fidelity: is d2d's Andariel the original's Andariel? (card bossfidelity, 2026-12-04)

> status: research, current. Owner question 2026-12-04: our gates and "solid" claims are calibrated against d2d, not game.exe 1.14d. Docs only: no game, no Wine instance, no d2d slot, no Go change, nothing pushed or posted. Method: the finished traces of this repo were read and joined (none re-run here), the fork source was read for the five points marked V read, and the open questions became an experiment plan. Companion: [fidelity-matrix](fidelity-matrix.md) (row MA13), [d2d-fidelity-riskmap](d2d-fidelity-riskmap.md), [boss1-trace](boss1-trace.md).

Tags: **V run** = game.exe's own code run under the emulator and compared with d2d's real or line-for-line code (case counts in the cited trace; nothing re-run in this card); **V read** = read in the game.exe disassembly or in the fork source (file named); **D** = 1.14d MPQ table; **S** = another trace of ours; **I** = inferred; **U** = unverified. "d2d" = the fork line the lab and the product run (fork head of 2026-12-02, checked for the commits named). Per the variable-control rules a claim a PR or a gate could rest on needs V run; everything tagged V read, S or I below is a pointer, not a proof.

## 1. Answer in six lines

1. **Data: the same.** d2d reads the game's own MPQ tables. Andariel's row (level 12, 1,024 life, defence 60, resists -50 / 50 / 50 / 80, experience 1,282, spray, poison bolt, melee 6 to 19) is compared against game.exe's real spawn code: 242,220 base-row cases and 136,624 boss-level cases show no real difference (V run; the one family, a boss life under one point, is a representation choice with the same outcome).
2. **Her brain: the same.** `andariel_think` equals game.exe's think on 3,830 of 3,830 cases (V run, `monsterai2-trace`), wake radius and think cadence on 141,000 cases (V run, `mon-wake-trace`), target search is upstream-verified (S), velocity on 122,646 cases (V run, `fid-monster-move`).
3. **Her damage records: the same, after one fix.** Her poison was x62 too strong on upstream until #164; the fork contains it (V read, commit 342c44812 of 2026-11-02, record 0 differ in 13,272 poison cases, V run). The spray and bolt physical, the monster to-hit and melee roll, player defence, block and the poison cuts by resist are equal (V run, counts in section 2).
4. **What nobody compared: the integration.** The cadence of her actions in frames (animation length, the action frame of spray and bolt, aidel), where her bolts fly and which obstacles stop them, how the hero's poison ticks and stacks with potions, and what she does when the hero leaves by town portal. Each of these is U against game.exe; no Andariel fight has ever been observed on game.exe (V: `open-findings.md`, boss never fought live; the `liveruns-checks.md` R4 recipe has no recorded result).
5. **Direction of the possible error: unknown.** Every proven d2d deviation for monsters made d2d easier or equal (monster-attack-trace Q verdict 3), but the unmeasured ones can go either way (section 3).
6. **Therefore:** "solid against d2d" is the claim the evidence supports (section 6). The ranking of levels (Paladin 15 / 14, Sorceress 18) is as sound as the integration items G1 to G4 below; none is likely to be more than a factor of about 1.3 on her damage rate (I, not measured), but that is a guess, which is why section 5 proposes a measurement.

## 2. Inventory of an Andariel fight

Columns: element, game.exe rule or value (Normal), what d2d does, the evidence, tag of the comparison. "Equal" means a differential found 0 differences.

| # | Element | game.exe 1.14d | d2d (fork) | Evidence | Tag |
|---|---|---|---|---|---|
| E1 | Stats at spawn | level 12 (act boss, no +3), life 2562 x MonLvl 40 percent = 1,024, defence 60, exp 1,282, fire -50, cold 50, light 50, poison 80, phys/magic 0 | same table, `make_boss` | boss_level 136,624 lines, 0 real differ; monster-stats 242,220, 0 differ; boss1-trace Q1 | V run |
| E2 | Her skills | AI `Andariel`; Skill1 AndrialSpray (seq), Skill2 AndyPoisonBolt (A1 mode); no minions; quest mod 22 | same slots, level = Sk lvl + 0 in Normal | monsterskill-trace Q2: 216 slot cases 0 differ (game side, d2d same arithmetic by read) | V run / V read |
| E3 | Think: melee branch `roll < p1` spray else A1; ranged `p2` stand, `p3` then `p4` Skill1 else Skill2, else pace 0 walk 7 | `andariel_think` (monsters.hpp:1064), mapped in ai.cpp:1374 | 3,830 / 3,830 compared, 0 differ; port equals game.exe on 6,000 | V run |
| E4 | Wake, aggro radius, think delay | aidist 35 subtiles, aidel 15 frames Normal | same | stand 85,820 and aidel 55,268 cases 0 differ | V run |
| E5 | Target choice (hero vs merc) | `005dd0b0` / `005ddc30` nearest-style search | ported, upstream calls it verified | riskmap section 3 | S |
| E6 | Speed | walk 6, run 8 (D); run at the hero | monster velocity rule | 122,646 cases x 2 seeds, 0 mismatches | V run |
| E7 | Melee swing: AR roll, physical roll 6 to 19, get-hit tiers | `0057ec10` family | `rules::monster_blow` | 100,000 / 100,000 / 100,672 cases 0 differ | V run |
| E8 | Melee side part El1 poison (100 percent, 33 / 33 over 30 in the row) | record builder `0057b7d0`, poison x 10, duration stat | El convention in `monster_blow` | read only (monsterhit-trace Q7); the row's unit conversion "not resolved" (boss1-trace Q6). Now V run (decomp56, pending merge): El1 is a percent of the level's damage: Normal 20 / 20 / 60, equal to d2d | V run |
| E9 | Spray and bolt launch record: physical and poison | `0059fa30` -> `0064b860` -> `0064ac60`; poison per frame in 256ths for ELen frames: bolt L1 32-64 x 800 (100-200 points), spray 50 to 100 | `andariel_missile` + `put_missile_element` (ai.cpp:722 in the fork; #164) | 13,272 poison cases 0 differ after the fix; 60,000 MissA launch cases 0 differ; skill-sourced 21,926 compared (covmissiles2) | V run |
| E10 | Brackets of her missile damage by level | (level - 1) x MinLevDam added | not Normal (level 1 brackets are 0) | covmissiles2 D1, matters from Nightmare | V run |
| E11 | Hit rule on the hero: to-hit, block (can-block = physical != 0), difficulty | `005ad730`, `0057dfb0` | to-hit gate merged; block gate for no-physical missiles still open | fid-missile-monster Q2, Q3 | V read both sides; effect nil for her (her missiles have physical) |
| E12 | Hero resist, poison cut (stat 0x2d) and length cut (stat 110, cap 75) | `0057be00`, `0057bf80` | same arithmetic | skdefenders: 26,628 / 26,748 cases 0 differ; flat-reduction order, magic resist, absorb differ (D1 to D3 there), not used in Normal Andariel | V run |
| E13 | Poison state on the hero: tick, replacement ("old kept if stronger"), stat 0x4a shared with potion regen | `0057ac50`; monster target removes and re-files the tick event first | `fight/tick.cpp:982-989`: replace when new rate >= old; potions are separate `Regen` entries | monster targets: 2,629 of 19,997 sequences differ (fid-poison-stun D1 to D3: ties, near rates, tiny); player target never run; D7 of skdefenders (immediate first tick) open | V run (monsters), U (player) |
| E14 | Antidote, Cleansing, resist length cuts | +50 poison resist for 750 ticks (FUN_005bf240 handler 6); Cleansing aura | same by read | fid-potions Q6, covpal-trace | V read |
| E15 | Healing potion arithmetic, overlap | amount joins the left over (5be3f0) | same | 40,000 cases 0 mismatch (fid-potions) | V run |
| E16 | Player defence, to-hit, block (Paladin shield) | `006223f0`, `00622720`, `00622560` | `character.hpp` / `combat.hpp` | 102,604 cases 0 differ after block floor 0 | V run (port side line-for-line) |
| E17 | Hero damage: Fire Ball, Fire Bolt, Charged Bolt, Zeal, Smite | elem_damage, MulDiv shares | merged fixes (#146; Zeal next-hit 276f85c01; burst once 7b0688f15) | skillfx.damage 116,000 cases 0 after merge; flight and hit of player missiles U | V run (damage), U (flight) |
| E18 | Hit recovery (hero gets hit) | get-hit branch of `00623f50` | merged | fid-hit-recovery: 110,836 + 73,694 cases equal; mode gate during a cast U | V run |
| E19 | Experience | `0057e2f0`, level-difference table | `rules::kill_exp` | 119,790 + 100,000 lines 0 differ | V run |
| E20 | Monster regeneration, area inactive while the hero is away (portal retreat) | not read | not read | no trace names it | U |
| E21 | Merc (Rogue) think, attack choice | `005e52d0` | `hireable_think` | 100,000 + 100,000 cases 0 differ; merc damage, life, aggro leash U | V run (think), U (rest) |
| E22 | Her missiles in flight: aim, speed, collision with walls and units, the spray fan | missile engine (MISSILES 1 of 59 verified upstream) | `ai.hpp` / `fight.cpp` | ai.cpp:2202 "aimed off by up to a quarter turn on the game's seed" (riskmap); player-missile engine row SK03 | U |
| E23 | Cast and attack frames (spray sequence, A1 frames, aidel) | AnimData and MonSeq tables, `0062a710` frames | d2d reads the same tables; riskmap notes fight.hpp:787 "attack frames taken as attack ticks", fight.hpp:515 "attackrate as IAS" | monster-attack-trace Q1: swing timing V read, rate not run; fights 4.6 s vs 5.5 s live on the first soak | V read, U |
| E24 | Clock | 25 frames a second while the machine keeps up | lockstep 40 ms per tick exact; real-time d2d also runs 40 ms ticks | d2d-tick-rate (V run on d2d) | V run (d2d), U (loaded Wine) |
| E25 | Randomness | per-unit LCG seeds, the think replays the seed after | same seeds per unit | seed after equal in all think oracles | V run |

## 3. Gaps, ranked by effect on Andariel's lethality or the hero's survival

Score = how far it could move her damage per second or the hero's life (I, my judgment), times how unverified it is. "Cheap" = a short fork-verb run (docs/forkdbg.md) or one emulator job.

| rank | gap | why it matters | evidence of risk | closes with |
|---|---|---|---|---|
| G1 | **Cast and attack cadence in frames** (E23): the action frame of A1, spray and bolt, the `aidel`, the recovery after a cast, hit recovery of her | her damage per second is directly the number of poison bolts and swings per minute; a one-frame difference in a 24-frame cycle is 4 percent, a missing pace or an attack-rate-as-IAS slip is 20 to 40 percent | think equal, but "attack frames as ticks" and "attackrate as IAS" are listed upstream gaps (riskmap rank 9, never closed); Blood Raven pace deviation shows the same class of error exists in boss AI (monsterai2 D4, 820 of 1,500) | static (a): `005f5830` follow-through into `0056ecb0` / `0059fa30` plus the animation frame readers; dynamic (b): frames between her actions |
| G2 | **Poison on the hero** (E13): stacking, replacement, interplay with potions (one stat 0x4a in game.exe, separate lists in d2d), first-tick-at-once (skdefenders D7), melee El1 poison (E8) | decides the fight (boss1-trace: poison, not melee, is her damage); the bolt is 100 to 200 points per hit at zero resist, per-tick rules change both lethality and potion use | monster-target poison replacement differs in 2,629 / 19,997 sequences; player target never run; the gates assume antidotes and a potion rate | dynamic (b) and a player-target differential: run `0057ac50` with a player defender |
| G3 | **Missile flight and obstacles** (E22) | her bolt and spray are the only ranged damage; walls and pillars that stop them, aim error, bolt speed (V velocity row) and the spray fan decide how many reach a hero standing at a door (the Sorceress tactic) | MISSILES 1 verified of 59; aim comment in `ai.cpp`; riskmap rank 1 (1.80) | dynamic: bolts launched versus bolts that hit a fixed hero; static: missile move and collide functions |
| G4 | **Retreat and return** (E20, mon-wake open items): do monsters regenerate while the hero is in town, does the room keep thinking, does she return to full life | the gate rows for Paladin 15 / 14 use `boss.retreat`; if d2d's Andariel heals less or keeps thinking differently the retreat result is not transferable | not read in game.exe; d2d side not read for this card | one game.exe run (b2) plus a d2d run of the same script |
| G5 | **Player missile flight and hit** (E17, riskmap rank 1): Fire Ball, Charged Bolt; the Sorceress kill time | easier or harder kill changes how long poison runs | damage formula 0 differ; flight U | dynamic: hits to kill with a fixed hero |
| G6 | **Real-time pressure on game.exe**: the original under Wine can drop below 25 frames; the bot's reaction latency is zero in lockstep and nonzero in real play | a loaded original is slower for the hero, not for the monster, so real play is not easier than d2d lockstep | d2d-tick-rate caveat | frame counter logging in (b) |
| G7 | Merc leash, damage, life when attacked by her (E21) | the Rogue is part of the gate kit | think equal, rest U | optional leg of (b) |
| G8 | Open smaller deviations: block gate for no-physical missiles (D1 of fid-missile-monster), flat-reduction order (skdefenders D1), put rule of curses (not her), cold enchanted length (fixed) | no effect on a Normal Andariel with no gear that reduces damage | traces above | none needed for her |

What is NOT a gap (do not re-open): stats, level, experience, think decision, wake radius, velocity, melee roll, hero defence arithmetic, potion arithmetic, resist cuts, boss life rule, minion rules (she has none), monster-vs-monster blows (irrelevant).

## 4. Bot findings (described, not changed)

- B1. The gates, the arena rows and the "solid" wording have never carried a "against d2d" qualifier in the code (`internal/boss/encounters.json` rows state counts only; the arena doc labels runs CHEATED, not "d2d"). The testing review already makes arena results direction-only; this card adds that every number is also engine-conditional (S: `docs/process/boss-arena.md`, `docs/process/variable-control.md` section 2).
- B2. `internal/boss/act1.go` Andariel kit values (`PreAntidoteBelow`, `MinPotions`) rest on no poison number (boss1-trace B7); G2 is the measurement that would give one.
- B3. The staged retreat (`encounters.json` `retreat: portal`, `retreatPct` 45 / 40) assumes the world pauses while the hero is in town: unchecked against game.exe (G4).

## 5. Experiment plan (design only; the coordinator approves any dynamic run)

### (a) Static, function-level, for the decompilation team (no game, about 2 agent-days, Sonnet)

| item | game.exe | d2d counterpart | question |
|---|---|---|---|
| S1 | `0x5f5830` (Andariel think) through `0056ecb0` / `0059fa30` and the mode setters `005a73e0`, `005a7c20` | `andariel_think`, ai.cpp:2204-2214 (spray), 2488 (bolt) | after the think, how many frames until the spray's events and the bolt's launch; does the cycle include a recovery d2d lacks |
| S2 | `0062a710` (attack frames), the A1 / A2 / SC / S1 frame readers, `005de190` (pace) | fight.hpp:787, :515, `monster_attack_frames` | the riskmap's two open comments: attack frames as ticks, attackrate as IAS; run the existing frame oracle (V run) for the five Andariel modes |
| S3 | `0057ac50`, `0057c6c0` (apply damage, poison add at +0x4c), the regen event type 3 handler | `fight/tick.cpp:982-989`, `monster_blow` | player-defender poison: replacement, first tick, sum with potion regen (G2): a differential with a player unit (tools/emu `vcs_run.sh` extended) |
| S4 | missile move and collide (`FUN_0064a930` family, the `0059fa30` flag 0x20 path) | `ai.hpp` / `fight.cpp` missile step | speed, wall stop, hit test radius |
| S5 | monster regeneration event and the "no player in room" tick rule | `monster.stats.regen`, room active rule | G4, with the active-room open item of mon-wake-trace |

Deliverable per item: V run counts (the existing harness style), a deviation row with the rule on both sides, and a local fork branch only when mismatches before > 0 and after the fix 0 (the existing rule).

### (b) Dynamic: one hidden game.exe instance, low load

Recommendation: ONE instance (the hidden one the coordinator assigns from `tools/instances.conf`; never i0), `nice 19`, the heavy-run window only, three runs of at most 6 minutes each, on a throwaway character. Worker-host load: one Wine process at about one core for 20 minutes in total; no other instance.

What is possible on the Wine path (V: docs/cheats.md for each; none new): SETUP by save edit before the start (level, stats, skills by save, quests, waypoints, start act, gear tier through the existing tier staging) and by memory writes (heal, life refill, `setstat`; ADR 0014 SETUP/INSTRUMENTATION/DIAGNOSIS, ledgered, throwaway only). NOT possible on game.exe: the d2d debug verbs (`debug goto`, `debug spawn`, `debug mon set`, `debug cast`, `dump`, `step`); the hero must walk to Catacombs 4 (U how long: the waypoint is at Catacombs 2; the bot and the arena already walk it on d2d) or take Andariel's level by quest and waypoint edits. Reading is free: `mem.OpenGame()` units (mode, position, life percent), the stat list (life, poison state 2, stat 0x4a), the missile table.

Measurements, the SAME hero setup in both engines, hero standing still at a fixed spot 6 cells from her door, a huge life pool (SETUP write of life, so the hero cannot die: a death would end the sample), no attacks from the hero for the first part (Part 1), then a fixed attack (Part 2):

| part | what | how read on game.exe | how read on d2d | oracle |
|---|---|---|---|---|
| 1 cadence | frames between her mode changes (A1, SC spray, A1 bolt, walk) | unit mode every 40 ms read; frame counter logged to detect drops | `monsters` per tick under lockstep | distribution of intervals per mode |
| 2 damage per hit | each hit's life drop and the poison state started (rate and length) | hero life every frame, stat 0x4a | `dump` per tick | per-hit ranges: melee 6 to 19, bolt record 32-64 x 800, spray 50-100 |
| 3 poison dps | life lost per second with no potion, then one potion at a fixed frame, then one antidote | same | same | equal slope within tolerance, plus the stack-or-replace outcome |
| 4 bolts launched vs hit | missiles in flight (id, owner, start position) against hits on the hero | missile table | `debug missiles` | share of bolts that reach the hero at the fixed spot, with and without a pillar between |
| 5 kill time (optional) | hits to kill her with a fixed attack | life percent | life | ratio of means |
| 6 retreat | Andariel's life and mode after 60 s with the hero in town | life percent after return | same | G4 yes/no |

Fixed in both arms (variable-control 1 to 10): class and gear tier (a Paladin T10 for the physical melee and a Sorceress T10 for the fire arm; one class is enough for parts 1 to 4), clvl, antidote count, merc off, hero position and facing, Normal difficulty, the same quest and level state, her unit found by class id; seeds free (the distribution is what is compared). Judge: a script, the committed sample criteria below, the hand never decides.

### (c) Statistical

n: a sample is one fight window of 3,000 frames (2 minutes); 10 windows per engine, each from a fresh game (fresh seed), so cadence has about 100 intervals per mode per engine and poison has about 40 bolts per engine. Pass criterion for "equivalent": for each measure, the mean ratio d2d / game.exe within 0.90 to 1.10 with a bootstrap 95 percent interval inside 0.85 to 1.15, and the interval distributions (cadence, per-hit) not rejected by a two-sample Kolmogorov-Smirnov test at p = 0.05 after the frame-drop correction. Windows in which game.exe fell below 24 frames a second on average are VOID and re-run, not dropped silently. A fail names the measure; it closes into a deviation row with a static item from (a) to find the cause.

### Cost

| step | agent-days | Worker-host / Wine load |
|---|---|---|
| (a) S1 to S5 | about 2 to 3 (Sonnet; S3 needs the emulator on the worker host, idle machine) | none on the worker host |
| (b) harness (a read-only Go logger and a script; the only code of this plan, written by a separate task) | about 1.5 | none until run |
| (b) setup rehearsal on game.exe (reach the room, fixed spot) | about 0.5 | one instance, nice 19, 3 x 6 minutes |
| (b) the 10 + 10 windows | about 1 | one instance, about 4 hours in all, window 23:00 to 07:00 only, d2d half on a lab slot |
| analysis and doc | about 0.5 | none |

Total about 5.5 to 6.5 agent-days, the dynamic part at most one Wine instance at nice 19 for about four hours (spread over nights). Recommended order: (a) S1 + S2 first (cheap, covers G1), the S3 differential next (G2), then the dynamic Part 1 to 3 as one run (G1 to G3 on real behaviour); Part 6 only if G4 stays open after S5.

## 6. Claim wording and owner decisions

Claim wording to use now (until the experiments close G1 to G4): "solid against d2d, the Diablo II engine the product runs; d2d's Andariel data and decision code match the original's on every compared count (several hundred thousand emulator cases in the traces above); her cast cadence, poison stacking and missile flight are not yet checked against the original."

Decisions for the owner:

1. **Is d2d fidelity part of the first-release claim?** Option A (recommended): yes, as the qualified wording above on every "solid" statement, with section 5(a) S1 to S3 done before release. Option B: claim "solid against real Diablo II" only after (b) passes. Option C: release with "against d2d" and no further work. The code-level evidence supports A cheaply; B needs the Wine run.
2. **Approve the dynamic experiment?** One hidden instance at nice 19, parts 1 to 4, in the 23:00 to 07:00 window, about 4 hours over nights, about 6 agent-days in total with (a). Without approval the plan stays (a) only.
3. **Does a gate level change if the experiment shows a difference?** Proposal: the gates (Paladin 15 / 14, Sorceress 18 provisional, arenagates re-derivation) are re-derived on d2d only AFTER G1 and G2 close, because those two move her damage rate; if the measured ratio is outside 0.90 to 1.10 the arena is re-run with a documented tuning knob or the d2d fork gets a fix (a PR candidate only with the existing differential proving it), and the old levels are marked "calibrated on d2d build X".

## 7. Matrix-cell updates (proposed text for `fidelity-matrix.md`, not applied)

- MA13: change "NONE" to "PARTIAL: Andariel stats, think, wake, velocity, melee, missile record and the hero-side defence, potion and resist arithmetic V run (0 differ, section 2 of boss-fidelity-2026-12-04); cast cadence, player-target poison stacking, missile flight and retreat state U".
- PR04 (Andariel kill): add "no observation of the original's Andariel exists; engine-conditional until boss-fidelity (b)".
- Companion gap rows G1 to G4 above, owner: the decompilation queue (items S1 to S5).

## 8. Dead ends and open questions

- A single game.exe-vs-d2d comparison of a whole fight was not found in the repo; the nearest are per-function oracles and the arena sweeps (d2d only).
- The fork head was read for the commits named (342c44812 and the Zeal, burst and cold-enchanted fixes); whether the lab and the shipped binary are built from that exact head was not re-checked here (U): the run records name the binary, take it from there.
- No glossary term is missing for this card.
