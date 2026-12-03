# Sorceress damage plan against Andariel (Normal), proposal for an opt-in attack table

> status: research proposal, 2026-12-04 (card sorcdmg). Advice and data only: no Go, no game, nothing applied. Consumer: the coordinator (review gap G5 of `docs/reviews/boss-fight-review-2026-12-03.md`). Gear tiers: `docs/research/fixed-loadouts-rev3-2026-12-04.md` (read from branch `agent/loadouts3`, it is not on main yet).

Tags: V = read this run from the 1.14d tables (`go run ./cmd/mpqcat /tmp/d2mpq data\global\excel\<file>.txt`: skills, monstats, monlvl, charstats, misc) or computed from them with the formula `docs/research/skill-damage-trace.md` proved against game.exe; S = a source named; EXP = veteran experience; U = unverified; I = my arithmetic on V inputs.

## 1. Verdict

Not sensible as it stands, fixable with data. The default table puts 14 points in Charged Bolt by clvl 18, and Andariel's Normal row halves lightning (V `monstats.txt` Normal: ResFi -50, ResLi 50, ResCo 50, ResPo 80). Her fire resistance is NEGATIVE, so Fire Ball does 1.5x. What a veteran does: Fire Bolt to clvl 11, then every point into Fire Ball, no Teleport, no Static Field, stand at the door, portal at 40 percent. The repo already has most of that table (`build-sorceress_fire_normal30`, experimental, profile `sorceress/fire`); the proposal below trims it for the Andariel window. S: Maxroll's Andariel guide also says fire is the best approach (https://maxroll.gg/d2/meta/andariel-farming-guide, Hell row -50 fire; the Normal numbers here are from the install).

## 2. Andariel's numbers (V)

- Level 12, life 2562 x monlvl HP 40 percent = 1025 (V monstats + monlvl; the repo's `danger.Boss` says 1024). In-game readout: U, check the unit life at the pull (log line).
- Melee A1 76-238 x monlvl DM 8 percent = 6 to 19 (V). Her ranged `AndyPoisonBolt`: poison 32-64 per frame-tick over 800 frames, about 100 to 200 damage per bolt over 32 s at zero resist (V missiles.txt `andypoisonbolt`, formula for total EMin x ELen / 256 is EXP). With Death's Hand (poison res 50 plus length -75 percent, loadouts rev3 section 6) about one tenth of that: 10 to 20 per bolt (I). Velocity 8, run 8 (V): she closes faster than the Sorceress walks.
- Obstacles in her room block her poison shots (S Maxroll page above).

## 3. Which attack, from the tables (V, vs Andariel, average roll, per cast)

Formula: (EMin + level brackets) x 2^HitShift / 256, plus synergy percent x sum of synergy levels, then (100 - resist). Fire Ball synergy +14 percent per Fire Bolt level, Fire Bolt +16 percent per Fire Ball level (V `Param8`). Cost: (mana + lvlmana x (L-1)) x 2^manashift / 256.

| attack, points at clvl 18 (18 skill points) | per cast vs her | mana | casts for 1025 | total mana |
|---|---|---|---|---|
| Fire Ball 7, Fire Bolt 11 (this proposal) | 198 | 8 | 5.2 | 41 |
| Charged Bolt 14 (default table), 16 bolts of 4.8 each, half of them hit (hit share U) | about 38 | 9.5 | 27 | 256 |
| Nova 7 (Maxroll order) | 26 | 21 | 39 | 820 |
| Ice Blast / Glacial Spike | 20 to 40 at these levels, cold halved | 8 to 12 | 30+ | 300+ |

Static Field (V `Param4`: 25 percent of current life, no minimum, radius 5 + level yards, 9 mana, range 3 subtiles in the bot's code): 1025 -> 769 -> 577 -> 432 -> 324 over four casts. Normal has no floor (V `docs/sme/class-druid.md` difficulty line: floors only in Nightmare 33 and Hell 50 percent; S classic.battle.net difficulty page). Whether a boss takes the full 25 percent is U. Even if she does, one point is about 6 percent of Fire Ball damage, two to three melee-range casts cost two to three of her attacks, and Fire Ball at clvl 18 does 198 per 8 mana from range. Verdict: do not buy it for this fight; it belongs to Charged Bolt and Ice builds that have nothing else. `staticOpener` is a no-op while the skill is unknown (V `internal/combat/fight.go` line 869), so the table needs no code.

Frost Nova (cold, halved on her; chill on a boss is U), Cold Armor/Frozen Armor (V: `skill_armor_percent`, a percent of ARMOR; the Sorceress wears none at T10/T18, so it adds about nothing; chills melee attackers only), Thunder Storm (clvl 24, needs Nova and Chain Lightning, lightning halved): none helps this fight; Frozen Armor and Warmth are bought at clvl 25/26. Warmth gives +30 percent mana recovery at level 1 (V), which matters between fights, not in one.

## 4. Skill order and the plan (clvl 1-24)

Points: clvl-1 plus Den (row 5); Radament and Izual come after Andariel. Totals at clvl 30: Fire Bolt 11, Fire Ball 17, Telekinesis 1, Teleport 1, Frozen Armor 1, Warmth 1, Fire Mastery 1 (33 points = 29 + Den + Radament + 2 Izual). Passes `buildfile.CheckTable` (legal order and prerequisites; run this session on a scratch copy, nothing left in `internal/`).

| clvl | spend |
|---|---|
| 2-11 | Fire Bolt each level (11 with the Den point); Fire Bolt is the attack at 2.5 mana flat and it is the Fire Ball synergy. The class start skill (V charstats `StartSkill fire bolt`) is not counted: any free level is margin |
| 12-22 | Fire Ball each level (Fire Ball needs clvl 12, Fire Bolt 1, V). Radament point (Act 2) goes on Fire Ball |
| 23, 24 | Telekinesis, Teleport (the Act 2 and later walker; no Teleport in the T10/T18/T24 kit means not before the kill) |
| 25, 26 | Frozen Armor, Warmth |
| 27-29, 30 | Fire Ball; 30 Fire Mastery plus the two Izual points on Fire Ball |

Alternative the veteran would also take (EXP): a Fire Wall line (Inferno 6, Blaze 12, Fire Wall 18, V reqlevel) needs three prerequisite points and wants a stationary target; Andariel does not stand still. Not proposed.

Stats: all points Vitality (str 10 stays, no armour), because life is the limit: 40 + (clvl-1) + 2 x (vit-10) (V charstats LifePerLevel 4/4, LifePerVitality 8/4; the review's 164 at clvl 16 on the energy plan checks within 5 percent) gives 227 life at clvl 18 against 179 on the energy plan. Mana: 35 + 2 x (clvl-1) + 2 x (energy-35) + 45 gear (Bane Ash 30, Lenyms Cord 15) = 114 at clvl 18 with no Energy points, against 41 mana for the kill. WHERE THE 24 ENERGY POINTS MATTER: not at Andariel (they buy 48 mana, six Fire Balls, for 48 life, one-third of a poison bolt or about four melee hits of hers). They would matter for door-crowd clearing and later for Teleport 24 and Blizzard 23+. Verdict: do not spend them before the kill; U for the clearing cost, measure mana at the door.

## 5. Damage and kill time (clvl, Fire Ball level, per cast vs her, casts, seconds)

Assumptions: life 1025 (V); resist -50 (V); Fire Bolt 11 synergy (V); cast time 13 frames = 0.52 s at 0 FCR (S rev3 section 8, U for 1.14d frames); +30 percent for projectile flight and misses (EXP/U); she is alone in the room and the pull is clean; no Static Field, no merc damage counted.

| clvl | Fire Ball | per cast | casts | seconds clean / +30% | mana |
|---|---|---|---|---|---|
| 14 | 3 | 91 | 11 | 5.8 / 7.6 | 67 |
| 16 | 5 | 145 | 7.1 | 3.7 / 4.8 | 50 |
| 17 | 6 | 171 | 6.0 | 3.1 / 4.0 | 45 |
| 18 | 7 | 198 | 5.2 | 2.7 / 3.5 | 41 |
| 20 | 10 | 316 | 3.2 | 1.7 / 2.2 | 31 |
| 22 | 12 | 408 | 2.5 | 1.3 / 1.7 | 26 |

Her damage on the Sorceress (I, U inputs): melee 12.5 average, rate U (assume one attack per 1.3 s), the review's 45.6 per attack includes the poison; poison is the real unknown (nothing in the install gives her speed of fire). She needs about 3 s to walk from the door, so at clvl 17+ she is dead as she arrives, at clvl 16 she lands one or two hits (about 25 to 90 life), at clvl 14 three to four. Floor for this plan without a merc: clvl 16 and life at least 180 (clvl 16 with all-vitality is about 205, I); with the Rogue alive clvl 14 is defensible; below 14 not. The gate's 10/11 floor is a tabulated number, not a kill plan (U against these rows). Default table, same fight (CB 14, 27 casts, 256 mana, I with U hit share): she kills a 179-life Sorceress long before; this is G5 in numbers.

## 6. Fighting position, kite, merc, potions (EXP unless tagged)

- Do not kite on foot: she runs at 8 (V), faster than the Sorceress; the existing script kite (G4) wastes the 3 seconds that kill her. Stand in the cleared antechamber next to an open town portal, cast from the door the moment she is visible; her poison bolts are blocked by walls and pillars, so keep a pillar between you at the pull if the layout has one (S Maxroll, layout U).
- Poison: Death's Hand gloves (rev3 T18) or one antidote at the door; drink another only when the green bar shows and life is under 60 percent.
- Portal (not leave-game) at about 40 percent life; heal at Akara; she keeps her damage. At clvl 17+ with this table the fight is usually over before the first potion.
- Merc: Act 2 mercenaries do not exist yet (Andariel precedes Act 2); the only merc is the free Rogue (rev3 section 7). Mandatory below clvl 15, nice-to-have from 16, never worth a hold above 17. If the Rogue is dead, revive only if cheap, else go on.
- Potions: belt of 8 (Sash): 6 healing + 2 mana is enough (the kill needs 41 mana, pool 114), plus 2 antidotes in the pack, one town portal scroll or tome charge. Minor Healing is 30 life and Minor Mana 20 in the table (V misc.txt `calc1`), so potions do not out-heal her; the portal is the heal.

## 7. Proposed table and profile changes

Table: `docs/research/sorceress-atk/build-sorceress_normal30_atk.json` (same schema as `build-sorceress_normal30.json`, 29 rows, opt-in by name, tier experimental, `combat: "fire"`, `mana_heavy: false`). To ship it the coordinator copies it to `internal/plandata/` and adds the catalog and selector lines (not mine to edit).

Differences from `build-sorceress_fire_normal30` (so nobody mistakes it for a new idea): no Frozen Armor and Warmth before clvl 25, Telekinesis/Teleport moved from 13/18 to 23/24 (two more Fire Ball levels at clvl 18-22), Radament point on Fire Ball, Fire Bolt 11 instead of 9 before clvl 12, stats unchanged (all Vitality).

Profile `sorceress/fire` (`internal/combat/classdata/profiles.json`), data only; the damage plan runs with NO change because bands already read `Fire Ball, Fire Bolt, Charged Bolt` with `requires: Fire Ball`. Recommended edits:
1. Drop `Charged Bolt` from both attack lists (never learned in this table; harmless).
2. `buffs`: leave Frozen Armor (inert until clvl 25).
3. Add an Andariel-class `encounters.boss` block when the schema from review section 6 exists: `kite: none`, `meleeBackoff: false`, `openers: []`, `survival: portalOutPct 40`.
4. Teleport `moves` entry is fine from clvl 24; before that the profile has no move and the walk uses stairs.

## 8. Go gaps (not data)

- No profile plays Frost Nova (so it is not in the table); an encounter row for a boss (review G1, G2, G4: survival lines, pre-portal, no script kite) is still needed; the table does not fix those, it makes the fight short enough that they matter less.
- `staticRange` 3 subtiles versus the test comment's 5 (review G5) is moot while Static Field is not bought.
- Fire Ball's explosion also hits the door crowd and friends; `combat` has no friendly-fire check for a Rogue standing in front (U).
- Atk table needs catalog and `leveler.SelectBuild` registration to be selectable.

## 9. How to verify live

- `Fire Ball` level and mana in the character snapshot at the pull (expect 5 at clvl 16, 7 at 18); Andariel life at first sight (expect 1025, else the plan's numbers move proportionally); casts and seconds from the combat log between first Fire Ball and kill message; `writes after start: 0`.
- Her resistances: read `Target.Res` from the install row (fire -50) rather than trusting memory.

## 10. Gaps in `docs/sme/`

Her attack and spray rate, poison stacking on a player, whether Static Field takes the full 25 percent from an act boss in Normal, and the hit share of Charged Bolt on a single target are not in the knowledge base; queue research or a d2d probe (all U above).

## 11. Sources

V: the five mpq tables above. S: https://maxroll.gg/d2/meta/andariel-farming-guide (fire best, poison blocked by obstacles); https://maxroll.gg/d2/guides/sorceress-leveling (the Nova/Static order the default table copies, D2R); `docs/research/skill-damage-trace.md` (formula); `docs/research/fixed-loadouts-rev3-2026-12-04.md` on `agent/loadouts3`; `docs/reviews/boss-fight-review-2026-12-03.md`. Reddit not used.
