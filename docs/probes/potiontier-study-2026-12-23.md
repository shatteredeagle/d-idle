# potiontier study: why the clvl 19 Amazon (seed 6212) bought only Minor Healing (2026-12-23)

> status: current. Card potiontier (TASK-75547), study only, no code changed. Source finding: docs/probes/amazonboss2-cause-2026-12-23.md finding 3.
Tags: V = read this run (log or code), S = another doc, U = unverified.

## Findings
1. (a) Vendor stock per the log (V): 1540 `shop: potion stock` lines in the run's bot log (zstdcat of `level.fresh-andariel-amazon-b_Amazon_6212.bot.log.zst`, streamed). Every one reads healing `["Minor Healing Potion/30"]` and mana `["Minor Mana Potion/60"]`: 348 lines with `maxHPTier` 2, 1192 with `maxHPTier` 4. No other tier ever appears; 0 `shop: bought` lines name Light Healing. The run is Act 1 only (Akara) until Andariel is dead.
2. (b) The plan takes the best tier (V): `internal/town/shop.go:206-219` `pickPotion` keeps stock of the kind with `belt.Tier <= maxTier` and `Cost <= budget`, sorts by tier descending, returns the first. `maxTier` is the band cap (`internal/town/belt/belt.go:128` `MaxTier`; 4 at clvl 13-30 per `plan.json`, S docs/research/akara-potion-stock-2026-12-03.md). No cap or rule is holding the tier down.
3. (c) The vendor did not stock a better tier (V table, S): Akara has Min/Max columns for hp1 and mp1 only; every potion row has level 0, levelreq 0 and no difficulty or clvl part (docs/research/akara-potion-stock-2026-12-03.md, docs/probes/potgrade-2026-12-06.md, Misc.txt read with mpqcat, S). Light comes from Act 2 (Drognan, Lysander), Healing from Act 3 (Ormus), Strong from Act 5 (Malah). Nothing was ignored by the bot. Reading a live Akara at clvl 19 is U for game.exe, but the in-run reader shows the real trade list and 1540 identical lists agree.
4. (d) Belt use (V): `shop: potion plan` lines read belt `slots` 8 (a belt with 2 rows), e.g. beltHP 6, beltMP 2, packHP 1. 1349 Minor Healing bought, `potionsUsed` 2762, 5854 `not drinking because no healing potion` lines, 8 to 13 potions drunk in the last 60 s of deaths (all V, from the amazonboss2 study). So the belt is small and a Minor potion (30 base) is weak; the fix is a stronger source, not a different pick.
5. `internal/town/potionact.go` `PotionActFor` is the pure chooser for buying in the newest unlocked act; it is not wired (header comment, V reading 2026-12-05). With Andariel the gate, Act 2 is closed, so even wired it would not help this cell.

## Verdict
True game stock; no bot-side tier choice and no table to change. No code owned or changed (the card keeps its first-guess owns removed). `config_hash` unchanged (91c76e41246d, nothing touched).

## Proposed cards (not started)
- potionpackbelt (hero lane, town): put the best pack tier (hp2 to hp4 drops) into the belt and drink it first; `docs/probes/potgrade-2026-12-06.md` already names hp2 drops sitting in the pack with Minor in the belt (U count here). Two-class test. Likely the only real lever in Act 1.
- bosskitbudget (already proposed in the amazonboss2 study): spend less gold on Minor spam and portals before the pull.
- potionact wire (bot lane, later): shop in Act 2+ once open; no effect on the Andariel gate.
- Live check (earned Amazon run): `shop: potion stock` from Drognan shows hp2 after Act 2 opens, and `shop: bought` names Light Healing.
