# Skill usage review: how the bot picks and casts skills, what other bots do, the gaps (2026-12-04)

Author: Claude (reviewer agent skillreview). Card `skillreview`.

> status: current, independent review, docs only. Applies nothing: no Go, no data, no knob, no game. Consumer: the coordinator (cards drafted in section 6) and the owner (three decisions in section 7). Scope: skill SELECTION and EXECUTION. Targeting, positioning, kiting, chicken, escape, merc and boss scripts belong to the sibling combat-flow review and are left out on purpose.

Tags: V = read this run (file and function named, or the URL fetched); S = from a source named but not re-read, or derived from V facts; U = unverified or judgment. Verified: offline (code, tables and lab documents read; no run was started). The arena numbers quoted are from CHEATED setups (docs/process/variable-control.md): direction only, never a gate.

## 0. Answer in ten lines

1. The pipeline is sound and mostly data: plan table -> skill points -> profile band -> one pick per tick. The weak part is not the engine, it is what the default tables and profiles give it to work with.
2. Three defaults ship rows the hero can never use (V): the Barbarian default buys no Shout, no Battle Orders and no Frenzy while its profile's top band and both buff groups need them; the Druid default buys no Cyclone Armor, no Oak Sage and no summon; no early Paladin table buys Holy Shield.
3. The default Sorceress is now a two-button hero (Fire Bolt, then Fire Ball). The Static Field opener, the Static Field immune fallback and the Frost Nova crowd cast still exist in Go but are dead for her: the table buys neither skill (V).
4. Every default table is one element. Immune handling exists and is correct in the pick (`PickAttack`, `PickByResist`), but with nothing second to pick the result is always "skip the monster". That is what Kolbot's `SkipImmune` does too, so it is not a break, but it is the whole answer today.
5. Casting is open loop: the bot waits a computed gap, it does not watch the hero's cast mode. The gap model knows 21 Sorceress skill names; every other class gets the flat `combat.castGapMs` (650), which is shorter than a Druid or Amazon cast (S). Faster cast rate is a knob fixed at 0, not read from the hero.
6. Other bots differ most in two things: (a) leveling is a SEQUENCE of builds with a scheduled respec (SoloPlay, Koolo, every Maxroll guide), ours is one table to clvl 30 and the respec has a planner but no game driver; (b) the attack is chosen per target: Kolbot by slots (boss, trash, immune fallback), SoloPlay by expected damage against that monster. Kolbot also closes the cast loop on game state; Koolo and botty are open loop like us.
7. Mana: the 58 percent mana town trips were measured on the Charged Bolt table. Nothing measures the Fire Ball table yet. Maxroll and SoloPlay answer mana with potions carried in the pack and no Energy (Koolo is the exception and buys Energy); I side with the potions, and section 4 says why Warmth early is a poor trade here.
8. Upkeep: the driver is good (state observed, real durations). The Barbarian 0.62 is a one-point artefact plus the one-in-four share rule; the fix is one profile word (`vital`), and it is moot until the default Barbarian owns a shout at all.
9. Top three cards: Barbarian default table and profile agree (data); attack-slot conditions so Static Field, Frost Nova and boss-only skills become profile rows (small Go, removes three literals); per-class cast length from the tables (small Go, removes the name list).
10. Biggest unknown: nothing here has a faithful measurement outside Sorceress and Paladin. Five classes have one proven skill each (V docs/skill-proof-matrix.md, generated).

## 1. How we choose and execute skills (V unless tagged)

### 1.1 From table to hand

