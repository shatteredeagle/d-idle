# Kolbot skill matrix and scaffold (2026-12-05)

> status: current, offline. Card `kolbotskills` (TASK-2120), branch `agent/skillscaffold`. Reads Kolbot's skill handling for all seven classes, rates each skill against our bot, and ships the missing skills as inert data rows plus two small refinements. Nothing here was measured in the live game.

Licence note. Kolbot and Kolbot SoloPlay are GPL 3.0. This doc and the data rows take ideas, rules, thresholds and structure only, paraphrased, with file and line cites. No Kolbot code or table was copied into the repo, and no code block here is longer than three lines. Where a number comes from Kolbot it is tagged S (read in the source) and stays U for 1.14d until a run of ours confirms it.

Tags: V verified live in our game, S read in a source (cited), I inference from what was read, U unverified guess.

## 1. Answer in ten lines

1. Kolbot treats skills as seven config slots (preattack, boss timed and untimed, trash timed and untimed, immune fallback timed and untimed) plus a low mana pair, and each class file runs the same pick (S, section 3). Our bands, PickAttack and the low mana ladder cover the same ground and add aim rows, press rows and a state based upkeep that Kolbot lacks.
2. The skills table below has 87 rows for the seven classes: 24 SAME, 2 OURS BETTER, 18 REFINE, 20 SCAFFOLD, 20 MISSING, 3 N/A.
3. The biggest differences are rules a slot cannot say today: boss only and crowd only skills, a recast interval (Lightning Fury 10 s, Poison Nova 2 s), curse choice by target kind, summon counts by skill level, and recast margins for buffs.
4. Shipped ON: the Raise Skeleton and Raise Skeletal Mage count now follows the game's own step curve (S, section 6). It replaces a guessed cap and costs no kill rate.
5. Shipped as a new mechanism with no current user: recast rows (`recasts` in a profile). Only two new builds use it, so every existing build plays the same line for line.
6. Eight new builds carry the scaffold: Barbarian whirlwind, Amazon lightningfury, Assassin martial, Druid elemental, Necromancer poisonmage, Sorceress meteor and nova, Paladin zealer. No plan table selects them, so they are inert until a table or the user names them.
7. A golden file proves it: for every plan table and level, what the profile plays with the skills the table owns is unchanged (section 6).
8. The Paladin aura flapping that the audit found is already fixed by `auraflap` (commit 335404b66), so no arena run is needed for it. The Sorceress immune fallback order needs an arena run and is a card.
9. Many scaffolded skills have capability driver none. That is the supported tier register, owned by another card, so the rows wait for a driver flip and a live proof. The cards list each flip.
10. Ranges: Kolbot's table differs from ours for 40 skills (section 5). Most differences are a different meaning of range, not a better number, so none was changed.

## 2. What was read

Kolbot (local read only clone, commit f74106d), cited as: Atk = libs/core/Attacks, Pre = libs/core/Precast.js, Skl = libs/core/Skill.js, SD = libs/core/GameData/SkillData.js, Attack.js = libs/core/Attack.js, Cfg = libs/config/_BaseConfigFile.js. Kolbot SoloPlay (local clone), cited as SP = libs/SoloPlay/Functions/ClassAttackOverrides and BuildFiles under libs/SoloPlay. Our side: `internal/combat/classdata/profiles.json`, `skills.json` (generated), `data/capabilities/capabilities.json`, `internal/combat/*.go`, the plan tables in `internal/plandata`, and the reviews `docs/research/skill-usage-review-2026-12-04.md`, `paladin-skill-usage-audit-2026-12-04.md`, `combat-flow-review-2026-12-04.md`. The wider deep read of the ecosystem is in `docs/research/priorart/kolbot-ecosystem-deep-read-2026-12-05.md` on branch `agent/priorartkolbot`; this doc does not repeat it.

## 3. How Kolbot structures skill use, and where ours stands

| Concept | Kolbot | Ours | Verdict |
|---|---|---|---|
| Attack slots | Seven slots in Config.AttackSkill (Cfg:538-544): preattack, boss timed, boss untimed, trash timed, trash untimed, immune fallback timed and untimed. | Bands per level and build, one preference list, one pick per tick. | The split by target kind is missing (card slotwhen 1653). |
| Timed and untimed pair | A timed skill is only cast when the game shows no skill delay; an untimed filler fills the wait (Atk/Sorceress.js:222-262; Skl:417 reads delay from skills.txt). | Same rule from the skills.txt delay (`skillReady`). | SAME |
| Immune fallback | Slots 5 and 6, plus per class dropping of an aura or skill the target resists (Atk/Paladin.js:56-92; Attack.js:2338-2415 counts Lower Resist and Conviction). | List order with PickByResist; resist read from the live stat list, which already shows curses. | SAME |
| Low mana skill | LowManaSkill pair replaces the pick when the cost is above mana (Atk/Sorceress.js:45-56). | Low mana ladder. | SAME |
| Mana gate | Cast only when cost is below current mana (Atk/Sorceress.js:222, 245). Static Field needs three casts of mana in SoloPlay (SP/SorceressAttacks.js:150). | Cost against mana, reserve for a left hand switch. | Static guard is REFINE |
| Cast wait | After a cast the class polls the game for the skill delay to clear, up to 1 s (Atk/Sorceress.js:272). | Open loop gap from a table (card castlen 1652). | Open gap; card castlen 1652 |
| Recast interval | Fixed seconds for Lightning Fury (10) and Poison Nova (2) (Cfg:653, 705). | Not expressible before this card. | Now data: `recasts` |
| Custom attack per monster | Config.CustomAttack by classid or name (Attack.js:146-190). | Encounter rows and boss rows in the planner. | SAME |
| Preattack | A skill cast on a target before it closes (Attack.js:2693-2725). | Opener rows (Static Field literal, Blizzard aim). | SAME |
| Buff and summon precast | One function per class: skill list with state, duration and a 25 percent recast margin; summons placed at random cells within 4 with retries (Pre:15-114, 311-368). | Upkeep driver with state ids from skills.txt, real durations, a share budget (mode 2 default). | Margin and swap slot are REFINE |
| Weapon swap for buffs | Cast from the slot with the most +skills (Pre:177-212). | Not handled. | MISSING (card 2121) |
| Curses | Boss slot and trash slot, state check, scareable test (Atk/Necromancer.js:66-206). | Curse rows with a when; mark driver for other classes. | REFINE |
| Army upkeep | Counts per skill level, one cast per corpse, wait for the count to rise (Atk/Necromancer.js:397-475). | Minion driver with census, capSeen. | SAME, count curve fixed here |
| After the fight | Class afterAttack: precast again, raise army, Redemption (Atk/Paladin.js:140-165). | Upkeep pass after a clear. | SAME |

