# Sorceress stat points: what players do vs what the bot does (2026-12-03)

> status: research, decides nothing, applies nothing. Author: Claude (Sonnet 5.5), internal agent run, card `sorcstats`. Docs only, no Go, no game. Tags: V = read this run from a page or repo file (URL or path given), S = snippet or secondary, U = unverified or from memory. Target classic 1.14d; the Maxroll and Icy Veins pages are D2R guides (stat rules are the same game rules; D2R-only items flagged).

## 1. What our bot does (V, repo files read this run)

- Default Sorceress table `sorceress_normal30` (`internal/plandata/build-sorceress_normal30.json`, selected by `leveler.SelectBuild`): a Charged Bolt main attack to clvl 20 (cold line: Frost Nova 6, Static Field 7, Telekinesis 11, Frozen Armor 12, Teleport 18, Ice Bolt 21, Ice Blast 22, Glacial Spike 23, Blizzard from 24). Combat profile sorceress/cold.
- Stat plan of the default, 5 points per level (V, summed rows): Vitality 5 per level at clvl 2-4; clvl 5-16 split 3 Vitality + 2 Energy; clvl 17-24 all Vitality; clvl 25-30 Strength 5, 3, 0, 0, 0, 5 (13 Strength) with the rest Vitality. Totals to clvl 30: Strength 13, Dexterity 0, Vitality 108, Energy 24. Strength is therefore 10 until clvl 25 and 15 at 26+ (the first Strength point is bought at clvl 25).
- Other tables: `_vit` (Vitality-first, 0 Energy, 13 Strength at the end), `_str` (default with 5 points moved from Vitality to Strength at clvl 11-13, Str 15 at 13), `_atk` (Fire Ball; all Vitality, 0 Strength), `sorceress_fire_normal30`, `sorceress_blizzard_endgame90`.
- The Strength trial (`docs/probes/sorceress-strength-2026-12-03.md`, V): pace within seed noise of Energy (final clvl 20/17/20 vs 18-20), about 10 less max life, and the bot never equips body armour (it only prints "gear advice"; it also sells found Leather Armor). So that trial measured nothing about armour.
- The Energy default came from `docs/research/sorceress-stall-diagnosis-2026-12-02.md` (per the table note, V as quoted from the plan: Energy reached clvl 16/17 38-41% earlier on 3 seeds at about 37 less max life). That is a bot-specific result (mana-starved Charged Bolt spam), not player advice.

## 2. What players do

