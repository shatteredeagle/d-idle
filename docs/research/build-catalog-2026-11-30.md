# Build catalog: default LEVELING build per class, and the later endgame build

> status: update 2026-12-02: the default Sorceress table `sorceress_normal30` now has the Energy stats; the old Vitality-first table is `sorceress_normal30_vit` (opt-in). See docs/sorcnormal30.md.
> status: research synthesis, 2026-11-30. Docs only; no data, code or contract changed. Author: Claude (internal agent run, card `buildcatalog`). Nothing here was run in a game.

User decision 2026-11-30: the default build per class is the top-rated LEVELING build (one that works from clvl 1 to about 30 in Normal), NOT the top-rated build overall. Endgame or farming builds do not work at low levels, so the endgame build is a separate later stage (respec or plan switch). This page ranks the builds the other docs already compare and names that default and that later stage for each of the 7 classes.

## 0. How to read this

Source tags (each claim carries the tag of the doc it comes from; nothing new was fetched, so there is no new V):

| Tag | Doc | What it is |
|---|---|---|
| SP | `builds-sorceress-paladin-2026-11-30.md` (branch `agent/builds-sor-pal`, not yet on main) | 5 Sorceress + 5 Paladin builds, Maxroll D2R text + Arreat |
| DN | `builds-druid-necromancer-2026-11-30.md` (branch `agent/builds-dru-nec`) | 5 Druid + 5 Necromancer builds |
| AAB | `builds-amazon-assassin-barbarian-2026-11-30.md` (branch `agent/builds-ama-ass-bar`) | 5 builds each |
| SG | `sorc-guides-2026-11-30.md`, `community-builds-2026-11-30.md` (CB) | Sorceress leveling and Paladin/Hammerdin sources, main |
| GPB, GDN, GAA | `guides-paladin-barbarian-`, `guides-druid-necromancer-`, `guides-amazon-assassin-2026-11-30.md` | clvl 1-30 leveling guides compared with our tables, main |
| CAP | `data/capabilities/capabilities.json` (schema `didle.cap/2`), `docs/capabilities.md` | skill table: `blocked: true` rows and rows whose delivery driver is `none` (= unsupported tier) |
| PD | `internal/plandata/build-*.json`, `build-catalog.json`, `internal/leveler/build.go`, `internal/gear/gear.go` | what the tables and the default selector are today (read on main c5a3d1f6c) |
| J | judgement of this page | the 1-5 numbers, see below |

Inherited evidence limits (read the source docs before relying on a row): almost every community guide is Diablo II: Resurrected (D2R) text, so gear, Sunder charms, Terror Zones, 3 respecs and ladder items are `[D2R]` and ignored here; the skill trees match 1.14d. The Amazon, Assassin and Barbarian pages came through a summarising fetch for Maxroll (AAB section 0). No classic Assassin source was read at all (AAB). Rows marked `S` in CAP are game knowledge, not read from `skills.txt` (Amazon, Assassin; Druid and Necromancer and Barbarian reqs are V from the patched `skills.txt` per the CAP header).

The two 1-5 numbers (J):
- Leveling viability (clvl 1-30 in Normal): 5 = the community levels a fresh hero on it with no respec and no gear; 4 = works with one small caveat; 3 = works only with a respec, a bridge skill or good gear; 2 = nobody levels it from scratch (guides level another build first); 1 = the key skill is clvl 30 or later, or blocked. Built from the "Online at" and "clvl 1 to 30" lines of SP, DN, AAB and the leveling guides.
- Bot suitability (1-5): copied from SP, DN, AAB (their own scores, which are judgement from skill shape plus CAP and the Paladin proof, not a test result); where a source gave none I say so.
- Selection rule: the product viability x bot suitability, ties broken by "no respec needed", then by evidence (a build with a real clvl 1-30 source beats an UNVERIFIED one).

Respec facts (CB, SP): 1.14d gives one free respec from the Den of Evil quest (SRC Arreat Summit 2010 snapshot; trigger details UNVERIFIED, still open in AAB section 6). D2R's 3 respecs do not exist. Every `respec.enabled` flag in the plan tables is false and no table implements a respec (PD; the Paladin v2 and Necromancer Bone files carry a documented respec pool, "NOT implemented, rows do not depend on it"). So "needs a respec" below means work the bot does not do today.

Where our tables stand (PD): the selector is `internal/leveler/build.go` (`SelectBuild`, `freshBuild`, `defaultBuild`, `endgameBuild`) plus `gear.DefaultBuild`. A fresh Sorceress gets `sorceress_normal30`, a fresh Paladin `paladin-normal30-v2`, the other five classes `<class>_..._normal30` from `gear.DefaultBuild`. The endgame map (`endgameBuild`) names one clvl 2-90 table per class, and the code comment says a mid-game switch of an existing character "is not supported". The guidefix branches (`agent/guidefix-ama-ass`, `-dru-nec`, `-pal-bar`) are NOT merged into main at c5a3d1f6c; I read their tables with `git show` and mark them "(guidefix)". Their effect is small and listed per class.