## 4. The skill matrix

One row per skill or small skill group that Kolbot uses. Classes: MISSING we do not use it, SCAFFOLD data rows now exist or a hook exists without data, REFINE we use it and Kolbot's rule suggests a better precondition, timing or fallback, SAME, OURS BETTER, N/A. The status is the state of this branch, not of main: a row that was MISSING on main and got profile rows here reads SCAFFOLD.


Counts per class (rows):

| Class | MISSING | SCAFFOLD | REFINE | SAME | OURS BETTER | N/A | rows |
|---|---|---|---|---|---|---|---|
| Sorceress | 3 | 3 | 4 | 3 | 1 | 2 | 16 |
| Paladin | 3 | 4 | 3 | 2 | 1 | 1 | 14 |
| Barbarian | 5 | 2 | 1 | 5 | 0 | 0 | 13 |
| Amazon | 1 | 4 | 2 | 4 | 0 | 0 | 11 |
| Assassin | 4 | 3 | 0 | 5 | 0 | 0 | 12 |
| Druid | 1 | 3 | 2 | 3 | 0 | 0 | 9 |
| Necromancer | 3 | 1 | 6 | 2 | 0 | 0 | 12 |
| All | 20 | 20 | 18 | 24 | 2 | 3 | 87 |

### 4.1 Sorceress

| Skill | How Kolbot uses it (S, cited) | Ours | Class | Action |
|---|---|---|---|---|
| Fire Bolt, Ice Bolt, Charged Bolt, Fire Ball, Glacial Spike, Ice Blast | Four attack slots (boss timed and untimed, trash timed and untimed) pick one skill per target; a cast needs mana above the cost and a clear missile line, range from the skill table (Atk/Sorceress.js:11-59, 222-262; Cfg:538-544). | Bands per level and profile, one pick per tick (PickAttack), range and hand from skills.json; boss and trash use the same list. | SAME | Card slotwhen (1653) adds the boss versus trash split. |
| Blizzard | Timed skill: cast only when the game shows no skill delay; needs a floor cell under the target (Atk/Sorceress.js:222; Skl:33-36). | skills.txt delay as cooldown plus an aim row that picks the cell with most hostiles (cluster) in the blizzard and cold builds. | OURS BETTER | None. |
| Meteor | Same timed path as Blizzard; floor needed (Skl:33-36); the Meteorb build leads with it (SoloPlay BuildFiles/sorceress.MeteorbBuild.js). | No profile named it. New build sorceress/meteor: band from level 30 and a lead aim row (12 frames, U). | SCAFFOLD | Card 2123 (kolbotsorcmeasure): measure lead frames and radius. |
| Hydra | Attack skill with floor needed; summon count 10 heads in the skill table (SD, Hydra row; Skl:33-36). | Capability row has driver none (unsupported tier), no band. | MISSING | Card 2122 (kolbotsorccaps): flip the driver after a live look at the head census. |
| Nova | Self nova used as an attack slot; the usual lightning immune check applies (Attack.js:2338-2415). | No profile named it. New build sorceress/nova: Nova band from level 18, Charged Bolt and bolts behind it. | SCAFFOLD | Card 2123 (kolbotsorcmeasure). |
| Static Field | Cast on named monsters (StaticList) while their life is above CastStatic (60), at most 3 casts a pass, range floor((level+4)*2/3) (Atk/Sorceress.js:103-147; SD:244; Cfg:718). SoloPlay adds: only when mana is above 3 times the cost, static beats the other skills on expected damage, fewer than 5 mobs within 15 (SP/SorceressAttacks.js:150-167). | Go literal opener with the same range formula (staticRange) and a life floor knob (combat.staticFloor*); no mana guard of three casts; unbought by the default table. | REFINE | Card slotwhen (1653) moves it into a profile row; add the mana guard there. |
| Frost Nova | SoloPlay casts it when any monster is within 7, is not already chilled, is not cold immune and the line is clear; never at Andariel (SP/SorceressAttacks.js:10-14, 105-114). | Go literal crowd cast, range 5 in the table; no chilled check found (I). | REFINE | Card slotwhen: add chilled state and a cold immune check as row conditions. |
| Chain Lightning, Lightning | Ordinary bolt skills in the slots. | Blocked on the d2d build in use (capability table). | N/A | None. |
| Frozen Armor, Shiver Armor, Chilling Armor | Armor with the most hard points is chosen once (Skl:171-179); recast when the state is gone or under 25 percent of the duration remains (Pre:47-50, 491-501); the weapon swap slot with the best +skills is used for the cast (Pre:177-212). | One group, first learned name wins; rebuff on lost state with real durations (upkeep); no swap handling. | REFINE | Card 2121 (kolbotbuffs): pick by level, recast margin. |
| Energy Shield, Thunder Storm | Both kept up inside the attack loop and in precast (Atk/Sorceress.js:83-90; Pre:483-489). | Energy Shield sits in the cold and lightning buff groups; Thunder Storm in none. New builds meteor and nova carry both. | SCAFFOLD | Card 2122 (kolbotsorccaps): arena check of mana cost. |
| Teleport | Reposition into range, and a stomp loop that teleports next to an immune monster so the mercenary kills it (Atk/Sorceress.js:152-196; SP/SorceressAttacks.js:249-264). | Travel and escape hops as move rows; no stomp. | REFINE | Card immuneanswer (1656) owns the stomp answer. |
| Telekinesis | Used to pull items and during the stomp loop (Atk/Sorceress.js:187). | Not used in combat. | MISSING | Not needed for kills; no card. |
| Enchant, Warmth | Enchant is cast on party members (Pre:371-448); Warmth is never cast by the class files. | Not used. | N/A | None. |
| Low mana skill | Config.LowManaSkill replaces the timed and untimed pick when mana is short (Atk/Sorceress.js:45-56; Cfg:547-548). | Low mana ladder in the pick. | SAME | None. |
| Immune fallback | Slots 5 and 6 are the fallback when the pick is immune to the target (Atk/Sorceress.js:25-42; Cfg:543-544). | Band order with PickByResist skips an immune element. | SAME | Card 2123 (kolbotsorcmeasure): order the tail of the cold band by expected damage. |
| Precast on weapon swap | Rebuffs from the swap slot when +skills there are higher. | None. | MISSING | Card 2121 (kolbotbuffs). |

