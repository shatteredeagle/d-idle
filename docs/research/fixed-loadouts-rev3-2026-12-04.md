# Fixed gear tiers for build tests (Normal, Paladin and Sorceress), rev 3 (final)

> status: research, 2026-12-04 (card loadouts3). Advice and data only: no code, no game. Supersedes the tier tables of `docs/research/fixed-loadouts-2026-12-02.md` rev 2 (kept for the bot-side "applying a tier" section and the item-by-item obtainability notes) and uses `docs/research/gear-sources-2026-12-03.md` + `data/research/gear-candidates.json` as the player-practice evidence. Consumer: agent/gearsetup2 (`data/gearTiers/<class>.json`, `pre.gear_tier`). Author: loadouts3 agent.

Tags: V = read this run from the 1.14d tables (`go run ./cmd/mpqcat /tmp/d2mpq data\global\excel\<file>.txt`: uniqueitems, setitems, sets, armor, weapons) or computed from `internal/plandata` rows; S = from the two input docs (their tags); EXP = veteran experience; U = unverified. Merge note: the brief names `agent/loadouts` and `agent/loadouts2`; neither branch exists, so commit 18b130375 (the loadouts2 work, rev 2) was merged by hash.

## 1. What changed in rev 3 and why (verdict first)
Rev 2 is sound on facts but not usable as a fork table. Three corrections drive everything below.
1. **A give by base code must be deterministic.** `debug give <code> pack q<n>` (docs/cheats.md) names a base and a quality, not an item. Ring (`rin`), amulet (`amu`), `cap` set, `mbl` set and similar bases carry several uniques or set items (V: counts printed in section 3). Rev 2 listed 10 to 12 such slots per tier (Angelic Halo/Wings, Nagelring, Manald Heal, Eye of Etlich, Infernal Cranium, Hsarus' Iron Stay ...). Rev 3 keeps ONLY items whose base has exactly one enabled unique (give q7) or one set item (give q5). Everything else is a documented gap with the exact fallback.
2. **Median-player luck budget.** [gear-sources] finding 1: almost nobody wears uniques in Normal; Paladin guides ship Scepter, a shop belt, Stealth. Rev 2 put 10 lucky finds in T18. Rev 3 keeps the user's preference (uniques and sets with fixed affixes) but drops every pick that is weaker than the plain alternative or only works as part of a set the table cannot complete. Each tier states how many slots are lucky finds (L) so a "floor arm" (white substitutes) is one list away (section 5).
3. **Sorceress strength is the build gap, not a loadout choice.** Str 10 until clvl 30 (V plan sums, energy plan: 10/25/43/47 at 10, 10/25/71/59 at 18, 10/25/101/59 at 24, 23/25/118/59 at 30). Rev 3 leaves body armor empty through T24 and says what it costs (section 4).
Runewords (Stealth, Leaf, Nadir, Steel, Malice) are marked "later" everywhere: the fork cannot equip them; every tier is complete without them.

Realism codes: S shop, R farmable on purpose (Countess), L lucky drop of that area band, X not realistic. Tier boundaries as in rev 2: Andariel at T18, Duriel T24, Mephisto and Diablo T30 (EXP).

## 2. Plan stats the tiers assume (V, summed `internal/plandata` rows; class start values U)
| tier | Paladin v2 str/dex/vit/ene | Sorceress energy str/dex/vit/ene |
|---|---|---|
| T10 | 42/21/52/15 (Might 7, Sacrifice 1, Prayer 1, Smite 1) | 10/25/43/47 (Charged Bolt 8) |
| T18 | 53/21/81/15 (Zeal 4, Holy Fire 2, Charge 1, Blessed Hammer 1) | 10/25/71/59 (CB 14, Teleport 1, Frozen Armor 1) |
| T24 | 59/31/95/15 (Blessed Hammer 7, Concentration 1, Blessed Aim 1) | 10/25/101/59 (CB 16, Blizzard 1, Glacial Spike 1) |
| T30 | 65/43/107/15 (Blessed Hammer 13) | 23/25/118/59 (Blizzard 7, Glacial Spike 3) |

## 3. Determinism of a give by base code (V, uniqueitems.txt and setitems.txt, enabled rows)
- Deterministic at q7 (one enabled unique on the base): `scp` Knell Striker, `mac` Crushflange, `kit` Steelclash, `fhl` Duskdeep, `lgl` Hand of Broc, `lbt` Hotspur, `lbl` Lenyms Cord, `tgl` Magefist, `sst` Bane Ash, `cst` Lazarus Spire, `ywn` Maelstromwrath, `skp` Tarnhelm, `vgl` Bloodfist, `lea` Blinkbats Form, `mbl` Nightsmoke, `vbl` Snakecord, `gsc` Rusthandle, `bwn` Gravenspine.
- Deterministic at q5 (one set item on the base): `buc` Hsarus' Iron Fist, `qui` Arctic Furs, `lgl` Death's Hand, `lbl` Death's Guard, `mbt` Hsarus' Iron Heel, `vbl` Arctic Binding, `rng` Angelic Mantle, `sbr` Angelic Sickle.
- NOT deterministic (several candidates): `rin` (9 uniques, 2 sets), `amu` (12 uniques, 9 sets), `cap` set (Infernal Cranium lvl 7, McAuley's Paragon lvl 20), `mbl` set (Hsarus' Iron Stay lvl 4, Hwanin's Seal lvl 28), `tgl` set, `vbt` set. If the fork filters by item level the low-level candidate would win (cap, mbl), but that is U: see verify item 1.
- Quality 5 (set) is inside the verb's "quality 0..8" range but is not listed in docs/cheats.md and has never been run here: U.

## 4. The tables
Columns: item (`code`, req clvl/str/dex, min ilvl = max(unique lvl, base level), realism). Min ilvl rule is EXP; levels and reqs are V.

### Paladin (hammerdin-leaning, build-paladin-normal30-v2)
| slot | T10 | T18 | T24 | T30 |
|---|---|---|---|---|
| weapon | Knell Striker `scp` q7 (5/25/-, ilvl 7, L; fire 20, poison 20 res, ED 70-80) | Crushflange `mac` q7 (9/27/-, ilvl 12, L; +15 str, fire res 50, ED 50-60, crush 33) | same | same |
| shield | Hsarus' Iron Fist `buc` q5 (3/12/-, ilvl 4, L; +10 str) | same | Steelclash `kit` q7 (17/47/-, ilvl 23, L; +1 Paladin skills, block 25, all res 15) | same |
| body | Arctic Furs `qui` q5 (2/12/-, ilvl 3, L; AC +275-325%, all res 10) | same | same | same |
| head | white Skull Cap `skp` (str 15, S) | white Full Helm `fhl` (str 41, S) | Duskdeep `fhl` q7 (17/41/-, ilvl 23, L; all res 15) | same |
| gloves | The Hand of Broc `lgl` q7 (5/0, ilvl 7, L; leech 3/3, +20 mana, poison res 10) | Death's Hand `lgl` q5 (6/0, ilvl 8, L; poison res 50, poison length -75%) | same | Magefist `tgl` q7 (23/45, ilvl 31, L; FCR 20, mana regen 25) |
| boots | Hotspur `lbt` q7 (5/0, ilvl 7, L; fire res 45) | Hsarus' Iron Heel `mbt` q5 (3/30, ilvl 12, L; fire res 25, FRW 20) | same | same |
| belt | Lenyms Cord `lbl` q7 Sash 8 slots (7/0, ilvl 10, L; +15 mana, mana regen 30, all res 5) | white Belt(M) `mbl` 12 slots (str 25, S, Fara) | same | Nightsmoke `mbl` q7 12 slots (20/25, ilvl 27, L; all res 10, +20 mana, 50% of damage taken to mana, dmg red 2) |
| amulet, rings | gap | gap | gap | gap |
| L count (of 7) | 6 | 5 | 6 | 7 |
| all res / fire / cold / ltng / poison (V sum of the above) | 15 / 75cap (80) / 15 / 15 / 45 | 10 / 75cap (85) / 10 / 10 / 60 | 40 / 75cap / 40 / 40 / 75cap (90) | 50 / 75cap / 50 / 50 / 50 |
| FCR / FHR | 0 / 0 | 0 / 0 | 0 / 0 | 20 (18 break, 13 frames) / 0 |

Set bonuses live (V sets.txt): Hsarus 2pc (Fist + Heel) = thorns 5 (T18 on; the 3rd piece Iron Stay would add +5 max damage, cannot be frozen, +25 lightning res: gap). No other set completes.

### Sorceress (build-sorceress_normal30_energy)
| slot | T10 | T18 | T24 | T30 |
|---|---|---|---|---|
| weapon | Bane Ash `sst` q7 (5/-, ilvl 7, L; fire res 50, +30 mana) | same | Lazarus Spire `cst` q7 (18/-, ilvl 24, L; +1 Sorceress skills, ltng res 75, +15 energy, mana regen 43) | same |
| shield | none (2-hand staff) | none | none | none |
| body | empty (str 10) | empty | empty | Blinkbats Form `lea` q7 (12/15, ilvl 16, L; FHR 40, FRW 10) |
| head | white Cap `cap` (str 0, S) | same | same | Tarnhelm `skp` q7 (15/15, ilvl 20, L; +1 all skills) |
| gloves | Hand of Broc `lgl` q7 (poison res 10) | Death's Hand `lgl` q5 (poison res 50, length -75%) | Bloodfist `vgl` q7 (9/0, ilvl 12, L; +40 life, FHR 30) | same |
| boots | Hotspur `lbt` q7 (fire res 45) | same | same | same |
| belt | Lenyms Cord `lbl` q7, Sash 8 slots | same | same | same (Belt(M) needs str 25, plan has 23) |
| amulet, rings | gap | gap | gap | gap |
| L count | 4 | 4 | 4 | 6 |
| all res / fire / cold / ltng / poison | 5 / 75cap / 5 / 5 / 15 | 5 / 75cap / 5 / 5 / 55 | 5 / 50 / 5 / 75cap (80) / 5 | 5 / 50 / 5 / 75cap / 5 |
| FCR / FHR | 0 / 0 | 0 / 0 | 0 / 30 (30 break) | 0 / 70 (effective 44, past the 42 break, U formula) |

Why no Gravenspine/Mahim route (the user asked to decide): Gravenspine `bwn` (+10 str +10 dex, req clvl 20, ilvl 27: Act 4, so T30 at the earliest) lifts str 23 to 33: Belt(M) 12 slots, Hard Leather, Heavy Boots open. It is a one-hand wand, so it replaces Lazarus Spire: lose +1 Sorceress skills, lightning res 75 (Mephisto and Diablo lightning), +43 mana regen. Gain 4 potion slots and about 30 AC of body armor. Net negative for a Charged Bolt/Blizzard plan: not used. Mahim-Oak Curio (+10 all stats, req clvl 25, ilvl 34, rarity 10, Act 5 only) would work as a pure addition but is X in Normal before T30. Honest approach = leave the slots empty and say so. Cost vs a human who puts 2 points in strength early (Arctic Furs: AC about 30, all res 10): body slot 0 AC and 0 res; belt stays 8 slots (2 potions per column). Consequence for Andariel (T18): none of it is poison; her melee (6-19, EXP) plus no body AC is survivable because the plan kites with Teleport and the poison answer is Death's Hand (below). The loss shows at Duriel and Mephisto as lower life/AC margin, not at Andariel. Recommendation to the main agent (build decision, not a loadout one): moving 2 plan points to strength at clvl 3-6 would unlock Arctic Furs/Greyform; not done here to keep the plan as the control.

## 5. Floor arm (median player) and dropped items
Floor arm = replace the L items with whites at test time: Paladin weapon `scp`/`mac`/`wsp` white, shield `pa2` Rondache (str 26) / `kit` white at T24, body `hla`/`chn` white, gloves `vgl`, boots `vbt`/`mbt`, belt as above. The Normal claim then reads "wearing white shop gear". Use only if the user wants both arms; JSON below is the kit arm.

Dropped from rev 2 and why:
- Paladin: Infernal Cranium (cap q5 not deterministic, white Skull Cap instead; all res 10 and 20% damage-to-mana lost); Angelic Mantle (AC and res worse than Arctic Furs, ilvl 17 L at T18, set cannot complete); Angelic Sickle (weak weapon, 2pc dex only); Angelic Halo/Wings, Nagelring, Manald Heal, Nokozan Relic (rin/amu ambiguous: gaps); Hsarus' Iron Stay (mbl set ambiguous: white Belt(M) kept, Stay is the upgrade); Hand of Broc at T18+ (replaced by Death's Hand for poison; Broc's mana/leech is the price).
- Sorceress: Infernal Cranium, Civerb's Icon, Angelic Halo, Nagelring, Manald Heal, Eye of Etlich (ambiguous bases); Arctic Binding at T24 (Duriel has no Normal cold threshold [gear-sources section 6]; Lenyms' mana regen matters more); Tarnhelm moved to the T30 body of the kit only (str 15).
- Both: Steelclash stays at T24 (gear-sources: ilvl 23, not T18); Magefist at T30; Insight/Spirit/Lore/Ancient's Pledge/Rhyme: not reproducible in Normal (Sol/Amn/Thul/Ort only from Act 4/5 Good).

## 6. Andariel poison answer per tier
Poison from Andariel (V monstats Normal: poison 80 on her; her sting is a long DoT, EXP) is the only real resist hole. Rule: total poison damage taken is about (1 - res) x (1 - length reduction) (EXP; classic rule, not re-proved).
| tier | Paladin | Sorceress |
|---|---|---|
| T10 | 45 res (Furs 10, Lenyms 5, Hand of Broc 10, Knell 20): not an attempt tier | 15 |
| T18 (the Andariel tier) | Death's Hand 50 + Furs 10 = 60 res, length -75%: about 10% of the unmitigated poison | Death's Hand 50 + Lenyms 5 = 55, length -75%: about 11% |
| T24 | 75 (cap) with Death's Hand, Furs, Steelclash, Duskdeep | 5: swap gloves to Death's Hand if Andariel is attempted late (Bloodfist FHR 30 is the price) |
| T30 | 50 (Nightsmoke, Duskdeep, Steelclash, Furs); no Death's Hand once Magefist is worn | 5, same swap |
Alternatives (V): Snakecord `vbl` (12/0, ilvl 16, poison res 25, length -50%, regen 5; a Sorceress could wear it instead of Lenyms at T18 but loses mana regen 30), Iratha's Collar (amulet, ambiguous base, res 30, length -75%), Venomsward (res 90, ilvl 27, too late for Andariel). Antidote potions: Akara sells them (EXP, U on stock): two or three in the belt column swap is the human add-on and costs belt slots the Sorceress does not have.

## 7. Mercenary, belt, potions (data, not worn)
| | Paladin | Sorceress |
|---|---|---|
| hire | T10 Rogue Scout cold (Id 1, free quest merc, V); T18+ Act 2 Desert Mercenary Prayer (Id 6, hire level 9, 350 gold, V); Defiance Id 7 and Blessed Aim Id 8 rejected (EXP: Defiance helps only while walking, BA adds AR a hammer does not need; no source gives a hammerdin aura, U) | T10 Rogue cold; T18+ Desert Prayer (Id 6). Iron Wolf cold (Id 16, hire level 15, 1,500 gold) rejected: weak (gear-sources [MXM]) |
| gear | whites by tier (U); `vou` polearm from T24. Later (fork gap, R): Malice (Ith El Eth, median 8 Countess runs) in a 3-socket polearm; Insight dropped (not Normal) | same |
| belt | T10 Sash 8 (2 per column); T18+ Belt(M) 12 (3 per column), T30 Nightsmoke 12 | Sash 8 all tiers (2 per column) |
| potions | three healing columns + one mana (`resource.PlanFor`, docs/belt-plan.md): T10 6 healing + 2 mana, T18+ 9 + 3 | two mana + two healing: 4 healing + 4 mana; the limit of the tier, report it. Tier of potion = the town band, not part of the kit |

## 8. Breakpoints reached (FCR/FHR tables S from gear-sources section 5, classic-era; 1.14d frames not proven, U)
- Paladin FCR 0/9/18/30/48/75/125 (15..9 frames): kit reaches 20 only at T30 (Magefist): 18 break, 13 frames. With Stealth later: 25 = 18 break at T18-T24, Stealth + Magefist 45 = 30 break (3 short of 48). FHR 0/7/15/27/48: kit 0; Stealth later 25 = 15 break.
- Sorceress FCR 0/9/20/37/63/105/200: kit 0 (13 frames). Maelstromwrath `ywn` (FCR 30, req 14, ilvl 19) is the alternative weapon column: 20 break (11 frames) but drops the staff (+1 skills, ltng res 75). FHR: Bloodfist 30 (T24); Blinkbats 40 + Bloodfist 30 = 70 (T30).
- Hammerdin FCR targets 75/125 are not a Normal goal; treat 18 as the floor and Stealth as the way to it (gear-sources finding 6).

## 9. Confidence
| item | tag |
|---|---|
| item facts (affixes, req, ilvl, determinism counts) | V (tables this run) |
| plan stat sums | V; start values U |
| quality 5 give works and picks the set item | U (verify 1) |
| Normal drop realism per area (L) | EXP; champion bump U |
| Paladin T18 and T24 kits wear as listed (str/dex): Crushflange 27 str, Heel 30, Steelclash 47, Duskdeep 41 vs plan 53/59 | V |
| Sorceress all items need str 0 or <= 15 at T30 (23) | V |
| resist sums | V arithmetic; poison formula EXP |
| FCR/FHR breakpoints | S, U for 1.14d frames |
Overall: high for the facts and wearability, medium for "median" realism (tiers are a lucky-biased kit, honest label: "fixed Normal kit, setup-equipped").

## 10. Open items that matter before using the tiers
1. MUST (blocks use): run the fork `debug give` q5 and q7 on `lgl`, `buc`, `qui`, `mbt` (set) and on `mbl`/`cap` (candidates ambiguous) ten times each and read the item names: proves q5 works, whether the ilvl or `lvl` filter applies, and whether a named-give verb is needed for rings/amulets/Stay.
2. MUST (cheap): the equip check at runstart (inventory snapshot) of every worn code; Magefist req 23/str 45 and Steelclash str 47 at the tier's stats are V, so a failure means a fork problem.
3. Optional: champion/unique ilvl bump (+2/+3, U): only changes which tier an L item belongs to; no kit above depends on a bump except Magefist (ilvl 31, Act 5 or Act 4 champions) and Nightsmoke (ilvl 27, Act 4).
4. Optional: 1.14d FCR frames (animation tables): only changes the label "13 frames" for Magefist; do not state frame counts as verified until run.
5. Optional: Charsi sockets: not needed (no kit item uses a socket); matters only when Stealth is added later (Larzuk Act 5 socket quest, S; 2-socket white `hla`/`chn` drops, vendor 2-socket stock U).
6. docs/sme gaps (queue research): Countess odds are now in gear-sources section 2 (V simulation) but not in docs/sme; Paladin hammerdin merc aura; poison damage per Andariel sting at Normal.

## 11. Proposed JSON for data/gearTiers (agent/gearsetup2 owns that directory; not edited here)
The same files are committed as `data/research/geartiers-rev3/paladin.json` and `sorceress.json` (copy over `data/gearTiers/<class>.json`). Format is the existing `didle.geartiers/1` (fields slot, code, name, quality; the loader rejects unknown fields). Diff against `agent/gearsetup2` rev 1: every T10-T30 `items` list changes (rev 1 had white bases and `gaps`; rev 3 has deterministic uniques/sets and the explicit gap strings). Slot names are the loader's `BodySlot` keys.

### data/gearTiers/paladin.json (proposed)
```json
{
 "version": "didle.geartiers/1",
 "class": "Paladin",
 "source": "docs/research/fixed-loadouts-rev3-2026-12-04.md (rev 3; items read from the 1.14d tables, determinism by base code checked in that doc)",
 "note": "Rev 3 proposal for data/gearTiers/paladin.json. Only items a give by base code and quality makes deterministically (one enabled unique, or one set item, on that base). Quality 5 = set, 7 = unique; quality 0 = white. Quality 5 is not yet proven in the fork: see the verify list in the doc.",
 "tiers": {
  "T10": {
   "clvl": 10,
   "items": [
    {
     "slot": "rhand",
     "code": "scp",
     "name": "Knell Striker",
     "quality": 7
    },
    {
     "slot": "lhand",
     "code": "buc",
     "name": "Hsarus' Iron Fist",
     "quality": 5
    },
    {
     "slot": "torso",
     "code": "qui",
     "name": "Arctic Furs",
     "quality": 5
    },
    {
     "slot": "head",
     "code": "skp",
     "name": "Skull Cap"
    },
    {
     "slot": "gloves",
     "code": "lgl",
     "name": "The Hand of Broc",
     "quality": 7
    },
    {
     "slot": "feet",
     "code": "lbt",
     "name": "Hotspur",
     "quality": 7
    },
    {
     "slot": "belt",
     "code": "lbl",
     "name": "Lenyms Cord",
     "quality": 7
    }
   ],
   "gaps": [
    "Rings and amulet (Nagelring, Manald Heal, Angelic Halo/Wings, Nokozan Relic, Eye of Etlich): several uniques/sets share the base code, a give by code is not deterministic; wait for a fork verb that gives a named unique/set item (index).",
    "Merc hire (Id 6 Prayer from Act 2) and merc gear: no verb gives or equips merc gear; whites only, later"
   ]
  },
  "T18": {
   "clvl": 18,
   "items": [
    {
     "slot": "rhand",
     "code": "mac",
     "name": "Crushflange",
     "quality": 7
    },
    {
     "slot": "lhand",
     "code": "buc",
     "name": "Hsarus' Iron Fist",
     "quality": 5
    },
    {
     "slot": "torso",
     "code": "qui",
     "name": "Arctic Furs",
     "quality": 5
    },
    {
     "slot": "head",
     "code": "fhl",
     "name": "Full Helm"
    },
    {
     "slot": "gloves",
     "code": "lgl",
     "name": "Death's Hand",
     "quality": 5
    },
    {
     "slot": "feet",
     "code": "mbt",
     "name": "Hsarus' Iron Heel",
     "quality": 5
    },
    {
     "slot": "belt",
     "code": "mbl",
     "name": "Belt(M)"
    }
   ],
   "gaps": [
    "Hsarus' Iron Stay (mbl q5 shares the base with Hwanin's Seal): upgrade for the white Belt(M) once a named give exists",
    "Stealth runeword (Tal+Eth) in a 2-socket body armor: later, no verb makes a runeword",
    "Rings and amulet (Nagelring, Manald Heal, Angelic Halo/Wings, Nokozan Relic, Eye of Etlich): several uniques/sets share the base code, a give by code is not deterministic; wait for a fork verb that gives a named unique/set item (index).",
    "Merc hire (Id 6 Prayer from Act 2) and merc gear: no verb gives or equips merc gear; whites only, later"
   ]
  },
  "T24": {
   "clvl": 24,
   "items": [
    {
     "slot": "rhand",
     "code": "mac",
     "name": "Crushflange",
     "quality": 7
    },
    {
     "slot": "lhand",
     "code": "kit",
     "name": "Steelclash",
     "quality": 7
    },
    {
     "slot": "torso",
     "code": "qui",
     "name": "Arctic Furs",
     "quality": 5
    },
    {
     "slot": "head",
     "code": "fhl",
     "name": "Duskdeep",
     "quality": 7
    },
    {
     "slot": "gloves",
     "code": "lgl",
     "name": "Death's Hand",
     "quality": 5
    },
    {
     "slot": "feet",
     "code": "mbt",
     "name": "Hsarus' Iron Heel",
     "quality": 5
    },
    {
     "slot": "belt",
     "code": "mbl",
     "name": "Belt(M)"
    }
   ],
   "gaps": [
    "Hsarus' Iron Stay: see T18",
    "Stealth runeword (Tal+Eth) in a 2-socket body armor: later, no verb makes a runeword",
    "Rings and amulet (Nagelring, Manald Heal, Angelic Halo/Wings, Nokozan Relic, Eye of Etlich): several uniques/sets share the base code, a give by code is not deterministic; wait for a fork verb that gives a named unique/set item (index).",
    "Merc hire (Id 6 Prayer from Act 2) and merc gear: no verb gives or equips merc gear; whites only, later"
   ]
  },
  "T30": {
   "clvl": 30,
   "items": [
    {
     "slot": "rhand",
     "code": "mac",
     "name": "Crushflange",
     "quality": 7
    },
    {
     "slot": "lhand",
     "code": "kit",
     "name": "Steelclash",
     "quality": 7
    },
    {
     "slot": "torso",
     "code": "qui",
     "name": "Arctic Furs",
     "quality": 5
    },
    {
     "slot": "head",
     "code": "fhl",
     "name": "Duskdeep",
     "quality": 7
    },
    {
     "slot": "gloves",
     "code": "tgl",
     "name": "Magefist",
     "quality": 7
    },
    {
     "slot": "feet",
     "code": "mbt",
     "name": "Hsarus' Iron Heel",
     "quality": 5
    },
    {
     "slot": "belt",
     "code": "mbl",
     "name": "Nightsmoke",
     "quality": 7
    }
   ],
   "gaps": [
    "Stealth runeword (Tal+Eth) in a 2-socket body armor: later, no verb makes a runeword",
    "Rings and amulet (Nagelring, Manald Heal, Angelic Halo/Wings, Nokozan Relic, Eye of Etlich): several uniques/sets share the base code, a give by code is not deterministic; wait for a fork verb that gives a named unique/set item (index).",
    "Merc hire (Id 6 Prayer from Act 2) and merc gear: no verb gives or equips merc gear; whites only, later"
   ]
  }
 }
}
```

### data/gearTiers/sorceress.json (proposed)
```json
{
 "version": "didle.geartiers/1",
 "class": "Sorceress",
 "source": "docs/research/fixed-loadouts-rev3-2026-12-04.md (rev 3; energy plan build-sorceress_normal30_energy)",
 "note": "Rev 3 proposal for data/gearTiers/sorceress.json. Strength is 10 until clvl 30 (23 at 30), so body armor, Skull Cap, Heavy Boots and Belt(M) are empty or white-free by design until T30. Only deterministic-by-base items; quality 7 = unique, 5 = set.",
 "tiers": {
  "T10": {
   "clvl": 10,
   "items": [
    {
     "slot": "rhand",
     "code": "sst",
     "name": "Bane Ash",
     "quality": 7
    },
    {
     "slot": "head",
     "code": "cap",
     "name": "Cap"
    },
    {
     "slot": "gloves",
     "code": "lgl",
     "name": "The Hand of Broc",
     "quality": 7
    },
    {
     "slot": "feet",
     "code": "lbt",
     "name": "Hotspur",
     "quality": 7
    },
    {
     "slot": "belt",
     "code": "lbl",
     "name": "Lenyms Cord",
     "quality": 7
    }
   ],
   "gaps": [
    "Body armor: empty, strength 10 (Quilted needs 12)",
    "Rings and amulet (Nagelring, Manald Heal, Angelic Halo/Wings, Nokozan Relic, Eye of Etlich): several uniques/sets share the base code, a give by code is not deterministic; wait for a fork verb that gives a named unique/set item (index).",
    "Merc hire (Id 6 Prayer from Act 2) and merc gear: no verb gives or equips merc gear; whites only, later"
   ]
  },
  "T18": {
   "clvl": 18,
   "items": [
    {
     "slot": "rhand",
     "code": "sst",
     "name": "Bane Ash",
     "quality": 7
    },
    {
     "slot": "head",
     "code": "cap",
     "name": "Cap"
    },
    {
     "slot": "gloves",
     "code": "lgl",
     "name": "Death's Hand",
     "quality": 5
    },
    {
     "slot": "feet",
     "code": "lbt",
     "name": "Hotspur",
     "quality": 7
    },
    {
     "slot": "belt",
     "code": "lbl",
     "name": "Lenyms Cord",
     "quality": 7
    }
   ],
   "gaps": [
    "Body armor: empty, strength 10",
    "Rings and amulet (Nagelring, Manald Heal, Angelic Halo/Wings, Nokozan Relic, Eye of Etlich): several uniques/sets share the base code, a give by code is not deterministic; wait for a fork verb that gives a named unique/set item (index).",
    "Merc hire (Id 6 Prayer from Act 2) and merc gear: no verb gives or equips merc gear; whites only, later"
   ]
  },
  "T24": {
   "clvl": 24,
   "items": [
    {
     "slot": "rhand",
     "code": "cst",
     "name": "Lazarus Spire",
     "quality": 7
    },
    {
     "slot": "head",
     "code": "cap",
     "name": "Cap"
    },
    {
     "slot": "gloves",
     "code": "vgl",
     "name": "Bloodfist",
     "quality": 7
    },
    {
     "slot": "feet",
     "code": "lbt",
     "name": "Hotspur",
     "quality": 7
    },
    {
     "slot": "belt",
     "code": "lbl",
     "name": "Lenyms Cord",
     "quality": 7
    }
   ],
   "gaps": [
    "Body armor: empty, strength 10",
    "Rings and amulet (Nagelring, Manald Heal, Angelic Halo/Wings, Nokozan Relic, Eye of Etlich): several uniques/sets share the base code, a give by code is not deterministic; wait for a fork verb that gives a named unique/set item (index).",
    "Merc hire (Id 6 Prayer from Act 2) and merc gear: no verb gives or equips merc gear; whites only, later"
   ]
  },
  "T30": {
   "clvl": 30,
   "items": [
    {
     "slot": "rhand",
     "code": "cst",
     "name": "Lazarus Spire",
     "quality": 7
    },
    {
     "slot": "head",
     "code": "skp",
     "name": "Tarnhelm",
     "quality": 7
    },
    {
     "slot": "torso",
     "code": "lea",
     "name": "Blinkbats Form",
     "quality": 7
    },
    {
     "slot": "gloves",
     "code": "vgl",
     "name": "Bloodfist",
     "quality": 7
    },
    {
     "slot": "feet",
     "code": "lbt",
     "name": "Hotspur",
     "quality": 7
    },
    {
     "slot": "belt",
     "code": "lbl",
     "name": "Lenyms Cord",
     "quality": 7
    }
   ],
   "gaps": [
    "Belt(M) 12 slots needs strength 25 (plan has 23): 8-slot Sash kept",
    "Stealth runeword (Tal+Eth) in a 2-socket body armor: later, no verb makes a runeword (Blinkbats Form is worn instead; Stealth needs str 20 and a 2-socket hla)",
    "Rings and amulet (Nagelring, Manald Heal, Angelic Halo/Wings, Nokozan Relic, Eye of Etlich): several uniques/sets share the base code, a give by code is not deterministic; wait for a fork verb that gives a named unique/set item (index).",
    "Merc hire (Id 6 Prayer from Act 2) and merc gear: no verb gives or equips merc gear; whites only, later"
   ]
  }
 }
}
```

