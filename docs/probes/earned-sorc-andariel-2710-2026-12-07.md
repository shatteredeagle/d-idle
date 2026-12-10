# Earned Sorceress at Andariel, seed 2710 (2026-12-07)

Evidence: lab job 20261207-075816-3229d3-208cb0 (`run -id level.fresh-andariel-sorc-a -class Sorceress -seed 2710`, M1 Mac, bot tip 9a9177103), bot log `level.fresh-andariel-sorc-a_Sorceress_2710.bot.log`. Line numbers below are of that log. Read with `d2why -attempts` and grep; all V from the log unless tagged.

## The three Andariel attempts

| time | log line | clvl | state at lair entry | end |
|---|---|---|---|---|
| 09:21:50 | 440616 | 18 | life 117/153, heal 6, def 55, no shield, weapon 1-5, merc alive | died, killer Dark One (melee), 16 hostiles near, belt 1 HP; journal `misfire/retreat` |
| 10:05:14 | 653224 | 18 | life 133/153, heal 3, mana 62/119, merc none, 27 hostiles | boss run cancelled at life 16% by the town trip (`bot: town trip due`), not a death |
| 10:47:31 | 817692 | 19 | life 154/154, heal 6, mana 131/131, def 63, merc alive | died, killer Dark One, 9 hostiles near, belt 0 HP |

Same shape each time: `approach: no shot`, then the hero stands at distance 3 from Andariel inside 8 to 27 adds (Dark Ones, Dark Shamans), opens with Static Field, takes about 30 life per second (attempt 3: 100 to 51 percent in 0.6 s, 51 to 24 in 1.3 s, virtual time) and drinks Minor Healing potions at 51, 24, 17 and 12 percent. Kites 0, novas 0. The killer is always an add, never Andariel (Andariel was at 87 percent).

## Dominant cause: the hero was on the wrong skill and stat table (bot bug)

The run started on the default table `sorceress_normal30_atk` (line 25, `class-aware start`): Fire Bolt to clvl 11, Fire Ball from 12, all Vitality. At clvl 11 (08:15:26) the leveler bought **Telekinesis** (`leveler: plan ... +1 Telekinesis`). Cause: the Sorceress starts with Fire Bolt 1 (skill block at clvl 2 reads `Fire Bolt=2` after one point; the table counts the start level as 0, its note tags that U), so she was one point ahead; the clvl 11 Fire Bolt row was already met, Fire Ball (row 12) needs clvl 12, and `Build.PlanWhy` walked on to the first row the game would take, the clvl 23 Telekinesis. Telekinesis is a skill of the legacy table and not of the fresh one, so `SelectBuild` moved her to the legacy `fallback` (Lightning) table from then on (minute lines: `table` changes from `sorceress_normal30_atk` to `fallback` at clvl 11). From clvl 12 to 19 she bought Charged Bolt 8 (never cast: the fight picks Fire Bolt, `planner shadow ... profile=Charged Bolt best=Fire Bolt`) and Energy and Strength instead of Vitality.

At Andariel (clvl 19) that cost, against the table she was meant to follow:
- no Fire Ball (8 points on the table; Andariel Normal fire resistance -50, per the table note); she fought with Fire Bolt 10 and Static Field 1;
- life 154 instead of about 234 (40 points of clvl 12 to 19 went to Energy and Strength; 2 life per Vitality, the Sorceress rate in charstats, U not read live).

Fix (this branch, card sorcaheadhold): a skill point that the next table row cannot use yet because of its level stays unspent until that row's level, instead of buying a later row's skill. Class-agnostic (`internal/leveler/plan.go`), tested on the Sorceress and Paladin fresh tables (`TestAheadPointWaitsForTheNextRow`).

## Second order (not fixed here)

- Gear: all white shop items (Skull Cap, Hard Leather Armor, Small Shield, Wand 2-4; no rings, no amulet), defence 63, no resist item. The T18 kit has Bane Ash, Greyform, Hotspur, Death's Hand and Lenyms Cord (data/gearTiers/sorceress.json). Gold 2,766 plus stash 3,962 at clvl 19.
- Potions: Minor only in both the earned belt and the arena belt (`-belt hp1,hp1,mp1,mp1`), so not the difference. Antidotes: the T18 kit carries 3; the earned hero had none at the fight. No death was poison.
- Attempt 2 entered the lair with heal 3 and no merc although the gate wants 6 potions: the potion gate is read when the board starts the boss, not at the lair door.
- Retreat: life fell from 51 to 0 percent within about 2 s of virtual time while the reflex drank; the journal says the retreat line was never crossed. With adds this dense a retreat trigger based on hostile count near the hero (as the SoloPlay Static rule "fewer than 5 mobs within 15", docs/research/kolbot-skill-matrix-2026-12-05.md) would be the idea to test, not copied code.

## Verdict

Mostly a bot bug (table drift), with under-gearing on top. Re-measure with a fresh earned Sorceress on main after the fix before changing any gate.