### 4.2 Paladin

| Skill | How Kolbot uses it (S, cited) | Ours | Class | Action |
|---|---|---|---|---|
| Attack aura with the attack slot | The aura rides with the attack skill: slot index +1 holds an aura, set right before the cast (Atk/Paladin.js:17-52, 296-299). | Aura ladder per band with elem and crowd rules; one aura pick per tick with a 30 s hold after a fight (auraflap). | OURS BETTER | Audit finding of 12 selections in 25 s is already fixed by commit 335404b66 (auraflap); no arena run needed. |
| Holy Fire, Holy Freeze, Holy Shock | Treated as attack auras; when the target is immune to the aura element the pick is dropped and the second slot set is used (Atk/Paladin.js:10, 56-72; Attack.js:2234-2268). | AuraPref elem skips the aura against an immune target; Holy Freeze and Holy Shock are in no ladder. | SAME | None. |
| Blessed Hammer | Three casts per call, only after positioning at one of six cells near the target (Atk/Paladin.js:179-212, 333-384); walks to a dodge point instead of casting at dolls when AvoidDolls (313-327). | Ground cast with hold, a hammer stance block on the hammerdin profiles; no doll rule. | REFINE | Card 2124 (kolbotpaladin): doll avoidance as data. |
| Holy Bolt | Ranged, extra range of 3 before it walks, friendly fire collision check; counts as damage only against undead (Atk/Paladin.js:215-236; Attack.js:2274-2300). | Skill row exists, no band names it; no undead only rule. | SCAFFOLD | Card 2124 (kolbotpaladin): needs a target filter row (undead only). |
| Fist of the Heavens | Used when the skill delay is clear; walks into range with friendly collision check (Atk/Paladin.js:237-254). | Capability driver none, no band. | MISSING | Card slotwhen (1653): boss only slot. |
| Zeal, Sacrifice, Vengeance, Attack | Melee branch with range 3, walks to the target with a wall and ranged collision check; the aura is set first, the cast uses the left hand (Atk/Paladin.js:255-277). | Zeal loop with press rows; Sacrifice behind life price rules; new build zealer carries Vengeance from level 30. | SCAFFOLD | Vengeance driver is none: card kolbotpaladin. |
| Smite | Plain walk rule excepted: Smite never walks into position (Atk/Paladin.js:284). | Smite in the hammerdin bands; walks like Zeal. | REFINE | Card 2124 (kolbotpaladin): no walk flag as a row. |
| Holy Shield | Precast when the state is gone or under 15 percent of the duration remains, and only while a shield is worn (shield gid cached) (Pre:523-539). | One buff group, rebuff on lost state; no shield check besides the item rules. | REFINE | Card 2121 (kolbotbuffs): wear check as a precondition. |
| Vigor, Salvation (running aura) | Config.Vigor swaps to Vigor while running, Config.RunningAura names another (Cfg:712-713). | Travelling aura missing (skill review gap 9); Vigor is a layout key only. | MISSING | Card 2124 (kolbotpaladin). |
| Redemption | After a clear, when life or mana is under 50 percent and more than 2 corpses lie nearby, set Redemption and wait 1.5 s (Atk/Paladin.js:140-165; Cfg:715). | Not used; bought by tables. | SCAFFOLD | New build zealer lists it as a resting aura at 50 percent life; mana and corpse count are not expressible. Card 2124 (kolbotpaladin). |
| Conviction, Fanaticism | Conviction lowers resistances and is counted in the immune check (Attack.js:2320-2336, 2358-2395). Fanaticism is the running melee aura of the Zealer builds (SoloPlay BuildFiles/paladin.ZealerBuild.js). | Aura rows exist; no band prefers them. New build zealer puts Fanaticism first. | SCAFFOLD | Card 2124 (kolbotpaladin): conviction aware immunity. |
| Charge | Left hand gap closer (SD, Charge row). | Move row exists, capability blocked on the d2d build. | N/A | Blocked, no card. |
| Low mana skill and immune fallback | Slots 5 to 8 and LowManaSkill (Atk/Paladin.js:56-99). | Band order and low mana ladder. | SAME | None. |
| Cleansing (poison) | SoloPlay switches to Cleansing when poisoned with no monster near (SP/PaladinAttacks.js:185). | Not used. | MISSING | Card 2124 (kolbotpaladin). |

