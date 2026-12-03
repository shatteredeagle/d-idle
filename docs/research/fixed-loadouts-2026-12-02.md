# Fixed gear tiers for build tests (Normal, Paladin and Sorceress)

> status: research, 2026-12-02 (card loadouts). Advice only: no code, no game. Consumer: the Proving Ground rows that test "is this build solid for an act" (user decision 2026-12-02). Named "tier" here, not "loadout": `docs/loadout.md` is the SKILL loadout and `docs/gearsets.md` is the Gear Sets feature.

Tags: V = read this run from the real 1.14d tables (`go run ./cmd/mpqcat /tmp/d2mpq data\global\excel\<file>.txt`: armor, weapons, uniqueitems, setitems, runes, hireling, belts). EXP = veteran experience, not looked up. U = unverified guess. Stat points per tier come from `internal/plandata/build-paladin-normal30-v2.json` and `build-sorceress_normal30_energy.json` (V, summed rows plus the class start values: Paladin 25/20/25/15, Sorceress 10/25/10/35, U for the start values).

## Principles
- Gear is the controlled variable, so a tier is a fixed list of base codes plus at most a few NAMED finds a median player has by then (one lucky find per tier, not a set of best-in-slot). Everything else is a vendor white base (Charsi, Fara, Akara, Hratli stock; EXP).
- Rolled ranges are not controlled: a unique's min-max roll, a rune word's range, a magic ring. Declare the roll policy per item (here: "median of the table range", U) and the setup must produce it or the label says "roll not fixed".
- Strength gates the Sorceress hard: her plan reaches str 13 (total 23) only at clvl 30, so Belt(M) (str 25, 12 slots) is out of reach at every tier and she keeps an 8-slot Sash or Light Belt (V belts.txt: sash 8, light belt 8, belt 12, heavy belt 12, girdle 16; V armor.txt str). A human puts 2 more points in strength or lives with 8 slots: say so in the card (build gap, not a loadout choice).
- Normal has no resist penalty (V P1 per docs/sme/builds-gear.md); a clvl 30 human has roughly +15 to +35 per element, poison often 0 (EXP).

## Boss mapping (EXP)
Andariel is attempted around clvl 20-24: tier 18 (a deliberately stricter claim). Duriel clvl 24-27: tier 24. Mephisto clvl 30+: tier 30. Diablo: tier 30. The rule "the tier is the highest threshold reached when the boss attempt starts" avoids arguing each case.

## Paladin (hammerdin-leaning, plan v2)
Stats from the plan (str/dex/vit): clvl 10 = 42/21/52, 18 = 53/21/81, 24 = 59/31/95, 30 = 65/43/107 (V, sums). Skills: Might 7, Holy Fire 2 by 18; Zeal 4, Charge 1, Blessed Hammer 1 at 18, 7 at 24, 13 at 30; Concentration and Blessed Aim 1 (V).

| slot | T10 | T18 | T24 | T30 |
|---|---|---|---|---|
| weapon | `scp` Scepter 6-11, str 25 | `gsc` Grand Scepter 8-18, str 37 | `wsp` War Scepter 10-17, str 55 | same as T24 (a hammer needs no weapon damage; EXP, U) |
| shield | `pa2` Rondache, str 26, lvl req 6 | `kit` Steelclash (unique, req 17, str 47, all res 15, block 25) | same | same |
| body | `hla` Hard Leather, str 20 | `chn` Chain Mail, str 48 | `chn` with Stealth (Tal+Eth, 2 sockets: FCR 25, FRW 25, FHR 25) | same |
| helm | `skp` Skull Cap | `fhl` Full Helm, str 41 | `fhl` | Duskdeep (`fhl` unique, req 17, all res 15) |
| gloves | `vgl` Heavy Gloves | `mgl` Bracers(M), str 25 | same | same |
| boots | `vbt` Heavy Boots, str 18 | `mbt` Chain Boots, str 30 | same | same |
| belt | `vbl` Light Belt, 8 slots | `mbl` Belt(M), str 25, 12 slots (Fara) | `tbl` Heavy Belt, str 45, 12 slots | same |
| jewelry | none | none | Manald Heal ring (`rin`, req 15) | + Nokozan Relic amulet (`amu`, fire 50, req 10) |
| resist (all four, from items) | 0 | 15 all (Steelclash res-all 15, V) | 15 | 30 all, fire 80 capped at 75 |

