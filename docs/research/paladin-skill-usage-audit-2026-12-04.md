# Paladin skill usage audit, 2026-12-04

> status: research, offline (card `palskill`, TASK-1741). No code change, no new game run, nothing pushed or posted. Consumer: the next boss-behaviour arena round (section 7). Companion models: [pal-skill-matrix.md](pal-skill-matrix.md) (damage model, I), [boss behaviour probe](../probes/boss-behaviour-2026-12-04.md).

Tags: **V** read from a log, frame or game table (source named); **S** a source or an earlier doc of ours; **I** my arithmetic from V inputs; **U** not known.

## Answer in plain words

1. The owner saw something real, but it is not a bug in binding. The bot never "binds" the left skill: it sends each swing as `cmd skill <id> ... left` (`internal/d2dcombat/input.go` Swing; `fight.go` skips SetLeft for a swinger backend), so the left-skill icon on screen is not what the bot attacks with (V code). What it attacks with is plain `Attack` for every fight below clvl 12 (the profile has no band for Sacrifice or Smite there, `avoid: Sacrifice`; V profiles.json), and from clvl 12 a mix of Zeal and plain Attack.
2. From clvl 12 Zeal is cast for about 60 to 70 percent of the kills at clvl 14 in three earned Paladins; the rest are plain Attack (V, section 2). Whether this was "intended": the Attack fallback is by design (Zeal costs 2 mana, nothing affordable falls to the free Attack), but no one decided that Zeal 3 beats Attack; in the d2d the matrix says it does not (section 4).
3. One aura only, yes. In the Andariel fights Might was up in every fight frame, with no swap (V, section 3). Outside fights the ladder flaps between Holy Fire, Might and Prayer.
4. The limit at clvl 14 is not mainly damage per second in contact; it is time in contact. The hero (175 life) loses about 24 life per second to Andariel and leaves or dies after about 5 s of swinging (V frames). The "about 30 dps" figure averages those 5 s with 15 s of running.

## 1. Method and sources (V)

- Clip frames `~/d2d-lab/clips/frames/paladin-clvl{14,16,18,20}-seed350/frames.jsonl`: 516, 522, 664, 520 state lines (0.2 s each) with `lskill`, `rskill`, `aura`, mana, life and Andariel's life. Bot logs of the same cells in `~/d2d-lab/clips/runs/`. Setup is CHEATED/IMPOSSIBLE (arena, level written, gear tier T10, merc; `docs/probes/test-characters.md` rule): mechanics only, never balance evidence.
- Earned Paladin, three seeds (411, 412, 413), clvl 1 to 20 played through, bot logs in `~/d2d-lab/earnedpal/out`: kill lines carry `last_skill` and `clvl` (minute lines). Uncheated play.
- 32 arena cells `~/d2d-lab/bossbehaviour/out/k14-{before,current,stairs,aa}-61x` (clvl 14, seeds 610 to 617).
- Game tables read with `cmd/mpqcat` on the user's MPQs (Skills.txt, Weapons.txt, MonStats.txt, CharStats.txt).

## 2. Which skill was left, right, and cast (V)

### Left and right in the clips
Left skill id 106 (Zeal) in all 2,222 frames of the four clips, including frame 1: it never changed. Right skill over the whole clip (clvl 14): Might 98 in 247 frames, Holy Fire 102 in 237, 27 frames on Sacrifice, Holy Bolt, Zeal and 0 at the start; 17 right-skill changes in 103 s. clvl 16: Might 270, Holy Fire 200, Prayer 20 (22 changes); clvl 18: 373 / 259 (19 changes); clvl 20: 269 / 218 (16 changes). The bot logs show `combat aura up` and `combat skill selected hand=select-right` (path verb) for each swap; none for the left hand in any log (zero `SetLeft` selections in 3 earned logs, "other sel 0").

### What was actually cast (kill lines, `last_skill`)

