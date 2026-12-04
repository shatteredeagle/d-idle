# Andariel fight anatomy: 8 arena fights with video, 2026-12-04 (card clips)

> status: current, ONE seed (350) per cell, one attempt per cell. EVERY row is CHEATED/IMPOSSIBLE-setup (level, position, gear tier T10, merc, gold are SETUP writes, `writes after start: 0`): MECHANICS ONLY, never balance or pace evidence. Tags: V = read from the frame series (`frames.jsonl`) or bot log of these runs, S = another doc, U = not shown, I = my arithmetic on V inputs.

## 1. Question and short answer

Why does the bot seem to need clvl ~20 for Andariel when her monster level is 12 (Normal)?

Short answer (V/I, numbers in section 4): it is not the area level and not a burst kill. Two separate things.
1. The "need clvl 20" is partly a bot gate: the board holds the boss until the Sorceress is at level 21 (20 with a merc) and the Paladin at 15 (14 with merc; 21 without the staged retreat) (V `internal/plandata/actgates.json`; the Sorceress number was measured with the default Charged Bolt table, 0 of 3 seeds at clvl 16 and 18). In 2 of 4 Sorceress cells here (clvl 18 and 20) the bot never fought her: gate_torso, gate_potions and gate_level held it back (V bot log "act gate unmet").
2. When the fight does happen it is a DRAG, not a burst: she has only 1024 life (V `bossMaxLife`, frames) and hits for about 17 to 23 per hit at about 10 to 12 life per second (V), but our hero deals 20 to 54 damage per second and heals almost nothing, so the kill takes 19 to 52 s and the hero's 130 to 241 life lasts 10 to 20 s. Who wins is the margin between these two clocks, and the clocks cross near clvl 20 for the Paladin. For the default Sorceress the damage is the lever (about 20 dps, kill time 50 s against 14 s of life).

## 2. How the clips were made (cheapest working way)

