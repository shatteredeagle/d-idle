# Fixed gear tiers for build tests (Normal, Paladin and Sorceress), rev 2

> status: SUPERSEDED for the tier tables by `docs/research/fixed-loadouts-rev3-2026-12-04.md` (rev 3, final); this page keeps the item notes and the bot-side section. Original: research, 2026-12-02 (cards loadouts, loadouts2). Advice only: no code, no game. Consumer: the Proving Ground rows that test "is this build solid for an act" (user decision 2026-12-02). Named "tier" here, not "loadout": `docs/loadout.md` is the SKILL loadout and `docs/gearsets.md` is the Gear Sets feature. Rev 2 (user direction 2026-12-02): per-build needs, ONLY unique and set items with fixed affixes, no runewords, no magic/rare/crafted items, no vendor whites except where a slot has no such item (then "empty").

Tags: V = read this run from the real 1.14d tables in /tmp/d2mpq (`go run ./cmd/mpqcat /tmp/d2mpq data\global\excel\<file>.txt`: uniqueitems, setitems, sets, armor, weapons, skills, levels, monstats, properties, belts). EXP = veteran experience, not looked up. U = unverified. Stat totals per tier are summed from `internal/plandata/build-paladin-normal30-v2.json` and `build-sorceress_normal30.json` (V; start values Paladin 25/20/25/15, Sorceress 10/25/10/35 are U). The Sorceress energy variant has the same skills and only moves points from vitality to energy; it also keeps str 10 until clvl 25+ (V), so every conclusion here holds for both.

## How "obtainable in Normal by clvl N" is judged
- No Normal quest or vendor gives a unique or set item (EXP); they are random drops (gambling is a rounding error, EXP). So "obtainable" = the item can drop in an area the hero can be in at that clvl, not "will drop".
- A drop needs item level (ilvl) >= max(unique/set `lvl`, base item `level`) (V columns `lvl`, armor/weapons `level`; the rule itself EXP). ilvl = monster level, or area level for chests; champions and unique packs add up to about +3 (EXP).
- Normal area levels (V Levels.txt): Act 1 1..12 (Catacombs 4 = 12), Act 2 12..18, Act 3 21..25, Act 4 26..28, Act 5 24..43 (Ice Caves 29, Temple 32..36). Bosses (V monstats, Normal): Andariel 12, Duriel 22, Mephisto 26, Diablo 40.
- Band used: T10 ilvl <= ~10 (Act 1), T18 <= ~18 (Act 1 to Act 2 end), T24 <= ~25 (Act 3), T30 <= ~31 (Act 4, early Act 5). Each item below shows its minimum ilvl; "T" column of the sheets is the first tier it can come from.
- Req clvl, Str, Dex are what the character must have to wear it (V). Sets: "2pc/3pc" are the partial bonuses, "full" the complete one (V sets.txt).
- Boss mapping (EXP): Andariel attempt at clvl ~18-20 uses T18, Duriel T24, Mephisto and Diablo T30; the tier is the highest threshold reached when the attempt starts.
- Roll policy: every item picked has min = max on its important affixes (V); where a range exists (ac%, ED) the setup takes the table midpoint (U) and says "roll not fixed".

