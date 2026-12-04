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
6. Other bots differ most in two things: (a) leveling is a SEQUENCE of builds with a scheduled respec (SoloPlay, Koolo), ours is one table to clvl 30 and the respec has a planner but no game driver; (b) attack config is a slot array per target kind (boss, trash, immune fallback, low mana) and casts are closed loop on game state.
7. Mana: the 58 percent mana town trips were measured on the Charged Bolt table. Nothing measures the Fire Ball table yet. Guides and bots answer mana with potions carried in the pack, not with Energy or early Warmth; I agree, and section 4 says why Warmth early is a poor trade here.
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

RESEARCH_PLACEHOLDER

## 3. Our rotation against the common one, per class

Common rotation: Normal difficulty leveling as the guides and bots in section 2 play it (S unless a row says otherwise). Proven skills: docs/skill-proof-matrix.md (generated; do not copy its counts).

| class (default table) | what our hero does (V tables and profile) | the common pattern | gap that matters most |
|---|---|---|---|
| Sorceress (`sorceress_normal30_atk`, profile `sorceress/fire`) | Fire Bolt to 11, Fire Ball from 12, nothing else until Telekinesis 23, Teleport 24, Frozen Armor 25, Warmth 26. No Static Field, no Frost Nova, 0 Energy, all Vitality | Fire Bolt then Fire Ball is standard. Humans add one point each in Static Field (bosses from Duriel on), Frozen Armor (chill on melee), Warmth and Teleport at 18, and carry mana potions | Static Field for Act 2 to 4 bosses; one element only; mana on the new table unmeasured |
| Paladin (`paladin-normal30-v2`, default profile) | Attack with Might to 11, Zeal with Might from 12 (Holy Fire only vs 3 or more), Blessed Hammer with Concentration from 23, Prayer when low. Holy Shield and Charge are profile rows no table buys | Holy Fire with Resist Fire synergy and Zeal to the low 20s, then a respec to Blessed Hammer with Concentration; Vigor for travel; Holy Shield at 24 | no respec, so Hammer starts at level 5 or so instead of 12+; no travel aura; Holy Shield dead |
| Barbarian (`barbarian_melee_normal30`, default profile) | Bash to 5, Double Swing from 6 (Bash kept as its synergy). No Howl, Shout, Battle Orders, Frenzy, Leap by 30 | Double Swing, Shout from 6 to 12, Frenzy and Battle Orders at 24, Howl as the panic button | the default buys none of the profile's buffs or its top band |
| Necromancer (`necromancer_summoner_normal30`, profile `summoner`) | Skeletons and mastery alternating, Clay Golem 6, Amplify Damage 11 on everything, mages, Corpse Explosion from 15, Teeth filler | the same; Corpse Explosion carries Act 2 on; Decrepify or Dim Vision situational | caps are guesses (`max` tagged U); otherwise the closest to the common pattern |
| Druid (`druid_fire_normal30`, default profile) | Firestorm, Molten Boulder 2, Fissure from 12. No Cyclone Armor, Oak Sage, Raven or wolf | Firestorm then Fissure; Oak Sage and a wolf or two as the tank line early; Cyclone Armor against elemental bosses | no tank line and no armor: a caster alone in melee reach; cast length above the flat gap (S) |
| Amazon (`amazon_bow_normal30`, default profile) | Magic Arrow, Fire Arrow, Exploding Arrow from 12 (Fire Arrow as synergy), Multiple Shot 1 | bow leveling varies; Multiple Shot or Exploding Arrow both common; Critical Strike and Valkyrie at 30 | all fire and physical arrows: fire immunes later; cast and shot length above the flat gap (S) |
| Assassin (`assassin_fireblast_normal30`, default profile) | Fire Blast, Burst of Speed 5, Wake of Fire from 12 laid by the trap driver | the same; Lightning Sentry at 24, Death Sentry at 30 | none ranked; trap counts and renewal are unproven live |

## 4. Gaps, ranked

Value: K = boss kill rate, L = leveling speed, S = safety. Cost: D = data rows only, G = small Go (one package, under 200 lines), GG = more. Evidence is from this repo's own documents; where there is none the row says so.