### 4.3 Barbarian

| Skill | How Kolbot uses it (S, cited) | Ours | Class | Action |
|---|---|---|---|---|
| Bash, Double Swing, Frenzy, Stun, Concentrate, Berserk | Boss slot, trash slot and an immune fallback; the pick drops to the low mana skill when the cost is above mana (Atk/Barbarian.js:59-85). Melee range 3 with a walk of under 10 when no wall is between (:129-146). | Bands with melee reach 4 and surround rules; Frenzy and Double Swing in the frenzy build, Bash and Double Swing in the default. | SAME | Range numbers differ (see section 5). |
| Double Throw | Falls back to the second slot when the thrown stack is 3 or less (Atk/Barbarian.js:78-82). | Capability driver none, no band; no weapon count read. | MISSING | Card 2125 (kolbotbarbmarks). |
| Whirlwind | Whirlwind goes through a helper that tries fifteen angles around the target to find a free landing cell, boss first angle 120 (Attack.js:2658-2690; Atk/Barbarian.js:114-127). | Move rows (whirl legs with pack and radius) and press row exist in the default profile; new build barbarian/whirlwind carries them with bands from level 30. Capability driver none. | SCAFFOLD | Card 2125 (kolbotbarbmarks): flip the driver after the whirl fidelity run A6. |
| Leap Attack | Gap closer with a floor cell (Skl:33-36). | Move row (gap and escape), capability driver none. | SAME | None. |
| Shout | Precast cast order Battle Command, Battle Orders, Shout, recast when the state is gone or under 25 percent of the duration remains (Pre:540-560, 47-50). | Buff group and a vital flag for Battle Orders; real durations from state. | SAME | Card 2121 (kolbotbuffs): recast margin. |
| Battle Orders | As above; cast from the swap slot with the best +skills (Pre:551, 177-212); SoloPlay casts Battle Command twice because the first cast raises the second (SoloPlay PrecastOverrides.js:258-266). | Vital buff of the default profile. | SAME | None. |
| Battle Command | First of the three shouts (Pre:553); from level 30 in SoloPlay (PrecastOverrides.js:258). | Layout key only. New group first in the frenzy, warcry and whirlwind buff ladders. | SCAFFOLD | Capability driver none: card kolbotbarbmarks. |
| Howl | SoloPlay: when more scareable monsters than the near monster limit stand within 6 and their level is below skill level plus character level, and life is 85 percent or less (SP/BarbarianAttacks.js:12-19, 189-191). | Layout key in frenzy; mark row not added because TestProfileSideLoops keeps the Barbarian a slot list class. | MISSING | Card 2125 (kolbotbarbmarks): decide side loop for the Barbarian. |
| Battle Cry | SoloPlay: cast when any curseable monster is within 5 and none of Battle Cry, Decrepify, Terror, Taunt is on it (SP/BarbarianAttacks.js:20-26, 195-209). | No row; capability driver none. | MISSING | Card 2125 (kolbotbarbmarks). |
| War Cry | SoloPlay: only for non elite monsters within 5, not Andariel and not the listed bosses, at most once per 1.5 s per stunned pack (SP/BarbarianAttacks.js:28-35, 211-216). | Attack band in the warcry build from level 30 with melee reach. | REFINE | Card 2125 (kolbotbarbmarks): boss exclusion list and the stun memory. |
| Taunt, Grim Ward | Taunt on ranged and dangerous monster class lists within 15 (30 in the throne); Grim Ward on corpses (SP/BarbarianAttacks.js:38-91, 400-430). | Taunt has a buff driver but no rule; Grim Ward none. | MISSING | Card 2125 (kolbotbarbmarks). |
| Find Item, Find Potion | After a clear, up to three passes over corpses within 20 (60 at Travincal): skips uniques except the council, unselectable corpses, waits up to 1 s for the corpse state (Atk/Barbarian.js:185-269, 276-301). | Capability driver none; not used. | MISSING | Card 2125 (kolbotbarbmarks): value is items, not kills. |
| Low mana skill | Second pick when the cost is above mana (Atk/Barbarian.js:71-75). | Low mana ladder. | SAME | None. |

### 4.4 Amazon