## Paladin (hammerdin-leaning, plan v2): what the build needs
Stats (str/dex/vit/ene): clvl 10 = 42/21/52/15, 18 = 53/21/81/15, 24 = 59/31/95/15, 30 = 65/43/107/15 (V sums). Skills: Zeal 4 by 18, Blessed Hammer 1 (18), 7 (24), 13 (30), Concentration and Blessed Aim 1 at 24 (V).
- Wearable: str 59-65 at T24/T30 opens Large/Kite shields, Full Helm, Ring Mail, Light Gauntlets (45), Belt(M) (25). Dex stays 21 until clvl ~20, so weapons with dex 25 (Angelic Sickle) wait for T24 (V).
- +Paladin skills: each +1 is +1 Blessed Hammer and +1 Concentration (EXP). Fixed sources: Steelclash (+1, ilvl 23), Rusthandle (+1, ilvl 23), Milabrega's Rod (+1), full Milabrega set +2 (V).
- Mana (BH is cheap but Zeal and auras are not; energy stays 15): set bonuses and uniques that add mana are the lever: Angelic 3pc +50 mana, Hand of Broc +20 and 3% steal, Lenyms, Nightsmoke (V).
- FCR: Paladin breakpoints 9/18/30/48/75/125 (V docs/sme/mechanics-breakpoints.md). In Normal the only fixed FCR is Magefist 20 (ilvl 31, so T30 at best): 13 frames, no breakpoint beyond 18 reachable. Hammerdin FCR targets 75/125 are an endgame problem, not a Normal one (EXP). Do not chase FCR in Normal tiers.
- Resists: no Normal penalty (V docs/sme/builds-gear.md); a clvl 30 human has +15..35 per element (EXP). The fixed items below give more than that, which is fine for a "solid" claim; poison is the one to watch at Andariel.
- Life and potions: Hsarus' Iron Stay is the only fixed 12-slot belt (str 25, +20 life); Nightsmoke at T30. Belt capacity 12 means 3 per column.
- Merc: unchanged from rev 1 (hire Act 2 Combat/Prayer Id 6, V hireling). No fixed-affix merc item is part of a tier: merc stays on white vendor gear (no named item verb exists anyway, see gaps).

### Paladin tiers (item, code, req clvl/str/dex, min ilvl)
| slot | T10 | T18 | T24 | T30 |
|---|---|---|---|---|
| weapon | Knell Striker `scp` (5/25/-, 7) | Crushflange `mac` (9/27/-, 12) | Angelic Sickle `sbr` (12/25/25, 17) | same |
| shield | Hsarus' Iron Fist `buc` (3/12/-, 4) | same | Steelclash `kit` (17/47/-, 23) | same |
| helm | Infernal Cranium `cap` (5/0, 7) | same | Duskdeep `fhl` (17/41, 23) | same |
| body | Arctic Furs `qui` (2/12, 3) | Angelic Mantle `rng` (12/36, 17) | same | same |
| gloves | The Hand of Broc `lgl` (5/0, 7) | same | same | Magefist `tgl` (23/45, 31) |
| boots | Hotspur `lbt` (5/0, 7) | Hsarus' Iron Heel `mbt` (3/30, 12) | same | same |
| belt | Lenyms Cord `lbl` Sash, 8 slots (7/0, 10) | Hsarus' Iron Stay `mbl`, 12 slots (3/25, 12) | same | Nightsmoke `mbl` (20/25, 27) |
| amulet | none | Angelic Wings `amu` (12, 17) | same | same |
| ring 1 | Nagelring `rin` (7, 10) | Angelic Halo `rin` (12, 17) | same | same |
| ring 2 | none | Nagelring | Manald Heal `rin` (15, 20) | same |
| FCR / all res / fire / cold / ltng / pois (sum of the above, V) | 0 / 25 / 75cap / 25 / 25 / 55 | 0 / 10 / 75cap / 30 / 35 / 20 | 0 / 55 / 75cap / 75cap / 55 / 65 | 20 / 65 / 75cap / 65 / 65 / 65 |

Obtainable: T10 whole column is Act 1 (ilvl <= 10). T18: Hsarus boots and belt need ilvl 12 (Catacombs, Andariel, Act 2); Angelic needs ilvl 17 (Act 2 Desert 4-5, Lair; `V` ilvl, EXP area). T24: Steelclash, Duskdeep, Sickle need ilvl 23 (Act 3 Kurast 3-4, Travincal, Durance), Manald ilvl 20. T30: Nightsmoke ilvl 27 (Act 4), Magefist ilvl 31 (Act 4 with a +3 pack, or Act 5): treat Magefist as "T30, may need Act 5"; without it FCR stays 0.
Set bonuses in effect (V sets.txt): T18 Hsarus 3/3 (with Iron Fist) = thorns 5, +5 max damage, cannot be frozen, +25 lightning res; Angelic 3/4 = +10 dex (2pc), +50 mana (3pc). T24 Angelic 4/4 = all res 25, half freeze duration, +40% magic find, +8% mana recovery; Hsarus drops to 2/3 (thorns 5) when Steelclash replaces Iron Fist.
Alternatives a player picks instead (V, not in the tiers): Rusthandle `gsc` (17/37, ilvl 23: +1 Paladin, thorns +3, lifesteal 8) or Bloodrise `mst` (15/36, ilvl 20: +3 Sacrifice, 120% ED) as weapon; Isenhart's Horns+Case (8/41 and 8/30, ilvl 15 and 18: 2pc +10 str); Stormguild `lrg` (13/34, ilvl 18: +25 lightning res, 30 block); Civerb's Ward/Cudgel (ilvl 13/15); Cleglaw's Pincers (ilvl 12); Milabrega's Rod+Orb (ilvl 23); Sigon's Visor (needs str 63, ilvl 23, +30 mana: wearable only at T30 str 65).