- Used: a passive screenshot tap, NOT the palette feed and NOT a replay render. `cmd/clipstap` sits in front of the lab d2d (the bot dials it through `D2D_DIAL`, the bot still launches its own d2d), forwards every line unchanged and, between two client commands, issues READ verbs only: `screenshot <png>` every 5 ticks (0.2 s virtual) once Andariel is listed, plus `state` and `monsters` for the life series (`frames.jsonl`). `tools/clips/encode.py` adds a text strip (Pillow) and encodes mp4 with the worker host's ffmpeg at 5 fps (= 1x). Why not the others: the palette frame feed needs the framefeed ring plus a viewer client and is sampled by wall time (not virtual), and `d2dreplay render` needs a recording that survives bot restarts (docs/d2d-replay.md Limits) and then plays the whole run again; the tap gives lockstep-exact frames in the same run at no extra step (V: 8 of 8 cells recorded; the run was lockstep so the clip is real time even though the run is accelerated).
- Reproduce: `go run ./cmd/d2scenario bossarena plan -class Paladin -axis level -values 14,16,18,20 -gear T10 -merc on -retreat off -attempts 1 -seed 350 -out PLAN` (Sorceress: `-belt hp1,hp1,mp1,mp1 -strength 20`), then per cell `d2scenario run -slot tools/d2dslot.sh -dir PLAN/scenarios -id boss.arena.andariel.<class>.level.<n> -class <Class> -seed 350 -repeat 1 -parallel 1 -out OUT` with `D2BOT_BIN` pointing at a one-screen wrapper that starts `clipstap -listen S.tap -upstream S -out FRAMES` (S = the bot's `--d2d-sock`) and runs the real bot with `D2D_DIAL=S.tap`; then `python3 tools/clips/series.py FRAMES` (numbers) and `encode.py FRAMES OUT.mp4 LABEL` (video). nice 19, `tools/agentrun.sh`, two cells in parallel at most; each cell waited 15 to 60 min for a slot (admission refuses above load 32 on the 16 cores).
- Tables: Paladin `paladin-normal30-v2`, Sorceress `sorceress_normal30` (the default on origin/main 17ae09060; the opt-in Fire Ball table `sorceress_normal30_atk` is NOT the default, `agent/sorcfireball` is merged but the fresh Sorceress still gets `sorceress_normal30`, V `internal/leveler/build.go` freshBuild). Retreat: default (Paladin encounter row on by default, Sorceress none).
- Files (not in the repo, size): clips and `index.md` under the lab clips dir (`clips/out/<class>-clvl<N>-seed350.mp4`, lengths 10 to 60 s because the fights last 2 to 19 s), frames and series under `clips/frames/<cell>/`, run dirs and bot logs under `clips/runs/<cell>/`.

## 3. Two defects found that change how to read the clips (V)

1. Arena kit lost its potions on main. The gear tier now starts with `debug clearinv` (earned-clone card) and the runner gives the pack potions BEFORE the tier, so the 8 hp1, 6 mp1 and the antidotes are wiped (V setup-ledger of a cell: the `give hp1 pack` rows precede `debug clearinv`; the runner's own selfcheck then fails "potions: want at least 18, got 4" and BLOCKS every arena cell). I switched that one check off in a scratch binary (not committed) to record anything. Effect: the hero starts with 4 belt Minor Healing potions (30 life each, V shop log `Minor Healing Potion/30`) and no antidote; earlier sweeps (bossarena-sweep-2026-12-03) had 12 healing plus 6 mana. Proposal (not done, outside my files): put the potion seeds after the gear seeds or give the pack potions after `clearinv`.
2. The fights are ordinary combat, not the `boss run` script: 0 `boss run` lines in 8 of 8 cells. The board holds the boss ("act gate unmet": gate_torso = no body armour in T10, gate_potions, gate_level), the hero is standing on her level and the combat loop engages her anyway. The Sorceress clvl 18 and 20 cells never engaged (they left for chores and stayed away).

## 4. The eight fights (V from `frames.jsonl`, fight window = from her first lost life to the first zero life)

| class clvl | outcome | fight s | her life left | hero max life | dealt dps | taken dps | worst 2 s loss | heal gained | mana start to end |
|---|---|---|---|---|---|---|---|---|---|
| Paladin 14 | hero died | 17.9 | 477/1024 | 175 | 30.5 | 10.2 | 89 | 8 | 13 to 8 of 15 |
| Paladin 16 | hero died | 19.2 | 54/1024 | 199 | 50.4 | 12.3 | 70 | 38 | 13 to 4 |
| Paladin 18 | hero died | 9.6 | 92/1024 | 223 | 96.7 | 23.1 | 115 | 0 | 13 to 7 |
| Paladin 20 | KILLED | 19.0 | 0 | 241 | 53.8 | 11.7 | 150 | 87 | 13 to 4 |
| Sorceress 14 | hero died | 1.6 | 1008/1024 | 130 (63 at pull) | 10.3 | 41.0 | 0 | 1 | 75 to 75 of 75 |
| Sorceress 16 | hero died | 13.8 | 753/1024 | 142 | 19.6 | 9.5 | 64 | 0 | 76 to 37 of 83 |
| Sorceress 18 | no fight | - | - | - | - | - | - | - | gates held the boss |
| Sorceress 20 | no fight | - | - | - | - | - | - | - | gates held the boss |

Her side (V): max life 1024 in all cells (the level 12 monster, matches the damage plan section 2: 2562 x 40 percent). Hits on the hero were 8 to 10 per fight of 17 to 23 life each (frame life steps of at least 8), about one per 1.5 to 2 s, so about 10 to 12 life per second; 23 in the Paladin 18 cell (I: the hero also stood in poison, the green cloud is visible in the Paladin 20 clip). Before the pull the hero lost 40 to 100 life to poison (no antidote, section 3) and went to town to heal (life 83 to 175 in the 12 s before the Paladin 14 pull, V frames).

## 5. Reading, per question of the brief

- Squishy (burst)? No (V). The worst 2 s of life loss is 64 to 150 (Sorceress 16 to Paladin 20), against 130 to 241 max life, and the hero never died in under 9 s apart from Sorceress 14, which entered at 63 of 130 life because of poison. Death takes 8 to 10 hits.
- Damage? Yes, mostly (I from V): kill time = 1024 / dealt dps = 34 s (Paladin 14), 20 s (16), 11 s (18), 19 s (20, observed), 52 s (Sorceress 16), against hero survival of life / taken dps = 17, 16, 10, 20 s and 14 s. Ratio kill time to survival: 1.9, 1.3, 1.1, about 1 (Paladin) and 3.7 (Sorceress 16). The Paladin wins only when the ratio gets to about 1 and heals add on (Paladin 20: 87 life of potions). The default Sorceress deals 20 dps (Charged Bolt table, 1 to 7 damage weapon, hero profile `sorceress/cold`) so no clvl in 14 to 22 closes a ratio of 3.7 (the earlier sweep: 0 of 3 seeds at clvl 16 and 18, V docs/probes/bossarena-sweep-2026-12-03.md). Fire Ball (opt-in table) multiplies the damage per cast by about 5 at clvl 18 to 20 (S docs/research/sorceress-andariel-damage-plan-2026-12-04.md section 5: 198 and 316 per cast) and gave 11 of 12 clean seed-cells (S docs/probes/sorceress-atk-arena-2026-12-03.md).
- Potions (V/S): the hero heals almost nothing in the fight (8, 38, 0, 87 life) because Minor Healing is 30 life and the bot logs "potion: not drinking because no rule asks for a drink" at 31 to 49 percent life and "chose chicken first" below 25 to 35 percent (counted over whole runs: 3 to 41 lines per cell). Then the chicken decision repeats ("combat abort without a chicken decision", about 15 lines in Paladin 18) without leaving, so the last 3 to 4 s of life are spent neither drinking nor escaping (V bot log of Paladin 18 and Sorceress 16; the hero died at 13 to 24 percent life). I: this is the cheapest lever for the Paladin, whose clocks are within 1.1 to 1.9.
- Mana (Sorceress): 76 to 37 of 83 in 13.8 s; not the limit in these fights (V). Resists: U (not read; her poison is the unresisted damage, Death's Hand gloves are not in T10, S damage plan section 2). Merc: alive at the pull in all cells (V `merc: alive`), dead at some point of the run in Paladin 16, Sorceress 14 and Sorceress 16 (V `merc: died`, whole run, not the fight window); its damage share is U. Positioning and kite: the Sorceress 16 fight logs 1 to 2 kites (V `combat fight` line); no cell shows the stand versus kite choice as the cause (U).
- Area level versus clvl: monster level 12 predicts her damage and life, not the bot's: the hero has a T10 weapon (6 to 11 Paladin, 1 to 5 Sorceress, V zone-entry log) and 3 to 4 potions of 30 life; the arena table (docs/research) and the gate are measurements of that bot, so "clvl 20" means "the clvl where this kit's two clocks cross", not the game's requirement (the actgates tag quotes a human at clvl 9 to 10, S).

## 6. Likely lever per class (I, from the numbers)

- Paladin: healing and the potion decision (clocks 1.1 to 1.9, heal 0 to 87), then damage (30 to 54 dps at 14 to 20). Life is not the first lever (worst burst far below max life). The retreat (portal at 45 percent) is the existing answer and was already on by default for the Paladin here, yet the hero never reached the portal (chicken loop), so check why the staged retreat did not fire before changing numbers (U).
- Sorceress: damage (attack table), clearly: 20 dps against 1024 life.
- Both: the arena kit fix of section 3 before any new arena sweep, otherwise runs differ from the earlier sweeps.

## 7. Limits

One seed, one attempt per cell (replays differ little but it is ONE sample; S bossarena-sweep section 3). The kit is the defective one of section 3. Window and dps are frame based (a frame is 5 to 6 ticks, 0.2 s), life steps of one frame can hide a potion and a hit in the same frame. `boss.retreat` was left at the default. No data or Go outside `cmd/clipstap` and `tools/clips` changed.