| step | where | what it does |
|---|---|---|
| Build table | `internal/plandata/build-*.json`, selected by `leveler.DefaultBuildName`, `freshBuild`, `SelectBuild` (`internal/leveler/build.go`) | Per-clvl rows: stat points and skill points by Skills.txt name, quest points tagged. Fresh Sorceress: `sorceress_normal30_atk`; fresh Paladin: `paladin-normal30-v2`; the other five: the `*_normal30` table from `gear.DefaultBuild`. The table names its combat profile in `combat`. |
| Spend | `Leveler.PlanFor`, `Leveler.Do`, `spendSkill`, `checkLearned` (`internal/leveler/leveler.go`) | Opens the panel, clicks the point through real input, re-reads the skill list to confirm. Prerequisites and required level come from Skills.txt (`DBRule`, `DBReq`), not from Go. |
| Respec | `internal/leveler/respec.go` | Data and planner only ("slice 1 ... no game driver"). `sorceress_fire_normal30` is the one table with an enabled step (to Blizzard at 26); no default uses one. |
| Profile | `internal/combat/classdata/profiles.json`, `LookupProfile`, `SelectProfile` (`classdata.go`) | Per class and build: level bands (`minLevel`, `requires`, attack order), aura ladder, buff groups, F-key layout, and optional rows: `melee`, `moves`, `presses`, `aims`, `traps`, `minions`, `marks`, `necro`, `stance`, `upkeep`, `avoid`, `lifePrice`. Unknown class or id is an error, never the Sorceress. |
| Skill facts | `makeSpec`, `KnownSkills` (`skills.go`), `classdata/skills.json` (generated from `data/capabilities`) | Mana cost, level, element, delay and prerequisites from Skills.txt; kind, hand, hold and range from the capability table. Ranges are Kolbot's (U in 1.14d). Effective level counts item bonuses and oskills (`internal/d2/skilllevel.go`). |
| Hotkeys | `EnsureHotkeys`, `bind`, `SetLeft`, `SetRight` (`bind.go`, `bindleft.go`) | Binds the profile layout (F1 to F8, eight keys) through the skill popup with real clicks. On the d2d backend a skill is cast by id (`idCaster`, `swinger` in `fighter.go`), so a skill learned mid-game is usable before it has a key. On a hotkey backend an attack with no key is dropped from the list (`attackSkills`). |
| Rotation | `Profile.Rotation` (`rotation.go`), `Fighter.rotationFor` (`slot.go`) | One typed list of slots (attack, upkeep, aura) that the fighter reads; a player loadout can replace the profile's. Aura slots carry a `When` (hero life, potions, crowd knob, target not immune); attack slots carry none. |

### 1.2 One fight tick (`Fighter.engage`, `fight.go`)

Order inside a tick, after survival: missile dodge, aura (`KeepAura`), mark (`markTick`: curses, cries), class upkeep (`classTick`: summons, raises, traps), stance, move rows (Teleport hop, Leap, Charge), Whirlwind, then the attack pick.

- Primary and secondary: `attackSkills` lists the band's names that are learned and usable, in band order. `PickAttack` takes the first that is not immune-blocked, affordable and off cooldown. That one rule covers the secondary (next name), the cooldown filler (a timed skill such as Blizzard reports not ready, the next name fills: Kolbot's timed and untimed pair) and the cheap fallback. In Nightmare and Hell `PickByResist` (`rules.go`) moves to a better element when the first does under 0.6 of the best damage factor.
- Low mana: `Fighter.lowMana` -> `resource.AttackChoice` (`internal/resource/attack.go`): affordable spell, cheapest spell under the economy line, free skill, melee if allowed, else wait or back off. Modelled on Kolbot's `LowManaSkill` (V comment there).
- Immune: nothing pickable -> `fallbackSkill` (Static Field if known) -> else `attackBlocked` and `packSkips` (`affix.go`) leave the monster. `ImmuneWorkaround` and `classOptions` (`rules.go`) are a from-memory table of skills by element (U in its own comment) and do not drive the pick.
- Opener and utility, all three still Go literals with knobs (known leftovers 7 to 9 of docs/research/build-flexibility-audit.md, still open today): `staticOpener` (elite or boss, `combat.staticCasts` (4), floors `combat.staticFloorNorm` (25) / NM (33) / Hell (50), Blood Raven special case), `fallbackSkill`, and `novaTick` in `castfirst.go` (Frost Nova when 3 hostiles stand within 4 subtiles, `combat.novaManaFloor` (25)). Telekinesis is bought as a Teleport prerequisite and never cast (no row, no code). Town portal is not a skill pick (`portal.go`, the sibling review).
- Buffs: `buffPass` (`fighter.go`) casts one due buff per group. With `combat.deliveryUpkeep` at 2, `upkeepDue` (`upkeep.go`) reads the buff's own state id from Skills.txt on the hero and recasts when it is gone, or by the real duration (`buffLimit`: Skills.txt length at the skill's level minus `combat.buffMarginSec` (6)); in a fight a non-vital buff gets one cast in four and keeps a 10 percent mana reserve (`UpkeepParams`). A buff cast cut by hit recovery is retried (`watchCast`). At 0 the old clock pass runs. The knob's default is in docs/knobs.md; the ledger has it on for sandboxes.
- Auras: `wantAura` (`aura.go`) walks the ladder: resting aura under a life line, crowd-only aura (`combat.holyFireMinMonsters` (3)), skip an aura whose element the target is immune to, else the first reachable. Re-applied after death or area change.
- Aim and range: the target must be inside `SkillSpec.Range`, on screen and in line of sight (`f.los`), else approach or drop it (the sibling review covers that part). Point skills aim through `aims` rows (`aimFor`: cluster centre, lead by target velocity in `ahead`); a unit skill is cast at the unit's cell. No projectile speed table: only the aim rows lead.