| Skill | How Kolbot uses it (S, cited) | Ours | Class | Action |
|---|---|---|---|---|
| Magic, Fire, Cold, Ice, Exploding, Immolation, Freezing Arrow; Multiple Shot; Guided Arrow | Timed and untimed pair per target; range 20 for the bow skills in the skill table; a quiver check in town when the bow or crossbow has no arrows (Atk/Amazon.js:15-59, 192-201). | Bands per build; range 25 in the table (U); quiver refill is a supply chore (I). | SAME | Range difference in section 5. |
| Poison Javelin, Lightning Bolt | Same pick as the bow skills; no javelin count check in the class file. | In the javelin profile and in new build lightningfury. | SAME | None. |
| Plague Javelin, Lightning Strike, Charged Strike, Power Strike | Plague Javelin and Lightning Fury are the mana burn answers of SoloPlay (SP/AmazonAttacks.js:56-62); the strike skills are plain melee picks. | Capability rows with a driver, no band names them. | MISSING | Card 2126 (kolbotamazon). |
| Lightning Fury | Treated as timed with a fixed 10 s delay between casts (Atk/Amazon.js:207-221, 271-273; Cfg:653); SoloPlay uses it from 10 hard points on groups of 3 mana burned (SP/AmazonAttacks.js:34, 56-62). | New recast row type; build amazon/lightningfury carries it (10 s) from level 30. | REFINE | Card 2130 (kolbotrecast): arena run before any existing build gets the row. |
| Jab | SoloPlay: when the weapon tier allows and the main skill is immune while physical is not, and the monster is not lightning enchanted (SP/AmazonAttacks.js:36, 177-185). | Last attack in the default amazon band and in new builds; no immune trigger. | REFINE | Card 2126 (kolbotamazon). |
| Fend, Strafe | Strafe in the missile list only; Fend never used. | Strafe: new band at level 22 and a press row in the multishot build; Fend capability row only. | SCAFFOLD | Card 2126 (kolbotamazon). |
| Valkyrie | Summoned once through the summon helper: random cell within 4, retry up to twice the count, waits for mana up to 100 polls of 500 ms (Pre:311-368, 477-480). | Summon group, count from census. | SAME | None. |
| Decoy | Used when a merc stomp is needed or from Nightmare on, away from the fight, lifetime 10 + 5 per level seconds (Atk/Amazon.js:154-156; SP/AmazonAttacks.js:27,33,87-120; SD Decoy duration). | Capability row Dopplezon exists; new group decoy in lightningfury (census unread). | SCAFFOLD | Card 2126 (kolbotamazon). |
| Inner Sight | Cast at a monster 3 to 13 away without the state and with a clear line; also before Slow Missiles on bosses (Atk/Amazon.js:94-100, 109-112). | Layout key, buff driver; new mark row in lightningfury (radius 8, U). | SCAFFOLD | Card 2126 (kolbotamazon): confirm the mark driver handles a non self row. |
| Slow Missiles | Boss and lightning enchanted only, at most 13 away (Atk/Amazon.js:102-118; SD:SlowMissiles state). | New mark row (eliteOrBoss) in lightningfury. | SCAFFOLD | Card 2126 (kolbotamazon). |
| Low mana skill and immune fallback | Slots 5 to 8 and LowManaSkill 0 and 1 (Atk/Amazon.js:15-59). | Band order and ladder. | SAME | None. |

### 4.5 Assassin

| Skill | How Kolbot uses it (S, cited) | Ours | Class | Action |
|---|---|---|---|---|
| Trap skills (sentries) | Five traps per target, laid in a plus pattern around it from at most 20 away; when traps stand within 15 of the last spot only the missing ones are laid; bosses (Duriel, Mephisto, Diablo, Baal) and players take the boss trap list (Atk/Assassin.js:242-296; Cfg:660-662). | Trap driver with a ladder per profile; count and range rules in trap.go. | SAME | None. |
| Fire Trauma (Fire Blast) | Range 15 in the table (SD, FireBlast); ordinary attack slot. | Default band skill, range 8 in the table. | SAME | Range difference in section 5. |
| Tiger Strike, Cobra Strike, Dragon Talon, Dragon Claw, Dragon Tail | Plain left hand melee picks at range 3 (SD rows); no charge up handling in the class file. | Capability rows with the attack driver; no band named them. New build assassin/martial: Dragon Talon from 24, Tiger Strike from 6. | SCAFFOLD | Card 2127 (kolbotassassin): charge up and kick rules need the first live look. |
| Fists of Fire, Claws of Thunder, Blades of Ice | Left hand elemental finishers, picked like any melee skill. | Attack driver rows, no band. | MISSING | Card 2127 (kolbotassassin). |
| Fade | Precast with the 25 percent recast rule; SoloPlay sets it before every pack (Pre:593-595). | Buff group with Quickness as the alternative; unbought by the default table (known gap). | SAME | Table gap is card tablecover. |
| Burst of Speed (Quickness) | Only used when Fade is off (Pre:605-607). | Quickness is the skills.txt name; in the same group as Fade. | SAME | None. |
| Venom | Precast after Fade (Pre:597-599); lasts 116 + 4 per level (SD). | Capability buff row; new buff group in martial. | SCAFFOLD | Card 2127 (kolbotassassin). |
| Blade Shield | Precast (Pre:601-603); the SD row marks it timed. | Capability row says damage with the attack driver, so it cannot sit in a buff group yet. | MISSING | Card 2127 (kolbotassassin): fix the row kind first. |
| Cloak of Shadows | Cast when a monster is within 20 and the state is off; the aggressive flag walks into range; SoloPlay skips lone main bosses and lowered resist targets (Atk/Assassin.js:51-79; SP/AssassinAttacks.js:124-165). | Buff driver row; new mark row in martial (self, radius 12, U). | SCAFFOLD | Card 2127 (kolbotassassin). |
| Shadow Warrior, Shadow Master | Summon through the helper after the fight (Pre:609-611). | Exclusive minion group, after fight. | SAME | None. |
| Mind Blast | SoloPlay casts it at casters in range at the start of a fight (SP/AssassinAttacks.js:12-32). | Buff driver row, no rule. | MISSING | Card 2127 (kolbotassassin). |
| Dragon Flight (Phoenix Strike slot) | Edge of the class skill range in Kolbot (Skl:79-80). | No capability row at all. | MISSING | Card 2127 (kolbotassassin): add the row. |

### 4.6 Druid