Base facts (V): Sorceress starts Str 10, Dex 25, Vit 10, Ene 35; 2 life per Vitality, 2 mana per Energy, +1 life and +2 mana per level (https://classic.battle.net/diablo2exp/classes/sorceress.shtml, https://www.theamazonbasin.com/wiki/index.php?title=Sorceress). Base armour requirements, repo `armor.txt` read earlier: Quilted 12, Leather 15, Hard Leather 20 (V, `docs/research/gear-sources-2026-12-03.md`).

| Question | Answer | Tag / source |
|---|---|---|
| Energy | "Don't allocate any Stat Points into Energy." Mana from gear, buffs, charms, potions. Same in the Lightning guide; warns against Energy-heavy Energy Shield builds. | V https://maxroll.gg/d2/guides/blizzard-fireball-sorceress , https://maxroll.gg/d2/guides/lightning-sorceress |
| Strength | Just enough to wear all gear. | V same two pages |
| Dexterity | Just enough for gear; block only when a shield is part of the build (Hardcore variants: enough for 50% block with Stormshield; Ubers variant of Lightning: up to the 75% cap). Normal softcore builds: gear only. | V same two pages |
| Vitality | Everything else. | V same two pages |
| Official Blizzard LoD advice | "needs Strength for armor, Vitality for life, Energy to keep casting" (all three, no ratio). | S https://classic.battle.net/diablo2exp/classes/sorceressstrat.shtml (via search snippet) |
| Classic hardcore, Energy exception | Hardcore untwinked players put Energy in (about 1:1 to 1:2 VIT:ENE) for Energy Shield builds. | S, from our own `docs/research/sorc-guides-2026-11-30.md` (source PD1), not re-fetched |

Per-level leveling table (Maxroll Sorceress Leveling, a D2R page, V https://maxroll.gg/d2/guides/sorceress-leveling):

| clvl | all 5 points per level into |
|---|---|
| 2-10 | Vitality |
| 11-13 | Strength |
| 14-16 | Vitality |
| 17-21 | 22 Strength, 3 Vitality (total) |
| 22-26 | Vitality |

That makes Strength 10 -> 25 at clvl 13 and 47 at clvl 21 (arithmetic from the table, V). Icy Veins (per `docs/research/sorc-guides-2026-11-30.md`, S, page returns 403 to fetch now) gives Vitality 2-8, Strength 9-11, Vitality 12-19, Strength 20-21: same shape, 25 Strength by clvl 11 and about 35 by 21. Energy: nothing in both. The Maxroll guide pairs the stat plan with Charsi 2-socket bases for Stealth and a shop Belt from Farah (V same page), which need Strength 20 (Stealth base) and 25 (Belt(M)); the Strength is the reason the bracket exists.

Gearing a Sorceress early (V Maxroll leveling page above): Charsi 2-socket helm and body armour (Ral/Tir, Lore, Stealth), Short Staff with +2/+3 Charged Bolt from Akara, Gemmed Cap, Belt from Farah in Act 2; Stealth is the standard body armour answer by clvl 17 in Normal. In Normal there is no Rhyme/Spirit/Treachery before Hell-ish loot in practice (Rhyme shield around clvl 29 is the top tip in one thread, S from `docs/research/gear-sources-2026-12-03.md`; Spirit and Treachery need ladder-era runes and levels the stock Normal path does not have: U). Reddit search through Arctic Shift timed out this run (two tries), so no thread was read; the thread claims above come from the repo research docs and are S.

Typical Normal Act 1 to Andariel (clvl 15-25) state a vet would show (S/U, derived from the Maxroll table, not a quoted build): Str about 25 (13) to 47 (21), Dex 25, Vit about 75-110 points, Energy 10 (base 35), life roughly 250-330 before gear. The point to take is that Strength is nonzero from clvl 11 and Energy is base.

## 3. Verdict on the bot

- A clvl 21 Sorceress with Str 10 and 24 Energy points is not what any guide recommends (V both Maxroll pages: 0 Energy, Strength to wear gear). A vet would say: no armour at all (Quilted needs 12), no Stealth (20), no Belt(M) (25), no Skull Cap (15), Heavy Boots (18): the hero wastes 5 equipment slots, and the 24 Energy points cost about 48 life in exchange for 48 mana (S, 2 per point). The bot's plan is wrong against the community standard on both counts.
- Mitigating (V repo): the bot only equips what the fixed-loadout step buys, and the loot filter sells found Leather Armor, so the Strength gap is currently free; and the Energy choice has a measured payoff on the bot's mana-starved Charged Bolt loop (section 1). The measured payoff is U as a general claim: the stall diagnosis compared against the old Vitality-first table, not against a Strength table plus Frozen Armor plus mana potions like Maxroll's.
- "How wrong": Strength 10 until clvl 25 (bot) vs 25 at 13 and 47 at 21 (Maxroll): 15 to 37 points behind. Energy 24 (bot) vs 0 (Maxroll). Neither gap hurts the bot until an equip step exists; once body armour, belt and Stealth bases are equipped, the gap is 20 to 30 armour points of defence and 4 potion slots (V, `docs/research/fixed-loadouts-rev3-2026-12-04.md` section 7: belt 8 -> 12 slots at Str 25).

## 4. Smallest correct change (data only, build-flexibility rules respected)

All three options are rows in a table (`internal/plandata/build-<name>.json`), no Go:

1. A (smallest, matches the earlier loadout rev-3 recommendation): the existing `_str` table already does it: Str 12 at clvl 11, 15 at 13 (5 points from Vitality). A second variant with 2 Strength points at clvl 2 (Str 12: Quilted Armor and the Arctic Furs base, unique base is also Quilted, S rev3 doc line "moving 2 plan points to strength at clvl 3-6") costs about 4 max life and works from clvl 3.
2. B (community plan): Maxroll's brackets (Strength 11-13, 17-21) as a table: Str 25 at 13, 47 at 21. This is what a Stealth/Belt(M)/Skull Cap loadout needs. Costs about 30 Vitality points by clvl 21 (about 60 life) vs the default and needs 0 Energy.
3. C: drop Energy (the `_vit` table is the existing 0-Energy base) and combine with A or B.

Effect on the held-out Sorceress check (U, no run done): "2 Strength points at setup" gives Str 12 only, enough for Quilted, no belt or Stealth; a real stat plan with Strength at clvl N gives the armour from clvl N, but only if the bot's equip step puts the armour on. Per the trial, with no equip step either change is a no-op on pace and costs 4 to 10 life. So the held-out result will not move until the equip step lands; the Strength rows are the prerequisite, not the fix.

## 5. Recommendation

1. Do not change the default stat rows until the equip step (rev 3) actually wears body armour: the Strength trial shows only a life cost without it.
2. Then switch the default to option A with a second step: 2 Strength at clvl 2-3 (Quilted), plus Maxroll's clvl 11-13 bracket if the loadout wants Stealth/Belt(M) (Str 25), keeping Dexterity 0 and Blizzard-style Vitality for the rest.
3. Energy: the bot's 24 Energy points are out of line with every guide read (0 Energy). Retest the Energy default against `_vit` + Strength with mana potions in the same loadout; until that retest the Energy rows are a bot workaround, labelled so in the plan note (suggestion only, the note is in a data file this card does not own).
4. Dexterity stays 0: no shield block for the bot (Sorceress block base 20, block formula needs Dex above 15 and a shield, U not re-derived here).

## 6. Sources

- Maxroll Sorceress Leveling (V): https://maxroll.gg/d2/guides/sorceress-leveling
- Maxroll Blizzard/Fireball Sorceress (V): https://maxroll.gg/d2/guides/blizzard-fireball-sorceress
- Maxroll Lightning Sorceress (V): https://maxroll.gg/d2/guides/lightning-sorceress
- Blizzard Arreat Summit class page (V base stats): https://classic.battle.net/diablo2exp/classes/sorceress.shtml; strategy page (S): https://classic.battle.net/diablo2exp/classes/sorceressstrat.shtml
- Amazon Basin wiki Sorceress (V base stats): https://www.theamazonbasin.com/wiki/index.php?title=Sorceress
- Icy Veins Blizzard Sorceress skills (S, fetch 403): https://www.icy-veins.com/d2/blizzard-sorceress-build-skills
- Repo: `docs/research/sorc-guides-2026-11-30.md`, `docs/research/gear-sources-2026-12-03.md`, `docs/research/fixed-loadouts-rev3-2026-12-04.md`, `docs/probes/sorceress-strength-2026-12-03.md`, `internal/plandata/build-sorceress_normal30*.json`.
- Not obtained: Reddit via Arctic Shift (search endpoint timed out), YouTube transcripts, Maxroll classic-only (1.14) pages; all Maxroll/Icy Veins stat tables are D2R pages (U that classic 1.14d players follow them, S that stat rules are identical).