### 1.3 Timing and failure detection

- Cast timing is open loop. `castReady` compares the clock with `castGap`: for a name in `scSkills` or `seqSkills` (`castgap.go`, a Go map of 21 Sorceress names) the gap is the cast length from the game's own animation rule (14 frames, the 13/12/11/10/9/8/7 table reproduced, V against game.exe per the file comment) plus one dispatch tick plus `combat.castMarginMs` (90); for every other skill it is `combat.castGapMs` (650). `combat.castFCR` (0) is a knob: the hero's faster-cast stat is not read anywhere in `internal/combat`, `internal/d2` or `internal/resource` (grep). Attack speed is not modelled either: melee holds use the profile's `holdMs` or a press row (`press.go`), both tagged as waiting for fidelity A1.
- The hero's cast mode is read only for diagnostics (`castlog.go`, `expect.go`) and to hold a buff cast (`buffPass`). The attack loop never waits for "cast finished".
- Cooldowns are closed by data: `SkillSpec.Delay` from Skills.txt, checked in `skillReady` against the bot's own last cast time (not the game's delay state).
- Failure detection: `expect.go` records, per paid cast, whether mana dropped inside the cast window and classes a miss as `no_mana`, `cooldown`, `los`, `cut`, `refill` or `no_effect`. It never changes a decision (owner decision 2026-11-29, card breakerdrop). The old Barbarian `no_effect` lines were regeneration masking a 2-mana cost (V docs/probes/cast-noeffect-2026-12-01.md). What does act on failure: `combat.noProgressSec` (12) drops a target whose life does not fall, and the cast-first watchdog (`forceCast`) forces a cast after 6 s without one.

### 1.4 Data or Go literal, per class

| class | data | still a literal in Go |
|---|---|---|
| Sorceress | bands, buffs, layout, Teleport move row, Blizzard aim row | `"Static Field"` (opener, fallback, range formula in `makeSpec`), `"Frost Nova"` (`novaTick`), the cast-length name map, `respecLevel`, `BuildBlizzard` as the default id in `LookupProfile` |
| Paladin | bands with per-band aura ladder, melee numbers, Zeal press, Charge move (blocked), stance on the hammer profiles | none found in the pick path |
| Necromancer | golems, summons, curses with conditions, corpse aims, stance | five buff state ids by name in `necro.go` (audit row 12; the upkeep driver reads the table instead) |
| Barbarian | bands, buffs, Leap and Whirlwind rows | none found |
| Druid, Assassin, Amazon | bands, minion groups, trap ladder, aim rows | none found; `classOptions` names skills for all seven classes but only advises |

## 2. What other bots and guides do

Sources were fetched by a research subagent this run and are tagged V(sub): the file or page was read by it, not re-read by me. S = search summary or memory. Bases: K = https://github.com/blizzhackers/kolbot/blob/restructure/d2bs/kolbot/libs , SP = https://github.com/blizzhackers/kolbot-SoloPlay/blob/restructuring , KO = https://github.com/dulingzhi/koolo/blob/main/internal (a 2023 fork snapshot; the original repository is gone, so its newer class files could not be read), BT = https://github.com/aeon0/botty . The repo's own older Kolbot survey is docs/archive/prior-art/04-combat.md; this section adds the leveling bots and the guides.

### 2.1 Pattern table