| Skill | How Kolbot uses it (S, cited) | Ours | Class | Action |
|---|---|---|---|---|
| Firestorm, Molten Boulder, Eruption (Fissure), Arctic Blast, Twister | Pair per target; Arctic Blast and Twister listed as missile skills (Skl:37-50). | Bands with an aim row for Eruption. | SAME | None. |
| Tornado | Aimed at the target x plus a random 2 either side (Atk/Druid.js:154-162). | Cast at the target cell, capability driver none. | REFINE | Card 2128 (kolbotdruid): jitter as an aim offset row. |
| Volcano | Floor needed (Skl:33-36), range 30 in the table. | Capability row; new build druid/elemental names it from level 30 with a cluster aim row. | SCAFFOLD | Card 2128 (kolbotdruid). |
| Armageddon, Hurricane | Both kept up with a rebuff when the state is gone; Hurricane lasts 10 + level of Cyclone Armor seconds (Atk/Druid.js:30-32; SD:Hurricane; SP/DruidAttacks.js:38-40, 150-153). | Capability drivers none; Hurricane sits in the tornado buff ladder, Armageddon nowhere. New build elemental lists both. | SCAFFOLD | Card 2128 (kolbotdruid): drivers. |
| Cyclone Armor | Rebuff when the state is gone, absorb based recast through the armor skill class (Atk/Druid.js:34-36; Pre:113, 562-564). | Buff group; default table does not buy it (known gap). | SAME | Table gap is card tablecover. |
| Raven, Spirit Wolf, Dire Wolf (Fenris), Grizzly | Counts: raven min(level, 5), others 1 per cast; summon through the helper (SD:956; Pre:566-570). | Minion groups with max 5, 5, 3, 1 (U guesses). | REFINE | Card 2128 (kolbotdruid): set Kolbot counts as S tags after live census. |
| Oak Sage, Heart of Wolverine, Spirit of Barbs | One spirit; Oak Sage skipped in town on hardcore without Battle Orders (Pre:576-585). | Exclusive spirit group. | SAME | None. |
| Poison Creeper, Carrion Vine, Solar Creeper | One vine kept up (Pre:572-574). | Capability rows driver none; new group vine in the elemental build. | SCAFFOLD | Card 2128 (kolbotdruid): map names to skills.txt. |
| Werewolf, Werebear, Fire Claws, Rabies, Hunger, Maul, Shock Wave, Feral Rage | Form skills; shared skill list decides what stays castable in a form (Skl:12-23, 455-467); SoloPlay Wolf and Plaguewolf builds. | Capability rows driver none. | MISSING | Card 2128 (kolbotdruid). |

### 4.7 Necromancer

| Skill | How Kolbot uses it (S, cited) | Ours | Class | Action |
|---|---|---|---|---|
| Raise Skeleton, Raise Skeletal Mage | Wanted count is skill level below 4, then level/3 + 2; one cast per corpse in reach (25), wait up to 200 ms for the count to rise (SD:402-404, 480-483; Atk/Necromancer.js:397-475; SP/NecromancerAttacks.js:14-40). | Wanted count was min(level, max) with guessed maxima 12 and 4 and a cap learned from a failed cast. | REFINE | Done: curve step3 in data, ON (section 6). |
| Revive | Count equals the skill level; refuses specials, base ids 312 and 571 and, when set, wide monsters (Atk/Necromancer.js:561-577; SD:589). | Revive rule with corpseBest aim; maximum 8 (U). | SAME | Specials and wide monster filter: card kolbotnecro. |
| Clay, Blood, Fire Golem | One golem by config, summoned in precast; leave the game when the iron golem falls under a life percent (Pre:516-518; Cfg:701, 708). | Golem ladder per profile (FireGolem, Clay Golem). | SAME | New poisonmage build lists BloodGolem first (U). |
| Iron Golem | Item based; chicken threshold 30 percent (Cfg:708). | Capability driver none. | MISSING | Card 2129 (kolbotnecro). |
| Amplify Damage, Weaken, Decrepify, Lower Resist, Dim Vision, Terror, Confuse, Life Tap, Attract, Iron Maiden | One curse per unit through a state check; boss curse and trash curse slots; target in range 25 with a clear line; Terror, Confuse, Attract only on monsters that can be scared; Dim Vision never on Oblivion Knights (Atk/Necromancer.js:66-107, 169-206; Skl:474-500). | Curse rows with when rules (any, eliteOrBoss, magicResist); cast memory and group replace rule; rows without a when are recognised, not cast. | REFINE | Card 2129 (kolbotnecro): scareable test and the ladder by boss kind. |
| Curse ladder by situation | SoloPlay: Iron Maiden only at Duriel in Normal, Decrepify or Weaken for bosses, Attract at a pack of 2 or more from over 8 away, Confuse only in the throne, Dim Vision from over 15 away (SP/NecromancerAttacks.js:126-232). | Per profile list order. | REFINE | Card 2129 (kolbotnecro). |
| Poison Nova | Cast then wait 2 s before the next nova; between novas the other skill is cast (Atk/Necromancer.js:316-327, 388-391; Cfg:705). | Casts every tick the band names it; new recast row type; build necromancer/poisonmage carries 2 s. | REFINE | Card 2130 (kolbotrecast). |
| Bone Spear, Teeth, Bone Spirit | Teeth range cut to 6 when 3 or fewer monsters stand near (SP/NecromancerAttacks.js:420-421); Bone Spirit as a bolt. | Bone Spear and Teeth bands; Bone Spirit band added to bonespear from level 30; driver none. | SCAFFOLD | Card 2129 (kolbotnecro): Bone Spirit driver. |
| Corpse Explosion, Poison Explosion | Explodes corpses near the target, radius floor((skill level + 7) / 3); with a full army all corpses, else at most two so the army keeps corpses (Atk/Necromancer.js:478-531). | Corpse aim row corpseNearPack radius 6, min hit 2 (U); Poison Explosion row in poisonmage. | REFINE | Card 2129 (kolbotnecro): radius formula and the army full rule. |
| Bone Armor | Recast when the absorb stat is under 75 percent of its maximum (Pre:63-82, 509-514). | State based rebuff only. | REFINE | Card 2121 (kolbotbuffs): absorb threshold needs a stat read. |
| Bone Prison, Bone Wall | SoloPlay casts Bone Prison at a target when mana is twice the cost, at most every 2 s (SP/NecromancerAttacks.js:260-270). | Capability driver none. | MISSING | Card 2129 (kolbotnecro). |
| Terror as escape | SoloPlay: with 3 or more monsters in reach and life under 75 percent (SP/NecromancerAttacks.js:283-286); the town worker casts Howl or Terror before the portal (see the deep read). | Terror is a curse row without a when. | MISSING | Card 2129 (kolbotnecro). |