## 1. Sorceress

### 1.1 Builds

| Build (source id) | Role | Leveling viability 1-30 | Bot suit. | Blocked / unsupported skills it needs (CAP) | Online at | Respec? |
|---|---|---|---|---|---|---|
| Fire Bolt then Fire Ball, Meteor 24 (SP S2, SG 1b) | LEVELING, Act clear | 5: Fire Bolt from clvl 1 (starting staff), Fire Ball clvl 12, nothing before; fire immune packs skip | 3 | none. Meteor needs Fire Wall (no driver) and Blaze (no row) only as prerequisite points | clvl 12 (Fire Ball), 24 (Meteor) | no |
| Blizzard (SP S1) | boss and Hell clear | 2: nobody levels pure cold; community levels Charged Bolt + Nova or Fire Ball to a respec at 24-26 | 3 | none (Blizzard has a driver); Telekinesis has none (a 1-point prerequisite) | clvl 24 (30+ comfortable) | YES (24-26) |
| Lightning / Chain Lightning (SP S3) | Hell boss, Baal | 2: Charged Bolt then Lightning from clvl 12 but Lightning and Chain Lightning are known broken on d2d | 1 | Lightning (blocked), Chain Lightning (blocked) | 12 / 18 | usually |
| Frozen Orb (SP S4) | endgame boss | 1: clvl 30 skill, needs Blizzard chain | 3 | Frozen Orb has no driver (CAP) | 30 | YES |
| Nova / Static Field (SP S5, SG 1c) | leveling bridge, Hell mobs | 3: accepted Normal bridge in the guides, mana hungry, weak later | 3 | none for Nova; Energy Shield needs Chain Lightning only as a prerequisite | 12 | to leave it |

Our catalogue (PD `build-catalog.json`, stars are estimates there): `sorceress_fire` leveling 5, `sorceress_blizzard` 4, `sorceress_lightning` 3.

### 1.2 Recommended default LEVELING build: Fire (Fire Bolt, Fire Ball)

Why (SP, SG, J): highest viability (5) x a bot score of 3 = 15; the next best (Nova) is 9. It needs no respec (SP S2: Fire Bolt points are the synergy), uses no blocked skill and its attack skills are plain targeted projectiles, which is the pattern the bot has the most proof for (Fire Bolt and Charged Bolt experimental, Frozen Armor recast and Teleport hops proven live, `docs/capabilities.md`). SG says the standard community line is lightning or Nova first then cold after a respec; our own estimate for fire is the best leveler (PD catalog 5).

Data today (PD): `sorceress_fire_normal30` EXISTS (Fire Bolt 9 points, Fire Ball 16, Frozen Armor, Warmth, Telekinesis, Teleport 18, Fire Mastery 30; `respec` absent), but it is NOT the default. The fresh-character default is `sorceress_normal30`, a COLD table (Charged Bolt 7, Ice Blast 14, Ice Bolt, Glacial Spike 24, Blizzard 30), and an already-started character stays on the legacy `fallback` (Lightning) table. SG section 5 rates that cold table "NOT SUPPORTED" against the sources for four rows (cold before clvl 21-24, no Static Field, Charged Bolt over-invested, Blizzard only at 30); the user decision above makes it the wrong default for a leveling build.

Distance from the guide order (SG, SP): the fire table matches the Fire Bolt then Fire Ball spine (SP S2, CONSENSUS with CB and G1). Small gaps: no Static Field (sources buy 1 at clvl 6, CONSENSUS in SG), Warmth at clvl 6 vs sources "late/optional" (DISAGREE), Meteor (clvl 24) is not bought by clvl 30 because the plan keeps adding Fire Ball. Not touched by guidefix.

What the bot cannot do yet for this build (CAP, `docs/capabilities.md`): nothing needs a blocked or driver-none skill. Gaps are behavioural: fire-immune packs have no second element (needs an avoid rule or Static Field/Fire Wall, the latter driver-none); Fire Ball and Fire Bolt are Experimental, not green in a Proving Ground row; kiting range control and a mana-potion column at clvl 12-30 are the cost; Normal Act 1 is the only ground ever played (`docs/capabilities.md`).

### 1.3 Later ENDGAME build: Blizzard (then Frozen Orb)

SP S1/S4: Blizzard from clvl 24, comfortable at 30-35, Frozen Orb needs clvl 30 + the Blizzard chain. Transition = the single Den respec at clvl 24-30 into the cold tree (SG: respec at 26), or stay fire into Meteor (no respec, SP S2) if cold immunes and the missing respec make the switch not worth it. Needs: Teleport staff or Teleport charges, FCR breakpoints (63/105), Spirit/Stealth/Lore/Ancients' Pledge runewords (SP, runewords exist offline in 1.14d), a Static Field point for cold immunes, an Act 2 Might mercenary in Nightmare. Our endgame table `sorceress_blizzard_endgame90` is a from-clvl-2 table with no respec (PD note in `build.go`), so it does not describe a fire-to-cold switch: that switch is not implemented, and Frozen Orb has no driver (CAP).