| pattern | who does it | source | ours |
|---|---|---|---|
| Attack config is a slot array: preattack, boss timed and untimed, trash timed and untimed, immune fallback pair, optional third pair | Kolbot `Config.AttackSkill[0..8]`, boss = `unit.isSpecial` | V(sub) K/config/_BaseConfigFile.js, K/core/Attack.js | one ordered band for every target; no boss slot, no preattack slot |
| Immunity is per element from Skills.txt `etype`, resist under 100; immune to all returns "cannot attack" and the monster is dropped; a merc may finish it | Kolbot `checkResist`, `canAttack`, `TeleStomp`; Koolo skips the fight by `skipOnImmunities` | V(sub) K/core/Attack.js, KO/action/character.go | same test and same drop (`PickAttack`, `packSkips`); no merc-finishes rule in the skill path |
| Pick by expected damage against this monster, not by a fixed order | SoloPlay `decideAttack` ranks every known skill by `GameData.avgSkillDamage(skill, unit)`, filtered by mana, delay and range; under 50 percent mana a cheaper skill doing at least 65 percent of the best | V(sub) SP/Core/ClassAttackOverrides/SorceressAttacks.js | fixed order; a resist-aware re-pick only in Nightmare and Hell (`PickByResist`, 0.6 tolerance) |
| Timed skill when its delay is clear, else the untimed filler | Kolbot `doCast` on `me.skillDelay` | V(sub) K/core/Attacks/Sorceress.js | same idea from Skills.txt `delay` and the bot's own clock |
| Low-mana skill | Kolbot `Config.LowManaSkill[timed, untimed]` | V(sub) | `resource.AttackChoice`, richer (economy line, melee, wait, back off) |
| Static Field to a life threshold or a count, on listed targets only | Kolbot `CastStatic` (default 60) and `StaticList`, at most 3 per pass; SoloPlay sets 25 / 33 / 50 by difficulty and never more than 3 on one unit; Koolo 8 casts in Normal on Andariel, Duriel, Mephisto at distance 1 to 5; botty a fixed 1.4 s | V(sub) K/core/Attacks/Sorceress.js, SP/Config/Sorceress.js, KO/character/sorceress_leveling.go, BT/src/char/sorceress | same shape (`combat.staticCasts`, the three floors) but the default hero owns no Static Field |
| Cast completion | Kolbot waits on the game: `me.attacking` to start (200 ms, 3 tries) and to end, then `me.skillDelay`; no FCR table. Koolo and botty are open loop: `casting_frames * 0.04 + 0.01` s with the frame count typed into the config | V(sub) K/core/Skill.js, KO/action/step/attack.go, BT/src/char/i_char.py | open loop like Koolo and botty, with a better model for one class and the same "typed in" FCR |
| Rebuff by state, with a timer as the second trigger | Kolbot `Precast.needToCast`: state missing or under 25 percent of the duration left; run after every clear (`afterAttack`); Koolo: state missing, at least 30 s apart; botty: once per run | V(sub) K/core/Precast.js, KO/action/buff.go | upkeep driver: state plus real duration minus a margin, with an in-fight share. At least as good |
| Aura follows the attack | Kolbot Paladin: odd slots are auras, set on the right hand before each cast; immune to the aura's element switches the pair; `Config.Vigor` while moving; Redemption after a fight under a life or mana line with corpses near | V(sub) K/core/Attacks/Paladin.js | aura ladder per band with conditions; no travel aura, no Redemption |
| Class side loops | Necromancer curses by target kind (`Config.Curse[special, normal]`), corpse explosion, counts for skeletons, mages, revives; Assassin `Traps` and `BossTraps`; Amazon `LightningFuryDelay`; Druid and Amazon summons in Precast | V(sub) K/core/Attacks/*.js | marks, minions, traps, corpse aims as profile rows: comparable; no boss trap list |
| Leveling is a sequence of builds with a scheduled respec; the attack slots are rewritten per level | SoloPlay `AutoBuildTemplate[level]` with `respecOne` (Sorceress 26, Paladin 19); Koolo `ShouldResetSkills` (Sorceress at 25 with Fire Ball above 10, Paladin at 21 with Holy Fire above 10); Maxroll respecs at 26, 19, 31 (Barbarian), about 38 (Druid) | V(sub) SP/BuildFiles, KO/character/*_leveling.go, maxroll pages below | one table; bands switch by level and by a required skill; respec planner without a driver |
| Give up on a target by a counter | Kolbot `MaxAttackCount` 300 and per-monster counts; Koolo 10 loops | V(sub) | `combat.noProgressSec` (12) and the per-unit time budget |
| Item charges and weapon swap | Kolbot `Skill.castCharges`, `precastCTA` (swap, Battle Command twice, Battle Orders, swap back) | V(sub) K/core/Skill.js, Precast.js | none |

### 2.2 Leveling builds the bots and guides use (Normal)

- Sorceress. Maxroll: Charged Bolt, Static Field and Frost Nova at 6, Nova from 12, Teleport 18, respec at 26 to Blizzard; "lots of mana potions", no Energy, Static first on elites (V(sub) https://maxroll.gg/d2/guides/sorceress-leveling). SoloPlay: the same start with `MPBuffer` 10 mana potions in the pack and a `hp hp mp mp` belt (V(sub) SP/BuildFiles/sorceress). Koolo: Fire Bolt, Frozen Armor, Warmth and Static Field early, Fire Ball from 12, Teleport 18, reset to Blizzard at 25; it DOES put points in Energy (to 45, later 60) (V(sub) KO/character/sorceress_leveling.go). So Fire Ball leveling has a bot precedent, and every source carries Static Field from level 6.
- Paladin. Maxroll, SoloPlay and Koolo agree: Might, Sacrifice, Resist Fire as the Holy Fire synergy, Holy Fire as the main aura from 6, Zeal from 12, respec at 19 to 21 into Blessed Hammer with Concentration, Blessed Aim and Vigor (V(sub) https://maxroll.gg/d2/guides/paladin-leveling , SP/BuildFiles/paladin/paladin.StartBuild.js, KO/character/paladin_leveling.go). Our SME review rejected the Holy Fire table because our aura ladder ignored it (V docs/sme/paladin-default-review-2026-12-02.md): a bot limit at the time, not a verdict on the build.
- Barbarian. Maxroll: Bash, a mastery, Double Swing 6 to 11, Bash 12 to 15, Howl, Taunt, Leap Attack, Shout at 21, Battle Orders and Frenzy at 24 to 25, respec at 31 (V(sub) https://maxroll.gg/d2/guides/barbarian-leveling).
- Necromancer. Maxroll levels with Teeth, Clay Golem 6, Amplify Damage 11, Iron Maiden 12, Bone Armor 14, Corpse Explosion from 17, Bone Spear 18 to 20; mana potions (V(sub) https://maxroll.gg/d2/guides/necromancer-leveling). That is our opt-in `necromancer_leveling_normal30`, not our summoner default.
- Druid. Maxroll: Firestorm to 11, Molten Boulder 6 to 7 for fire-resistant monsters, Fissure 12 to 26; no summons mentioned (V(sub) https://maxroll.gg/d2/guides/druid-leveling).
- Amazon. Maxroll: Fire Arrow, Poison Javelin on the swap in Act 1, Multiple Shot 11, Exploding Arrow 12 to 26, mana potions (V(sub) https://maxroll.gg/d2/guides/amazon-leveling-guide).
- Assassin. Maxroll: Fire Blast, Burst of Speed kept up always, Wake of Fire 12 to 26 with two traps down, Fire Blast on bosses (V(sub) https://maxroll.gg/d2/guides/assassin-leveling).
- Timing facts: Sorceress cast frames 13 / 12 / 11 / 10 / 9 / 8 / 7 at 0 / 9 / 20 / 37 / 63 / 105 / 200 FCR, Lightning 19 at 0, Paladin 15 at 0 (V(sub) https://almarsguides.com/Computer/Games/Diablo2/Misc/GameMechanics/Breakpoints/FasterCastRate/ ; the first row equals our `castTicks`). Druid 18 and Amazon 19 base frames are S (community tables, not fetched). Static Field: 25 percent of remaining life, floors 33 and 50 percent in Nightmare and Hell, none in Normal (V(sub) https://diablo2.wiki.fextralife.com/Static+Field , a wiki). Not found: buff durations in seconds and cast-delay lengths from a fetched page; our code reads both from Skills.txt, which is the better source.
- Caveat: the Maxroll pages are written for the current Resurrected game. Skill prerequisites and synergies of these leveling builds are the same tables as 1.14d (S), but any number from them is U for 1.14d.

## 3. Our rotation against the common one, per class

Common rotation: Normal difficulty leveling as the guides and bots in section 2 play it (S unless a row says otherwise). Proven skills: docs/skill-proof-matrix.md (generated; do not copy its counts).

| class (default table) | what our hero does (V tables and profile) | the common pattern | gap that matters most |
|---|---|---|---|
| Sorceress (`sorceress_normal30_atk`, profile `sorceress/fire`) | Fire Bolt to 11, Fire Ball from 12, nothing else until Telekinesis 23, Teleport 24, Frozen Armor 25, Warmth 26. No Static Field, no Frost Nova, 0 Energy, all Vitality | Koolo levels the same way (Fire Bolt, Fire Ball) but adds Frozen Armor, Warmth and Static Field before 12 and Teleport at 18, then resets to Blizzard at 25; Maxroll and SoloPlay use Charged Bolt, Nova and Static Field, respec at 26. All three cast Static Field on bosses and elites and carry mana potions | every source owns Static Field from 6, ours never; one element only; no respec; mana on the new table unmeasured |
| Paladin (`paladin-normal30-v2`, default profile) | Attack with Might to 11, Zeal with Might from 12 (Holy Fire only vs 3 or more), Blessed Hammer with Concentration from 23, Prayer when low. Holy Shield and Charge are profile rows no table buys | Maxroll, SoloPlay and Koolo agree: Holy Fire with Resist Fire as synergy, Zeal from 12, respec at 19 to 21 into Blessed Hammer, Concentration, Blessed Aim, Vigor | ours puts 7 points in Might where they put 10 to 20 in Resist Fire and Holy Fire; no respec, so Hammer grows from 1; no travel aura; Holy Shield dead |
| Barbarian (`barbarian_melee_normal30`, default profile) | Bash to 5, Double Swing from 6 (Bash kept as its synergy). No Howl, Shout, Battle Orders, Frenzy, Leap by 30 | Maxroll: the same Bash and Double Swing start, then Howl, Taunt, Leap Attack 18, Shout 21, Battle Orders and Frenzy 24 to 25 | the default buys none of the profile's buffs or its top band |
| Necromancer (`necromancer_summoner_normal30`, profile `summoner`) | Skeletons and mastery alternating, Clay Golem 6, Amplify Damage 11 on everything, mages, Corpse Explosion from 15, Teeth filler | Maxroll levels a caster instead: Teeth, Clay Golem, Amplify Damage, Iron Maiden for bosses, Corpse Explosion from 17, Bone Spear 18 (our opt-in `necromancer_leveling_normal30`). A summoner start is a common human choice (U) | summon caps are guesses (`max` tagged U); which of the two tables is the better default is unmeasured |
| Druid (`druid_fire_normal30`, default profile) | Firestorm, Molten Boulder 2, Fissure from 12. No Cyclone Armor, Oak Sage, Raven or wolf | Maxroll: exactly this (Firestorm, Molten Boulder for fire-resistant monsters, Fissure), no summons. Our own guide table adds Oak Sage 16 and Cyclone Armor 18 | matches the guide; a tank line is my judgment only (U); cast length above the flat gap (S) |
| Amazon (`amazon_bow_normal30`, default profile) | Magic Arrow, Fire Arrow, Exploding Arrow from 12 (Fire Arrow as synergy), Multiple Shot 1 | Maxroll: the same, plus Poison Javelin on the weapon swap in Act 1 and mana potions for Exploding Arrow | no weapon swap; fire immunes later; shot length above the flat gap (S) |
| Assassin (`assassin_fireblast_normal30`, default profile) | Fire Blast, Burst of Speed 5, Wake of Fire from 12 laid by the trap driver | Maxroll: the same, two Wake of Fire down, Fire Blast on bosses, Burst of Speed always up | none ranked; trap counts and renewal are unproven live |

## 4. Gaps, ranked

Value: K = boss kill rate, L = leveling speed, S = safety. Cost: D = data rows only, G = small Go (one package, under 200 lines), GG = more. Evidence is from this repo's own documents; where there is none the row says so.

| # | gap | value | cost | risk | evidence | lowest-risk fix |
|---|---|---|---|---|---|---|
| 1 | Barbarian default table and profile disagree: the table never buys Shout, Battle Orders, Frenzy; the profile's `requires: Frenzy` band and both buff groups never fire | S, K (Shout doubles defence at level 1, S), L | D | low: an existing guide table (`barbarian_frenzy_guide`) already has the order | V tables and profile; the 0.62 uptime run had to write the two shouts into the hero to have anything to measure (V docs/probes/darklaunch-ready-combat-2026-12-03.md 2.1) | table rows: Shout by 21 (Maxroll) or earlier, Frenzy and Battle Orders at 24; then `upkeep.vital: ["Battle Orders"]` on the profile |
| 2 | Leveling is one table; respec has no game driver. Every bot and guide read respecs once in Normal (19 to 26) | L, K: Hammer and Blizzard arrive at level 8 to 12 instead of growing from 1; it also frees the early table to be the strongest early build (Holy Fire) | GG (the driver) | medium: one-shot per difficulty, wrong click wastes it | V `respec.go` header; SME review wanted the Hammer band held to 23 because Hammer 1 loses (V docs/sme/paladin-default-review-2026-12-02.md) | finish the driver behind `ship: dark`; until then keep tables respec-free as today |
| 3 | Sorceress boss kit is Fire Ball only; Static Field opener exists but is a literal and unbought | K from Duriel on (Static is percent of current life; no floor in Normal, S) | D (1 point after Andariel) + G to make it a profile row | low for the point; Static needs melee reach at level 1 (range 3 subtiles in our formula) which is a safety cost | arena: attack table was the lever at Andariel (V, CHEATED, direction only); no run past Andariel exists; Koolo casts 8 Statics on Andariel, Duriel and Mephisto in Normal, Kolbot at most 3 per pass (V(sub)) | row: Static Field 1 point at clvl 19 to 24; measure Duriel and Mephisto arena cells with and without `combat.staticCasts` |
| 4 | One element per default table; immune answer is always "skip" | L and K in Nightmare (first fire immune packs), nil in Normal | D (second element after 30) or the respec of gap 2 | low | none: no Nightmare run exists (U) | add a second-element tail to the Sorceress table past clvl 30 (Fire Ball plus a cold or lightning line) and list it second in the band; measure an immune-pack cell |
| 5 | Cast gap is a Sorceress name list; other classes use 650 ms flat; hero FCR and IAS never read | L (DPS) for all casters once gear has FCR; correctness for Druid and Amazon where the cast is longer than the gap (18 and 19 frames against 16.25, S community tables) | G | low: gap can only get closer to the game's own length | V `castgap.go`; audit row 13; no measurement of dropped casts per class (U). Koolo and botty type the frame count into the config; Kolbot waits on the game instead (V(sub)) | per-class base frames in classdata, cast kind from Skills.txt, FCR from the hero stat list; keep the knob as an override |
| 6 | Attack slots have no conditions: no boss-only or crowd-only attack, so the three Sorceress rules live in Go | K, and removes three literals | G | low: aura slots already carry `When` | V `rotation.go`, audit rows 7 to 9 | extend the slot `When` to attack slots (target is boss or elite, crowd of n within r, target life above pct, max casts per target) and move Static Field and Frost Nova into profile rows |
| 7 | Druid default buys no Cyclone Armor, Oak Sage or summon; its buff and minion rows are dead | S, small: Maxroll levels without them too | D | low | V table and profile; no Druid run beyond the proof row (U) | either add Oak Sage and Cyclone Armor as in our guide table, or delete the dead rows from the default profile so the profile says what the hero does |
| 8 | Mana economy on the Fire Ball table is unmeasured; Warmth at 26, 0 Energy | L | D | low | 58 percent of town trips were mana on the Charged Bolt table (V docs/research/sorceress-stall-diagnosis-2026-12-02.md); guides say 0 Energy (V docs/research/sorceress-stats-2026-12-03.md) | measure first: town-trip reasons on the new table. If mana still leads, carry mana potions in the pack (SoloPlay `MPBuffer` 10, belt `hp hp mp mp`), not Energy. Warmth early is +30 percent of a small regeneration (S: about 0.3 mana a second on a 114 pool): one Fire Bolt every 8 s for a point worth 14 percent Fire Ball damage. Not worth it before 20 |
| 9 | Paladin: no travel aura (Vigor), Holy Shield never bought, Hammer aimed as a ground point without a stance on the default profile | L (walk speed), S (block) | D for rows; G for a "travelling" aura condition | low | Paladin already kills Andariel without retreat (owner fact); pace is field time (V docs/research/act1-leveling-curve-2026-12-04.md) | defer; revisit when the respec exists (the Hammer build wants Vigor as synergy anyway) |
| 10 | Skill ranges are Kolbot's numbers, U in 1.14d; Necromancer and Druid caps are guesses | L (wasted approach or wasted casts) | D | low | tags in `skills.json` comment and profile `source` fields | read Skills.txt range and summon cap columns once in the generator; replace U tags |
| 11 | Item charges and weapon-swap buffs (Call to Arms) not handled | later acts only | GG | medium | grep: no charge handling in `internal/combat` | defer past Normal |
| 12 | Failure detection is diagnostic only | none today | none | none | by owner decision; `combat.noProgressSec` covers the stuck case | no change. Kolbot's equivalent is also "skip after n attacks without damage" |

Not gaps (checked): the timed and untimed pairing, the low-mana ladder, state-based rebuff with real durations, synergy-aware point plans on the Sorceress, Druid, Amazon bow, Barbarian (Bash feeds Double Swing) and Necromancer tables, and "no silent Sorceress fallback".

### Seven-class view and what to measure

| class | proof state (matrix) | first gap | measure |
|---|---|---|---|
| Sorceress | fire build: 2 proven | 3, 8 | faithful-kit arena cells for Duriel and Mephisto (static on and off, n >= 8 per cell per the variable-control rules); town-trip reasons on the atk table |
| Paladin | default: 5 proven | 2, 9 | Hammer band entry level sweep (18, 21, 23) on a staged hero; kills by last skill per clvl band |
| Barbarian | 1 proven | 1 | readiness row `rc.buffs-stay-up.barbarian` with the hero's own points, vital on and off |
| Necromancer | 1 proven | 10 | summon count seen against `max`; Corpse Explosion casts per pack |
| Druid | 1 proven | 7, 5 | `cast expect` cut and no_effect share per skill at the flat gap against a per-class gap; deaths with and without the tank line |
| Amazon | 1 proven | 5 | same cast-gap pair; arrows fired per kill |
| Assassin | 1 proven | none ranked | traps standing per fight; renewals |

## 5. Ranked plan (top 10)

1. Barbarian default agrees with its profile (gap 1). Data.
2. Attack-slot conditions; Static Field and Frost Nova become profile rows (gap 6). Small Go, removes literals, unlocks 3.
3. Per-class cast length from tables and the hero's FCR (gap 5). Small Go.
4. Static Field point in the Sorceress table after Andariel plus Duriel and Mephisto cells (gap 3). Data plus lab.
5. Measure mana trips on the Fire Ball table; pack mana potions if it still leads (gap 8). Lab, then data.
6. Druid: profile and table agree, one way or the other (gap 7). Data.
7. Respec game driver, dark (gap 2). The largest lever for Paladin and for any later Blizzard or Corpse Explosion plan.
8. Second element for the Sorceress past clvl 30 and an immune-pack cell (gap 4). Data plus lab.
9. Read ranges and summon caps from Skills.txt in the capability generator (gap 10). Tooling.
10. Paladin Vigor travel aura and Holy Shield once 7 exists (gap 9).

Constraints kept: no skill locks (every proposal buys or uses a skill by the game's own rules; nothing gates a class skill behind a quest), and build flexibility (no skill id or name in Go; cards 2 and 3 remove names).

## 6. First three cards, drafted

**Card A. `barbshouts`: the default Barbarian buys and keeps the shouts its profile names.**
- owns: `internal/plandata/build-barbarian_melee_normal30.json`, `internal/combat/classdata/profiles.json` (the two barbarian entries), `internal/leveler/frenzy_test.go`, `internal/combat/upkeep_test.go`, `docs/classes/barbarian.md`.
- criteria: (1) the table buys Shout by clvl 21 at the latest, Frenzy and Battle Orders at 24, legal by `buildfile.CheckTable`; (2) profile `upkeep.vital` names Battle Orders; (3) a test shows every skill named in the default profile's bands and buffs is bought by the default table by clvl 30, written for the Barbarian and one other class; (4) readiness row with the hero's own points reports buff uptime, vital on against off.
- evidence: section 4 row 1; docs/probes/darklaunch-ready-combat-2026-12-03.md 2.4. Build-specific part: the table rows and the vital word, both data.

**Card B. `slotwhen`: attack slots take conditions; Static Field and Frost Nova leave Go.**
- owns: `internal/delivery/` (slot `When`), `internal/combat/rotation.go`, `fight.go`, `castfirst.go`, `affix.go`, `classdata.go`, `classdata/profiles.json`, their tests, `docs/combat.md`.
- criteria: (1) a band entry may be a name or an object with `when` (targetIs boss or elite, crowdWithin n and radius, targetLifeAbovePct per difficulty, maxCastsPerTarget, onlyWhenBlocked); (2) the Sorceress profiles carry the opener, the fallback and the crowd cast as rows with today's numbers as defaults, knobs keep working; (3) no skill name left in `fight.go`, `castfirst.go`, `affix.go`, `makeSpec`; (4) golden test: same decisions as today on the cold table; second test on a Necromancer or Paladin row (boss-only attack); (5) `ship: on`.
- evidence: section 1.2, audit rows 7 to 9, section 2 (slot arrays).

**Card C. `castlen`: cast length per class from the tables, FCR from the hero.**
- owns: `internal/combat/castgap.go`, `castgap_test.go`, `classdata/basic.json` (base frames per class), `internal/d2` stat read if missing, `docs/fixcastgap.md`.
- criteria: (1) base cast frames per class are data with a source tag; the cast or sequence kind comes from Skills.txt, no name map; (2) the gap uses the hero's faster-cast stat unless `combat.castFCR` is set above 0; (3) tests on Sorceress (table unchanged at 0 FCR) and Druid; (4) a lab pair per class reports the share of `cut` and `no_effect` casts before and after; (5) melee attack speed is out of scope (fidelity A1).
- evidence: section 1.3, section 4 row 5, docs/sme/cast-timing-sources.md.

## 7. Three owner decisions

1. Respec: may the leveling plan depend on the Akara respec (one per difficulty, real game rule) once the driver exists, as SoloPlay, Koolo and every Maxroll guide do (at 19 to 26)? Today every default is respec-free by design. A yes also reopens the Paladin Holy Fire start.
2. Static Field for the default Sorceress: one point after Andariel (my recommendation) or stay two-button until a measured boss needs it?
3. Defaults for the five classes without a v2 table: fix the tables now from the existing guide tables (cards A and gap 7), or leave them until each class gets its own proof run?