## Sorceress (sorceress_normal30; the energy variant differs only in energy/vit): what the build needs
Stats (str/dex/vit/ene), default plan: clvl 10 = 10/25/55/35, 18 = 10/25/95/35, 24 = 10/25/125/35, 30 = 23/25/142/35; energy variant clvl 30 = 23/25/118/59 (V sums). Skills: Charged Bolt 8/14/16/16, Teleport 1 from 18, Blizzard 1 at 24 and 7 at 30, Glacial Spike 3 at 30, Frozen Armor, Static Field, Frost Nova 1 each (V).
- STRENGTH IS THE CONSTRAINT. She stays at str 10 through clvl 24 and has 23 at 30 (V). Gear she can wear: str 0 items (cap, Gloves(L), Heavy Gloves, Leather Boots, Sash, Light Belt, staves, wands, all jewelry). NOT wearable: any body armor at T10-T24 (Quilted needs 12, Leather 15, Hard Leather 20: V armor.txt), Skull Cap 15 (so Tarnhelm), Heavy Boots 18, Belt(M) 25. 8-slot belts (Sash, Light Belt) are what she has; 12 slots is not reachable by points in the plan.
- Fixed-affix strength sources (V): Gravenspine `bwn` Bone Wand (req clvl 20, no str req, +10 str, +10 dex, cold dmg, +2 Necromancer skills, +25..50 mana; ilvl 27, Act 4): at T30 her 23 becomes 33 and Belt(M), Hard Leather, Heavy Boots open, but she must give up the staff (Lazarus Spire). The Mahim-Oak Curio amulet (+10 str/dex/vit/energy, req clvl 25, ilvl 34: Act 5 only, rarity 10) is the same idea without losing the weapon but is a late, unlikely drop. Hsarus' Iron Fist (+10 str) needs str 12 and a free hand (no staff). Arctic Furs 2pc +5 str needs str 12 for the Furs. Verdict: no fixed-affix route gives a 12-slot belt before T30; the tiers keep 8 slots and say so. A human would put 2 points into strength at clvl 3-6 for Arctic Furs/Greyform, accept that, and buy mana pots; changing the plan is a build decision for the user, not this doc (U whether it pays).
- FCR: Sorceress 9/20/37/63/105/200 (V mechanics-breakpoints.md; Charged Bolt and Blizzard are in the general row). The only fixed FCR she can wear in Normal is Maelstromwrath `ywn` (req 14, no str, FCR 30, ilvl 19, one-hand wand): 13 -> 11 frames, but it replaces the staff. Magefist needs str 45, Arcanna's full set needs Light Plate (str 41): both out of reach. So tiers carry FCR 0; Maelstromwrath is the alternative weapon column.
- Resists: Normal has none to cap; Duriel (cold) at T24 and Andariel (poison) at T18 are the real checks (EXP). Cold res: Arctic Binding 40. Lightning: Lazarus Spire 75. Poison: Death's Hand 50.
- Mana and life: energy plan needs mana per hit; fixed sources are Lenyms (+15, +30% recovery), Civerb's Icon (+40% recovery), Lazarus Spire (+15 energy, +43% recovery), Manald Heal, Angelic Halo +20 life, Bloodfist +40 life (V).
- Hit recovery: Bloodfist 30% and Blinkbats Form 40% FHR; Sorceress FHR breakpoints 5/9/14/20/30/42/60/86 (V breakpoints-per-class.md, effective value formula in mechanics-breakpoints.md): 70% is about 44 effective, past the 42 break (U arithmetic).
- Merc: Act 2 Combat/Prayer (Id 6) or Act 3 Iron Wolf cold (Id 16), V hireling; white gear (no fixed merc item).