| # | gap | value | cost | risk | evidence | lowest-risk fix |
|---|---|---|---|---|---|---|
| 1 | Barbarian default table and profile disagree: the table never buys Shout, Battle Orders, Frenzy; the profile's `requires: Frenzy` band and both buff groups never fire | S, K (Shout doubles defence at level 1, S), L | D | low: an existing guide table (`barbarian_frenzy_guide`) already has the order | V tables and profile; the 0.62 uptime run had to write the two shouts into the hero to have anything to measure (V docs/probes/darklaunch-ready-combat-2026-12-03.md 2.1) | table rows: Shout at 6 to 12, Frenzy and Battle Orders at 24; then `upkeep.vital: ["Battle Orders"]` on the profile |
| 2 | Leveling is one table; respec has no game driver | L, K: Hammer, Blizzard, Corpse Explosion builds arrive strong instead of at level 1 | GG (the driver) | medium: one-shot per difficulty, wrong click wastes it | V `respec.go` header; SME review wanted the Hammer band held to 23 because Hammer 1 loses (V docs/sme/paladin-default-review-2026-12-02.md) | finish the driver behind `ship: dark`; until then keep tables respec-free as today |
| 3 | Sorceress boss kit is Fire Ball only; Static Field opener exists but is a literal and unbought | K from Duriel on (Static is percent of current life; no floor in Normal, S) | D (1 point after Andariel) + G to make it a profile row | low for the point; Static needs melee reach at level 1 (range 3 subtiles in our formula) which is a safety cost | arena: attack table was the lever at Andariel (V, CHEATED, direction only); no run past Andariel exists | row: Static Field 1 point at clvl 19 to 24; measure Duriel and Mephisto arena cells with and without `combat.staticCasts` |
| 4 | One element per default table; immune answer is always "skip" | L and K in Nightmare (first fire immune packs), nil in Normal | D (second element after 30) or the respec of gap 2 | low | none: no Nightmare run exists (U) | add a second-element tail to the Sorceress table past clvl 30 (Fire Ball plus a cold or lightning line) and list it second in the band; measure an immune-pack cell |
| 5 | Cast gap is a Sorceress name list; other classes use 650 ms flat; hero FCR and IAS never read | L (DPS) for all casters once gear has FCR; correctness for Druid and Amazon where the cast is longer than the gap (18 and 19 frames against 16.25, S community tables) | G | low: gap can only get closer to the game's own length | V `castgap.go`; audit row 13; no measurement of dropped casts per class (U) | per-class base frames in classdata, cast kind from Skills.txt, FCR from the hero stat list; keep the knob as an override |
| 6 | Attack slots have no conditions: no boss-only or crowd-only attack, so the three Sorceress rules live in Go | K, and removes three literals | G | low: aura slots already carry `When` | V `rotation.go`, audit rows 7 to 9 | extend the slot `When` to attack slots (target is boss or elite, crowd of n within r, target life above pct, max casts per target) and move Static Field and Frost Nova into profile rows |
| 7 | Druid default has no tank line and no armor; buff and minion rows are dead | S | D | low | V table and profile; no Druid run beyond the proof row (U) | rows: Oak Sage 6, Summon Spirit Wolf or Raven 1 to 2, Cyclone Armor 12 (the guide table has them) |
| 8 | Mana economy on the Fire Ball table is unmeasured; Warmth at 26, 0 Energy | L | D | low | 58 percent of town trips were mana on the Charged Bolt table (V docs/research/sorceress-stall-diagnosis-2026-12-02.md); guides say 0 Energy (V docs/research/sorceress-stats-2026-12-03.md) | measure first: town-trip reasons on the new table. If mana still leads, carry mana potions in the pack (Kolbot `MPBuffer`), not Energy. Warmth early is +30 percent of a small regeneration (S: about 0.3 mana a second on a 114 pool): one Fire Bolt every 8 s for a point worth 14 percent Fire Ball damage. Not worth it before 20 |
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
6. Druid tank line and armor rows (gap 7). Data.
7. Respec game driver, dark (gap 2). The largest lever for Paladin and for any later Blizzard or Corpse Explosion plan.
8. Second element for the Sorceress past clvl 30 and an immune-pack cell (gap 4). Data plus lab.
9. Read ranges and summon caps from Skills.txt in the capability generator (gap 10). Tooling.
10. Paladin Vigor travel aura and Holy Shield once 7 exists (gap 9).

Constraints kept: no skill locks (every proposal buys or uses a skill by the game's own rules; nothing gates a class skill behind a quest), and build flexibility (no skill id or name in Go; cards 2 and 3 remove names).

## 6. First three cards, drafted

**Card A. `barbshouts`: the default Barbarian buys and keeps the shouts its profile names.**
- owns: `internal/plandata/build-barbarian_melee_normal30.json`, `internal/combat/classdata/profiles.json` (the two barbarian entries), `internal/leveler/frenzy_test.go`, `internal/combat/upkeep_test.go`, `docs/classes/barbarian.md`.
- criteria: (1) the table buys Shout by clvl 12, Frenzy and Battle Orders at 24, legal by `buildfile.CheckTable`; (2) profile `upkeep.vital` names Battle Orders; (3) a test shows every skill named in the default profile's bands and buffs is bought by the default table by clvl 30, written for the Barbarian and one other class; (4) readiness row with the hero's own points reports buff uptime, vital on against off.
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

1. Respec: may the leveling plan depend on the Akara respec (one per difficulty, real game rule) once the driver exists, as the other bots' leveling does? Today every default is respec-free by design.
2. Static Field for the default Sorceress: one point after Andariel (my recommendation) or stay two-button until a measured boss needs it?
3. Defaults for the five classes without a v2 table: fix the tables now from the existing guide tables (cards A and gap 7), or leave them until each class gets its own proof run?