| source | clvl | Attack | Zeal |
|---|---|---|---|
| clip cells (older tip, kit defect: no mana potions) | 14 / 16 / 18 | 201 / 219 / 159 | 0 / 0 / 0 |
| clip cell | 20 | 86 | 87 |
| earned 411 / 412 / 413 | 1 to 11 | 100 percent | 0 |
| earned 411 / 412 / 413 | 12 | 479 / 490 / 405 | 602 / 561 / 477 |
| earned 411 / 412 / 413 | 14 | 244 / 226 / 391 | 575 / 429 / 605 |
| earned 411 / 412 / 413 | 17 | 79 / 348 / 399 | 896 / 1496 / 1281 |
| arena k14, 32 cells pooled | 14 | 2,647 | 2,178 |

So: before clvl 12 it is plain Attack by construction (V profiles.json: the bands are `[Zeal, Attack]` from 12, `[Attack]` below; Sacrifice is on `avoid`; Smite is only in the hammerdin profiles). That matches the owner's "left was always a normal swing" for every level up to 11 (and the whole leveling run is 11 of 20 levels). The clip cells at clvl 14 to 18 show no Zeal in kill lines although the fight with Andariel did cast it (mana dropped 2 per cast, 3 to 5 casts in 22 s; `cast expect failed Zeal no_effect` once, ok 4). Why those older-tip cells differ from the arena rows (about 45 percent Zeal) is U.

### Why Attack at clvl 12 and up (I)
`PickAttack` takes the first affordable skill in the band list (`skills.go`); Zeal costs 2 mana (Skills.txt mana 2, lvlmana 0, V mpqcat). The planner shadow line says `warnings=mana_starved` at clvl 14 (V bot log). The arena hero has max mana 15 at every clvl 14 to 20 (V frames `mana=x/15`, energy 15): the level write did not grant the 1.5 mana per level a played hero gets (CharStats ManaPerLevel 6 quarter-units, V; a played clvl 14 Paladin has about 35, I). Zeal's share is mana-bound; I did not isolate it (U).

### Zeal is not held
The d2d backend swings by skill id once per fight tick (`Swing`), so `press.go`'s held-click slices apply only to a click backend (V code). The strike chain is one cast of 2 to 5 strikes (Zeal level 1 to 4+, calc1), 15 ticks per strike in d2d against 7 in game.exe (S, pal-skill-matrix section 3.2, "V run").

## 3. Auras (V)

- Andariel fight frames: aura 98 (Might) in 116, 122, 275 and 122 frames of clvl 14, 16, 18, 20; zero changes inside the fight. The ladder Prayer (life) / Holy Fire (`needsCrowd`) / Might therefore resolves to Might for a single boss (right).
- Outside the boss: in one arena cell (k14-current-610) 12 right-skill selections in 25 s of clearing, Holy Fire to Might to Holy Fire to Prayer; 293, 316, 236 selections in the three earned runs (Might 132 / 129 / 101, Holy Fire 122 / 124 / 87, Prayer 38 / 61 / 47 aura-ups). Each swap is a verb call, cheap, but nothing I read shows a pause (U cost).
- Resists V (MonStats, Normal): Andariel physical 0, fire -50, cold 50, lightning 50, poison 50 (Normal; 80 in the base row), magic 0. A -50 fire resist makes Holy Fire damage x1.5, not x2 (I, the engine applies 100 minus resist).

## 4. The build at clvl 14 and 16 (V)

Arena hero skills (state `skill_levels`, ledger): clvl 14: Might 6, Sacrifice 1, Prayer 1, Holy Bolt 1, Holy Fire 1, Zeal 3 (13 points, matches table `paladin-normal30-v2` rows 2 to 14). clvl 16: Holy Fire 2, Zeal 4. clvl 18: Holy Fire 3, Blessed Hammer 1. Zeal and its prerequisite Sacrifice are learned (Zeal reqlevel 12, reqskill Sacrifice, V Skills.txt). Stats at clvl 14: str 49, vit 65, energy 15, life 175.

Kit weapon: the T10 Paladin kit is a Scepter (`data/gearTiers/paladin.json`, V), 6 to 11 damage, no speed modifier, str 25 (Weapons.txt, V); class `mele`, so Zeal is allowed (skill itypea `mele`, V). The 6 to 11 in the clip strip is the weapon, not a hit.