## 5. Range differences (U in 1.14d on both sides)

Kolbot gives each skill a range number (SD rows, read by Skl:351). Ours is `reach.range` in the capability table. Melee skills show 3 against 7 because Kolbot means the distance at which it stops walking, ours means the reach inside which the swing counts. Bow skills show 20 against 25, the other ranged picks differ by a few subtiles. Both sets were copied from the same sources early on, so none of this was changed. Card 2131 (kolbotranges) measures the real reach on the arena before a number moves.

| Class | Skill | Kolbot | Ours |
|---|---|---|---|
| Amazon | Cold Arrow | 20 | 25 |
| Amazon | Exploding Arrow | 20 | 25 |
| Amazon | Fend | 3 | 7 |
| Amazon | Fire Arrow | 20 | 25 |
| Amazon | Guided Arrow | 20 | 25 |
| Amazon | Ice Arrow | 20 | 25 |
| Amazon | Jab | 3 | 7 |
| Amazon | Multiple Shot | 20 | 25 |
| Amazon | Strafe | 20 | 25 |
| Assassin | Cobra Strike | 3 | 7 |
| Assassin | Dragon Claw | 3 | 7 |
| Assassin | Dragon Tail | 3 | 7 |
| Assassin | Dragon Talon | 3 | 7 |
| Assassin | Fire Trauma | 15 | 8 |
| Assassin | Tiger Strike | 3 | 7 |
| Barbarian | Bash | 3 | 7 |
| Barbarian | Berserk | 3 | 7 |
| Barbarian | Concentrate | 3 | 7 |
| Barbarian | Double Swing | 3 | 7 |
| Barbarian | Frenzy | 3 | 7 |
| Barbarian | Howl | 5 | 0 |
| Barbarian | Leap Attack | 10 | 7 |
| Barbarian | Stun | 3 | 7 |
| Barbarian | War Cry | 5 | 6 |
| Barbarian | Whirlwind | 3 | 10 |
| Druid | Fire Claws | 3 | 7 |
| Druid | Firestorm | 10 | 14 |
| Druid | Molten Boulder | 10 | 20 |
| Druid | Shock Wave | 8 | 12 |
| Druid | Tornado | 5 | 15 |
| Druid | Twister | 5 | 15 |
| Druid | Volcano | 30 | 25 |
| Necromancer | Corpse Explosion | 40 | 20 |
| Necromancer | Poison Nova | 20 | 8 |
| Necromancer | Teeth | 15 | 20 |
| Paladin | Blessed Hammer | 3 | 9 |
| Paladin | Sacrifice | 3 | 7 |
| Paladin | Smite | 3 | 7 |
| Paladin | Vengeance | 3 | 7 |
| Paladin | Zeal | 3 | 7 |

Only skills with a plain number in both tables are listed (40 rows). Formula ranges (Static Field, Inferno, Hurricane) and rows with no number in ours are left out.

## 6. What this branch changed

### 6.1 Scaffold builds (data only, `internal/combat/classdata/profiles.json`)

No plan table names these builds, so no character plays them until a table or the user does. Every row carries a source tag: S for a Kolbot rule (paraphrased), U for a planning value.

| Profile | Rows from Kolbot | Waits for |
|---|---|---|
| barbarian/whirlwind | Whirlwind band from level 30, leap and whirl move rows, Whirlwind press row, buff order Battle Command, Battle Orders, Shout | driver flips for Whirlwind and Battle Command (card 2125) |
| amazon/lightningfury | Lightning Fury band with a 10 s recast row, Jab as the physical fallback, Inner Sight and Slow Missiles mark rows, a decoy minion group | Lightning Fury driver and the census check (card 2126) |
| assassin/martial | Dragon Talon, Tiger Strike, Cobra Strike bands, Fade or Quickness then Venom buffs, a Cloak of Shadows mark row | live look at charge up skills (card 2127) |
| druid/elemental | Volcano band from level 30 with a cluster aim row, Cyclone Armor, Armageddon, Hurricane buffs, a vine group | drivers for Volcano, Armageddon, Hurricane, vines (card 2128) |
| necromancer/poisonmage | Poison Nova band with a 2 s recast row, Lower Resist and Decrepify first for bosses, Blood Golem, Poison Explosion corpse row | the recast arena run (card 2130) |
| sorceress/meteor | Meteor band from level 30 with a lead aim row, Thunder Storm and Energy Shield buffs | lead frames and mana check (cards 2122, 2123) |
| sorceress/nova | Nova band from level 18, Thunder Storm and Energy Shield | card 2123 |
| paladin/zealer | Fanaticism first, Redemption as a resting aura at 50 percent life, Vengeance from level 30, Smite step | Vengeance driver, mana and corpse condition of Redemption (card 2124) |

Rows added to builds that already exist, each for a skill no plan table buys today: Battle Command first in the buff ladder of barbarian/frenzy and barbarian/warcry, a Strafe band (level 22) and press row in amazon/multishot, a Bone Spirit band (level 30) in necromancer/bonespear. The default profile of every class has no new band or buff, because `TestDefaultTableBuysWhatItsProfileNames` pins them to what the default table buys.