### Sorceress tiers
| slot | T10 | T18 | T24 | T30 |
|---|---|---|---|---|
| weapon | Bane Ash `sst` (5/-, 7) | same | Lazarus Spire `cst` (18/-, 24) | same |
| helm | Infernal Cranium `cap` (5, 7) | same | same | Tarnhelm `skp` (15/15, 20) |
| body | none (str gap) | none | none | Blinkbats Form `lea` (12/15, 16) |
| gloves | The Hand of Broc `lgl` (5, 7) | Death's Hand `lgl` (6, 8) | Bloodfist `vgl` (9, 12) | same |
| boots | Hotspur `lbt` (5, 7) | same | same | same |
| belt | Lenyms Cord `lbl` Sash, 8 (7, 10) | same | Arctic Binding `vbl` Light Belt, 8 (2, 7) | same |
| amulet | none | Civerb's Icon `amu` (9, 13) | The Eye of Etlich `amu` (15, 20) | same |
| ring 1 | Nagelring `rin` (7, 10) | Angelic Halo `rin` (12, 17) | same | same |
| ring 2 | none | Nagelring | Manald Heal `rin` (15, 20) | same |
| shield | none (staff) | none | none | none |
| FCR / all res / fire / cold / ltng / pois (V sums) | 0 / 15 / 75cap / 15 / 15 / 25 | 0 / 15 / 75cap / 15 / 15 / 65 | 0 / 10 / 55 / 50 / 75cap / 10 | 0 / 0 / 45 / 40 / 75 / 0 |

Notes: Bane Ash is Short Staff with +5 Fire Bolt, +2 Warmth, fire res 50, +30 mana (V skills 36/37): the skill levels are mostly wasted on a cold plan, fire res and mana are the point. T30 swaps Cranium (all res 10) for Tarnhelm (+1 all skills): a conscious trade, flip it back for a poison/cold boss (T30 poison res is 0). T30 body needs str 15 which the plan has only from clvl ~26 (V): until then empty. Obtainable: T10 all Act 1 (Lenyms needs ilvl 10, Jail/Andariel edge); T18 Bloodfist/Halo/Icon ilvl 12-17 (Act 2); T24 Lazarus ilvl 24 (Act 3 Kurast 4, Travincal), Eye and Manald ilvl 20; T30 Tarnhelm ilvl 20, Blinkbats ilvl 16 (both T24-droppable, only wearable at T30). Alternates (not in tiers): Maelstromwrath (FCR 30), Gravenspine (str route above), Death's Guard `lbl` (cannot be frozen), Snakecord `vbl` (poison res 25), Arcanna's Deathwand `wst` (ilvl 24, +1 Sorceress, needs only str 0) with Arcanna's Sign amulet and Head (str 15): a 3-piece without the Flesh (str 41, out of reach) so no full-set FCR.

## Applying a tier to a Proving Ground row (honest label)
Findings in the repo (V, read this run):
- `internal/scenario/setup.go`: `pre.items`/`pre.pack` become `debug give <code> pack [q<n>]`, `pre.belt` gives potions, `pre.merc` hires. Every one of them tags the setup CHEATED (`given-item`, `merc`, `stat-write`; the `cheated` line near the end of `BuildSetup`). `SetupTag` then writes ledger `setup: CHEATED`, and the release view and gates ignore CHEATED runs (`pgpage.go` ReleaseView). So today a gear-carrying row can never give the verdict the user wants.
- `debug equip <code> <slot>` exists (docs/cheats.md) but wears NORMAL quality only and `setup.go` has no `pre.equip`. A unique, Stealth or a magic ring cannot be worn by any current verb, and `gear.decisions=player` means the bot never equips for itself. No verb gives or equips merc gear (`debug merc hire|kill|revive|hurt|level|heal` only). Both are fork gaps (U, private fork).
- `herosave.go`: a created or edited save is CHEATED provenance and "keeps a CHEATED hero out of the chain".

