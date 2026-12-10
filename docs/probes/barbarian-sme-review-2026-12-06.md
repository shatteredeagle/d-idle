# Barbarian Andariel: veteran review and five levers (card barbsme, 2026-12-06)

Author: Claude (agent barbsme, d2-sme style review). Read-only advice: no code, no game, no measurement was run for this note.

Tags: `known` = I am confident of it from 1.14d play or data tables; `likely` = I believe it but a data check is cheap and should come first; `guess` = plausible, unverified. Evidence from the repo is cited by file (docs/probes/barbarian-andariel-2026-12-05.md, potsupply-2026-12-06.md, data/gearTiers/barbarian.json, internal/plandata/build-barbarian_melee_normal30.json, docs/research/kolbot-skill-matrix-2026-12-05.md). The potgrade note named in the brief is not on main; I did not see it.

## What the data says (repo facts)
- The hero is not killed; it is worn down. 19 of 23 chickens are on Catacombs 4 at 16 to 28 percent life, belt empty, Andariel at 100 percent life in most views. Idle time is mostly hit recovery under the crowd (665 s anim_lock) and backing off while surrounded.
- Potions: a Minor Healing is 12 percent of about 377 life. Raising the pack drink window changed nothing (chickens 15 vs 15). The lever "drink more" is dead; "be hit less" and "heal per second" are what remains.
- Gear is fixed normal quality, no leech, no resists, no sockets. Skills before clvl 24 are Bash, Axe Mastery, Double Swing, Howl, Shout (rows 12 and 13), Double Throw (14). Frenzy only from 25.

## Q1. How a competent human gets a Normal Act 1 Barbarian to Andariel