### 6.2 Code

1. Recast rows (`internal/combat/recast.go`): a profile lists `recasts` with a skill, a minimum interval in milliseconds and a source tag. The skill leaves the attack list until the interval has passed, so the band falls through to the next skill. A row only lengthens the cooldown from skills.txt. Without rows nothing changes. Tests: `recast_test.go` (failed first on missing profiles; two classes, a nil profile, validation).
2. Summon count curve (`necro.go`, `minions.go`): `curve: "step3"` on a summon rule or minion group means one per level below 4, then level/3 + 2, bounded by max. Set on Raise Skeleton and Raise Skeletal Mage of all four Necromancer profiles; the revive row and every Druid group keep one per level. ON, because it only moves a guess to the game's own count and the learned cap still applies. Tests: `summoncurve_test.go` (failed first on both builds).
3. Existing tests adjusted: `profileid_test.go` used the name whirlwind as its unknown Barbarian build (now nosuchbuild), and `profileskills_test.go` counted exactly four Sorceress Teleport rows (now one per Sorceress profile).

### 6.3 Tests and proof

- `TestEveryProfileRowNamesASkillOfItsClass`: every skill in any profile section (bands, auras, buffs, marks, moves, presses, aims, corpse aims, recasts, minion groups, necro rows) is a capability row of the profile's class. With `D2LOD_SKILLS_TXT` pointing at a skills.txt it also checks the real names and class codes (run once here against the box's extracted table, green).
- `TestProfileRowsAreInertWithoutTheSkill`: a hero who owns no skill gets exactly the unconditioned band, in all 30 profiles.
- `TestScaffoldRowsLeaveEveryExistingTableUnchanged`: `testdata/tablerotations.golden.txt` records, for every plan table and every level it has rows for, the attack order, buff groups and aura ladder cut to the skills the table owns by then. The golden was generated from main's profiles, then the test passes with the new data. A scaffold row for a skill a table buys would change a line and fail.
- `TestWishForStep3`, `TestNecroSkeletonRowsUseTheStepCurve`, `TestRecast*` as above.

### 6.4 Dark launch

Nothing was shipped dark. No existing build changed its kill rate: the recast rows and the new builds are unreachable from a table, and the curve only trims a count the game would refuse anyway. The changes that would alter play are carded with their arena measurement and a dark knob: card 2130 (recast rows on poisonnova and javelin), card 2121 (buff margins and armor choice), card 2123 (Sorceress immune order, Meteor lead). Each of those cards writes its own `data/darklaunch/<knob>.json` row when it adds the knob.

## 7. Cards (To Do, ids 2121 to 2131)

| Card | Id | What it carries |
|---|---|---|
| kolbotbuffs | 2121 | Buff recast margin (25 percent of the duration), best armor by level, Holy Shield wear check, Bone Armor absorb threshold, weapon swap slot for +skills |
| kolbotsorccaps | 2122 | Capability driver flips for Hydra and the Thunder Storm mana check, with the live proof rows |
| kolbotsorcmeasure | 2123 | Arena runs: Meteor lead frames and radius, Nova, Sorceress immune fallback order, Static Field mana guard |
| kolbotpaladin | 2124 | Doll avoidance for Blessed Hammer, Holy Bolt undead only filter, Smite no walk, travelling aura (Vigor), Redemption mana and corpse condition, Conviction aware immunity, Cleansing on poison, Vengeance driver |
| kolbotbarbmarks | 2125 | Howl, Battle Cry, War Cry boss list, Taunt, Grim Ward, Find Item, Double Throw, Whirlwind and Battle Command drivers, and the decision whether the Barbarian becomes a side loop class |
| kolbotamazon | 2126 | Plague Javelin and strike skills as bands, Jab immune trigger, Fend, decoy census, Inner Sight and Slow Missiles through the mark driver |
| kolbotassassin | 2127 | Martial arts charge up and kick rules, elemental finishers, Venom and Blade Shield capability rows, Mind Blast, Dragon Flight row, Cloak of Shadows exclusions |
| kolbotdruid | 2128 | Tornado aim jitter, Volcano, Armageddon and Hurricane drivers, vine names, form skills, Kolbot counts for the animals |
| kolbotnecro | 2129 | Scareable test, curse ladder by boss kind, Corpse Explosion radius, army full rule, revive filters, Bone Prison, Bone Spirit driver, Terror escape, Iron Golem |
| kolbotrecast | 2130 | Enable recast rows on poisonnova and javelin behind a knob, arena measurement |
| kolbotranges | 2131 | Measure real reach for the 40 differing ranges before any number moves |

Existing cards that own related rows: slotwhen 1653 (boss and crowd slots, Static Field and Frost Nova rows), castlen 1652 (cast wait), immuneanswer 1656 (stomp and second element), tablecover 1655 and tables5 1659 (default tables buying what profiles name).

## 8. Open points for the coordinator

1. `TestProfileSideLoops` keeps the Barbarian a slot list class, which blocks mark rows for Howl and Battle Cry. The rows are carded (2125) instead of forced.
2. The capability table is the supported tier register (owned by the skb card); the scaffold leaves it alone. Skills with driver none stay out of play until that register flips them.
3. The Paladin aura hysteresis needs no arena measurement: `auraflap` is merged (commit 335404b66) and tests `TestAuraDoesNotFlapWithCrowd` and `TestAuraStableHammerdin` pin it.
4. Skill names: Kolbot's Burst of Speed is our Quickness, Fire Blast is Fire Trauma, Decoy is Dopplezon, Poison Creeper is a vine row whose skills.txt name is unconfirmed (U).