## 2. Paladin

### 2.1 Builds

| Build | Role | Leveling viability | Bot suit. | Blocked / unsupported skills (CAP) | Online at | Respec? |
|---|---|---|---|---|---|---|
| Zealot: Zeal + Holy Fire/Might aura (SP P2, GPB 2a/2c) | LEVELING, melee clear | 5: the standard Normal line; Zeal at clvl 12 (needs Sacrifice) | 5 (Zeal GREEN 3 of 3 in the Paladin proof) | none; Charge only for mobility | clvl 12 | no |
| Holy Fire aura line (SP P5, GPB 2a) | LEVELING (clvl 6-12 part of the above) | 4: Holy Fire at 6; "struggles in Hell" (SP X9) | 4 (Holy Fire GREEN 2 of 3) | none | clvl 6 | no |
| Hammerdin (SP P1, CB 1) | endgame farm, all-round Hell | 3: melee Paladin to clvl 18, Hammer clvl 18, community respecs at 18-19 | 4 (proof row for Blessed Hammer RED, not learned in the run) | Charge (blocked, no driver) only gates Holy Shield; Blessed Hammer itself has a driver | clvl 18 | community: yes (18-19); data: no |
| Smiter (SP P3) | boss | 2 | 3 | Charge blocked gates Holy Shield; aura/wand swapping | 24-30 | yes |
| Fist of the Heavens (SP P4) | late elite sniper | 1 | 2 | Fist of the Heavens (driver none), Conversion (none), Vengeance (none), Charge (blocked) | 30+ | yes |

### 2.2 Recommended default LEVELING build: Zealot with the Holy Fire aura early (no respec)

Why (SP, GPB, J): 5 x 5 = 25, the best product in the whole catalogue, no respec, no blocked skill, GREEN Zeal in the Paladin proof (`docs/probes/paladin-proof-2026-11-29.md` via SP). The community leveling table (GPB 2a, two sources): Might 2, Sacrifice 3, Resist Fire x3 (clvl 4, Den, 5), Holy Fire x4 at 6-9, Zeal from 12, Holy Fire again 13-17; Hammerdin's clvl 1-18 is the same line before its respec. Hammerdin is the endgame, not the leveling vehicle (viability 3, weak before 18, SP and catalog estimate leveling 3).

Data today (PD): the default is the Hammer line: `paladin-normal30-v2` (fresh) / `paladin-normal30` (legacy). Its clvl 1-30 totals: Might 7, Zeal 4, Holy Fire 2, Blessed Hammer 11 from clvl 18, Concentration 1 at clvl 23 (guidefix: Blessed Aim 19, Concentration 20). `paladin-zealot-lite` (catalog id `paladin_zeal_start`, leveling 4) exists and is a hybrid, not a pure Zealot: Might 11, Zeal 5, Holy Fire 2, Blessed Hammer 8 from clvl 21. So a Zealot default is a table choice among existing data, but the best-matching guide table (Resist Fire 3, Holy Fire 4 at 6-9, Zeal piled from 12) does NOT exist; the nearest is zealot-lite. GPB 4a lists the distance: clvl 4-9 is Might/Prayer instead of Resist Fire/Holy Fire (moderate), Hammer starts at 18 without the community's respec (large), main attack is Smite from clvl 2 in the profile vs plain attack then Zeal (differs). The hammer gate behind Andariel was removed on main (`aa3fac2a4`, PD git log), so it no longer delays the Hammer line.

What the bot cannot do yet (CAP, SP): Charge is blocked (no driver), so Charge for movement, and Holy Shield (needs Charge in the table), are out; Vengeance and Fist of the Heavens have no driver. For the Zealot itself nothing: Zeal, Might, Holy Fire, Prayer are green or experimental. Needed: an aura-swap rule for fire-immune monsters (Fanaticism or Might, SP P5), a Zeal-first profile (plain attack to 11, Zeal from 12), Defiance/Prayer Act 2 mercenary (Experimental in CAP).

### 2.3 Later ENDGAME build: Hammerdin

SP P1/CB 1/GPB 2b: the respec at clvl 18-19 (community; IVP spends 1 Hammer, 1 Vigor, 7 Blessed Aim, 1 Concentration then every level into Hammer) or a no-respec plan with Hammer from 18 (the shipped v2 table). Needs: Concentration before casting Hammers, Holy Shield (needs the blocked Charge as a prerequisite point, usable only if the driver exists), Vigor, Insight/Herald of Zakarum/Spirit runewords (SP), an Enigma later; a mana kit larger than our 1-of-4 belt column (CB, single source). Endgame table: `paladin_hammerdin_endgame90` (PD). The transition (plan switch at clvl 18-30, or respec) is not implemented.