Proposal:
1. Data: `data/gearTiers/<class>.json` per tier: list of {slot, code, quality, name, roll policy, source}, resists and belt plan. A new `pre.gear_tier: "<class>/T24"` makes `BuildSetup` emit the verbs from the table and REFUSE any item not in the table (so setup cannot smuggle a best-in-slot item). Class and tier are data; no class check in Go (AGENTS.md build flexibility).
2. Label: add a fifth ledger setup tag SETUP-EQUIPPED, between EARNED and SETUP. Meaning: gear from the tier table written before `runstart`, ledgered with reasons; levels, skills, stats, quests, gold and the boss kill are earned in the run; writes after start 0. The tag record carries `gear_tier=<class>/T24`. The honest sentence for a result is "kills Andariel at clvl N wearing the fixed T18 Normal kit (setup-equipped)", never "uncheated" and never "earned gear". A run that also sets level, points or position stays SETUP or CHEATED by the existing rules. This needs the coordinator's decision (ledger and ADR-level, not an agent edit).
3. Tier-up without a post-start write: staged runs. A stage ends when the hero reaches the threshold clvl (a stop condition on level, in town, saved). The harness then, with the bot stopped, applies the next tier through lab verbs on the saved hero (`debug unequip`, `clearinv`, give, equip), each ledgered SETUP before the next `d2cheat runstart`. The new run resumes the save (`pre.from_save` style). Gear never changes inside a run, so `writes after start: 0` holds. A boss attempt is a stage of its own.
4. Chain caveat: a save that went through a gear verb carries given items and must be tagged SETUP-EQUIPPED provenance, not EARNED; the earned chain (`tools/provingground/earned/milestones.json`) must not accept it. Either add a provenance class `setup-equipped` to `herosave.go`, or restart each stage from an EARNED-level save of the same hero and re-apply the whole tier (simpler, costs levelling time).
5. Wearing: until a fork verb wears non-white items, the harness wears them pre-start through real input on the inventory desk (setup input, not a bot decision), or the tier uses white bases plus uniques that auto-equip by `debug give ... pack` + the inventory desk. Say which in the card.

Verification live: ledger `d2cheat ledger --since-run <run>` prints `writes after start: 0`; a read of the worn slots at runstart (inventory snapshot) matches the table; log lines for the tier id and the item codes; mercenary gear read from the merc panel (U, no verb to set it).

## Fork equip gaps that block these tiers (V docs/cheats.md lines 69-75, repo `internal/scenario/setup.go`; fork behaviour U)
1. No named unique/set. `debug give <code> q7` makes "a unique by item level", not a chosen one; q5 is not listed. A base like `cap` has War Bonnet (unique), Infernal Cranium and McAuley's Paragon (sets) and `rin` has four uniques: the verb cannot pick. Needed: a token for the unique/set row index (`u<n>` / `s<n>`) or the name, with the roll policy (min/mid/max).
2. `debug equip <code> <slot>` wears a NORMAL item only: no way to equip a given q5/q7 item, or an item already in the pack. Needed: equip-from-pack by slot and item id, or `equip <code> <slot> q<n> u<n>`.
3. No set-state verification: nothing reads "N of M set pieces worn". Read it from the character panel or the item stat reads (U); a setup check should compare the worn codes and one stat (e.g. Angelic 3pc mana +50).
4. Jewelry slots: `equip` is documented for body slots and belt (8); ring 1/ring 2/amulet slot numbers are not listed (U).
5. Merc: no verb gives or equips merc gear (`debug merc` has hire/kill/revive/hurt/level/heal only). All merc items stay vendor white; no tier names a merc item.
6. No runeword gap any more: rev 2 uses none (rev 1 needed Stealth/Insight; dropped).
7. Item level of a given unique: the `l<ilvl>` token exists on pack/belt give but not on the ground form; the tier should state ilvl only for documentation, the setup bypasses drop rules.
8. Provenance/label rules in the section below are unchanged: setup-equipped, never "earned".

## Gaps in docs/sme (queue research)
- Median Normal clvl 30 resists for Paladin and Sorceress, and poison needs at Andariel (EXP only).
- Paladin hammerdin FCR breakpoints (`class-paladin.md` lists U).
- Merc hire/aura choice for hammerdin (Prayer vs Defiance vs Blessed Aim) with numbers: U here.
- Rune availability by Normal act (Countess drop odds): not in repo.