1. Do not fight the lair crowd at all. A human treats Catacombs 4 as a run, not a clear (known for the general habit; the Catacombs 4 layout and path length are a guess to check in the map data). The merc and hero kill what blocks the way; the crowd is dragged behind and left. The bot's logs show 54 crowd-retreats and 23 chickens, i.e. it engages the crowd every time it is touched.
2. Retreat by town portal, not by leaving the game (known mechanic: a portal returns you to the same spot, the level and its dead monsters persist; leaving the game rebuilds the level). The bot has a town-portal safety decision (3 in 8 runs) but chicken (25 percent) fires first 19 times. Each chicken costs a full walk back through four levels in a 45 virtual-minute budget. A human portals at 40 to 50 percent, restocks, and steps back in with Andariel's room half done (likely: monsters regenerate slowly, a boss's life comes back over minutes, not instantly).
3. Skills (likely, from Maxroll and Icy Veins style Normal routes): Bash early, then put points where they change the fight. The Warcries tree beats extra attack points in a crowd: Howl (monsters flee: breaks a surround, known behaviour, strength depends on level difference), Find Potion (corpses drop potions of the monster's level grade, which can beat the vendor grade in Act 1; likely), Shout (defence for hero and merc), Battle Orders at clvl 24 (big life, mana, stamina bonus; known). Concentrate (level 18 skill, likely uninterruptible on swing, needs Bash and Stun as prerequisites; check skills.txt) would attack the 665 s of hit recovery directly, but costs Stun points that do nothing else (guess for the value, known for the prerequisite shape). Iron Skin and Natural Resistance: skip in Normal (likely; the defence number is small against poison and the resist is for Nightmare plus).
4. Weapon: a human uses a one-handed axe or mace in each hand when Double Swing or Frenzy is the main skill (guess: dual wield uses both weapons per swing, to be checked in skills.txt; the bot keeps a shield in lhand for every tier, `data/gearTiers/barbarian.json`). Block matters little for a low-dexterity Barbarian (likely) so the shield may be a net loss against a crowd; this is the one claim I rate worth a test before any skill change.
5. Merc: Act 1 only (Andariel unlocks Act 2, known), so the Rogue. Rogue arrow type matters: Cold Arrow slows and so protects the hero in a pack, Fire Arrow does damage (likely). The bot has no merc equip verb (gaps list in the tier file) so the merc is naked; the merc is dead in a large share of the logged runs. A human keeps the Rogue alive by reviving her in town on every portal trip, which ties back to point 2.
6. Rejuvenation potions: not sold in Act 1 (known). They arrive by drops and Find Potion. Do not plan on them.
7. Life leech: a normal-quality 2ax gives nothing. A magic or rare weapon with "of Leech" style leech (likely a few percent per hit) heals single digits per swing at these damage numbers; against a crowd of weak hits it is small (guess). Leech is a late lever, not the first one.
8. Which fights to skip: everything optional on Catacombs 4 and the door packs; take Andariel with the merc alive and at least 6 potions in the belt (the belt is the only fast supply, known: pack drinks cost a panel visit, 1.2 s measured in potsupply).
9. Stairs and waypoint: Catacombs 2 has the last waypoint before the lair (likely, verify in the area data); a town portal opened at the Catacombs 4 arrival stairs is the human's reset point. Fighting at the stair or a corridor mouth keeps the crowd to one or two attackers (known principle; the exact spots are a guess).
10. Kolbot SoloPlay (kolbot-skill-matrix, ideas only): precast shouts, Double Swing or Frenzy, Howl when more than the near-monster limit stand within 6 at 85 percent life or less, Battle Cry and War Cry on packs, Find Potion and Find Item after a clear, Taunt on ranged monsters, potion at 75 percent, chicken at 10. It never backs off a crowd; it uses crowd control (Howl, Battle Cry) instead of movement. Of those, the bot has none except Shout.

## Q2. What looks wrong to a veteran

| # | Observation | Tag | Why it matters |
|---|---|---|---|
| a | Chicken at 25 percent beats portal-retreat | likely | Throws away progress and costs four-level walks |
| b | No crowd control (Howl, Battle Cry, Taunt) | known (missing rows) | Kolbot's Barbarian uses it instead of backing off |
| c | Backing off while surrounded at 57 to 62 percent life | known (logs) | Free hits, no gain; the "fight on" tweak failed too, so the real fix is fewer attackers, not stance |
| d | Half the belt is mana (`hp1,hp1,mp1,mp1`) | likely | A melee Barbarian with Bash and Double Swing barely spends mana; but hp1x4 measured 1 of 8, so the potion grade, not the layout, is the cap |
| e | Minor Healing only | likely | Akara's stock depends on level and difficulty; check the real stock at clvl 18 before concluding "Minor only" (guess that Light Healing is available) |
| f | Shield plus one axe on a Double Swing and Frenzy build | guess | See Q1 point 4 |
| g | Stats and level | guess | clvl 14 to 24 is the normal human window for Andariel, so level alone is not the miss; Battle Orders at 24 is the first big jump, and clvl 26 and 28 were never tested |
| h | Frenzy at 25 only | likely | Double Throw is paid at 14 only for the prerequisite; those points sit dead for ten levels |
| i | Merc naked and often dead | known (gaps list, logs) | Hero takes the whole crowd |

Overall: I would not call the build wrong; I would call the tactics wrong. A Normal Barbarian at clvl 18 to 22 with 377 life and normal gear is borderline, and every human fixes borderline with tempo (portal, skip, crowd control), not with extra potions.

## Q3. Five ranked changes

All metrics are continuous so n=8 can show a direction. Use the same pair of registered seed sets for both arms (never different seeds per arm: the baseline and the A/A already differ by 2 of 8 kills), run an A/A first on the new set, and prefer a Catacombs-4-only drill (start at the Catacombs 3 to 4 stairs, kit and potions as now, 16 seeds, short budget) for iteration, with the full from-town cell only as the final confirmation.

| rank | Change | Expected effect | How to measure |
|---|---|---|---|
| 1 | Portal-first retreat on Catacombs 4: at about 45 percent life with the lair crowd near, portal, restock hp potions, revive the merc, re-enter; chicken only as the last resort below about 15 percent | Chickens drop, Catacombs 4 progress persists, Andariel gets hit more often per budget; I expect the largest single gain (likely) | Per run: chickens, portals, time spent in Catacombs 4, Andariel life percent at run end, kills; success = Andariel life at end below 50 percent in more than half the runs |
| 2 | Howl as a crowd side action (kolbot's rule: 4 or more hostiles within 6 and life 85 percent or less) plus Taunt or Battle Cry only if Howl works | Fewer simultaneous attackers, less anim_lock; the owner's Howl row is carded (2125) | anim_lock seconds and p95 hostiles-near per fight in d2why, chickens per run, Howl cast count and "no_effect" rate |
| 3 | Fix or verify the supply: read Akara's real stock at clvl 18 and 22 (one throwaway read), buy the best grade, and spend one point on Find Potion (needs Howl) with a corpse-pickup pass after each pack | Potions that heal 25 to 40 percent instead of 12 percent; without a stronger grade the potion levers are dead (potsupply result) | Stock listing; heal per drink in logs; potions at Andariel entry; belt0 line count per run |
| 4 | Weapon setup test: two one-handed weapons (no shield) at T18 and T24 against the current axe plus shield | Higher damage per swing from Double Swing and Frenzy if dual wield helps (guess); costs block | Kill time of a fixed pack in the drill (a plain throwaway arena fight, 16 seeds), life lost per kill |
| 5 | Level and Battle Orders cell: clvl 26 and 28 from town, plus Concentrate (needs Stun) as an alternative spend of those points | Battle Orders is the known first big jump; this also fills the untested rows of the gate board | Kills of 16 per cell with a CI; compare to the 20 and 22 cells; I give a low prior for level alone (guess) |

Ordering rationale: 1 and 2 change the fight's shape and are measurable on non-kill metrics; 3 is a cheap read that decides whether a whole class of levers can work; 4 is one data swap; 5 is the expensive one and the evidence (0 of 8 at 20 and 22, 1 of 7 at 24) says level alone is not enough.

## Not done / limits
- No measurement here; every effect is expectation (likely or guess). Nothing was checked against skills.txt, the area data or the vendor tables; check those before writing a card.
- Whirlwind is deliberately absent: it is a clvl 30 plus tool, the driver is unsupported (barbarian-andariel note), and it needs a free landing area that a crowd does not give.
- Merc choice is fixed to the Rogue by the rules above; her gear is the only merc lever and needs a fork verb.