## 3. Necromancer

### 3.1 Builds

| Build | Role | Leveling viability | Bot suit. | Blocked / unsupported skills (CAP) | Online at | Respec? |
|---|---|---|---|---|---|---|
| Teeth then Bone Spear (DN N1, GDN 3a) | LEVELING (every guide's spine) | 5: Teeth from clvl 2, Bone Spear clvl 18; "fastest Necromancer" (IV-NLV in DN) | 4 | none for the line; Iron Maiden (driver none) is a community trick the profile skips | clvl 2 / 18 | no |
| Bone Spear / Prison / Corpse Explosion (DN N2) | clear, endgame | 3: Prison 24 and Spirit 30 need points after a respec at 27-28 | 3 | Bone Prison, Bone Wall, Bone Spirit (all driver none), Decrepify (none) | 18 / 24 / 30 | yes (27-28) |
| Summoner: Skeleton, Mage, Golem, Revive (DN N3) | safe, slow farm | 2: both guides level Bone first (GDN 5c) | 2 | Iron Golem, Blood Golem (none, not in golemLadder), Decrepify, Terror, Dim Vision (none); Revive 30 | 24-30 | yes |
| Poison Nova (DN N4) | AoE clear | 1: Poison Nova is clvl 30, respec at 30 | 3 | none for Poison Nova itself; Lower Resist/curses partly none | 30 | yes (30) |
| Corpse Explosion + curses hybrid (DN N5) | support, thin | 3 (UNVERIFIED as a standalone build) | 3 | Terror/Confuse/Life Tap none (curse rule missing) | clvl 6 | no |

Catalogue (PD): `necromancer_bone` leveling 3, `necromancer_summoner` leveling 3, `necromancer_poison_nova` 2 (estimates).

### 3.2 Recommended default LEVELING build: Teeth then Bone Spear

Why (DN, GDN, J): 5 x 4 = 20; both ranking docs (DN section 5, GDN) name it first; Teeth and Bone Spear are projectiles like Fire Bolt (CAP `projectile`), no summons, forms or corpse targeting needed; Teeth does not "shotgun" (one target per tooth, DN), which also sidesteps the hit-once concern for nova shapes. No respec until the end of Normal.

Data today (PD): the default is NOT this build. `gear.DefaultBuild("nec")` returns `necromancer_summoner_normal30` (Raise Skeleton 8, Skeleton Mastery 7 (8 guidefix), Raise Skeletal Mage 8, Corpse Explosion 5 by clvl 30). The Bone table `necromancer_leveling_normal30` EXISTS (Teeth 14, Clay Golem 1, Amplify Damage 1, Bone Armor 1, Corpse Explosion 6, Bone Spear 9 (10 guidefix)) with a `bonespear` combat profile, and matches the guide order (GDN 5b: "SUPPORTED" on Teeth, Clay Golem 6, Amplify 11, Bone Armor 14, Bone Spear 18-27). Remaining gaps vs the guides (GDN 5b): second Izual point (guidefix adds it), Iron Maiden at 12 not bought (a deliberate repo choice), Energy 5 at clvl 2-3 (supported by Maxroll, disputed by Icy Veins). GDN 5c rates the Summoner default "DISAGREE: both guides level a Bone character first", and its Raise Skeletal Mage points "NOT SUPPORTED".

What the bot cannot do yet (CAP, DN): for Teeth + Bone Spear nothing is blocked; Clay Golem and Amplify Damage are rows with drivers (Amplify Damage has curse support). Missing: Iron Maiden cast rule (driver none) for the Normal-boss Clay Golem trick, corpse targeting for Corpse Explosion (a quest point Bone Spear needs it as a prerequisite, but casting it is a separate pattern), Bone Wall/Prison/Spirit (all driver none) for the later respec. No Necromancer skill has ever run live (CAP header: no row is supported).

### 3.3 Later ENDGAME build: Bone Spear + Prison + Corpse Explosion (or Poison Nova)

DN N2/N4, GDN 3a: Maxroll and Icy Veins respec at clvl 27-28 into Bone Spear/Prison/Wall/Corpse Explosion (Bone Spirit at clvl 30), or at 30 into Poison Nova. Needs: the single respec; a Bone Prison/Wall/Spirit driver and a corpse-target rule for Corpse Explosion (all CAP driver none); Decrepify and Lower Resist curse timers; Stealth/Lore/Ancients' Pledge then Enigma and Insight on the merc (runewords exist offline); the 75% FCR breakpoint. The shipped endgame table is `necromancer_summoner_endgame90`, i.e. a Summoner, which does not continue the Bone default: either the endgame table is replaced by a Bone/CE one or the Summoner stays the planned late switch (DN ranks N3 as "later").

## 4. Druid

### 4.1 Builds

| Build | Role | Leveling viability | Bot suit. | Blocked / unsupported skills (CAP) | Online at | Respec? |
|---|---|---|---|---|---|---|
| Fire: Firestorm, Molten Boulder, Fissure (Eruption) (DN D1, GDN 2a) | LEVELING, clear | 5: all guides level this way; Eruption at clvl 12 | 4 | none for the line (Firestorm, Molten Boulder, Eruption have drivers) | clvl 12 | no |
| Tornado / Hurricane Wind (DN D2) | MF clear | 1: Tornado 24, Hurricane 30, guides respec at clvl 45 | 3 | Tornado (none), Hurricane (none), Armageddon (none) | 24 / 30 | YES (45) |
| Summon Druid (DN D3) | support, boss | 2: pets Spirit Wolf 6, Fenris 18, Grizzly 30; "not a starter" | 3 | Vines, Cycle of Life, Plague Poppy (none); pet-count upkeep missing | 18-30 | yes |
| Fury Werewolf (DN D4) | melee boss | 1: clvl 30 + respec | 2 | Wearwolf, Wearbear, Feral Rage, Maul, Rabies, Fire Claws, Hunger, Shock Wave, Fury (all none: shapeshift state) | 30 | YES (30+) |
| Arctic Blast "Windy" (DN D5) | unverified | n/a (UNVERIFIED, no source) | n/a | - | - | - |

Catalogue (PD): `druid_fire` leveling 4, `druid_tornado` 2.

### 4.2 Recommended default LEVELING build: Fire (Firestorm to Fissure/Eruption)

Why (DN, GDN, J): 5 x 4 = 20, the only line every guide levels (CONSENSUS IV-DLV, MX-DLV, IV-FUR in DN). Ground cast on a hostile pack, no state; the same shape as Sorceress area spells. No respec until Wind at clvl 45.

Data today (PD): `druid_fire_normal30` EXISTS and IS the default (`gear.DefaultBuild("dru")`): Firestorm 11 (12 guidefix), Molten Boulder 2, Eruption 16 (19 guidefix), plus Oak Sage 16, Arctic Blast 17 and Cyclone Armor 18 on main, which no guide buys before clvl 30 (GDN 5a: "NOT SUPPORTED", costs three Eruption levels). The guidefix branch removes those three and adds the second Izual point. The table is also called `druid_fire_guide` (a variant with Volcano at 24). GDN 5a otherwise marks the order SUPPORTED. Distance to the guide order after guidefix: close (Strength 34 vs guides about 10-15 is the remaining minor difference).

What the bot cannot do yet (CAP, DN): nothing in the line is blocked. Gaps: fire-immune packs (Volcano and Molten Boulder are physical; no avoid rule, DN D1), a Lower Resist wand rule (Nightmare), the 2 s Eruption cooldown is D2R text, 1.14d UNVERIFIED (DN), no Druid skill has ever run live (CAP header), Act 2 Normal mercenary (Prayer/Defiance) not data-driven.

### 4.3 Later ENDGAME build: Tornado + Hurricane + Cyclone Armor (Wind), or Fire to the end

DN D2: IV-DLV stays Fire to clvl 44 and respecs at 45 into Hurricane 16, Tornado 20, Cyclone Armor 15; MX-DLV says "before Mephisto in Nightmare". Needs: the single respec (not implemented), Tornado and Hurricane and Armageddon drivers (all driver none in CAP; Tornado's random flight needs lead logic), Enigma or a Teleport staff, Oak Sage and Grizzly 1 point each. Our endgame table is `druid_tornado_endgame90` (PD), so the data path exists but the bot cannot cast its main skills; staying Fire into Volcano/Armageddon-free play is the only supported later stage until those drivers exist.

## 5. Amazon

### 5.1 Builds

| Build | Role | Leveling viability | Bot suit. | Blocked / unsupported skills (CAP) | Online at | Respec? |
|---|---|---|---|---|---|---|
| Fire Arrow then Exploding Arrow bow (AAB A5, GAA 2a) | LEVELING, mana-light single target | 4: community line Fire Arrow 2-5, Poison Javelin 6-10, Exploding Arrow 12-31; mana heavy, ammo | 4 | none (all Amazon rows have drivers, tier experimental) | clvl 1 / 12 | no (respec 32-38 is the Javazon switch) |
| Poison / Plague Javelin (AAB A2) | clear, cow farmer | 3: Poison Javelin clvl 6; Icy Veins levels javelin-only to 17 then Charged Strike 18 (GAA 2a); Plague 24 | 3 | none | 6 / 18 | no |
| Javazon: Lightning Fury + Charged Strike (AAB A1) | clear and boss | 3: Charged Strike 18, Lightning Fury clvl 30, full build 35-38 after respec | 3 | none; thrown ammo and repair rule missing | 18 / 30 / 38 | YES (35-38) |
| Multiple Shot bow (AAB A3) | clear | 2: gear dependent (Buriza-class) | 2 | none; ammo, kiting | 6 + gear | no |
| Strafe bow (AAB A4) | clear and boss | 1: clvl 24, needs Guided Arrow 18 | 2 | none; movement-coupled skill | 24 | no |

Catalogue (PD): `amazon_bow` leveling 4, `amazon_javelin` 4.

### 5.2 Recommended default LEVELING build: Fire Arrow then Exploding Arrow bow

Why (AAB, GAA, J): 4 x 4 = 16; AAB section 5 names it the best Amazon fit; REPO SME and the Maxroll leveling guide agree on the order, and it needs no respec for clvl 1-30. The javelin line scores 3 x 3 = 9 (a source gives Poison Javelin to 17 then Charged Strike, melee range 7, which the profile cannot play).

Data today (PD): `amazon_bow_normal30` EXISTS and IS the default (`gear.DefaultBuild("ama")`): Magic Arrow 1, Fire Arrow 8, Multiple Shot 1 (clvl 7; Maxroll buys it at 11), Exploding Arrow 19 from clvl 12. Matches GAA's comparison "SUPPORTED" for the skills; the open differences are Energy 15 at clvl 14-16 which no source buys (GAA 5, replace with Vitality) and zero Dexterity beyond +3 (AS1: Dex is the bow stat). The guidefix branch changes the bow file only in rows and stats (same skill totals). The javelin table spends 17 points on Lightning Bolt at 14-30 that no source buys (GAA 5), another reason to keep the bow as default.

What the bot cannot do yet (AAB A5, CAP): no skill blocked or driver none. Needs, none built: an ammo rule (carry stacks, refill, an NPC the SME doc calls UNVERIFIED), a mana-potion belt column, a mercenary (Defiance/Prayer in Normal), a weapon-swap if a javelin start is kept. Amazon skills are all CAP tier experimental, S-tagged reqs (not read from `skills.txt`).

### 5.3 Later ENDGAME build: Javazon (Lightning Fury + Charged Strike), or Freezing Arrow

AAB A1/A5: respec at clvl 35-38 (Maxroll `[D2R]` 38, Icy Veins 35; free-respec trigger UNVERIFIED) into Lightning Fury 9-20, Charged Strike 19, Pierce, Valkyrie, Decoy, Dodge/Avoid/Evade. Needs: the respec; Lightning Fury is a thrown projectile with quantity, so a thrown-ammo and repair rule; Hell lightning immunes with Infinity ladder-only (AAB), so a second element (Fire Arrow) must stay; Titan's Revenge or Thunderstroke javelins (1.14d uniques, S); an Act 2 Might merc. Endgame table `amazon_multishot_endgame90` (PD) is a Multiple Shot bow, not a Javazon, and AAB scores Multiple Shot 2 (gear gate, ammo, Decoy kiting), so the data and the recommended later build disagree: the endgame data would be a Javazon table that does not exist yet.

## 6. Assassin

### 6.1 Builds

| Build | Role | Leveling viability | Bot suit. | Blocked / unsupported skills (CAP) | Online at | Respec? |
|---|---|---|---|---|---|---|
| Wake of Fire + Fire Blast (AAB S2, GAA 3a) | LEVELING and Normal-Nightmare clear | 4: Fire Blast clvl 1-11, Wake of Fire from 12 to 31 (GAA, Maxroll and Icy Veins) | 3 | none (all Assassin rows have drivers); fire immunes need a second element | clvl 12 / 24 | no (respec 35-38 to lightning) |
| Dragon Talon Kicksin (AAB S3) | boss, melee | 3 (UNVERIFIED leveling, Talon is clvl 1 with no prerequisite) | 4 | none; Act 3 Fire merc | clvl 1 | no |
| Lightning + Death Sentry Trapsin (AAB S1) | clear and boss, late | 1: online at 38 | 2 | none; trap planning | 24 / 30 / 38 | YES (38) |
| Blade Fury / Blade Shield (AAB S4) | clear | 2: Blade Fury 18, Blade Shield 30 | 2 | none; positioning, durability | 18 / 30 | no |
| Phoenix Strike / Dragon Tail (AAB S5) | late elemental melee | 1 (thin evidence) | 2 | none; charge-up bookkeeping | 18 / 30 | UNVERIFIED |

Catalogue (PD): `assassin_traps` leveling 3.

### 6.2 Recommended default LEVELING build: Wake of Fire + Fire Blast

Why (AAB, GAA, J): 4 x 3 = 12 against Dragon Talon's 3 x 4 = 12: a tie on the numbers. Broken by evidence, not by the no-respec rule (both need none): Wake of Fire is the only Assassin line with a source clvl 1-30 table (GAA 3a, Maxroll and Icy Veins agree on Fire Blast 2-11, Wake from 12) while Dragon Talon's leveling is UNVERIFIED (AAB S3, GAA section 4). Dragon Talon stays the best candidate for a later boss stage.

Data today (PD): `assassin_fireblast_normal30` EXISTS and IS the default: Fire Blast ("Fire Trauma") 10 (6 guidefix), Claw Mastery 1, Burst of Speed ("Quickness") 1 (5 guidefix, matching the two guides' consensus), Wake of Fire Sentry 20 from clvl 12. Near the guide order; the guidefix branch closes the Burst of Speed gap.

What the bot cannot do yet (AAB S2, CAP): no skill is blocked; the cost is behavioural. Trap placement at a pack (the bot lays one Wake at a target), fire-immune skips ("not recommended in Hell without a second element or a respec", AAB), mana (13 per Wake, 20 per Inferno), Strangling Gas throw potions (a community damage tool, GAA) not modelled. No classic Assassin source was read, so trap caps in 1.14d are UNVERIFIED (AAB).

### 6.3 Later ENDGAME build: Lightning + Death Sentry (or Dragon Talon for bosses)

AAB S1/S3: Maxroll respecs at clvl 36-38 into Lightning Sentry 15, Death Sentry 9, Charged Bolt Sentry 10 plus Burst of Speed 3 (D2R). Needs: the respec (not implemented), a trap-stacking script (five sentries then Death Sentry, none in the bot), a second element for lightning immunes (8-15 per Hell act, REPO SME in AAB), Stealth/Leaf/Lore (offline), Infinity is ladder-only so the merc is Defiance/Holy Freeze. The endgame table is `assassin_sentry_endgame90` (PD), consistent with this plan. A no-respec alternative for bosses is Dragon Talon (S3) with an Act 3 Fire Iron Wolf.

## 7. Barbarian

### 7.1 Builds

| Build | Role | Leveling viability | Bot suit. | Blocked / unsupported skills (CAP) | Online at | Respec? |
|---|---|---|---|---|---|---|
| Double Swing (then Frenzy at 24) (AAB B2, GPB 3a) | LEVELING, single target | 4: Bash then Double Swing from 6 is the guides' "Singer" line; Frenzy clvl 24 | 4 (melee loop shared with the Paladin) | none for the line | clvl 6 / 24 | no |
| Whirlwind (AAB B1) | clear | 1: clvl 30, needs Leap Attack 18 | 1 | Whirlwind (none), Leap Attack (none), Leap (none), potion lock while spinning | 30 | yes |
| Double Throw (AAB B3) | ranged elite | 2: clvl 12, strong only with throwing weapons | 2 | Double Throw (none), ammo | 12 + gear | no |
| War Cry (AAB B4, GPB 3a) | stun clear, MF | 1: clvl 30 after the community respec | 2 | Battle Cry, Battle Command (none); Find Item, Find Potion, Grim Ward (none); War Cry has a driver | 30 | YES (30) |
| Concentrate / Berserk (AAB B5) | melee, thin | 2 (no community source) | 3 | none | 18 / 30 | UNVERIFIED |

Catalogue (PD): `barbarian_frenzy` leveling 4, `barbarian_warcry` 2.

### 7.2 Recommended default LEVELING build: Bash and Double Swing, Frenzy from clvl 24

Why (AAB, GPB, J): 4 x 4 = 16; every other Barbarian line scores 6 or less. AAB section 5 ranks Frenzy first for the bot: it reuses the Paladin melee loop, mana is cheap (Frenzy 3) and the plan table already exists.

Data today (PD): `barbarian_melee_normal30` EXISTS and IS the default (`gear.DefaultBuild("bar")`): Bash 7, Axe Mastery 6, Double Swing 5, Howl, Shout, Double Throw, Increased Stamina 2, Iron Skin 2, Frenzy 5 from 24, Battle Orders. GPB 4b rates this "DIFFERS, moderate to large": about 7 points go to Howl, Shout, Double Throw, Stamina, Iron Skin that no leveling guide buys; both guides pile Double Swing and Bash and never use Frenzy before the clvl 30 War Cry respec. The guidefix branch (`guidefix-pal-bar`) rewrites the table to Bash 8, Axe Mastery 4, Double Swing 20 with no Frenzy by clvl 30, i.e. the guide's Singer order; that changes the stage the recommendation takes: Double Swing line to 30 on the guidefix table, Frenzy then as an optional bot-friendly step once clvl 24 points exist (table `barbarian_frenzy_guide` adds Frenzy 7 from clvl 25). Open: two-weapon wielding (Double Swing works with two weapons per Maxroll in GPB), whether the bot buys and equips a second weapon.

What the bot cannot do yet (CAP, AAB): the line itself is not blocked. Missing: a Normal-boss merc (Act 2 Desert Mercenary), the Strangling Gas swap throw (GPB), buff handling (Battle Orders is driver-capable, Battle Command is driver none). Leap/Leap Attack escape moves are driver none.

### 7.3 Later ENDGAME build: Frenzy (no respec) or War Cry (respec at clvl 30)

GPB 3a: both community guides respec at clvl 30 (cow level) to War Cry with Battle Command and Battle Orders, Natural Resistance, Increased Speed. Needs: the respec; War Cry stuns (driver present, mana is the constraint at high FCR), Battle Command (driver none) buff upkeep, Find Item/Find Potion (corpse targeting + weapon swap, none) for the MF variant; Grief/Oath/Treachery items are ladder or `[D2R]`-shaped (AAB, UNVERIFIED offline). The endgame table is `barbarian_warcry_endgame90` (PD). I rank Frenzy (AAB B2, bot 4, no respec) as the safer later stage for the bot and War Cry as the community's own endgame; choosing between them is a user decision that this page does not make.

## 8. Summary, 7 classes

| Class | Default leveling build | Viability | Bot suit. | Data table today (default / the leveling table that exists) | Gaps | Later endgame build |
|---|---|---|---|---|---|---|
| Sorceress | Fire Bolt then Fire Ball | 5 | 3 | default: `sorceress_normal30` (cold). Leveling table: `sorceress_fire_normal30` EXISTS | default must change cold to fire; no Static Field; fire-immune packs; Fire Ball only Experimental | Blizzard (then Frozen Orb) via the Den respec at clvl 24-30; or stay fire into Meteor. Respec not implemented, Frozen Orb driver none |
| Paladin | Zealot with early Holy Fire (no respec) | 5 | 5 | default: `paladin-normal30-v2` (Hammer line). Nearest leveling: `paladin-zealot-lite` (a hybrid) | the exact guide table (Resist Fire 3, Holy Fire 4, Zeal piled from 12) does not exist; Charge blocked | Hammerdin: respec at 18-19 or plan switch; Holy Shield and Charge unsupported |
| Necromancer | Teeth then Bone Spear | 5 | 4 | default: `necromancer_summoner_normal30` (Summoner). Leveling: `necromancer_leveling_normal30` EXISTS | default must change; Iron Maiden rule missing; corpse targeting; nothing ever ran live | Bone Spear/Prison/CE respec at 27-28 (or Poison Nova at 30); Prison/Wall/Spirit drivers none; shipped endgame table is a Summoner |
| Druid | Fire: Firestorm then Eruption | 5 | 4 | default: `druid_fire_normal30` EXISTS and is the default | Oak Sage/Arctic Blast/Cyclone Armor at 16-18 cost 3 Eruption levels (guidefix removes); fire immunes; nothing ever ran live | Tornado + Hurricane at the clvl 45 respec; Tornado/Hurricane/Armageddon drivers none, or stay Fire |
| Amazon | Fire Arrow then Exploding Arrow bow | 4 | 4 | default: `amazon_bow_normal30` EXISTS and is the default | ammo rule, mana belt column, merc; Energy 15 points unsupported by sources | Javazon (Lightning Fury + Charged Strike) respec at 35-38; thrown-ammo rule; no Javazon endgame table (shipped one is Multiple Shot) |
| Assassin | Wake of Fire + Fire Blast | 4 | 3 | default: `assassin_fireblast_normal30` EXISTS and is the default | Burst of Speed 1 vs 5 (guidefix fixes); trap placement; fire immunes; no classic Assassin source | Lightning + Death Sentry respec at 36-38 (`assassin_sentry_endgame90`); or Dragon Talon for bosses |
| Barbarian | Bash and Double Swing, Frenzy from 24 | 4 | 4 | default: `barbarian_melee_normal30` EXISTS and is the default | table spends about 7 points on skills no guide buys, Frenzy before the guides' War Cry (guidefix fixes); two-weapon and merc open | Frenzy (no respec) or War Cry (respec at 30; `barbarian_warcry_endgame90`); Battle Command driver none |

Rows that need a table change to make the user's rule true (data not touched here): Sorceress (cold to `sorceress_fire_normal30`), Paladin (Hammer to a Zealot table), Necromancer (Summoner to `necromancer_leveling_normal30`). The other four classes already default to the leveling line.

## 9. Open questions

1. The guidefix branches are unmerged; the numbers marked "guidefix" read from their branch files and may move at merge.
2. Is the Den of Evil respec free and one per character in 1.14d, and what exactly triggers it (CB, AAB, GPB all flag UNVERIFIED)? Every "respec at clvl N" row depends on it, and no plan table implements a respec.
3. The 1-5 viability numbers are this page's judgement from the cited "online at" lines, not measured; the PD catalogue stars are labelled estimates in the file itself.
4. Dragon Talon leveling (Assassin) and Concentrate/Berserk (Barbarian) have no leveling source; they could overtake the picks if a source is read.
5. Whether the endgame stage should continue the default leveling line (for example Fire to Meteor, Bone to Bone/CE) or switch class lines (Blizzard, Summoner): the shipped endgame tables are not consistent with the recommended leveling lines for Necromancer, Amazon and Sorceress. A user decision.
6. Nothing past Normal Act 1 has been played by the bot (`docs/capabilities.md`), so "comes online at clvl N" is a game fact from the sources, not a bot capability.