Skill values from Skills.txt (V) and the matrix (S/I):
- Might: damagepercent = 40 + 10 per level above 1 (Param3 40, Param4 10): Might 6 = +90 percent.
- Sacrifice: damage +180 percent +15 per level (ln12 with Param1 180, Param2 15), mana 0, attack rating +20 percent; the life price is 8 percent of damage dealt (Param3 8, S).
- Zeal: strikes min(2 + level - 1, 5); damage bonus 0 below level 5, then +6 per level, +12 per Sacrifice level; attack rating +10 +10 per level; 2 mana.
- Holy Fire level 1 to 4: 1.0 to 1.75 damage per second per monster in reach, level 6 about 2.25 (S, matrix: V run of the game function).
- Holy Bolt 1 point: no attack role in any profile (V `profiles.json`: not in a band), it is the prerequisite of Blessed Hammer (reqlevel 18, V).

Model (I, d2d swing 15 ticks = 1.67 strikes per second, scepter average 8.5, strength bonus +49 percent from 49 Str, no misses, defence ignored):

| setup | per strike | hero dps |
|---|---|---|
| Attack, no aura | 12.7 | 21 |
| Attack or Zeal 3, Might 6 | 20.3 | 34 |
| Sacrifice 1, Might 6 | 35.6 | 59 |
| Sacrifice 4, Might 6 | 39.4 | 66 |
| Zeal 3 to 4 plus Might 6, d2d | about 20.3 (Zeal's own bonus 0 to 6 percent; matrix 17.5 to 18.2 against Attack 16.5 to 16.7) | 34 to 36 |
| Might 6 to 9 (3 more points) | 22.9 with Sacrifice 0 | +4 dps per three points |
| Holy Fire 3 on Andariel | 2 per second x 1.5 (fire -50) = 3 | +3 dps single target |

So in the d2d: Might 6 is worth +13 dps against Holy Fire 1 to 3 at +1.5 to 3 on a lone boss (I). Zeal beats Attack in game.exe (7 tick spacing, matrix 31.8 against 16.7 at Zeal 4) but the d2d spacing makes it about equal (matrix; S, D1 "no PR candidate"). The only large lever on the table is Sacrifice (+75 percent per strike for one point, already learned and never used because it is on `avoid`).

Observed damage on Andariel in the clips (V frames, life drops per 0.2 s): clvl 14: 28 hits totalling 555 life in 15.8 s; 12 of them are 28 to 45 life and make 476 of the total, all in the 4.8 s while the hero is in attack mode (pmode A1) at frames 118 to 141; after the hero turns away only 2 to 9 per hit. clvl 16: 19 large hits, 922; clvl 18: 18, 904; clvl 20: 20, 948. Who delivers the 40 life hits (hero strike or merc arrow) I cannot tell from frames (U); the model strike is about 20, so part is likely the Rogue. Contact rate is about 100 per second in the clips (V frames), the bossbehaviour "about 30 dps" is the average over the whole 16 s window.

Why the hero stops: life 175 at pull, 60 at frame 142 (4.8 s later), 0 at frame 196 (V frames; Andariel about 24 life per second, I); Andariel A1 damage 76 to 238 at to-hit 153 in the base row (V MonStats, Normal row 180 to 220); the hero has no life buffer from `Holy Shield` (needs clvl 24 and Charge, V) and Prayer 1 heals little (U).

## 5. What guides do (S, web)

Icy Veins Zealot (D2R): Might 1, Sacrifice 1, Resist Fire to level 6, Holy Fire 6 points from clvl 6 to 11, Zeal 1 at 12, rest in Holy Fire until the Fanaticism respec at 30 (https://www.icy-veins.com/d2/zealot-paladin-build; leveling page https://www.icy-veins.com/d2/paladin-fastest-leveling-build not read in full). Wowhead's leveling pointer: Holy Fire for packs, Zeal for single targets. Maxroll's leveling page goes to Blessed Hammer from clvl 20 (https://maxroll.gg/d2/guides/paladin-leveling). Earlier mined sources are in `builds-sorceress-paladin-2026-11-30.md` (Holy Fire 6 to 9 in Normal, Zeal main, Might first). The guides are for human play with merc and potions; they do not argue Holy Fire against a single boss. Our v2 table spends only 3 Holy Fire points by 18 and 6 Might.

## 6. Ranked recommendations (all I, estimates from section 4)

1. **Sacrifice as the opening and main attack against bosses, Zeal after** (profile, data only): drop `avoid: Sacrifice` for the default Paladin profile in a boss band (or put Sacrifice before Zeal in the `Zeal` band for elite and boss targets). Expected: hero dps 34 to 59 (+75 percent per strike) for a life price of 8 percent of damage dealt, about 4.7 life per second at 59 dps against a clvl 14 hero's 175 life (I), i.e. about 20 percent more life loss per second against Andariel's 24. Net effect on time-to-kill of 1024 life for the hero alone: 30 s to 17 s. Unknown: whether d2d's block cancels Sacrifice as it does Smite (matrix D8, S).
2. **No Holy Fire swap in the ladder unless 6 or more monsters are in reach, and pin Might for bosses** (profile aura `needsCrowd` threshold, data only): Holy Fire 1 to 3 needs about 6 to 9 monsters inside 9 subtiles to match Might 6's +13 dps (I; the matrix gave 3 at clvl 6). Today the ladder flaps (12 selections in 25 s). Expected: no damage change in the boss fight (Might already up), less noise in trash and fewer wasted right-click sequences (U size).
3. **Move the three Holy Fire / Prayer / Holy Bolt points before clvl 18 into Sacrifice (levels 2 to 4) and Might 7 to 9** (table `paladin-normal30-v2` rows 4, 10, 11): Sacrifice 4 +11 percent per strike over Sacrifice 1, Might +4 percent per point; both small next to recommendation 1, and Holy Bolt must come back at 17 for Blessed Hammer 18 (reqskill, V). Expected: +5 to 10 percent damage; costs Prayer's heal and Holy Fire's AoE (U value). Do this last.
4. Not recommended now: weapon (a 6 to 11 Scepter is weak, but only +3 average damage is available without a gear card), and a mana fix (energy points, mana potions) for Zeal, because Sacrifice costs none; the arena's 15 max mana is a setup artefact (V) that makes any Zeal share read low.

Survival is the bigger gate: more life (vit already 65), a heal for the retreat leg, or a longer window with the merc alive would raise contact time from 5 s toward the 10 s that 100 dps in contact needs. That is the boss-behaviour card's area, not the skill table.

## 7. Experiment plan (not run; for the arena owner)

Register seeds 620 to 627 under `boss_behaviour_3` first (clvl 14, Paladin, gear T10, merc on, from-town, `-attempts 1`, `-behaviour on`). Arms, same seeds, 8 seeds each:
- A control: current tip.
- A2: A again (A/A, estimates the seed noise; a difference under it counts as zero).
- B: Sacrifice before Zeal for bosses (recommendation 1) only.
- C: B plus Might pinned and Holy Fire only at 6 or more hostiles (recommendation 2).
- D: C plus the table change (recommendation 3), only if C moves the numbers.
Measure per cell: Andariel life percent at the end, seconds in attack mode (pmode A1) per pull, hero life lost per second of contact, kills, `writes after start: 0` from the ledger. Report the Sacrifice life price (hero life lost to the 8 percent) separately. Because the arena hero has 15 max mana, also run the A arm once with max mana set by setup to the played value (about 35) and mark it CHEATED; the clip kit defect (no pack potions) must be fixed first or named in each cell.

## 8. What I could not settle

- Who delivers the 40-life hits (hero or merc): needs a cell with the merc off, or the hit log of the d2d (U).
- Why the older clip tip shows zero Zeal in kills at clvl 14 to 18 and the arena rows show about 45 percent (U).
- Whether the left-skill icon in the game window shows Zeal or Attack in a real earned run: the clips show Zeal (V), the journals of the earned runs are hashes only (U).
- Holy Fire and Prayer values at the table's levels are from the matrix (S), not rerun.