Notes: Steelclash is the only unique on base `kit` below req 30, so a quality-7 give of `kit` is deterministic (V uniqueitems filter; Milabrega's Orb is a set item on the same base, quality 5). `pa3` Heraldic Shield (str 40, req 12) is the fallback white. Stealth is the one runeword a median Normal player has by clvl 24 (Countess runes, a 2-socket base; EXP, V rune order r07 r05 in runes.txt). FCR: Paladin Hammerdin FCR breakpoints are U in our docs (docs/sme/class-paladin.md); 25 is a plausible first break. Potions: three healing columns plus one mana (`resource.PlanFor`, docs/belt-plan.md), tier by the town band; belt slots as in the table. Merc: T10 Rogue cold (hireling Id 1, V), T18+ Desert Mercenary Combat/Prayer (Id 6, V; Defiance is Id 7, Blessed Aim Id 8, hire level 9, 350 gold). Merc gear (U, all vendor whites): T10 Short Bow, cap, Leather; T18 spear or trident, Full Helm, Chain Mail; T24 Voulge (`vou`, 2-hand polearm), same armor; T30 Insight (Ral Tir Tal Sol, polearm: Meditation 12-17, V runes.txt) only if the runes exist, else T24 kit.

## Sorceress (energy plan, Charged Bolt then Blizzard)
Stats (str/dex/vit/ene): clvl 10 = 10/25/43/47, 18 = 10/25/71/59, 24 = 10/25/101/59, 30 = 23/25/118/59 (V, sums + U start). Skills: Charged Bolt 8 (10), 14 (18), 16 (24 and 30), Teleport 1 at 18, Blizzard 1 (24), 7 (30), Glacial Spike 3 (30) (V).

| slot | T10 | T18 | T24 | T30 |
|---|---|---|---|---|
| weapon | `sst` Short Staff (start) | `cst` Gnarled Staff (white) | `bst` Battle Staff | `wst` War Staff (white; no str gate, V) |
| shield | none (2-hand staff) | none | none | none |
| body | `lea` Leather Armor, str 15 (cannot wear more than str 23: `hla` str 20 is the cap) | `hla` Hard Leather, str 20 | `hla` with Stealth (2 sockets: FCR 25, V) | same |
| helm | `cap` | `skp` Tarnhelm (unique, req 15, +1 all skills, V) | same | same |
| gloves | `lgl` Gloves(L) | same | `vgl` Heavy Gloves (str 0) | same |
| boots | `lbt` Leather Boots | same | same | `vbt` Heavy Boots, str 18 (only at str 23) |
| belt | `lbl` Sash, 8 slots | `vbl` Light Belt, 8 | same | same (Belt(M) needs str 25: gap) |
| jewelry | none | Eye of Etlich amulet (`amu`, req 15, +1 all skills, V) | + Manald Heal ring (`rin`) | same |
| resist | 0 | 0 | 0 | 0 to 10 (flag: a human takes a resist ring or Lenymo Cord; none fixed here, U) |

Notes: FCR 25 from Stealth sits on the 20 break (Sorceress breaks 9/20/37/63/105/200, EXP; docs/sme/mechanics-breakpoints.md is the owner). Tarnhelm and Eye are one named find per tier (the "lucky" rule); drop them for a poor-luck control arm. Mana: the plan is mana-heavy; potions two mana columns to clvl 30 (docs/belt-plan.md), 8 slots means 2 per column: it is the real limit of this tier, report it. Merc: Act 2 Desert Combat Prayer (Id 6) or, from Act 3, Iron Wolf cold (Id 16: Glacial Spike, Frozen Armor, hire level 15, V). Merc gear as the Paladin's.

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

## Gaps in docs/sme (queue research)
- Median Normal clvl 30 resists for Paladin and Sorceress, and poison needs at Andariel (EXP only).
- Paladin hammerdin FCR breakpoints (`class-paladin.md` lists U).
- Merc hire/aura choice for hammerdin (Prayer vs Defiance vs Blessed Aim) with numbers: U here.
- Rune availability by Normal act (Countess drop odds): not in repo.
